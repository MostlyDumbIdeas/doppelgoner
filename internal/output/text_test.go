package output

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/errors"
	"github.com/MostlyDumbIdeas/doppelgoner/internal/scan"
)

func TestWriteTextEmptyResult(t *testing.T) {
	result := &scan.ScanResult{
		Groups:      nil,
		TotalFiles:  100,
		TotalSize:   1024 * 1024,
		Reclaimable: 0,
	}

	var buf bytes.Buffer
	err := WriteText(&buf, result)
	if err != nil {
		t.Fatalf("WriteText() error = %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "No duplicates found") {
		t.Errorf("Expected 'No duplicates found' in output, got: %s", output)
	}
}

func TestWriteTextWithGroups(t *testing.T) {
	modTime := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Hash: [32]byte{1, 2, 3},
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/tmp/file1.txt", Size: 1024, ModTime: modTime, IsSuggestedKeep: true},
					{Path: "/tmp/file2.txt", Size: 1024, ModTime: modTime, IsSuggestedKeep: false},
				},
			},
		},
		TotalFiles:  100,
		TotalSize:   1024 * 1024,
		Reclaimable: 1024,
	}

	var buf bytes.Buffer
	err := WriteText(&buf, result)
	if err != nil {
		t.Fatalf("WriteText() error = %v", err)
	}

	output := buf.String()
	expectedStrings := []string{
		"Found 1 duplicate groups",
		"1.0 KB reclaimable",
		"Group 1 - 2 files",
		"/tmp/file1.txt",
		"/tmp/file2.txt",
		"2024-01-15",
		"Summary:",
		"100 files scanned",
	}

	for _, s := range expectedStrings {
		if !strings.Contains(output, s) {
			t.Errorf("Expected %q in output, got: %s", s, output)
		}
	}

	if !strings.Contains(output, "* /tmp/file1.txt") {
		t.Error("Expected suggested keep file to be marked with *")
	}
}

func TestWriteTextWithErrors(t *testing.T) {
	modTime := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Hash: [32]byte{1, 2, 3},
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/tmp/file1.txt", Size: 1024, ModTime: modTime},
					{Path: "/tmp/file2.txt", Size: 1024, ModTime: modTime},
				},
			},
		},
		TotalFiles:  100,
		TotalSize:   1024 * 1024,
		Reclaimable: 1024,
		Errors: []scan.ScanError{
			{Path: "/tmp/unreadable", Category: errors.ErrPermission, Err: os.ErrPermission, Time: time.Now()},
		},
	}

	var buf bytes.Buffer
	err := WriteText(&buf, result)
	if err != nil {
		t.Fatalf("WriteText() error = %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "1 errors encountered") {
		t.Errorf("Expected error count in output, got: %s", output)
	}
}

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		input    int64
		expected string
	}{
		{0, "0 B"},
		{1, "1 B"},
		{512, "512 B"},
		{1023, "1023 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1024 * 1024, "1.0 MB"},
		{1024 * 1024 * 1024, "1.0 GB"},
		{1024 * 1024 * 1024 * 1024, "1.0 TB"},
		{int64(1.5 * 1024 * 1024 * 1024 * 1024), "1.5 TB"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := formatBytes(tt.input)
			if result != tt.expected {
				t.Errorf("formatBytes(%d) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestShortenPath(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("Could not get home directory")
	}

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "path under home",
			input:    filepath.Join(home, "Documents", "file.txt"),
			expected: "~/Documents/file.txt",
		},
		{
			name:     "home directory exactly",
			input:    home,
			expected: "~",
		},
		{
			name:     "absolute path not under home",
			input:    "/tmp/file.txt",
			expected: "/tmp/file.txt",
		},
		{
			name:     "path with similar prefix",
			input:    home + "extra/file.txt",
			expected: home + "extra/file.txt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := shortenPath(tt.input)
			if result != tt.expected {
				t.Errorf("shortenPath(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestHomeDir(t *testing.T) {
	result := homeDir()
	expected, err := os.UserHomeDir()
	if err != nil {
		if result != "" {
			t.Errorf("homeDir() = %q when UserHomeDir fails, want empty", result)
		}
		return
	}

	if result != expected {
		t.Errorf("homeDir() = %q, want %q", result, expected)
	}
}

func TestWriteTextMultipleGroups(t *testing.T) {
	modTime := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
	result := &scan.ScanResult{
		Groups: []scan.DuplicateGroup{
			{
				Hash: [32]byte{1, 2, 3},
				Size: 1024,
				Files: []scan.FileInfo{
					{Path: "/tmp/a1.txt", Size: 1024, ModTime: modTime},
					{Path: "/tmp/a2.txt", Size: 1024, ModTime: modTime},
				},
			},
			{
				Hash: [32]byte{4, 5, 6},
				Size: 2048,
				Files: []scan.FileInfo{
					{Path: "/tmp/b1.txt", Size: 2048, ModTime: modTime},
					{Path: "/tmp/b2.txt", Size: 2048, ModTime: modTime},
					{Path: "/tmp/b3.txt", Size: 2048, ModTime: modTime},
				},
			},
		},
		TotalFiles:  500,
		TotalSize:   1024 * 1024 * 10,
		Reclaimable: 1024 + 2048*2,
	}

	var buf bytes.Buffer
	err := WriteText(&buf, result)
	if err != nil {
		t.Fatalf("WriteText() error = %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Found 2 duplicate groups") {
		t.Error("Expected '2 duplicate groups' in output")
	}
	if !strings.Contains(output, "Group 1 - 2 files") {
		t.Error("Expected 'Group 1 - 2 files' in output")
	}
	if !strings.Contains(output, "Group 2 - 3 files") {
		t.Error("Expected 'Group 2 - 3 files' in output")
	}
}
