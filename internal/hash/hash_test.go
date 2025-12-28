//go:build !windows

package hash

import (
	"context"
	goerrors "errors"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/errors"
	"github.com/cespare/xxhash/v2"
	"github.com/zeebo/blake3"
)

func TestPartialHash_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty")
	if err := os.WriteFile(path, []byte{}, 0644); err != nil {
		t.Fatal(err)
	}

	hash, err := PartialHash(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := xxhash.Sum64([]byte{})
	if hash != expected {
		t.Errorf("expected %x, got %x", expected, hash)
	}
}

func TestPartialHash_SmallFile(t *testing.T) {
	dir := t.TempDir()
	content := []byte("hello world")
	path := filepath.Join(dir, "small")
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatal(err)
	}

	hash, err := PartialHash(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := xxhash.Sum64(content)
	if hash != expected {
		t.Errorf("expected %x, got %x", expected, hash)
	}
}

func TestPartialHash_ExactlyPartialHashSize(t *testing.T) {
	dir := t.TempDir()
	content := make([]byte, PartialHashSize)
	for i := range content {
		content[i] = byte(i % 256)
	}
	path := filepath.Join(dir, "exact8kb")
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatal(err)
	}

	hash, err := PartialHash(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := xxhash.Sum64(content)
	if hash != expected {
		t.Errorf("expected %x, got %x", expected, hash)
	}
}

func TestPartialHash_LargeFile(t *testing.T) {
	dir := t.TempDir()
	content := make([]byte, PartialHashSize*2)
	for i := range content {
		content[i] = byte(i % 256)
	}
	path := filepath.Join(dir, "large")
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatal(err)
	}

	hash, err := PartialHash(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := xxhash.Sum64(content[:PartialHashSize])
	if hash != expected {
		t.Errorf("expected %x, got %x", expected, hash)
	}
}

func TestPartialHash_FileNotFound(t *testing.T) {
	_, err := PartialHash("/nonexistent/file/path")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}

	var scanErr errors.ScanError
	if !goerrors.As(err, &scanErr) {
		t.Fatalf("expected ScanError, got %T", err)
	}

	if scanErr.Category != errors.ErrNotExist {
		t.Errorf("expected ErrNotExist, got %v", scanErr.Category)
	}
}

func TestPartialHash_PermissionDenied(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission test not reliable on Windows")
	}
	if os.Getuid() == 0 {
		t.Skip("test not reliable when running as root")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "noperm")
	if err := os.WriteFile(path, []byte("secret"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0644) })

	_, err := PartialHash(path)
	if err == nil {
		t.Fatal("expected error for permission denied")
	}

	var scanErr errors.ScanError
	if !goerrors.As(err, &scanErr) {
		t.Fatalf("expected ScanError, got %T", err)
	}

	if scanErr.Category != errors.ErrPermission {
		t.Errorf("expected ErrPermission, got %v", scanErr.Category)
	}
}

func TestPartialHash_KnownTestVector(t *testing.T) {
	dir := t.TempDir()
	content := []byte("The quick brown fox jumps over the lazy dog")
	path := filepath.Join(dir, "testvector")
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatal(err)
	}

	hash, err := PartialHash(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := xxhash.Sum64(content)
	if hash != expected {
		t.Errorf("expected %x, got %x", expected, hash)
	}

	if expected != 0x0b242d361fda71bc {
		t.Errorf("xxhash test vector mismatch: expected 0x0b242d361fda71bc, got %x", expected)
	}
}

func TestFullHash_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty")
	if err := os.WriteFile(path, []byte{}, 0644); err != nil {
		t.Fatal(err)
	}

	hash, err := FullHash(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	h := blake3.New()
	expected := h.Sum(nil)
	var expectedArr [32]byte
	copy(expectedArr[:], expected)

	if hash != expectedArr {
		t.Errorf("expected %x, got %x", expectedArr, hash)
	}
}

func TestFullHash_SmallFile(t *testing.T) {
	dir := t.TempDir()
	content := []byte("hello world")
	path := filepath.Join(dir, "small")
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatal(err)
	}

	hash, err := FullHash(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	h := blake3.New()
	h.Write(content)
	expected := h.Sum(nil)
	var expectedArr [32]byte
	copy(expectedArr[:], expected)

	if hash != expectedArr {
		t.Errorf("expected %x, got %x", expectedArr, hash)
	}
}

func TestFullHash_LargeFile(t *testing.T) {
	dir := t.TempDir()
	content := make([]byte, FullHashBufferSize*3+1234)
	for i := range content {
		content[i] = byte(i % 256)
	}
	path := filepath.Join(dir, "large")
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatal(err)
	}

	hash, err := FullHash(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	h := blake3.New()
	h.Write(content)
	expected := h.Sum(nil)
	var expectedArr [32]byte
	copy(expectedArr[:], expected)

	if hash != expectedArr {
		t.Errorf("expected %x, got %x", expectedArr, hash)
	}
}

