//go:build !windows

package scan

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/config"
)

func TestWalkerBasicEnumeration(t *testing.T) {
	tmpDir := t.TempDir()

	createTestFile(t, filepath.Join(tmpDir, "file1.txt"), 100)
	createTestFile(t, filepath.Join(tmpDir, "file2.txt"), 200)
	createTestFile(t, filepath.Join(tmpDir, "subdir", "file3.txt"), 300)

	cfg := config.DefaultConfig()
	walker := NewWalker([]string{tmpDir}, cfg)

	files, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	if len(files) != 3 {
		t.Errorf("expected 3 files, got %d", len(files))
	}
}

func TestWalkerHiddenFileExclusion(t *testing.T) {
	tmpDir := t.TempDir()

	createTestFile(t, filepath.Join(tmpDir, "visible.txt"), 100)
	createTestFile(t, filepath.Join(tmpDir, ".hidden"), 100)
	createTestFile(t, filepath.Join(tmpDir, ".hiddendir", "file.txt"), 100)

	cfg := config.DefaultConfig()
	cfg.Hidden = false
	walker := NewWalker([]string{tmpDir}, cfg)

	files, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	if len(files) != 1 {
		t.Errorf("expected 1 file (hidden excluded), got %d", len(files))
	}

	if files[0].Path != filepath.Join(tmpDir, "visible.txt") {
		t.Errorf("expected visible.txt, got %s", files[0].Path)
	}
}

func TestWalkerHiddenFileInclusion(t *testing.T) {
	tmpDir := t.TempDir()

	createTestFile(t, filepath.Join(tmpDir, "visible.txt"), 100)
	createTestFile(t, filepath.Join(tmpDir, ".hidden"), 100)
	createTestFile(t, filepath.Join(tmpDir, ".hiddendir", "file.txt"), 100)

	cfg := config.DefaultConfig()
	cfg.Hidden = true
	walker := NewWalker([]string{tmpDir}, cfg)

	files, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	if len(files) != 3 {
		t.Errorf("expected 3 files (hidden included), got %d", len(files))
	}
}

func TestWalkerMinSizeFilter(t *testing.T) {
	tmpDir := t.TempDir()

	createTestFile(t, filepath.Join(tmpDir, "small.txt"), 50)
	createTestFile(t, filepath.Join(tmpDir, "medium.txt"), 100)
	createTestFile(t, filepath.Join(tmpDir, "large.txt"), 200)

	cfg := config.DefaultConfig()
	cfg.MinSize = "100B"
	walker := NewWalker([]string{tmpDir}, cfg)

	files, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	if len(files) != 2 {
		t.Errorf("expected 2 files (>=100 bytes), got %d", len(files))
	}

	for _, f := range files {
		if f.Size < 100 {
			t.Errorf("file %s has size %d, should be >= 100", f.Path, f.Size)
		}
	}
}

func TestWalkerMaxSizeFilter(t *testing.T) {
	tmpDir := t.TempDir()

	createTestFile(t, filepath.Join(tmpDir, "small.txt"), 50)
	createTestFile(t, filepath.Join(tmpDir, "medium.txt"), 100)
	createTestFile(t, filepath.Join(tmpDir, "large.txt"), 200)

	cfg := config.DefaultConfig()
	cfg.MaxSize = "100B"
	cfg.MinSize = "1B"
	walker := NewWalker([]string{tmpDir}, cfg)

	files, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	if len(files) != 2 {
		t.Errorf("expected 2 files (<=100 bytes), got %d", len(files))
	}

	for _, f := range files {
		if f.Size > 100 {
			t.Errorf("file %s has size %d, should be <= 100", f.Path, f.Size)
		}
	}
}

func TestWalkerSizeRange(t *testing.T) {
	tmpDir := t.TempDir()

	createTestFile(t, filepath.Join(tmpDir, "tiny.txt"), 10)
	createTestFile(t, filepath.Join(tmpDir, "small.txt"), 50)
	createTestFile(t, filepath.Join(tmpDir, "medium.txt"), 100)
	createTestFile(t, filepath.Join(tmpDir, "large.txt"), 200)

	cfg := config.DefaultConfig()
	cfg.MinSize = "50B"
	cfg.MaxSize = "150B"
	walker := NewWalker([]string{tmpDir}, cfg)

	files, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	if len(files) != 2 {
		t.Errorf("expected 2 files (50-150 bytes), got %d", len(files))
	}
}

