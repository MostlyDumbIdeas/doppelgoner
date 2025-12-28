// Package security provides path validation and privilege checks for safe file operations.
package security

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type ValidatedPath struct {
	Original  string
	Resolved  string
	IsSymlink bool
}

type PathValidator struct {
	allowedRoots []string
}

func NewPathValidator(roots []string) (*PathValidator, error) {
	if len(roots) == 0 {
		return nil, fmt.Errorf("at least one root path required")
	}

	absRoots := make([]string, 0, len(roots))
	for _, root := range roots {
		absRoot, err := filepath.Abs(root)
		if err != nil {
			return nil, fmt.Errorf("invalid root path %q: %w", root, err)
		}
		resolved, err := filepath.EvalSymlinks(absRoot)
		if err == nil {
			absRoot = resolved
		}
		absRoots = append(absRoots, absRoot)
	}

	return &PathValidator{allowedRoots: absRoots}, nil
}

func (v *PathValidator) ValidatePath(path string) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("cannot resolve path %q: %w", path, err)
	}
	resolved, err := filepath.EvalSymlinks(absPath)
	if err == nil {
		absPath = resolved
	}

	for _, root := range v.allowedRoots {
		if isWithinRoot(absPath, root) {
			return nil
		}
	}

	return fmt.Errorf("path %q is outside allowed scan roots", path)
}

func (v *PathValidator) ValidatePathForDeletion(path string) error {
	_, err := v.ValidatePathForDeletionResolved(path)
	return err
}

func (v *PathValidator) ValidatePathForDeletionResolved(path string) (*ValidatedPath, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("cannot resolve path %q: %w", path, err)
	}

	info, err := os.Lstat(absPath)
	if err != nil {
		return nil, fmt.Errorf("cannot stat path %q: %w", path, err)
	}

	result := &ValidatedPath{
		Original:  absPath,
		IsSymlink: info.Mode()&os.ModeSymlink != 0,
	}

	if result.IsSymlink {
		resolved, err := filepath.EvalSymlinks(absPath)
		if err != nil {
			return nil, fmt.Errorf("cannot resolve symlink %q: %w", path, err)
		}
		result.Resolved = resolved

		for _, root := range v.allowedRoots {
			if isWithinRoot(resolved, root) {
				return result, nil
			}
		}
		return nil, fmt.Errorf("symlink target %q is outside allowed scan roots", resolved)
	}

	result.Resolved = absPath
	return result, v.ValidatePath(path)
}

func isWithinRoot(path, root string) bool {
	cleanPath := filepath.Clean(path)
	cleanRoot := filepath.Clean(root)

	if cleanPath == cleanRoot {
		return true
	}

	rootWithSep := cleanRoot
	if !strings.HasSuffix(rootWithSep, string(filepath.Separator)) {
		rootWithSep = cleanRoot + string(filepath.Separator)
	}

	return strings.HasPrefix(cleanPath, rootWithSep)
}

func (v *PathValidator) AllowedRoots() []string {
	result := make([]string, len(v.allowedRoots))
	copy(result, v.allowedRoots)
	return result
}
