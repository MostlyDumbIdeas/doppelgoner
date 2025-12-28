package errors

import (
	"os"
	"time"
)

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

func WrapError(path string, err error) ScanError {
	return ScanError{
		Path:     path,
		Category: CategorizeError(err),
		Err:      err,
		Time:     time.Now(),
	}
}

func IsTooManyFilesError(err error) bool {
	return isTooManyFilesError(err)
}
