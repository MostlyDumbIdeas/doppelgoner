package ui

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectFileType(t *testing.T) {
	tests := []struct {
		name        string
		filename    string
		content     []byte
		wantType    FileType
		wantMimeNot string
	}{
		{
			name:     "go source by extension",
			filename: "main.go",
			content:  []byte("package main\n"),
			wantType: FileTypeText,
		},
		{
			name:     "python source by extension",
			filename: "script.py",
			content:  []byte("print('hello')\n"),
			wantType: FileTypeText,
		},
		{
			name:     "json file",
			filename: "data.json",
			content:  []byte(`{"key": "value"}`),
			wantType: FileTypeText,
		},
		{
			name:     "markdown file",
			filename: "README.md",
			content:  []byte("# Title\n\nSome text\n"),
			wantType: FileTypeText,
		},
		{
			name:     "yaml file",
			filename: "config.yaml",
			content:  []byte("key: value\n"),
			wantType: FileTypeText,
		},
		{
			name:     "html file",
			filename: "index.html",
			content:  []byte("<html><body>Hello</body></html>"),
			wantType: FileTypeText,
		},
		{
			name:     "css file",
			filename: "styles.css",
			content:  []byte("body { color: black; }"),
			wantType: FileTypeText,
		},
		{
			name:     "javascript file",
			filename: "app.js",
			content:  []byte("console.log('hello');"),
			wantType: FileTypeText,
		},
		{
			name:     "typescript file",
			filename: "app.ts",
			content:  []byte("const x: number = 1;"),
			wantType: FileTypeText,
		},
		{
			name:     "shell script",
			filename: "script.sh",
			content:  []byte("#!/bin/bash\necho hello\n"),
			wantType: FileTypeText,
		},
		{
			name:     "dockerfile",
			filename: "Dockerfile",
			content:  []byte("FROM alpine\n"),
			wantType: FileTypeText,
		},
		{
			name:     "makefile",
			filename: "Makefile",
			content:  []byte("all:\n\techo hello\n"),
			wantType: FileTypeText,
		},
		{
			name:     "gitignore",
			filename: ".gitignore",
			content:  []byte("*.log\n"),
			wantType: FileTypeText,
		},
		{
			name:     "png image",
			filename: "image.png",
			content:  []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A},
			wantType: FileTypeImage,
		},
		{
			name:     "jpeg image",
			filename: "photo.jpg",
			content:  []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46},
			wantType: FileTypeImage,
		},
		{
			name:     "gif image",
			filename: "animation.gif",
			content:  []byte{0x47, 0x49, 0x46, 0x38, 0x39, 0x61},
			wantType: FileTypeImage,
		},
		{
			name:     "zip archive",
			filename: "archive.zip",
			content:  []byte{0x50, 0x4B, 0x03, 0x04, 0x00, 0x00, 0x00, 0x00},
			wantType: FileTypeBinary,
		},
		{
			name:     "pdf document",
			filename: "document.pdf",
			content:  []byte("%PDF-1.4\n"),
			wantType: FileTypeBinary,
		},
		{
			name:     "binary executable",
			filename: "program.exe",
			content:  []byte{0x4D, 0x5A, 0x90, 0x00, 0x03, 0x00, 0x00, 0x00},
			wantType: FileTypeBinary,
		},
		{
			name:     "unknown extension with text content",
			filename: "file.xyz",
			content:  []byte("This is plain text content\n"),
			wantType: FileTypeText,
		},
		{
			name:     "unknown extension with binary content",
			filename: "file.xyz",
			content:  []byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05},
			wantType: FileTypeBinary,
		},
		{
			name:     "sql file",
			filename: "query.sql",
			content:  []byte("SELECT * FROM users;\n"),
			wantType: FileTypeText,
		},
		{
			name:     "rust source",
			filename: "main.rs",
			content:  []byte("fn main() {}\n"),
			wantType: FileTypeText,
		},
		{
			name:     "elixir source",
			filename: "app.ex",
			content:  []byte("defmodule App do\nend\n"),
			wantType: FileTypeText,
		},
		{
			name:     "nix file",
			filename: "flake.nix",
			content:  []byte("{ pkgs }: pkgs.hello\n"),
			wantType: FileTypeText,
		},
		{
			name:     "svg image",
			filename: "icon.svg",
			content:  []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`),
			wantType: FileTypeImage,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			path := filepath.Join(tmpDir, tt.filename)
			if err := os.WriteFile(path, tt.content, 0644); err != nil {
				t.Fatalf("failed to create test file: %v", err)
			}

			gotType, gotMime := detectFileType(path)
			if gotType != tt.wantType {
				t.Errorf("detectFileType(%q) type = %v, want %v (mime: %s)", tt.filename, gotType, tt.wantType, gotMime)
			}
			if tt.wantMimeNot != "" && gotMime == tt.wantMimeNot {
				t.Errorf("detectFileType(%q) mime = %q, should not be %q", tt.filename, gotMime, tt.wantMimeNot)
			}
		})
	}
}

func TestFriendlyNameFor(t *testing.T) {
	tests := []struct {
		ext      string
		mimeType string
		want     string
	}{
		{".go", "text/x-go", "Go source"},
		{".py", "text/x-python", "Python source"},
		{".md", "text/markdown", "Markdown"},
		{".json", "application/json", "JSON"},
		{".unknown", "text/plain", "Plain text"},
		{".unknown", "application/pdf", "PDF document"},
		{".unknown", "image/png", "PNG image"},
		{".unknown", "video/mp4", "MP4 video"},
		{".unknown", "application/x-something", "Something"},
	}

	for _, tt := range tests {
		t.Run(tt.ext+"_"+tt.mimeType, func(t *testing.T) {
			got := friendlyNameFor(tt.ext, tt.mimeType)
			if got != tt.want {
				t.Errorf("friendlyNameFor(%q, %q) = %q, want %q", tt.ext, tt.mimeType, got, tt.want)
			}
		})
	}
}

func TestClassifyMimeType(t *testing.T) {
	tests := []struct {
		mimeType string
		ext      string
		wantType FileType
	}{
		{"text/plain", ".txt", FileTypeText},
		{"text/html", ".html", FileTypeText},
		{"text/css", ".css", FileTypeText},
		{"application/json", ".json", FileTypeText},
		{"application/javascript", ".js", FileTypeText},
		{"application/xml", ".xml", FileTypeText},
		{"application/atom+xml", ".atom", FileTypeText},
		{"application/ld+json", ".jsonld", FileTypeText},
		{"image/png", ".png", FileTypeImage},
		{"image/jpeg", ".jpg", FileTypeImage},
		{"image/svg+xml", ".svg", FileTypeImage},
		{"audio/mpeg", ".mp3", FileTypeBinary},
		{"video/mp4", ".mp4", FileTypeBinary},
		{"font/ttf", ".ttf", FileTypeBinary},
		{"application/pdf", ".pdf", FileTypeBinary},
		{"application/zip", ".zip", FileTypeBinary},
		{"application/octet-stream", ".bin", FileTypeBinary},
		{"application/x-unknown", ".xyz", FileTypeUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.mimeType, func(t *testing.T) {
			gotType, _ := classifyMimeType(tt.mimeType, tt.ext)
			if gotType != tt.wantType {
				t.Errorf("classifyMimeType(%q, %q) = %v, want %v", tt.mimeType, tt.ext, gotType, tt.wantType)
			}
		})
	}
}

func TestIsLikelyText(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name    string
		content []byte
		want    bool
	}{
		{
			name:    "plain ascii text",
			content: []byte("Hello, World!\nThis is a test.\n"),
			want:    true,
		},
		{
			name:    "utf8 text with BOM",
			content: append([]byte{0xEF, 0xBB, 0xBF}, []byte("UTF-8 text")...),
			want:    true,
		},
		{
			name:    "utf16 LE BOM",
			content: []byte{0xFF, 0xFE, 'H', 0, 'i', 0},
			want:    true,
		},
		{
			name:    "utf16 BE BOM",
			content: []byte{0xFE, 0xFF, 0, 'H', 0, 'i'},
			want:    true,
		},
		{
			name:    "binary with null bytes",
			content: []byte{0x00, 0x01, 0x02, 0x03},
			want:    false,
		},
		{
			name:    "empty file",
			content: []byte{},
			want:    true,
		},
		{
			name:    "mostly printable",
			content: []byte("This is mostly printable text with some\ttabs\n"),
			want:    true,
		},
	}

	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(tmpDir, "test"+string(rune('0'+i)))
			if err := os.WriteFile(path, tt.content, 0644); err != nil {
				t.Fatalf("failed to write test file: %v", err)
			}

			got := isLikelyText(path)
			if got != tt.want {
				t.Errorf("isLikelyText() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGeneratePreview(t *testing.T) {
	tmpDir := t.TempDir()

	t.Run("text file preview", func(t *testing.T) {
		path := filepath.Join(tmpDir, "test.go")
		content := "package main\n\nfunc main() {\n\tprintln(\"hello\")\n}\n"
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("failed to write test file: %v", err)
		}

		preview, err := GeneratePreview(path, 10, 256)
		if err != nil {
			t.Fatalf("GeneratePreview() error = %v", err)
		}

		if preview.FileType != FileTypeText {
			t.Errorf("FileType = %v, want FileTypeText", preview.FileType)
		}
		if preview.MimeType != "Go source" {
			t.Errorf("MimeType = %q, want 'Go source'", preview.MimeType)
		}
		if preview.Content == "" {
			t.Error("Content should not be empty")
		}
	})

	t.Run("binary file preview", func(t *testing.T) {
		path := filepath.Join(tmpDir, "test.bin")
		content := []byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05}
		if err := os.WriteFile(path, content, 0644); err != nil {
			t.Fatalf("failed to write test file: %v", err)
		}

		preview, err := GeneratePreview(path, 10, 256)
		if err != nil {
			t.Fatalf("GeneratePreview() error = %v", err)
		}

		if preview.FileType != FileTypeBinary {
			t.Errorf("FileType = %v, want FileTypeBinary", preview.FileType)
		}
	})

	t.Run("image file preview", func(t *testing.T) {
		path := filepath.Join(tmpDir, "test.png")
		content := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}
		if err := os.WriteFile(path, content, 0644); err != nil {
			t.Fatalf("failed to write test file: %v", err)
		}

		preview, err := GeneratePreview(path, 10, 256)
		if err != nil {
			t.Fatalf("GeneratePreview() error = %v", err)
		}

		if preview.FileType != FileTypeImage {
			t.Errorf("FileType = %v, want FileTypeImage", preview.FileType)
		}
	})

	t.Run("special filename", func(t *testing.T) {
		path := filepath.Join(tmpDir, "Dockerfile")
		content := "FROM alpine:latest\n"
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("failed to write test file: %v", err)
		}

		preview, err := GeneratePreview(path, 10, 256)
		if err != nil {
			t.Fatalf("GeneratePreview() error = %v", err)
		}

		if preview.FileType != FileTypeText {
			t.Errorf("FileType = %v, want FileTypeText", preview.FileType)
		}
		if preview.MimeType != "Dockerfile" {
			t.Errorf("MimeType = %q, want 'Dockerfile'", preview.MimeType)
		}
	})
}

func TestHumanizeBytes(t *testing.T) {
	tests := []struct {
		bytes int64
		want  string
	}{
		{0, "0 B"},
		{100, "100 B"},
		{1023, "1023 B"},
		{1024, "1.0 KiB"},
		{1536, "1.5 KiB"},
		{1048576, "1.0 MiB"},
		{1073741824, "1.0 GiB"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := humanizeBytes(tt.bytes)
			if got != tt.want {
				t.Errorf("humanizeBytes(%d) = %q, want %q", tt.bytes, got, tt.want)
			}
		})
	}
}
