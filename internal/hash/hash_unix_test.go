//go:build !windows

package hash

import (
	"context"
	goerrors "errors"
	"fmt"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/errors"
)

func TestCategorizeError_Unix(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected errors.Category
	}{
		{"EMFILE", syscall.EMFILE, errors.ErrTooManyOpen},
		{"ENFILE", syscall.ENFILE, errors.ErrTooManyOpen},
		{"ENOSPC", syscall.ENOSPC, errors.ErrNoSpace},
		{"EXDEV", syscall.EXDEV, errors.ErrCrossDevice},
		{"EIO", syscall.EIO, errors.ErrIO},
		{"EACCES", syscall.EACCES, errors.ErrPermission},
		{"EPERM", syscall.EPERM, errors.ErrPermission},
		{"ENOENT", syscall.ENOENT, errors.ErrNotExist},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CategorizeError(tt.err)
			if got != tt.expected {
				t.Errorf("CategorizeError(%v) = %v, want %v", tt.err, got, tt.expected)
			}
		})
	}
}

func TestIsTooManyFilesError_Unix(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{"EMFILE", syscall.EMFILE, true},
		{"ENFILE", syscall.ENFILE, true},
		{"other errno", syscall.ENOENT, false},
		{"regular error", goerrors.New("test"), false},
		{"nil", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isTooManyFilesError(tt.err)
			if got != tt.expected {
				t.Errorf("isTooManyFilesError(%v) = %v, want %v", tt.err, got, tt.expected)
			}
		})
	}
}

func TestWithFileLimit_EMFILERetry(t *testing.T) {
	var attempts int32

	err := WithFileLimit(context.Background(), func() error {
		count := atomic.AddInt32(&attempts, 1)
		if count < 3 {
			return syscall.EMFILE
		}
		return nil
	})

	if err != nil {
		t.Errorf("expected success after retries, got: %v", err)
	}

	if attempts != 3 {
		t.Errorf("expected 3 attempts, got %d", attempts)
	}
}

func TestWithFileLimit_EMFILEExhaustsRetries(t *testing.T) {
	var attempts int32

	err := WithFileLimit(context.Background(), func() error {
		atomic.AddInt32(&attempts, 1)
		return syscall.EMFILE
	})

	if err == nil {
		t.Error("expected error after exhausting retries")
	}

	if !isTooManyFilesError(err) {
		t.Errorf("expected EMFILE error, got: %v", err)
	}

	if attempts != 3 {
		t.Errorf("expected 3 attempts, got %d", attempts)
	}
}

func TestWithFileLimit_BackoffBeforeRetry(t *testing.T) {
	var timestamps []time.Time

	start := time.Now()
	err := WithFileLimit(context.Background(), func() error {
		timestamps = append(timestamps, time.Now())
		if len(timestamps) < 3 {
			return syscall.EMFILE
		}
		return nil
	})

	if err != nil {
		t.Errorf("expected success, got: %v", err)
	}

	if len(timestamps) != 3 {
		t.Fatalf("expected 3 timestamps, got %d", len(timestamps))
	}

	firstToSecond := timestamps[1].Sub(timestamps[0])
	if firstToSecond < 90*time.Millisecond {
		t.Errorf("expected ~100ms backoff between 1st and 2nd attempt, got %v", firstToSecond)
	}

	secondToThird := timestamps[2].Sub(timestamps[1])
	if secondToThird < 180*time.Millisecond {
		t.Errorf("expected ~200ms backoff between 2nd and 3rd attempt, got %v", secondToThird)
	}

	totalTime := timestamps[2].Sub(start)
	if totalTime < 280*time.Millisecond {
		t.Errorf("expected at least 280ms total time for retries, got %v", totalTime)
	}
}

func TestIsTooManyFilesError_WrappedErrno(t *testing.T) {
	wrapped := fmt.Errorf("file operation failed: %w", syscall.EMFILE)
	if !isTooManyFilesError(wrapped) {
		t.Error("expected wrapped EMFILE to be detected")
	}

	doubleWrapped := fmt.Errorf("outer: %w", fmt.Errorf("inner: %w", syscall.ENFILE))
	if !isTooManyFilesError(doubleWrapped) {
		t.Error("expected double-wrapped ENFILE to be detected")
	}
}

func TestCategorizeError_WrappedErrno(t *testing.T) {
	wrapped := fmt.Errorf("disk full: %w", syscall.ENOSPC)
	if CategorizeError(wrapped) != errors.ErrNoSpace {
		t.Error("expected wrapped ENOSPC to be categorized as ErrNoSpace")
	}

	wrappedPerm := fmt.Errorf("access denied: %w", syscall.EACCES)
	if CategorizeError(wrappedPerm) != errors.ErrPermission {
		t.Error("expected wrapped EACCES to be categorized as ErrPermission")
	}
}
