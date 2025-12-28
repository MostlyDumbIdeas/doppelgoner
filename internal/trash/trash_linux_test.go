//go:build linux

package trash

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	errs "github.com/MostlyDumbIdeas/doppelgoner/internal/errors"
)

func TestLinuxTrasher_Supported(t *testing.T) {
	trasher := NewTrasher()
	if !trasher.Supported() {
		t.Error("expected Linux trasher to be supported")
	}
}

func TestLinuxTrasher_TrashFile(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "testfile.txt")
	if err := os.WriteFile(testFile, []byte("test content"), 0644); err != nil {
		t.Fatal(err)
	}

	trashBase := filepath.Join(tmpDir, "trash")
	t.Setenv("XDG_DATA_HOME", trashBase)

	trasher := NewTrasher()
	trashPath, err := trasher.Trash(testFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := os.Stat(testFile); !os.IsNotExist(err) {
		t.Error("expected original file to be removed")
	}

	if _, err := os.Stat(trashPath); err != nil {
		t.Errorf("expected trash file to exist: %v", err)
	}

	infoPath := filepath.Join(trashBase, "Trash", "info", filepath.Base(trashPath)+".trashinfo")
	if _, err := os.Stat(infoPath); err != nil {
		t.Errorf("expected .trashinfo file to exist: %v", err)
	}
}

func TestLinuxTrasher_TrashInfoFormat(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "testfile.txt")
	if err := os.WriteFile(testFile, []byte("test content"), 0644); err != nil {
		t.Fatal(err)
	}

	trashBase := filepath.Join(tmpDir, "trash")
	t.Setenv("XDG_DATA_HOME", trashBase)

	absTestFile, _ := filepath.Abs(testFile)

	trasher := NewTrasher()
	trashPath, err := trasher.Trash(testFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	infoPath := filepath.Join(trashBase, "Trash", "info", filepath.Base(trashPath)+".trashinfo")
	content, err := os.ReadFile(infoPath)
	if err != nil {
		t.Fatalf("failed to read .trashinfo: %v", err)
	}

	contentStr := string(content)
	if !strings.HasPrefix(contentStr, "[Trash Info]\n") {
		t.Error("expected .trashinfo to start with [Trash Info]")
	}

	if !strings.Contains(contentStr, "Path=") {
		t.Error("expected .trashinfo to contain Path=")
	}

	if !strings.Contains(contentStr, "DeletionDate=") {
		t.Error("expected .trashinfo to contain DeletionDate")
	}

	originalPath, deletionDate, err := parseTrashInfo(infoPath)
	if err != nil {
		t.Fatalf("failed to parse .trashinfo: %v", err)
	}

	if originalPath != absTestFile {
		t.Errorf("expected original path %q, got %q", absTestFile, originalPath)
	}

	if deletionDate.IsZero() {
		t.Error("expected valid deletion date")
	}

	if time.Since(deletionDate) > time.Minute {
		t.Error("deletion date seems too old")
	}
}

func TestLinuxTrasher_NameCollisionHandling(t *testing.T) {
	tmpDir := t.TempDir()
	trashBase := filepath.Join(tmpDir, "trash")
	t.Setenv("XDG_DATA_HOME", trashBase)

	trasher := NewTrasher()
	var trashPaths []string

	for i := 0; i < 3; i++ {
		testFile := filepath.Join(tmpDir, "collision.txt")
		if err := os.WriteFile(testFile, []byte("content "+string(rune('0'+i))), 0644); err != nil {
			t.Fatal(err)
		}

		trashPath, err := trasher.Trash(testFile)
		if err != nil {
			t.Fatalf("iteration %d: unexpected error: %v", i, err)
		}
		trashPaths = append(trashPaths, trashPath)
	}

	uniquePaths := make(map[string]bool)
	for _, p := range trashPaths {
		if uniquePaths[p] {
			t.Errorf("duplicate trash path: %s", p)
		}
		uniquePaths[p] = true
	}

	expectedNames := []string{"collision.txt", "collision.1.txt", "collision.2.txt"}
	for i, expected := range expectedNames {
		if filepath.Base(trashPaths[i]) != expected {
			t.Errorf("expected %q, got %q", expected, filepath.Base(trashPaths[i]))
		}
	}
}

