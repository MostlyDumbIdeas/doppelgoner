package security

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewPathValidator(t *testing.T) {
	t.Run("valid roots", func(t *testing.T) {
		tmpDir := t.TempDir()
		v, err := NewPathValidator([]string{tmpDir})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(v.AllowedRoots()) != 1 {
			t.Errorf("expected 1 root, got %d", len(v.AllowedRoots()))
		}
	})

	t.Run("empty roots", func(t *testing.T) {
		_, err := NewPathValidator(nil)
		if err == nil {
			t.Error("expected error for empty roots")
		}
	})
}

func TestPathValidator_ValidatePath(t *testing.T) {
	tmpDir := t.TempDir()
	subDir := filepath.Join(tmpDir, "subdir")
	if err := os.Mkdir(subDir, 0750); err != nil {
		t.Fatalf("failed to create subdir: %v", err)
	}
	testFile := filepath.Join(subDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("test"), 0600); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	v, err := NewPathValidator([]string{tmpDir})
	if err != nil {
		t.Fatalf("failed to create validator: %v", err)
	}

	t.Run("path within root", func(t *testing.T) {
		if err := v.ValidatePath(testFile); err != nil {
			t.Errorf("unexpected error for valid path: %v", err)
		}
	})

	t.Run("root path itself", func(t *testing.T) {
		if err := v.ValidatePath(tmpDir); err != nil {
			t.Errorf("unexpected error for root path: %v", err)
		}
	})

	t.Run("path outside root", func(t *testing.T) {
		outsidePath := "/some/other/path"
		if err := v.ValidatePath(outsidePath); err == nil {
			t.Error("expected error for path outside root")
		}
	})
}

func TestPathValidator_ValidatePathForDeletion(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("test"), 0600); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	v, err := NewPathValidator([]string{tmpDir})
	if err != nil {
		t.Fatalf("failed to create validator: %v", err)
	}

	t.Run("valid file", func(t *testing.T) {
		if err := v.ValidatePathForDeletion(testFile); err != nil {
			t.Errorf("unexpected error for valid file: %v", err)
		}
	})

	t.Run("non-existent file", func(t *testing.T) {
		nonExistent := filepath.Join(tmpDir, "nonexistent.txt")
		if err := v.ValidatePathForDeletion(nonExistent); err == nil {
			t.Error("expected error for non-existent file")
		}
	})
}

func TestPathValidator_Symlinks(t *testing.T) {
	tmpDir := t.TempDir()
	subDir := filepath.Join(tmpDir, "subdir")
	if err := os.Mkdir(subDir, 0750); err != nil {
		t.Fatalf("failed to create subdir: %v", err)
	}
	testFile := filepath.Join(subDir, "real.txt")
	if err := os.WriteFile(testFile, []byte("test"), 0600); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	symlinkWithin := filepath.Join(tmpDir, "link_within.txt")
	if err := os.Symlink(testFile, symlinkWithin); err != nil {
		t.Skipf("cannot create symlinks: %v", err)
	}

	v, err := NewPathValidator([]string{tmpDir})
	if err != nil {
		t.Fatalf("failed to create validator: %v", err)
	}

	t.Run("symlink within root", func(t *testing.T) {
		if err := v.ValidatePathForDeletion(symlinkWithin); err != nil {
			t.Errorf("unexpected error for symlink within root: %v", err)
		}
	})
}

func TestIsWithinRoot(t *testing.T) {
	tests := []struct {
		path     string
		root     string
		expected bool
	}{
		{"/home/user/file.txt", "/home/user", true},
		{"/home/user", "/home/user", true},
		{"/home/username/file.txt", "/home/user", false},
		{"/home/other/file.txt", "/home/user", false},
		{"/home/user/../other/file.txt", "/home/user", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := isWithinRoot(tt.path, tt.root)
			if got != tt.expected {
				t.Errorf("isWithinRoot(%q, %q) = %v, want %v",
					tt.path, tt.root, got, tt.expected)
			}
		})
	}
}

func TestIsRunningAsRoot(t *testing.T) {
	isRoot := IsRunningAsRoot()
	uid := GetEffectiveUserID()
	t.Logf("IsRunningAsRoot: %v, UID: %d", isRoot, uid)
}
