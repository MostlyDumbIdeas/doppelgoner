package scan

import (
	goerrors "errors"
	"os"
	"testing"
	"time"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/errors"
)

func TestCategorizeError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected errors.Category
	}{
		{
			name:     "nil error",
			err:      nil,
			expected: errors.ErrInternal,
		},
		{
			name:     "not exist error",
			err:      os.ErrNotExist,
			expected: errors.ErrNotExist,
		},
		{
			name:     "permission error",
			err:      os.ErrPermission,
			expected: errors.ErrPermission,
		},
		{
			name:     "generic error",
			err:      goerrors.New("some error"),
			expected: errors.ErrIO,
		},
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

func TestWrapError(t *testing.T) {
	testErr := os.ErrPermission
	scanErr := WrapError("/test/path", testErr)

	if scanErr.Path != "/test/path" {
		t.Errorf("Path = %q, want %q", scanErr.Path, "/test/path")
	}
	if scanErr.Category != errors.ErrPermission {
		t.Errorf("Category = %v, want %v", scanErr.Category, errors.ErrPermission)
	}
	if !goerrors.Is(scanErr.Err, testErr) {
		t.Errorf("Err = %v, want %v", scanErr.Err, testErr)
	}
	if scanErr.Time.IsZero() {
		t.Error("Time should not be zero")
	}
}

func TestNewExecutionError(t *testing.T) {
	testErr := os.ErrNotExist
	execErr := NewExecutionError("/test/path", ActionDelete, testErr)

	if execErr.Path != "/test/path" {
		t.Errorf("Path = %q, want %q", execErr.Path, "/test/path")
	}
	if execErr.Action != ActionDelete {
		t.Errorf("Action = %v, want %v", execErr.Action, ActionDelete)
	}
	if execErr.Category != errors.ErrNotExist {
		t.Errorf("Category = %v, want %v", execErr.Category, errors.ErrNotExist)
	}
	if !goerrors.Is(execErr.Err, testErr) {
		t.Errorf("Err = %v, want %v", execErr.Err, testErr)
	}
}

func TestSummarizeErrors(t *testing.T) {
	testErrors := []ScanError{
		{Path: "/a", Category: errors.ErrPermission, Err: os.ErrPermission, Time: time.Now()},
		{Path: "/b", Category: errors.ErrPermission, Err: os.ErrPermission, Time: time.Now()},
		{Path: "/c", Category: errors.ErrNotExist, Err: os.ErrNotExist, Time: time.Now()},
		{Path: "/d", Category: errors.ErrIO, Err: goerrors.New("io error"), Time: time.Now()},
	}

	summary := SummarizeErrors(testErrors)

	if summary.Total != 4 {
		t.Errorf("Total = %d, want %d", summary.Total, 4)
	}

	if !summary.HasErrors() {
		t.Error("HasErrors() = false, want true")
	}

	if summary.CountByCategory(errors.ErrPermission) != 2 {
		t.Errorf("CountByCategory(ErrPermission) = %d, want %d",
			summary.CountByCategory(errors.ErrPermission), 2)
	}

	if summary.CountByCategory(errors.ErrNotExist) != 1 {
		t.Errorf("CountByCategory(ErrNotExist) = %d, want %d",
			summary.CountByCategory(errors.ErrNotExist), 1)
	}

	if summary.SamplePaths[errors.ErrPermission] != "/a" {
		t.Errorf("SamplePaths[ErrPermission] = %q, want %q",
			summary.SamplePaths[errors.ErrPermission], "/a")
	}
}

func TestSummarizeErrorsEmpty(t *testing.T) {
	summary := SummarizeErrors(nil)

	if summary.Total != 0 {
		t.Errorf("Total = %d, want %d", summary.Total, 0)
	}

	if summary.HasErrors() {
		t.Error("HasErrors() = true, want false")
	}

	if summary.CountByCategory(errors.ErrPermission) != 0 {
		t.Errorf("CountByCategory should return 0 for empty summary")
	}
}