func TestLinuxTrasher_FileNotFound(t *testing.T) {
	trasher := NewTrasher()
	_, err := trasher.Trash("/nonexistent/file/path")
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

func TestLinuxTrasher_PermissionDenied(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("test not reliable when running as root")
	}

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "noperm.txt")
	if err := os.WriteFile(testFile, []byte("content"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := os.Chmod(tmpDir, 0000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(tmpDir, 0755) })

	trashBase := t.TempDir()
	t.Setenv("XDG_DATA_HOME", trashBase)

	trasher := NewTrasher()
	_, err := trasher.Trash(testFile)
	if err == nil {
		t.Fatal("expected error for permission denied")
	}
}

func TestLinuxTrasher_TrashDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	testDir := filepath.Join(tmpDir, "testdir")
	if err := os.Mkdir(testDir, 0755); err != nil {
		t.Fatal(err)
	}

	testFile := filepath.Join(testDir, "file.txt")
	if err := os.WriteFile(testFile, []byte("content"), 0644); err != nil {
		t.Fatal(err)
	}

	trashBase := filepath.Join(tmpDir, "trash")
	t.Setenv("XDG_DATA_HOME", trashBase)

	trasher := NewTrasher()
	trashPath, err := trasher.Trash(testDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := os.Stat(testDir); !os.IsNotExist(err) {
		t.Error("expected original directory to be removed")
	}

	if _, err := os.Stat(trashPath); err != nil {
		t.Errorf("expected trash directory to exist: %v", err)
	}

	trashedFile := filepath.Join(trashPath, "file.txt")
	if _, err := os.Stat(trashedFile); err != nil {
		t.Errorf("expected file in trashed directory: %v", err)
	}
}

func TestGetHomeTrash(t *testing.T) {
	t.Run("with XDG_DATA_HOME", func(t *testing.T) {
		t.Setenv("XDG_DATA_HOME", "/custom/data")
		if got := getHomeTrash(); got != "/custom/data/Trash" {
			t.Errorf("expected /custom/data/Trash, got %q", got)
		}
	})

	t.Run("with HOME only", func(t *testing.T) {
		t.Setenv("XDG_DATA_HOME", "")
		t.Setenv("HOME", "/home/testuser")
		if got := getHomeTrash(); got != "/home/testuser/.local/share/Trash" {
			t.Errorf("expected /home/testuser/.local/share/Trash, got %q", got)
		}
	})
}

func TestSplitLines(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{"", nil},
		{"single", []string{"single"}},
		{"line1\nline2", []string{"line1", "line2"}},
		{"line1\r\nline2", []string{"line1", "line2"}},
		{"line1\nline2\n", []string{"line1", "line2"}},
		{"line1\nline2\nline3", []string{"line1", "line2", "line3"}},
	}

	for _, tt := range tests {
		got := splitLines(tt.input)
		if len(got) != len(tt.expected) {
			t.Errorf("splitLines(%q) = %v, want %v", tt.input, got, tt.expected)
			continue
		}
		for i := range got {
			if got[i] != tt.expected[i] {
				t.Errorf("splitLines(%q)[%d] = %q, want %q", tt.input, i, got[i], tt.expected[i])
			}
		}
	}
}

