//go:build linux

package trash

import (
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/errors"
)

type linuxTrasher struct{}

func NewTrasher() Trasher {
	return &linuxTrasher{}
}

func (t *linuxTrasher) Supported() bool {
	return true
}

func (t *linuxTrasher) Trash(path string) (string, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", NewError(path, errors.ErrInternal, err)
	}

	info, err := os.Lstat(absPath)
	if err != nil {
		return "", NewError(absPath, categorizeError(err), err)
	}

	trashDir, err := findTrashDir(absPath)
	if err != nil {
		return "", err
	}

	filesDir := filepath.Join(trashDir, "files")
	infoDir := filepath.Join(trashDir, "info")

	if err := os.MkdirAll(filesDir, 0700); err != nil {
		return "", NewError(filesDir, categorizeError(err), err)
	}
	if err := os.MkdirAll(infoDir, 0700); err != nil {
		return "", NewError(infoDir, categorizeError(err), err)
	}

	baseName := filepath.Base(absPath)
	trashName := baseName
	trashPath := filepath.Join(filesDir, trashName)
	infoPath := filepath.Join(infoDir, trashName+".trashinfo")

	deletionDate := time.Now().Format("2006-01-02T15:04:05")
	encodedPath := pathEscape(absPath)
	trashInfo := fmt.Sprintf("[Trash Info]\nPath=%s\nDeletionDate=%s\n", encodedPath, deletionDate)

	for i := 1; ; i++ {
		f, err := os.OpenFile(infoPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err == nil {
			_, _ = f.WriteString(trashInfo)
			f.Close()
			break
		}
		if !os.IsExist(err) {
			return "", NewError(infoPath, categorizeError(err), err)
		}
		ext := filepath.Ext(baseName)
		name := baseName[:len(baseName)-len(ext)]
		trashName = fmt.Sprintf("%s.%d%s", name, i, ext)
		trashPath = filepath.Join(filesDir, trashName)
		infoPath = filepath.Join(infoDir, trashName+".trashinfo")
	}

	err = os.Rename(absPath, trashPath)
	if err != nil {
		if isCrossDevice(err) {
			err = copyAndDelete(absPath, trashPath, info)
			if err != nil {
				_ = os.Remove(infoPath)
				return "", err
			}
			return trashPath, nil
		}
		_ = os.Remove(infoPath)
		return "", NewError(absPath, categorizeError(err), err)
	}

	return trashPath, nil
}

func findTrashDir(filePath string) (string, error) {
	homeTrash := getHomeTrash()
	if homeTrash == "" {
		return "", NewError(filePath, errors.ErrInternal, fmt.Errorf("unable to determine home trash directory"))
	}

	if sameFilesystem(filePath, homeTrash) || sameFilesystem(filePath, filepath.Dir(homeTrash)) {
		return homeTrash, nil
	}

	mountPoint := findMountPoint(filePath)
	if mountPoint == "" {
		return homeTrash, nil
	}

	uid := os.Getuid()
	topTrash := filepath.Join(mountPoint, fmt.Sprintf(".Trash-%d", uid))

	if err := os.MkdirAll(topTrash, 0700); err != nil {
		return homeTrash, nil
	}

	if err := ensureSecureTrashDir(topTrash); err != nil {
		return homeTrash, nil
	}

	return topTrash, nil
}

func getHomeTrash() string {
	xdgDataHome := os.Getenv("XDG_DATA_HOME")
	if xdgDataHome != "" {
		return filepath.Join(xdgDataHome, "Trash")
	}

	home := os.Getenv("HOME")
	if home == "" {
		return ""
	}

	return filepath.Join(home, ".local", "share", "Trash")
}

func sameFilesystem(path1, path2 string) bool {
	var stat1, stat2 syscall.Stat_t

	if err := syscall.Stat(path1, &stat1); err != nil {
		return false
	}
	if err := syscall.Stat(path2, &stat2); err != nil {
		return false
	}

	return stat1.Dev == stat2.Dev
}

func findMountPoint(path string) string {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return ""
	}

	var pathStat syscall.Stat_t
	if err := syscall.Stat(absPath, &pathStat); err != nil {
		return ""
	}
	pathDev := pathStat.Dev

	current := filepath.Dir(absPath)
	for {
		parent := filepath.Dir(current)
		if parent == current {
			return current
		}

		var parentStat syscall.Stat_t
		if err := syscall.Stat(parent, &parentStat); err != nil {
			return current
		}

		if parentStat.Dev != pathDev {
			return current
		}

		current = parent
	}
}

func ensureSecureTrashDir(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}

	if !info.IsDir() {
		return fmt.Errorf("trash path is not a directory")
	}

	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("trash path is a symlink")
	}

	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return fmt.Errorf("unable to get file ownership")
	}

	if stat.Uid != uint32(os.Getuid()) {
		return fmt.Errorf("trash directory not owned by current user")
	}

	if info.Mode().Perm()&0077 != 0 {
		if err := os.Chmod(path, 0700); err != nil {
			return err
		}
	}

	return nil
}

