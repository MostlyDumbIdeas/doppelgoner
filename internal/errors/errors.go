package errors

import (
	"fmt"
	"time"
)

type Category int

const (
	ErrPermission Category = iota
	ErrNotExist
	ErrIO
	ErrTooManyOpen
	ErrNoSpace
	ErrCrossDevice
	ErrInternal
)

func (c Category) String() string {
	switch c {
	case ErrPermission:
		return "permission denied"
	case ErrNotExist:
		return "file not found"
	case ErrIO:
		return "I/O error"
	case ErrTooManyOpen:
		return "too many open files"
	case ErrNoSpace:
		return "no space left"
	case ErrCrossDevice:
		return "cross-device operation"
	case ErrInternal:
		return "internal error"
	default:
		return "unknown error"
	}
}

type ScanError struct {
	Path     string
	Category Category
	Err      error
	Time     time.Time
}

func (e ScanError) Error() string {
	return fmt.Sprintf("%s: %s: %v", e.Category, e.Path, e.Err)
}

func (e ScanError) Unwrap() error {
	return e.Err
}
