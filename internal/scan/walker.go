package scan

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/config"
)

type devInode struct {
	dev uint64
	ino uint64
}

// WalkResult holds files discovered during a walk along with any errors.
type WalkResult struct {
	Files  []FileInfo
	Errors []ScanError
}

// Walker traverses directory trees collecting file metadata.
type Walker struct {
	roots          []string
	minSize        int64
	maxSize        int64
	includeHidden  bool
	followSymlinks bool
	ignorePatterns []string
}

// NewWalker creates a Walker configured from the given roots and config.
func NewWalker(roots []string, cfg *config.Config) *Walker {
	return &Walker{
		roots:          roots,
		minSize:        cfg.MinSizeBytes(),
		maxSize:        cfg.MaxSizeBytes(),
		includeHidden:  cfg.Hidden,
		followSymlinks: cfg.FollowSymlinks,
		ignorePatterns: cfg.Ignore,
	}
}

const (
	progressFileInterval = 100
	progressTimeInterval = 100 * time.Millisecond
	initialFilesCapacity = 10000
)

// Walk traverses the roots and returns discovered files. Errors are logged but not returned.
func (w *Walker) Walk(ctx context.Context, progress chan<- ScanProgress) ([]FileInfo, error) {
	result := w.WalkWithErrors(ctx, progress)
	if ctx.Err() != nil {
		return result.Files, ctx.Err()
	}
	return result.Files, nil
}

// WalkWithErrors traverses the roots and returns files along with collected errors.
func (w *Walker) WalkWithErrors(ctx context.Context, progress chan<- ScanProgress) WalkResult {
	files := make([]FileInfo, 0, initialFilesCapacity)
	var scanErrors []ScanError
	visited := make(map[devInode]string)
	var filesScanned int
	var bytesScanned int64
	lastProgressTime := time.Now()

	sendProgress := func(currentPath string) {
		if progress == nil {
			return
		}
		select {
		case progress <- ScanProgress{
			Phase:        PhaseEnumerating,
			FilesScanned: filesScanned,
			BytesScanned: bytesScanned,
			CurrentPath:  currentPath,
		}:
		default:
		}
	}

	collectError := func(path string, err error) {
		category := categorizeError(err)
		scanErrors = append(scanErrors, ScanError{
			Path:     path,
			Category: category,
			Err:      err,
			Time:     time.Now(),
		})
	}

	for _, root := range w.roots {
		expandedRoot := expandPath(root)
		absRoot, err := filepath.Abs(expandedRoot)
		if err != nil {
			collectError(root, err)
			continue
		}

		err = filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, err error) error {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}

			if err != nil {
				collectError(path, err)
				return nil
			}

			name := d.Name()

			if !w.includeHidden && isHidden(name, path) {
				if d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}

			if w.shouldIgnore(name) {
				if d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}

			if d.IsDir() {
				return nil
			}

			isSymlink := d.Type()&os.ModeSymlink != 0

			if isSymlink && !w.followSymlinks {
				return nil
			}

			info, err := d.Info()
			if err != nil {
				collectError(path, err)
				return nil
			}

			if isSymlink {
				resolved, err := filepath.EvalSymlinks(path)
				if err != nil {
					collectError(path, err)
					return nil
				}

				resolvedInfo, err := os.Stat(resolved)
				if err != nil {
					collectError(path, err)
					return nil
				}

				dev, ino := getDevInode(resolvedInfo, resolved)
				if ino != 0 {
					key := devInode{dev: dev, ino: ino}
					if _, ok := visited[key]; ok {
						return nil
					}
					visited[key] = resolved
				}

				info = resolvedInfo
			}

			if !info.Mode().IsRegular() {
				return nil
			}

			dev, ino := getDevInode(info, path)
			if ino != 0 {
				key := devInode{dev: dev, ino: ino}
				if _, ok := visited[key]; ok {
					return nil
				}
				visited[key] = path
			}

			size := info.Size()
			if size < w.minSize {
				return nil
			}
			if w.maxSize >= 0 && size > w.maxSize {
				return nil
			}

			files = append(files, FileInfo{
				Path:    path,
				Size:    size,
				ModTime: info.ModTime(),
			})

			filesScanned++
			bytesScanned += size

			if filesScanned%progressFileInterval == 0 || time.Since(lastProgressTime) >= progressTimeInterval {
				sendProgress(path)
				lastProgressTime = time.Now()
			}

			return nil
		})

		if err != nil && !errors.Is(err, context.Canceled) {
			collectError(absRoot, err)
		}

		if ctx.Err() != nil {
			return WalkResult{Files: files, Errors: scanErrors}
		}
	}

	sendProgress("")

	return WalkResult{Files: files, Errors: scanErrors}
}

func (w *Walker) shouldIgnore(name string) bool {
	for _, pattern := range w.ignorePatterns {
		if matched, _ := filepath.Match(pattern, name); matched {
			return true
		}
	}
	return false
}

func expandPath(p string) string {
	if strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

func categorizeError(err error) ErrorCategory {
	if os.IsPermission(err) {
		return ErrPermission
	}
	if os.IsNotExist(err) {
		return ErrNotExist
	}
	return ErrIO
}