func isCrossDevice(err error) bool {
	if linkErr, ok := err.(*os.LinkError); ok {
		if errno, ok := linkErr.Err.(syscall.Errno); ok {
			return errno == syscall.EXDEV
		}
	}
	return false
}

func copyAndDelete(src, dst string, info os.FileInfo) error {
	if info.Mode()&os.ModeSymlink != 0 {
		return copySymlinkAndDelete(src, dst)
	}
	if info.IsDir() {
		return copyDirAndDelete(src, dst, info)
	}
	return copyFileAndDelete(src, dst, info)
}

func copySymlinkAndDelete(src, dst string) error {
	target, err := os.Readlink(src)
	if err != nil {
		return NewError(src, categorizeError(err), err)
	}
	if err := os.Symlink(target, dst); err != nil {
		return NewError(dst, categorizeError(err), err)
	}
	if err := os.Remove(src); err != nil {
		return NewError(src, categorizeError(err), err)
	}
	return nil
}

func copyFileAndDelete(src, dst string, info os.FileInfo) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return NewError(src, categorizeError(err), err)
	}
	defer srcFile.Close()

	dstFile, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_EXCL, info.Mode().Perm())
	if err != nil {
		return NewError(dst, categorizeError(err), err)
	}

	_, err = io.Copy(dstFile, srcFile)
	if err != nil {
		dstFile.Close()
		_ = os.Remove(dst)
		return NewError(src, categorizeError(err), err)
	}

	if err := dstFile.Close(); err != nil {
		_ = os.Remove(dst)
		return NewError(dst, categorizeError(err), err)
	}

	if err := os.Remove(src); err != nil {
		return NewError(src, categorizeError(err), err)
	}

	return nil
}

func copyDirAndDelete(src, dst string, info os.FileInfo) error {
	if err := os.MkdirAll(dst, info.Mode().Perm()); err != nil {
		return NewError(dst, categorizeError(err), err)
	}

	entries, err := os.ReadDir(src)
	if err != nil {
		return NewError(src, categorizeError(err), err)
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		isSymlink := entry.Type()&os.ModeSymlink != 0

		if entry.Type() == 0 {
			info, err := os.Lstat(srcPath)
			if err != nil {
				return NewError(srcPath, categorizeError(err), err)
			}
			isSymlink = info.Mode()&os.ModeSymlink != 0
		}

		if isSymlink {
			if err := copySymlinkAndDelete(srcPath, dstPath); err != nil {
				return err
			}
			continue
		}

		entryInfo, err := entry.Info()
		if err != nil {
			return NewError(srcPath, categorizeError(err), err)
		}

		if err := copyAndDelete(srcPath, dstPath, entryInfo); err != nil {
			return err
		}
	}

	if err := os.Remove(src); err != nil {
		return NewError(src, categorizeError(err), err)
	}

	return nil
}

func fileExists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func categorizeError(err error) errors.Category {
	if err == nil {
		return errors.ErrInternal
	}

	if os.IsNotExist(err) {
		return errors.ErrNotExist
	}

	if os.IsPermission(err) {
		return errors.ErrPermission
	}

	if errno, ok := extractErrno(err); ok {
		switch errno {
		case syscall.ENOSPC:
			return errors.ErrNoSpace
		case syscall.EXDEV:
			return errors.ErrCrossDevice
		case syscall.EMFILE, syscall.ENFILE:
			return errors.ErrTooManyOpen
		case syscall.EIO:
			return errors.ErrIO
		case syscall.EACCES, syscall.EPERM:
			return errors.ErrPermission
		case syscall.ENOENT:
			return errors.ErrNotExist
		}
	}

	return errors.ErrIO
}

func extractErrno(err error) (syscall.Errno, bool) {
	if pathErr, ok := err.(*os.PathError); ok {
		if errno, ok := pathErr.Err.(syscall.Errno); ok {
			return errno, true
		}
	}
	if linkErr, ok := err.(*os.LinkError); ok {
		if errno, ok := linkErr.Err.(syscall.Errno); ok {
			return errno, true
		}
	}
	if errno, ok := err.(syscall.Errno); ok {
		return errno, true
	}
	return 0, false
}

func parseTrashInfo(path string) (originalPath string, deletionDate time.Time, err error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", time.Time{}, err
	}

	lines := splitLines(string(content))
	for _, line := range lines {
		if len(line) > 5 && line[:5] == "Path=" {
			encodedPath := line[5:]
			originalPath = pathUnescape(encodedPath)
		}
		if len(line) > 13 && line[:13] == "DeletionDate=" {
			dateStr := line[13:]
			deletionDate, _ = time.Parse("2006-01-02T15:04:05", dateStr)
		}
	}

	return originalPath, deletionDate, nil
}

func pathEscape(path string) string {
	return url.PathEscape(path)
}

func pathUnescape(path string) string {
	unescaped, err := url.PathUnescape(path)
	if err != nil {
		return path
	}
	return unescaped
}

func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			line := s[start:i]
			if len(line) > 0 && line[len(line)-1] == '\r' {
				line = line[:len(line)-1]
			}
			lines = append(lines, line)
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}
