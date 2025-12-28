//go:build !windows

package hash

import (
	"errors"
	"syscall"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/scan"
)

func isTooManyFilesError(err error) bool {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return errno == syscall.EMFILE || errno == syscall.ENFILE
	}
	return false
}

func categorizeErrno(err error) (scan.ErrorCategory, bool) {
	var errno syscall.Errno
	if !errors.As(err, &errno) {
		return scan.ErrIO, false
	}

	switch errno {
	case syscall.EMFILE, syscall.ENFILE:
		return scan.ErrTooManyOpen, true
	case syscall.ENOSPC:
		return scan.ErrNoSpace, true
	case syscall.EXDEV:
		return scan.ErrCrossDevice, true
	case syscall.EIO:
		return scan.ErrIO, true
	case syscall.EACCES, syscall.EPERM:
		return scan.ErrPermission, true
	case syscall.ENOENT:
		return scan.ErrNotExist, true
	}

	return scan.ErrIO, false
}
