//go:build darwin

package trash

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	errs "github.com/MostlyDumbIdeas/doppelgoner/internal/errors"
)

func TestDarwinTrasher_Supported(t *testing.T) {
	trasher := NewTrasher()
	supported := trasher.Supported()

	_, osascriptErr := exec.LookPath("osascript")
	expected := osascriptErr == nil

	if supported != expected {
		t.Errorf("expected Supported() = %v, got %v", expected, supported)
	}
}

func TestDarwinTrasher_TrashFile(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("skipping test in CI environment - requires Finder")
	}

	if !hasFinderAutomationPermission() {
		t.Skip("skipping test - no Finder Automation permission (requires granting terminal access in System Preferences)")
	}

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "testfile.txt")
	if err := os.WriteFile(testFile, []byte("test content"), 0600); err != nil {
		t.Fatal(err)
	}

	trasher := NewTrasher()
	if !trasher.Supported() {
		t.Skip("trash not supported on this system")
	}

	trashPath, err := trasher.Trash(testFile)
	if err != nil {
		if strings.Contains(err.Error(), "Not authorised") || strings.Contains(err.Error(), "-1743") {
			t.Skip("skipping test - Finder Automation permission denied")
		}
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := os.Stat(testFile); !os.IsNotExist(err) {
		t.Error("expected original file to be removed")
	}

	t.Logf("file moved to: %s", trashPath)
}

func hasFinderAutomationPermission() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "osascript", "-e", `tell application "Finder" to return name`)
	err := cmd.Run()
	return err == nil
}

func TestDarwinTrasher_FileNotFound(t *testing.T) {
	trasher := NewTrasher()
	_, err := trasher.Trash("/nonexistent/file/path/12345abcde")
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

func TestEscapeAppleScriptString(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"simple", "simple"},
		{`with"quotes`, `with\"quotes`},
		{`with\backslash`, `with\\backslash`},
		{`both"and\here`, `both\"and\\here`},
		{"/path/to/file.txt", "/path/to/file.txt"},
		{"with\nnewline", `with\nnewline`},
		{"with\rcarriage", `with\rcarriage`},
		{"with\ttab", `with\ttab`},
		{"multi\n\r\t", `multi\n\r\t`},
	}

	for _, tt := range tests {
		got := escapeAppleScriptString(tt.input)
		if got != tt.expected {
			t.Errorf("escapeAppleScriptString(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestConvertFinderPathToPOSIX(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"/already/posix/path", "/already/posix/path"},
		{"Macintosh HD:Users:test:file.txt", "/Volumes/Macintosh HD/Users/test/file.txt"},
		{"External:Folder:File.txt", "/Volumes/External/Folder/File.txt"},
		{"Volume:", "/Volumes/Volume"},
	}

	for _, tt := range tests {
		got := convertFinderPathToPOSIX(tt.input)
		if got != tt.expected {
			t.Errorf("convertFinderPathToPOSIX(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestCategorizeOsascriptError(t *testing.T) {
	tests := []struct {
		errMsg   string
		expected errs.Category
	}{
		{"File not found", errs.ErrNotExist},
		{"file doesn't exist", errs.ErrNotExist},
		{"Permission denied", errs.ErrPermission},
		{"access not allowed", errs.ErrPermission},
		{"not allowed", errs.ErrPermission},
		{"disk full", errs.ErrNoSpace},
		{"no space left on device", errs.ErrNoSpace},
		{"unknown error", errs.ErrIO},
	}

	for _, tt := range tests {
		got := categorizeOsascriptError(tt.errMsg)
		if got != tt.expected {
			t.Errorf("categorizeOsascriptError(%q) = %v, want %v", tt.errMsg, got, tt.expected)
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
