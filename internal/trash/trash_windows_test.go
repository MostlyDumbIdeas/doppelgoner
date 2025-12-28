//go:build windows

package trash

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	errs "github.com/MostlyDumbIdeas/doppelgoner/internal/errors"
)

func TestWindowsTrasher_Supported(t *testing.T) {
	trasher := NewTrasher()
	if !trasher.Supported() {
		t.Error("expected Windows trasher to be supported on Windows")
	}
}

func TestWindowsTrasher_TrashFile(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("skipping test in CI environment - requires recycle bin")
	}

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "testfile.txt")
	if err := os.WriteFile(testFile, []byte("test content"), 0644); err != nil {
		t.Fatal(err)
	}

	trasher := NewTrasher()
	if !trasher.Supported() {
		t.Skip("trash not supported on this system")
	}

	trashPath, err := trasher.Trash(testFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := os.Stat(testFile); !os.IsNotExist(err) {
		t.Error("expected original file to be removed")
	}

	t.Logf("file moved to: %s", trashPath)
}

func TestWindowsTrasher_FileNotFound(t *testing.T) {
	trasher := NewTrasher()
	_, err := trasher.Trash("C:\\nonexistent\\file\\path\\12345abcde.txt")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}

	var trashErr Error
	if !errors.As(err, &trashErr) {
		t.Fatalf("expected Error, got %T", err)
	}

	if trashErr.Category != errs.ErrNotExist {
		t.Errorf("expected ErrNotExist, got %v", trashErr.Category)
	}
}

func TestWindowsTrasher_TrashDirectory(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("skipping test in CI environment - requires recycle bin")
	}

	tmpDir := t.TempDir()
	testDir := filepath.Join(tmpDir, "testdir")
	if err := os.Mkdir(testDir, 0755); err != nil {
		t.Fatal(err)
	}

	testFile := filepath.Join(testDir, "file.txt")
	if err := os.WriteFile(testFile, []byte("content"), 0644); err != nil {
		t.Fatal(err)
	}

	trasher := NewTrasher()
	if !trasher.Supported() {
		t.Skip("trash not supported on this system")
	}

	trashPath, err := trasher.Trash(testDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := os.Stat(testDir); !os.IsNotExist(err) {
		t.Error("expected original directory to be removed")
	}

	t.Logf("directory moved to: %s", trashPath)
}

func TestGetRecycleBinPath(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"C:\\Users\\test\\file.txt", ""},
		{"D:\\Data\\folder", ""},
	}

	for _, tt := range tests {
		got := getRecycleBinPath(tt.input)
		if got != tt.expected {
			t.Errorf("getRecycleBinPath(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestMapSHFileOpErrorMessage(t *testing.T) {
	tests := []struct {
		code     int
		expected string
	}{
		{0x78, "security settings denied access"},
		{0x7C, "path is invalid"},
		{0x82, "file is too large for destination file system"},
		{0x9999, "file operation error"},
	}

	for _, tt := range tests {
		got := mapSHFileOpErrorMessage(tt.code)
		if got != tt.expected {
			t.Errorf("mapSHFileOpErrorMessage(%d) = %q, want %q", tt.code, got, tt.expected)
		}
	}
}

func TestMapSHFileOperationError(t *testing.T) {
	tests := []struct {
		code     int
		expected errs.Category
	}{
		{0x78, errs.ErrPermission},
		{0x7C, errs.ErrNotExist},
		{0x402, errs.ErrNotExist},
		{0x82, errs.ErrNoSpace},
		{0x9999, errs.ErrIO},
	}

	for _, tt := range tests {
		got := mapSHFileOperationError(tt.code)
		if got != tt.expected {
			t.Errorf("mapSHFileOperationError(%d) = %v, want %v", tt.code, got, tt.expected)
		}
	}
}

func TestCategorizeError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected errs.Category
	}{
		{"nil", nil, errs.ErrInternal},
		{"not exist", os.ErrNotExist, errs.ErrNotExist},
		{"permission", os.ErrPermission, errs.ErrPermission},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := categorizeError(tt.err)
			if got != tt.expected {
				t.Errorf("categorizeError(%v) = %v, want %v", tt.err, got, tt.expected)
			}
		})
	}
}

func TestShFileOpError(t *testing.T) {
	err := &shFileOpError{code: 0x78}
	if err.Error() != "security settings denied access" {
		t.Errorf("expected 'security settings denied access', got %q", err.Error())
	}

	abortedErr := &shFileOpError{code: -1, aborted: true}
	if abortedErr.Error() != "operation was aborted" {
		t.Errorf("expected 'operation was aborted', got %q", abortedErr.Error())
	}
}

