//go:build !windows

package hash

import (
	goerrors "errors"
	"syscall"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/errors"
)

func isTooManyFilesError(err error) bool {
	var errno syscall.Errno
	if goerrors.As(err, &errno) {
		return errno == syscall.EMFILE || errno == syscall.ENFILE
	}
	return false
}

func categorizeErrno(err error) (errors.Category, bool) {
	var errno syscall.Errno
	if !goerrors.As(err, &errno) {
		return errors.ErrIO, false
	}

	switch errno {
	case syscall.EMFILE, syscall.ENFILE:
		return errors.ErrTooManyOpen, true
	case syscall.ENOSPC:
		return errors.ErrNoSpace, true
	case syscall.EXDEV:
		return errors.ErrCrossDevice, true
	case syscall.EIO:
		return errors.ErrIO, true
	case syscall.EACCES, syscall.EPERM:
		return errors.ErrPermission, true
	case syscall.ENOENT:
		return errors.ErrNotExist, true
	}

	return errors.ErrIO, false
}