func TestWalkerGlobPatternMatching(t *testing.T) {
	tmpDir := t.TempDir()

	createTestFile(t, filepath.Join(tmpDir, "file.txt"), 100)
	createTestFile(t, filepath.Join(tmpDir, "file.log"), 100)
	createTestFile(t, filepath.Join(tmpDir, "data.tmp"), 100)
	createTestFile(t, filepath.Join(tmpDir, "node_modules", "package.json"), 100)

	cfg := config.DefaultConfig()
	cfg.Ignore = []string{"*.log", "*.tmp", "node_modules"}
	walker := NewWalker([]string{tmpDir}, cfg)

	files, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	if len(files) != 1 {
		t.Errorf("expected 1 file after filtering, got %d", len(files))
	}

	if len(files) > 0 && filepath.Base(files[0].Path) != "file.txt" {
		t.Errorf("expected file.txt, got %s", files[0].Path)
	}
}

func TestWalkerSymlinkCycleDetection(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink test not reliable on Windows")
	}

	tmpDir := t.TempDir()

	dir1 := filepath.Join(tmpDir, "dir1")
	dir2 := filepath.Join(tmpDir, "dir2")
	if err := os.MkdirAll(dir1, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir2, 0755); err != nil {
		t.Fatal(err)
	}

	createTestFile(t, filepath.Join(dir1, "file1.txt"), 100)
	createTestFile(t, filepath.Join(dir2, "file2.txt"), 100)

	link1 := filepath.Join(dir1, "link_to_dir2")
	link2 := filepath.Join(dir2, "link_to_dir1")

	if err := os.Symlink(dir2, link1); err != nil {
		t.Fatalf("failed to create symlink: %v", err)
	}
	if err := os.Symlink(dir1, link2); err != nil {
		t.Fatalf("failed to create symlink: %v", err)
	}

	cfg := config.DefaultConfig()
	cfg.FollowSymlinks = true
	walker := NewWalker([]string{tmpDir}, cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	files, err := walker.Walk(ctx, nil)
	if err != nil && !errors.Is(err, context.DeadlineExceeded) {
		t.Logf("Walk returned error (may be expected): %v", err)
	}

	if ctx.Err() == context.DeadlineExceeded {
		t.Error("Walk timed out, possible infinite loop from symlink cycle")
	}

	if len(files) < 2 {
		t.Errorf("expected at least 2 files, got %d", len(files))
	}
}

func TestWalkerSymlinkNoFollow(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink test not reliable on Windows")
	}

	tmpDir := t.TempDir()

	realFile := filepath.Join(tmpDir, "real.txt")
	createTestFile(t, realFile, 100)

	linkFile := filepath.Join(tmpDir, "link.txt")
	if err := os.Symlink(realFile, linkFile); err != nil {
		t.Fatalf("failed to create symlink: %v", err)
	}

	cfg := config.DefaultConfig()
	cfg.FollowSymlinks = false
	walker := NewWalker([]string{tmpDir}, cfg)

	files, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	if len(files) != 1 {
		t.Errorf("expected 1 file (symlink not followed), got %d", len(files))
	}
}

func TestWalkerPermissionErrorHandling(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("test uses Unix-specific permission model")
	}
	if os.Getuid() == 0 {
		t.Skip("test requires non-root user")
	}

	tmpDir := t.TempDir()

	createTestFile(t, filepath.Join(tmpDir, "readable.txt"), 100)

	unreadableDir := filepath.Join(tmpDir, "unreadable")
	if err := os.MkdirAll(unreadableDir, 0000); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(unreadableDir, 0755) }()

	cfg := config.DefaultConfig()
	walker := NewWalker([]string{tmpDir}, cfg)

	files, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk should not fail on permission error: %v", err)
	}

	if len(files) != 1 {
		t.Errorf("expected 1 file, got %d", len(files))
	}
}

