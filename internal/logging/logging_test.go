package logging

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestLevelString(t *testing.T) {
	tests := []struct {
		level    Level
		expected string
	}{
		{LevelDebug, "DEBUG"},
		{LevelInfo, "INFO"},
		{LevelWarn, "WARN"},
		{LevelError, "ERROR"},
		{Level(99), "UNKNOWN"},
	}

	for _, tt := range tests {
		if got := tt.level.String(); got != tt.expected {
			t.Errorf("Level(%d).String() = %q, want %q", tt.level, got, tt.expected)
		}
	}
}

func TestLoggerEnabled(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := New(buf, LevelInfo)

	logger.Info("test message", nil)
	if buf.Len() == 0 {
		t.Error("expected log output when enabled")
	}

	buf.Reset()
	logger.SetEnabled(false)
	logger.Info("test message", nil)
	if buf.Len() != 0 {
		t.Error("expected no log output when disabled")
	}
}

func TestLoggerLevelFiltering(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := New(buf, LevelWarn)

	logger.Debug("debug message", nil)
	logger.Info("info message", nil)
	if buf.Len() != 0 {
		t.Error("expected no output for messages below warn level")
	}

	logger.Warn("warn message", nil)
	if buf.Len() == 0 {
		t.Error("expected output for warn level message")
	}
}

func TestLoggerJSONOutput(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := New(buf, LevelInfo)

	logger.Info("test message", map[string]string{"key": "value"})

	var entry Entry
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("failed to parse log output as JSON: %v", err)
	}

	if entry.Level != "INFO" {
		t.Errorf("Level = %q, want %q", entry.Level, "INFO")
	}
	if entry.Message != "test message" {
		t.Errorf("Message = %q, want %q", entry.Message, "test message")
	}
	if entry.Fields["key"] != "value" {
		t.Errorf("Fields[key] = %q, want %q", entry.Fields["key"], "value")
	}
}

func TestLoggerWithFields(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := New(buf, LevelInfo)
	logger = logger.WithFields(map[string]string{"base": "field"})

	logger.Info("test", map[string]string{"extra": "value"})

	var entry Entry
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("failed to parse log output: %v", err)
	}

	if entry.Fields["base"] != "field" {
		t.Errorf("expected base field to be present")
	}
	if entry.Fields["extra"] != "value" {
		t.Errorf("expected extra field to be present")
	}
}

func TestLogDeletion(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := New(buf, LevelInfo)

	logger.LogDeletion("/path/to/file", "TRASH", 1024, nil)

	var entry Entry
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("failed to parse log output: %v", err)
	}

	if !strings.Contains(entry.Message, "completed") {
		t.Errorf("expected success message, got %q", entry.Message)
	}
	if entry.Fields["path"] != "/path/to/file" {
		t.Errorf("Fields[path] = %q, want %q", entry.Fields["path"], "/path/to/file")
	}
	if entry.Fields["action"] != "TRASH" {
		t.Errorf("Fields[action] = %q, want %q", entry.Fields["action"], "TRASH")
	}
}

func TestLogDeletionWithError(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := New(buf, LevelInfo)

	testErr := errors.New("permission denied")
	logger.LogDeletion("/path/to/file", "DELETE", 1024, testErr)

	var entry Entry
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("failed to parse log output: %v", err)
	}

	if entry.Level != "ERROR" {
		t.Errorf("Level = %q, want %q", entry.Level, "ERROR")
	}
	if entry.Fields["error"] != "permission denied" {
		t.Errorf("Fields[error] = %q, want %q", entry.Fields["error"], "permission denied")
	}
}

func TestLogScanError(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := New(buf, LevelInfo)

	testErr := errors.New("access denied")
	logger.LogScanError("/some/path", "permission denied", testErr)

	var entry Entry
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("failed to parse log output: %v", err)
	}

	if entry.Level != "WARN" {
		t.Errorf("Level = %q, want %q", entry.Level, "WARN")
	}
	if entry.Fields["path"] != "/some/path" {
		t.Errorf("Fields[path] = %q, want %q", entry.Fields["path"], "/some/path")
	}
	if entry.Fields["category"] != "permission denied" {
		t.Errorf("Fields[category] = %q, want %q", entry.Fields["category"], "permission denied")
	}
}

func TestDefaultLogger(t *testing.T) {
	origOut := defaultLogger.out
	origEnabled := defaultLogger.enabled
	origLevel := defaultLogger.level
	t.Cleanup(func() {
		defaultLogger.mu.Lock()
		defaultLogger.out = origOut
		defaultLogger.enabled = origEnabled
		defaultLogger.level = origLevel
		defaultLogger.mu.Unlock()
	})

	buf := &bytes.Buffer{}
	SetOutput(buf)
	SetEnabled(true)
	SetLevel(LevelInfo)

	Info("test message", nil)

	if buf.Len() == 0 {
		t.Error("expected output from default logger")
	}
}