func TestFullHash_FileNotFound(t *testing.T) {
	_, err := FullHash("/nonexistent/file/path")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}

	var scanErr errors.ScanError
	if !goerrors.As(err, &scanErr) {
		t.Fatalf("expected ScanError, got %T", err)
	}

	if scanErr.Category != errors.ErrNotExist {
		t.Errorf("expected ErrNotExist, got %v", scanErr.Category)
	}
}

func TestFullHash_PermissionDenied(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission test not reliable on Windows")
	}
	if os.Getuid() == 0 {
		t.Skip("test not reliable when running as root")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "noperm")
	if err := os.WriteFile(path, []byte("secret"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0644) })

	_, err := FullHash(path)
	if err == nil {
		t.Fatal("expected error for permission denied")
	}

	var scanErr errors.ScanError
	if !goerrors.As(err, &scanErr) {
		t.Fatalf("expected ScanError, got %T", err)
	}

	if scanErr.Category != errors.ErrPermission {
		t.Errorf("expected ErrPermission, got %v", scanErr.Category)
	}
}

func TestFullHash_KnownTestVector(t *testing.T) {
	dir := t.TempDir()
	content := []byte("The quick brown fox jumps over the lazy dog")
	path := filepath.Join(dir, "testvector")
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatal(err)
	}

	hash, err := FullHash(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	h := blake3.New()
	h.Write(content)
	expected := h.Sum(nil)
	var expectedArr [32]byte
	copy(expectedArr[:], expected)

	if hash != expectedArr {
		t.Errorf("expected %x, got %x", expectedArr, hash)
	}

	expectedHex := "2f1514181aadccd913abd94cfa592701a5686ab23f8df1dff1b74710febc6d4a"
	gotHex := ""
	for _, b := range hash {
		gotHex += string("0123456789abcdef"[b>>4]) + string("0123456789abcdef"[b&0xf])
	}
	if gotHex != expectedHex {
		t.Errorf("blake3 test vector mismatch:\n  expected: %s\n  got:      %s", expectedHex, gotHex)
	}
}

func TestFullHashContext_Cancellation(t *testing.T) {
	dir := t.TempDir()
	content := make([]byte, FullHashBufferSize*10)
	path := filepath.Join(dir, "large")
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := FullHashContext(ctx, path)
	if err == nil {
		t.Fatal("expected error for cancelled context")
	}
}

func TestPartialHashContext_Cancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := PartialHashContext(ctx, "/any/path")
	if err == nil {
		t.Fatal("expected error for cancelled context")
	}
}

func TestCategorizeError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected errors.Category
	}{
		{"nil", nil, errors.ErrInternal},
		{"not exist", os.ErrNotExist, errors.ErrNotExist},
		{"permission", os.ErrPermission, errors.ErrPermission},
		{"unknown", goerrors.New("unknown error"), errors.ErrIO},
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
	originalErr := os.ErrNotExist
	path := "/some/path"

	scanErr := WrapError(path, originalErr)

	if scanErr.Path != path {
		t.Errorf("expected path %q, got %q", path, scanErr.Path)
	}
	if scanErr.Category != errors.ErrNotExist {
		t.Errorf("expected category ErrNotExist, got %v", scanErr.Category)
	}
	if !goerrors.Is(scanErr.Err, originalErr) {
		t.Errorf("expected wrapped error to contain original")
	}
	if scanErr.Time.IsZero() {
		t.Error("expected time to be set")
	}
}

func TestSetFileLimit(t *testing.T) {
	originalLimit := GetFileLimit()
	defer SetFileLimit(originalLimit)

	SetFileLimit(10)
	if GetFileLimit() != 10 {
		t.Errorf("expected limit 10, got %d", GetFileLimit())
	}

	SetFileLimit(0)
	if GetFileLimit() != DefaultFileLimit {
		t.Errorf("expected default limit %d for 0, got %d", DefaultFileLimit, GetFileLimit())
	}

	SetFileLimit(-1)
	if GetFileLimit() != DefaultFileLimit {
		t.Errorf("expected default limit %d for -1, got %d", DefaultFileLimit, GetFileLimit())
	}
}

func TestWithFileLimit_Concurrency(t *testing.T) {
	originalLimit := GetFileLimit()
	defer SetFileLimit(originalLimit)

	SetFileLimit(5)

	var wg sync.WaitGroup
	concurrentOps := 20
	results := make(chan int, concurrentOps)

	for i := 0; i < concurrentOps; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			err := WithFileLimit(context.Background(), func() error {
				time.Sleep(10 * time.Millisecond)
				results <- id
				return nil
			})
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		}(i)
	}

	wg.Wait()
	close(results)

	count := 0
	for range results {
		count++
	}
	if count != concurrentOps {
		t.Errorf("expected %d results, got %d", concurrentOps, count)
	}
}

