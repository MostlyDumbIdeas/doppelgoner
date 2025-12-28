//go:build windows

package errors

import (
	goerrors "errors"
	"syscall"
)

const (
	ERROR_TOO_MANY_OPEN_FILES syscall.Errno = 4
	ERROR_NO_MORE_FILES       syscall.Errno = 18
	ERROR_NOT_SAME_DEVICE     syscall.Errno = 17
	ERROR_SHARING_VIOLATION   syscall.Errno = 32
	ERROR_DISK_FULL           syscall.Errno = 112
	ERROR_HANDLE_DISK_FULL    syscall.Errno = 39
)

func isTooManyFilesError(err error) bool {
	var errno syscall.Errno
	if goerrors.As(err, &errno) {
		return errno == ERROR_TOO_MANY_OPEN_FILES || errno == ERROR_NO_MORE_FILES
	}
	return false
}

func categorizeErrno(err error) (Category, bool) {
	var errno syscall.Errno
	if !goerrors.As(err, &errno) {
		return ErrIO, false
	}

	switch errno {
	case ERROR_TOO_MANY_OPEN_FILES, ERROR_NO_MORE_FILES:
		return ErrTooManyOpen, true
	case ERROR_DISK_FULL, ERROR_HANDLE_DISK_FULL:
		return ErrNoSpace, true
	case ERROR_NOT_SAME_DEVICE:
		return ErrCrossDevice, true
	case syscall.ERROR_ACCESS_DENIED:
		return ErrPermission, true
	case syscall.ERROR_FILE_NOT_FOUND, syscall.ERROR_PATH_NOT_FOUND:
		return ErrNotExist, true
	}

	return ErrIO, false
}
