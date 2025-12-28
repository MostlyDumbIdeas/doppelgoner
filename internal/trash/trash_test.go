package trash

import (
	"errors"
	"testing"

	errs "github.com/MostlyDumbIdeas/doppelgoner/internal/errors"
)

func TestErrorInterface(t *testing.T) {
	originalErr := errors.New("original error")
	trashErr := NewError("/path/to/file", errs.ErrPermission, originalErr)

	if trashErr.Path != "/path/to/file" {
		t.Errorf("expected path '/path/to/file', got %q", trashErr.Path)
	}

	if trashErr.Category != errs.ErrPermission {
		t.Errorf("expected category ErrPermission, got %v", trashErr.Category)
	}

	if !errors.Is(trashErr.Unwrap(), originalErr) {
		t.Error("expected Unwrap to return original error")
	}

	if trashErr.Time.IsZero() {
		t.Error("expected time to be set")
	}

	errStr := trashErr.Error()
	if errStr == "" {
		t.Error("expected non-empty error string")
	}
}

func TestNewTrasher(t *testing.T) {
	trasher := NewTrasher()
	if trasher == nil {
		t.Fatal("expected non-nil trasher")
	}
}

func TestTrasherSupported(t *testing.T) {
	trasher := NewTrasher()
	supported := trasher.Supported()
	t.Logf("Trash supported on this platform: %v", supported)
}