func TestLinuxTrasher_TrashSymlink(t *testing.T) {
	tmpDir := t.TempDir()
	trashBase := filepath.Join(tmpDir, "trash")
	t.Setenv("XDG_DATA_HOME", trashBase)

	targetFile := filepath.Join(tmpDir, "target.txt")
	if err := os.WriteFile(targetFile, []byte("target content"), 0644); err != nil {
		t.Fatal(err)
	}

	symlink := filepath.Join(tmpDir, "link.txt")
	if err := os.Symlink(targetFile, symlink); err != nil {
		t.Fatal(err)
	}

	trasher := NewTrasher()
	trashPath, err := trasher.Trash(symlink)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := os.Lstat(symlink); !os.IsNotExist(err) {
		t.Error("expected symlink to be removed")
	}

	info, err := os.Lstat(trashPath)
	if err != nil {
		t.Fatalf("expected trashed symlink to exist: %v", err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Error("expected trashed item to be a symlink")
	}

	if _, err := os.Stat(targetFile); err != nil {
		t.Error("expected target file to still exist")
	}
}

func TestLinuxTrasher_TrashDirectoryWithSymlinks(t *testing.T) {
	tmpDir := t.TempDir()
	trashBase := filepath.Join(tmpDir, "trash")
	t.Setenv("XDG_DATA_HOME", trashBase)

	testDir := filepath.Join(tmpDir, "testdir")
	if err := os.Mkdir(testDir, 0755); err != nil {
		t.Fatal(err)
	}

	targetFile := filepath.Join(tmpDir, "external_target.txt")
	if err := os.WriteFile(targetFile, []byte("external content"), 0644); err != nil {
		t.Fatal(err)
	}

	regularFile := filepath.Join(testDir, "regular.txt")
	if err := os.WriteFile(regularFile, []byte("regular content"), 0644); err != nil {
		t.Fatal(err)
	}

	symlink := filepath.Join(testDir, "link.txt")
	if err := os.Symlink(targetFile, symlink); err != nil {
		t.Fatal(err)
	}

	trasher := NewTrasher()
	trashPath, err := trasher.Trash(testDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := os.Stat(testDir); !os.IsNotExist(err) {
		t.Error("expected directory to be removed")
	}

	trashedSymlink := filepath.Join(trashPath, "link.txt")
	info, err := os.Lstat(trashedSymlink)
	if err != nil {
		t.Fatalf("expected trashed symlink to exist: %v", err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Error("expected trashed item to be a symlink")
	}

	if _, err := os.Stat(targetFile); err != nil {
		t.Error("expected external target file to still exist")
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

func TestPathEscapeUnescape(t *testing.T) {
	tests := []struct {
		input   string
		escaped string
	}{
		{"/simple/path", "%2Fsimple%2Fpath"},
		{"/path with spaces", "%2Fpath%20with%20spaces"},
		{"/path%special", "%2Fpath%25special"},
	}

	for _, tt := range tests {
		escaped := pathEscape(tt.input)
		if escaped != tt.escaped {
			t.Errorf("pathEscape(%q) = %q, want %q", tt.input, escaped, tt.escaped)
		}

		unescaped := pathUnescape(escaped)
		if unescaped != tt.input {
			t.Errorf("pathUnescape(%q) = %q, want %q", escaped, unescaped, tt.input)
		}
	}
}

func TestLinuxTrasher_TrashFileWithSpecialChars(t *testing.T) {
	tmpDir := t.TempDir()
	trashBase := filepath.Join(tmpDir, "trash")
	t.Setenv("XDG_DATA_HOME", trashBase)

	testFile := filepath.Join(tmpDir, "file with spaces.txt")
	if err := os.WriteFile(testFile, []byte("test content"), 0644); err != nil {
		t.Fatal(err)
	}

	absTestFile, _ := filepath.Abs(testFile)

	trasher := NewTrasher()
	trashPath, err := trasher.Trash(testFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	infoPath := filepath.Join(trashBase, "Trash", "info", filepath.Base(trashPath)+".trashinfo")
	originalPath, _, err := parseTrashInfo(infoPath)
	if err != nil {
		t.Fatalf("failed to parse .trashinfo: %v", err)
	}

	if originalPath != absTestFile {
		t.Errorf("expected original path %q, got %q", absTestFile, originalPath)
	}
}

