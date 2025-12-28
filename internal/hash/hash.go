package hash

import (
	"context"
	goerrors "errors"
	"os"
	"sync"
	"time"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/errors"
)

const (
	PartialHashSize    = 8 * 1024
	FullHashBufferSize = 64 * 1024
	DefaultFileLimit   = 256
)

var (
	initOnce      sync.Once
	fileSemaphore chan struct{}
	fileLimit     int = DefaultFileLimit
	fileLimitMu   sync.RWMutex
)

var partialBufPool = sync.Pool{
	New: func() interface{} {
		b := make([]byte, PartialHashSize)
		return &b
	},
}

var fullBufPool = sync.Pool{
	New: func() interface{} {
		b := make([]byte, FullHashBufferSize)
		return &b
	},
}

func initSemaphore() {
	initOnce.Do(func() {
		fileLimitMu.RLock()
		limit := fileLimit
		fileLimitMu.RUnlock()
		fileSemaphore = make(chan struct{}, limit)
	})
}

func SetFileLimit(limit int) {
	fileLimitMu.Lock()
	defer fileLimitMu.Unlock()
	if limit <= 0 {
		limit = DefaultFileLimit
	}
	fileLimit = limit
}

func GetFileLimit() int {
	fileLimitMu.RLock()
	defer fileLimitMu.RUnlock()
	return fileLimit
}

func WithFileLimit(ctx context.Context, fn func() error) error {
	const maxRetries = 3
	const backoffBase = 100 * time.Millisecond

	initSemaphore()

	if err := ctx.Err(); err != nil {
		return err
	}

	var lastErr error
	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			backoff := backoffBase * time.Duration(1<<(attempt-1))
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case fileSemaphore <- struct{}{}:
			err := fn()
			<-fileSemaphore
			if err == nil {
				return nil
			}
			if !isTooManyFilesError(err) {
				return err
			}
			lastErr = err
		}
	}

	if lastErr != nil {
		return lastErr
	}
	return goerrors.New("failed to acquire file handle")
}

func CategorizeError(err error) errors.Category {
	if err == nil {
		return errors.ErrInternal
	}

	if os.IsNotExist(err) {
		return errors.ErrNotExist
	}

	if os.IsPermission(err) {
		return errors.ErrPermission
	}

	if cat, ok := categorizeErrno(err); ok {
		return cat
	}

	return errors.ErrIO
}

func WrapError(path string, err error) errors.ScanError {
	return errors.ScanError{
		Path:     path,
		Category: CategorizeError(err),
		Err:      err,
		Time:     time.Now(),
	}
}
