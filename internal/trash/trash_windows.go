//go:build windows

package trash

import (
	"os"
	"path/filepath"
	"unsafe"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/errors"
	"golang.org/x/sys/windows"
)

const (
	FO_DELETE          = 0x0003
	FOF_ALLOWUNDO      = 0x0040
	FOF_NOCONFIRMATION = 0x0010
	FOF_NOERRORUI      = 0x0400
	FOF_SILENT         = 0x0004
)

type SHFILEOPSTRUCTW struct {
	hwnd                  uintptr
	wFunc                 uint32
	pFrom                 *uint16
	pTo                   *uint16
	fFlags                uint16
	fAnyOperationsAborted int32
	hNameMappings         uintptr
	lpszProgressTitle     *uint16
}

var (
	shell32              = windows.NewLazySystemDLL("shell32.dll")
	procSHFileOperationW = shell32.NewProc("SHFileOperationW")
)

type windowsTrasher struct{}

func NewTrasher() Trasher {
	return &windowsTrasher{}
}

func (t *windowsTrasher) Supported() bool {
	return true
}

func (t *windowsTrasher) Trash(path string) (string, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", NewError(path, errors.ErrInternal, err)
	}

	pathW, err := windows.UTF16FromString(absPath)
	if err != nil {
		return "", NewError(absPath, errors.ErrInternal, err)
	}
	pathW = append(pathW, 0)

	op := SHFILEOPSTRUCTW{
		wFunc:  FO_DELETE,
		pFrom:  &pathW[0],
		fFlags: FOF_ALLOWUNDO | FOF_NOCONFIRMATION | FOF_NOERRORUI | FOF_SILENT,
	}

	ret, _, _ := procSHFileOperationW.Call(uintptr(unsafe.Pointer(&op)))
	if ret != 0 {
		return "", NewError(absPath, mapSHFileOperationError(int(ret)), &shFileOpError{code: int(ret)})
	}

	if op.fAnyOperationsAborted != 0 {
		return "", NewError(absPath, errors.ErrInternal, &shFileOpError{code: -1, aborted: true})
	}

	recyclePath := getRecycleBinPath(absPath)
	return recyclePath, nil
}

type shFileOpError struct {
	code    int
	aborted bool
}

func (e *shFileOpError) Error() string {
	if e.aborted {
		return "operation was aborted"
	}
	return mapSHFileOpErrorMessage(e.code)
}

func mapSHFileOpErrorMessage(code int) string {
	switch code {
	case 0x71:
		return "source and destination are the same file"
	case 0x72:
		return "multiple file paths were specified but destination is not a directory"
	case 0x73:
		return "rename operation failed"
	case 0x74:
		return "source is a root directory"
	case 0x75:
		return "operation cancelled by user"
	case 0x76:
		return "destination is a subtree of source"
	case 0x78:
		return "security settings denied access"
	case 0x79:
		return "source or destination path exceeded MAX_PATH"
	case 0x7A:
		return "source contains multiple paths with different roots"
	case 0x7C:
		return "path is invalid"
	case 0x7D:
		return "source and destination have same root but different network locations"
	case 0x7E:
		return "destination path exists"
	case 0x80:
		return "destination exists but is a file not a directory"
	case 0x81:
		return "destination exists but is a directory not a file"
	case 0x82:
		return "file is too large for destination file system"
	case 0x83:
		return "source is a read-only CD-ROM"
	case 0x84:
		return "source is a read-only DVD"
	case 0x85:
		return "source is a writable CD"
	case 0x86:
		return "file exceeded MAX_PATH"
	case 0x87:
		return "destination folder is a registered virtual folder"
	case 0x88:
		return "destination is a virtual folder"
	case 0xB7:
		return "MAX_PATH exceeded"
	case 0x402:
		return "unknown error with path"
	case 0x10000:
		return "unspecified error"
	case 0x10074:
		return "destination is a root directory"
	default:
		return "file operation error"
	}
}

func mapSHFileOperationError(code int) errors.Category {
	switch code {
	case 0x78:
		return errors.ErrPermission
	case 0x7C, 0x402:
		return errors.ErrNotExist
	case 0x82:
		return errors.ErrNoSpace
	default:
		return errors.ErrIO
	}
}

func getRecycleBinPath(originalPath string) string {
	return ""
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

	return errors.ErrIO
}
