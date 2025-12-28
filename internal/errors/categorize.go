package errors

import (
	"os"
	"time"
)

// CategorizeError classifies an error into a POSIX-aligned category.
func CategorizeError(err error) Category {
	if err == nil {
		return ErrInternal
	}

	if os.IsNotExist(err) {
		return ErrNotExist
	}

	if os.IsPermission(err) {
		return ErrPermission
	}

	if cat, ok := categorizeErrno(err); ok {
		return cat
	}

	return ErrIO
}

// WrapError creates a ScanError with the appropriate category and timestamp.
func WrapError(path string, err error) ScanError {
	return ScanError{
		Path:     path,
		Category: CategorizeError(err),
		Err:      err,
		Time:     time.Now(),
	}
}

// IsTooManyFilesError returns true if the error is EMFILE or ENFILE.
func IsTooManyFilesError(err error) bool {
	return isTooManyFilesError(err)
}