func TestWalkerContextCancellation(t *testing.T) {
	tmpDir := t.TempDir()

	for i := 0; i < 100; i++ {
		createTestFile(t, filepath.Join(tmpDir, "file"+string(rune('0'+i%10))+".txt"), 100)
	}

	cfg := config.DefaultConfig()
	walker := NewWalker([]string{tmpDir}, cfg)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := walker.Walk(ctx, nil)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled error, got %v", err)
	}
}

func TestWalkerProgressUpdates(t *testing.T) {
	tmpDir := t.TempDir()

	for i := 0; i < 150; i++ {
		createTestFile(t, filepath.Join(tmpDir, "file_"+string(rune('a'+i%26))+string(rune('0'+i/26))+".txt"), 100)
	}

	cfg := config.DefaultConfig()
	walker := NewWalker([]string{tmpDir}, cfg)

	progress := make(chan ScanProgress, 100)

	var updates []ScanProgress
	done := make(chan struct{})
	go func() {
		for p := range progress {
			updates = append(updates, p)
		}
		close(done)
	}()

	files, err := walker.Walk(context.Background(), progress)
	close(progress)
	<-done

	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	if len(files) != 150 {
		t.Errorf("expected 150 files, got %d", len(files))
	}

	if len(updates) == 0 {
		t.Error("expected at least one progress update")
	}

	for _, u := range updates {
		if u.Phase != PhaseEnumerating {
			t.Errorf("expected PhaseEnumerating, got %v", u.Phase)
		}
	}
}

func TestWalkerEmptyDirectory(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := config.DefaultConfig()
	walker := NewWalker([]string{tmpDir}, cfg)

	files, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	if len(files) != 0 {
		t.Errorf("expected 0 files, got %d", len(files))
	}
}

func TestWalkerMultipleRoots(t *testing.T) {
	tmpDir1 := t.TempDir()
	tmpDir2 := t.TempDir()

	createTestFile(t, filepath.Join(tmpDir1, "file1.txt"), 100)
	createTestFile(t, filepath.Join(tmpDir2, "file2.txt"), 100)

	cfg := config.DefaultConfig()
	walker := NewWalker([]string{tmpDir1, tmpDir2}, cfg)

	files, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	if len(files) != 2 {
		t.Errorf("expected 2 files from multiple roots, got %d", len(files))
	}
}

func TestWalkerNonexistentRoot(t *testing.T) {
	cfg := config.DefaultConfig()
	walker := NewWalker([]string{"/nonexistent/path/that/does/not/exist"}, cfg)

	files, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk should not fail for nonexistent path: %v", err)
	}

	if len(files) != 0 {
		t.Errorf("expected 0 files, got %d", len(files))
	}
}

func TestWalkerFileInfoFields(t *testing.T) {
	tmpDir := t.TempDir()

	testFile := filepath.Join(tmpDir, "test.txt")
	createTestFile(t, testFile, 100)

	cfg := config.DefaultConfig()
	walker := NewWalker([]string{tmpDir}, cfg)

	files, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}

	f := files[0]
	if f.Path != testFile {
		t.Errorf("expected path %s, got %s", testFile, f.Path)
	}
	if f.Size != 100 {
		t.Errorf("expected size 100, got %d", f.Size)
	}
	if f.ModTime.IsZero() {
		t.Error("expected non-zero ModTime")
	}
	if f.PartialHash != 0 {
		t.Error("expected PartialHash to be 0 (not computed by walker)")
	}
	if f.FullHash != [32]byte{} {
		t.Error("expected FullHash to be empty (not computed by walker)")
	}
	if f.IsSuggestedKeep {
		t.Error("expected IsSuggestedKeep to be false")
	}
}

func TestWalkerRelativePath(t *testing.T) {
	tmpDir := t.TempDir()

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origDir) }()

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}

	subdir := filepath.Join(tmpDir, "subdir")
	if err := os.MkdirAll(subdir, 0755); err != nil {
		t.Fatal(err)
	}
	createTestFile(t, filepath.Join(subdir, "file.txt"), 100)

	cfg := config.DefaultConfig()
	walker := NewWalker([]string{"subdir"}, cfg)

	files, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	if len(files) != 1 {
		t.Errorf("expected 1 file, got %d", len(files))
	}

	if len(files) > 0 && !filepath.IsAbs(files[0].Path) {
		t.Logf("path: %s", files[0].Path)
	}
}