func TestWithFileLimit_ErrorPropagation(t *testing.T) {
	expectedErr := goerrors.New("test error")
	err := WithFileLimit(context.Background(), func() error {
		return expectedErr
	})
	if !goerrors.Is(err, expectedErr) {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}
}

func TestWithFileLimit_ContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := WithFileLimit(ctx, func() error {
		t.Error("function should not be called with cancelled context")
		return nil
	})
	if err == nil {
		t.Fatal("expected error for cancelled context")
	}
}

func TestPartialHash_DifferentFilesSameSize(t *testing.T) {
	dir := t.TempDir()

	content1 := []byte("aaaabbbbccccdddd")
	content2 := []byte("ddddccccbbbbaaaa")
	path1 := filepath.Join(dir, "file1")
	path2 := filepath.Join(dir, "file2")

	if err := os.WriteFile(path1, content1, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path2, content2, 0644); err != nil {
		t.Fatal(err)
	}

	hash1, err := PartialHash(path1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	hash2, err := PartialHash(path2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if hash1 == hash2 {
		t.Error("expected different hashes for different content")
	}
}

func TestFullHash_DifferentFilesSameSize(t *testing.T) {
	dir := t.TempDir()

	content1 := []byte("aaaabbbbccccdddd")
	content2 := []byte("ddddccccbbbbaaaa")
	path1 := filepath.Join(dir, "file1")
	path2 := filepath.Join(dir, "file2")

	if err := os.WriteFile(path1, content1, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path2, content2, 0644); err != nil {
		t.Fatal(err)
	}

	hash1, err := FullHash(path1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	hash2, err := FullHash(path2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if hash1 == hash2 {
		t.Error("expected different hashes for different content")
	}
}

func TestPartialHash_IdenticalFiles(t *testing.T) {
	dir := t.TempDir()

	content := []byte("identical content here")
	path1 := filepath.Join(dir, "file1")
	path2 := filepath.Join(dir, "file2")

	if err := os.WriteFile(path1, content, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path2, content, 0644); err != nil {
		t.Fatal(err)
	}

	hash1, err := PartialHash(path1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	hash2, err := PartialHash(path2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if hash1 != hash2 {
		t.Errorf("expected identical hashes for same content: %x != %x", hash1, hash2)
	}
}

func TestFullHash_IdenticalFiles(t *testing.T) {
	dir := t.TempDir()

	content := []byte("identical content here")
	path1 := filepath.Join(dir, "file1")
	path2 := filepath.Join(dir, "file2")

	if err := os.WriteFile(path1, content, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path2, content, 0644); err != nil {
		t.Fatal(err)
	}

	hash1, err := FullHash(path1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	hash2, err := FullHash(path2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if hash1 != hash2 {
		t.Errorf("expected identical hashes for same content: %x != %x", hash1, hash2)
	}
}

func BenchmarkPartialHash_Small(b *testing.B) {
	dir := b.TempDir()
	content := []byte("hello world benchmark test content")
	path := filepath.Join(dir, "small")
	if err := os.WriteFile(path, content, 0644); err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := PartialHash(path)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPartialHash_8KB(b *testing.B) {
	dir := b.TempDir()
	content := make([]byte, PartialHashSize)
	path := filepath.Join(dir, "8kb")
	if err := os.WriteFile(path, content, 0644); err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := PartialHash(path)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFullHash_Small(b *testing.B) {
	dir := b.TempDir()
	content := []byte("hello world benchmark test content")
	path := filepath.Join(dir, "small")
	if err := os.WriteFile(path, content, 0644); err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := FullHash(path)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFullHash_1MB(b *testing.B) {
	dir := b.TempDir()
	content := make([]byte, 1024*1024)
	path := filepath.Join(dir, "1mb")
	if err := os.WriteFile(path, content, 0644); err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, err := FullHash(path)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFullHash_10MB(b *testing.B) {
	dir := b.TempDir()
	content := make([]byte, 10*1024*1024)
	path := filepath.Join(dir, "10mb")
	if err := os.WriteFile(path, content, 0644); err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, err := FullHash(path)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFullHash_Streaming_NoMemoryBlowup(b *testing.B) {
	dir := b.TempDir()
	size := 100 * 1024 * 1024
	content := make([]byte, size)
	path := filepath.Join(dir, "100mb")
	if err := os.WriteFile(path, content, 0644); err != nil {
		b.Fatal(err)
	}
	content = nil
	runtime.GC()

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	beforeAlloc := m.Alloc

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := FullHash(path)
		if err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()

	runtime.GC()
	runtime.ReadMemStats(&m)
	afterAlloc := m.Alloc

	allocDiff := int64(afterAlloc) - int64(beforeAlloc)
	maxExpectedAlloc := int64(FullHashBufferSize * 10)
	if allocDiff > maxExpectedAlloc {
		b.Logf("Warning: memory allocation grew by %d bytes, expected < %d bytes", allocDiff, maxExpectedAlloc)
	}
}
