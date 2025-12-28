//go:build darwin

package trash

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/errors"
)

type darwinTrasher struct{}

func NewTrasher() Trasher {
	return &darwinTrasher{}
}

func (t *darwinTrasher) Supported() bool {
	_, err := exec.LookPath("osascript")
	return err == nil
}

func (t *darwinTrasher) Trash(path string) (string, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", NewError(path, errors.ErrInternal, err)
	}

	if _, err := os.Lstat(absPath); err != nil {
		return "", NewError(absPath, categorizeError(err), err)
	}

	escapedPath := escapeAppleScriptString(absPath)
	script := fmt.Sprintf(`tell application "Finder" to delete POSIX file "%s"`, escapedPath)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "osascript", "-e", script) //nolint:gosec // path is escaped via escapeAppleScriptString
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	output, err := cmd.Output()
	if err != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg == "" {
			errMsg = err.Error()
		}
		return "", NewError(absPath, categorizeOsascriptError(errMsg), fmt.Errorf("osascript: %s", errMsg))
	}

	trashPath := strings.TrimSpace(string(output))
	if trashPath == "" {
		home := os.Getenv("HOME")
		if home != "" {
			trashPath = filepath.Join(home, ".Trash", filepath.Base(absPath))
		}
	} else {
		trashPath = convertFinderPathToPOSIX(trashPath)
	}

	return trashPath, nil
}

func escapeAppleScriptString(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	s = strings.ReplaceAll(s, "\n", "\\n")
	s = strings.ReplaceAll(s, "\r", "\\r")
	s = strings.ReplaceAll(s, "\t", "\\t")
	return s
}

func convertFinderPathToPOSIX(finderPath string) string {
	if !strings.Contains(finderPath, ":") {
		return finderPath
	}

	parts := strings.Split(finderPath, ":")
	if len(parts) < 2 {
		return finderPath
	}

	posixParts := make([]string, 0, len(parts))
	for i, part := range parts {
		if i == 0 {
			posixParts = append(posixParts, "/Volumes/"+part)
		} else if part != "" {
			posixParts = append(posixParts, part)
		}
	}

	result := strings.Join(posixParts, "/")

	return result
}

func categorizeOsascriptError(errMsg string) errors.Category {
	lower := strings.ToLower(errMsg)

	if strings.Contains(lower, "not found") || strings.Contains(lower, "doesn't exist") {
		return errors.ErrNotExist
	}

	if strings.Contains(lower, "permission") || strings.Contains(lower, "access") ||
		strings.Contains(lower, "not allowed") || strings.Contains(lower, "not authorized") {
		return errors.ErrPermission
	}

	if strings.Contains(lower, "disk full") || strings.Contains(lower, "no space") {
		return errors.ErrNoSpace
	}

	return errors.ErrIO
}

func categorizeError(err error) errors.Category {
	if err == nil {
		return errors.ErrInternal
	}

	if os.IsNotExist(err) {
		return errors.ErrNotExist
	}

	if os.IsPermission(err) {
		return errors.ErrPermission
	}

	return errors.ErrIO
}