func TestWalkerSpecialFiles(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("special files test not applicable on Windows")
	}

	tmpDir := t.TempDir()

	createTestFile(t, filepath.Join(tmpDir, "regular.txt"), 100)

	cfg := config.DefaultConfig()
	walker := NewWalker([]string{tmpDir}, cfg)

	files, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	if len(files) != 1 {
		t.Errorf("expected 1 regular file, got %d", len(files))
	}
}

func TestWalkerDefaultIgnorePatterns(t *testing.T) {
	tmpDir := t.TempDir()

	createTestFile(t, filepath.Join(tmpDir, "regular.txt"), 100)
	createTestFile(t, filepath.Join(tmpDir, "node_modules", "package.json"), 100)
	createTestFile(t, filepath.Join(tmpDir, ".git", "config"), 100)
	createTestFile(t, filepath.Join(tmpDir, "temp.tmp"), 100)
	createTestFile(t, filepath.Join(tmpDir, ".DS_Store"), 100)
	createTestFile(t, filepath.Join(tmpDir, "Thumbs.db"), 100)

	cfg := config.DefaultConfig()
	cfg.Hidden = true
	walker := NewWalker([]string{tmpDir}, cfg)

	files, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	if len(files) != 1 {
		t.Errorf("expected 1 file (others filtered by default patterns), got %d", len(files))
		for _, f := range files {
			t.Logf("found: %s", f.Path)
		}
	}
}

func TestWalkerEmptyFiles(t *testing.T) {
	tmpDir := t.TempDir()

	emptyFile := filepath.Join(tmpDir, "empty.txt")
	if err := os.WriteFile(emptyFile, []byte{}, 0644); err != nil {
		t.Fatal(err)
	}

	createTestFile(t, filepath.Join(tmpDir, "nonempty.txt"), 100)

	cfg := config.DefaultConfig()
	walker := NewWalker([]string{tmpDir}, cfg)

	files, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	if len(files) != 1 {
		t.Errorf("expected 1 file (empty files excluded by default min size), got %d", len(files))
	}
}

func TestWalkerZeroMinSize(t *testing.T) {
	tmpDir := t.TempDir()

	emptyFile := filepath.Join(tmpDir, "empty.txt")
	if err := os.WriteFile(emptyFile, []byte{}, 0644); err != nil {
		t.Fatal(err)
	}

	createTestFile(t, filepath.Join(tmpDir, "nonempty.txt"), 100)

	cfg := config.DefaultConfig()
	cfg.MinSize = "0B"
	walker := NewWalker([]string{tmpDir}, cfg)

	files, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	if len(files) != 2 {
		t.Errorf("expected 2 files (empty files included with 0 min size), got %d", len(files))
	}
}

func TestWalkerDeepNesting(t *testing.T) {
	tmpDir := t.TempDir()

	deepPath := tmpDir
	for i := 0; i < 10; i++ {
		deepPath = filepath.Join(deepPath, "level"+string(rune('0'+i)))
	}
	createTestFile(t, filepath.Join(deepPath, "deep.txt"), 100)

	cfg := config.DefaultConfig()
	walker := NewWalker([]string{tmpDir}, cfg)

	files, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	if len(files) != 1 {
		t.Errorf("expected 1 file in deep path, got %d", len(files))
	}
}

func TestWalkerDeterministicOrder(t *testing.T) {
	tmpDir := t.TempDir()

	names := []string{"zebra.txt", "apple.txt", "mango.txt", "banana.txt"}
	for _, name := range names {
		createTestFile(t, filepath.Join(tmpDir, name), 100)
	}

	cfg := config.DefaultConfig()
	walker := NewWalker([]string{tmpDir}, cfg)

	files1, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	files2, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	if len(files1) != len(files2) {
		t.Fatalf("different file counts: %d vs %d", len(files1), len(files2))
	}

	sort.Slice(files1, func(i, j int) bool { return files1[i].Path < files1[j].Path })
	sort.Slice(files2, func(i, j int) bool { return files2[i].Path < files2[j].Path })

	for i := range files1 {
		if files1[i].Path != files2[i].Path {
			t.Errorf("different paths at index %d: %s vs %s", i, files1[i].Path, files2[i].Path)
		}
	}
}

