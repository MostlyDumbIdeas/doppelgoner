//go:build windows

package hash

import (
	"errors"
	"syscall"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/scan"
)

const (
	ERROR_TOO_MANY_OPEN_FILES syscall.Errno = 4
	ERROR_NO_MORE_FILES       syscall.Errno = 18
	ERROR_SHARING_VIOLATION   syscall.Errno = 32
	ERROR_DISK_FULL           syscall.Errno = 112
	ERROR_HANDLE_DISK_FULL    syscall.Errno = 39
)

func isTooManyFilesError(err error) bool {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return errno == ERROR_TOO_MANY_OPEN_FILES || errno == ERROR_NO_MORE_FILES
	}
	return false
}

func categorizeErrno(err error) (scan.ErrorCategory, bool) {
	var errno syscall.Errno
	if !errors.As(err, &errno) {
		return scan.ErrIO, false
	}

	switch errno {
	case ERROR_TOO_MANY_OPEN_FILES, ERROR_NO_MORE_FILES:
		return scan.ErrTooManyOpen, true
	case ERROR_DISK_FULL, ERROR_HANDLE_DISK_FULL:
		return scan.ErrNoSpace, true
	case syscall.ERROR_ACCESS_DENIED:
		return scan.ErrPermission, true
	case syscall.ERROR_FILE_NOT_FOUND, syscall.ERROR_PATH_NOT_FOUND:
		return scan.ErrNotExist, true
	}

	return scan.ErrIO, false
}
