//go:build !windows

package errors

import (
	goerrors "errors"
	"syscall"
)

func isTooManyFilesError(err error) bool {
	var errno syscall.Errno
	if goerrors.As(err, &errno) {
		return errno == syscall.EMFILE || errno == syscall.ENFILE
	}
	return false
}

func categorizeErrno(err error) (Category, bool) {
	var errno syscall.Errno
	if !goerrors.As(err, &errno) {
		return ErrIO, false
	}

	switch errno { //nolint:exhaustive
	case syscall.EMFILE, syscall.ENFILE:
		return ErrTooManyOpen, true
	case syscall.ENOSPC:
		return ErrNoSpace, true
	case syscall.EXDEV:
		return ErrCrossDevice, true
	case syscall.EIO:
		return ErrIO, true
	case syscall.EACCES, syscall.EPERM:
		return ErrPermission, true
	case syscall.ENOENT:
		return ErrNotExist, true
	default:
		return ErrIO, false
	}
}