func TestWalkerOverlappingRoots(t *testing.T) {
	tmpDir := t.TempDir()

	subdir := filepath.Join(tmpDir, "subdir")
	if err := os.MkdirAll(subdir, 0755); err != nil {
		t.Fatal(err)
	}

	createTestFile(t, filepath.Join(tmpDir, "file1.txt"), 100)
	createTestFile(t, filepath.Join(subdir, "file2.txt"), 100)

	cfg := config.DefaultConfig()
	walker := NewWalker([]string{tmpDir, subdir}, cfg)

	files, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	if len(files) != 2 {
		t.Errorf("expected 2 files (overlapping roots should deduplicate), got %d", len(files))
		for _, f := range files {
			t.Logf("found: %s", f.Path)
		}
	}
}

func TestWalkerHardlinkDetection(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("hardlink test requires elevated privileges on Windows")
	}

	tmpDir := t.TempDir()

	original := filepath.Join(tmpDir, "original.txt")
	createTestFile(t, original, 100)

	hardlink := filepath.Join(tmpDir, "hardlink.txt")
	if err := os.Link(original, hardlink); err != nil {
		t.Fatalf("failed to create hardlink: %v", err)
	}

	cfg := config.DefaultConfig()
	walker := NewWalker([]string{tmpDir}, cfg)

	files, err := walker.Walk(context.Background(), nil)
	if err != nil {
		t.Fatalf("Walk failed: %v", err)
	}

	if len(files) != 1 {
		t.Errorf("expected 1 file (hardlinks should be deduplicated), got %d", len(files))
		for _, f := range files {
			t.Logf("found: %s", f.Path)
		}
	}
}

func TestWalkerWithErrors(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("test uses Unix-specific permission model")
	}
	if os.Getuid() == 0 {
		t.Skip("test requires non-root user")
	}

	tmpDir := t.TempDir()

	createTestFile(t, filepath.Join(tmpDir, "readable.txt"), 100)

	unreadableDir := filepath.Join(tmpDir, "unreadable")
	if err := os.MkdirAll(unreadableDir, 0755); err != nil {
		t.Fatal(err)
	}
	createTestFile(t, filepath.Join(unreadableDir, "hidden.txt"), 100)
	if err := os.Chmod(unreadableDir, 0000); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(unreadableDir, 0755) }()

	cfg := config.DefaultConfig()
	walker := NewWalker([]string{tmpDir}, cfg)

	result := walker.WalkWithErrors(context.Background(), nil)

	if len(result.Files) != 1 {
		t.Errorf("expected 1 file, got %d", len(result.Files))
	}

	if len(result.Errors) == 0 {
		t.Error("expected at least one error for unreadable directory")
	}

	hasPermError := false
	for _, e := range result.Errors {
		if e.Category == ErrPermission {
			hasPermError = true
			break
		}
	}
	if !hasPermError {
		t.Error("expected permission error in errors list")
	}
}

func TestWalkerTildeExpansion(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("cannot determine home directory")
	}

	testCases := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "tilde with subpath",
			input:    "~/Documents",
			expected: filepath.Join(home, "Documents"),
		},
		{
			name:     "tilde with deep path",
			input:    "~/a/b/c",
			expected: filepath.Join(home, "a", "b", "c"),
		},
		{
			name:     "no tilde",
			input:    "/absolute/path",
			expected: "/absolute/path",
		},
		{
			name:     "relative path",
			input:    "relative/path",
			expected: "relative/path",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := expandPath(tc.input)
			if result != tc.expected {
				t.Errorf("expandPath(%q) = %q, want %q", tc.input, result, tc.expected)
			}
		})
	}
}

func createTestFile(t *testing.T, path string, size int) {
	t.Helper()

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("failed to create directory %s: %v", dir, err)
	}

	data := make([]byte, size)
	for i := range data {
		data[i] = byte(i % 256)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("failed to create file %s: %v", path, err)
	}
}
