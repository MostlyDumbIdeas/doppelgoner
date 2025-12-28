// Package logging provides structured JSON logging for audit trails and debugging.
package logging

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

func (l Level) String() string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

type Entry struct {
	Time    time.Time         `json:"time"`
	Level   string            `json:"level"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

type Logger struct {
	mu      *sync.Mutex
	out     io.Writer
	level   Level
	enabled bool
	fields  map[string]string
}

var defaultLogger = &Logger{
	mu:      &sync.Mutex{},
	out:     os.Stderr,
	level:   LevelInfo,
	enabled: false,
	fields:  make(map[string]string),
}

func Default() *Logger {
	return defaultLogger
}

func New(out io.Writer, level Level) *Logger {
	return &Logger{
		mu:      &sync.Mutex{},
		out:     out,
		level:   level,
		enabled: true,
		fields:  make(map[string]string),
	}
}

func (l *Logger) SetEnabled(enabled bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.enabled = enabled
}

func (l *Logger) Enabled() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.enabled
}

func (l *Logger) SetLevel(level Level) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.level = level
}

func (l *Logger) SetOutput(out io.Writer) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.out = out
}

func (l *Logger) WithFields(fields map[string]string) *Logger {
	l.mu.Lock()
	defer l.mu.Unlock()
	newFields := make(map[string]string)
	for k, v := range l.fields {
		newFields[k] = v
	}
	for k, v := range fields {
		newFields[k] = v
	}
	return &Logger{
		mu:      l.mu,
		out:     l.out,
		level:   l.level,
		enabled: l.enabled,
		fields:  newFields,
	}
}

func (l *Logger) log(level Level, msg string, fields map[string]string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if !l.enabled || level < l.level {
		return
	}

	allFields := make(map[string]string)
	for k, v := range l.fields {
		allFields[k] = v
	}
	for k, v := range fields {
		allFields[k] = v
	}

	entry := Entry{
		Time:    time.Now(),
		Level:   level.String(),
		Message: msg,
	}
	if len(allFields) > 0 {
		entry.Fields = allFields
	}

	data, err := json.Marshal(entry)
	if err != nil {
		_, _ = fmt.Fprintf(l.out, "[%s] %s: %s (json marshal error: %v)\n",
			level.String(), time.Now().Format(time.RFC3339), msg, err)
		return
	}
	_, _ = fmt.Fprintln(l.out, string(data))
}

func (l *Logger) Debug(msg string, fields map[string]string) {
	l.log(LevelDebug, msg, fields)
}

func (l *Logger) Info(msg string, fields map[string]string) {
	l.log(LevelInfo, msg, fields)
}

func (l *Logger) Warn(msg string, fields map[string]string) {
	l.log(LevelWarn, msg, fields)
}

func (l *Logger) Error(msg string, fields map[string]string) {
	l.log(LevelError, msg, fields)
}

func (l *Logger) LogDeletion(path string, action string, size int64, err error) {
	fields := map[string]string{
		"path":   path,
		"action": action,
		"size":   fmt.Sprintf("%d", size),
	}
	if err != nil {
		fields["error"] = err.Error()
		l.log(LevelError, "file operation failed", fields)
	} else {
		l.log(LevelInfo, "file operation completed", fields)
	}
}

func (l *Logger) LogScanError(path string, category string, err error) {
	fields := map[string]string{
		"path":     path,
		"category": category,
	}
	if err != nil {
		fields["error"] = err.Error()
	}
	l.log(LevelWarn, "scan error", fields)
}

func SetEnabled(enabled bool) {
	defaultLogger.SetEnabled(enabled)
}

func SetLevel(level Level) {
	defaultLogger.SetLevel(level)
}

func SetOutput(out io.Writer) {
	defaultLogger.SetOutput(out)
}

func Debug(msg string, fields map[string]string) {
	defaultLogger.Debug(msg, fields)
}

func Info(msg string, fields map[string]string) {
	defaultLogger.Info(msg, fields)
}

func Warn(msg string, fields map[string]string) {
	defaultLogger.Warn(msg, fields)
}

func Error(msg string, fields map[string]string) {
	defaultLogger.Error(msg, fields)
}

func LogDeletion(path string, action string, size int64, err error) {
	defaultLogger.LogDeletion(path, action, size, err)
}

func LogScanError(path string, category string, err error) {
	defaultLogger.LogScanError(path, category, err)
}
