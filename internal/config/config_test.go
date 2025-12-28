package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.MinSize != "1B" {
		t.Errorf("expected MinSize to be '1B', got %q", cfg.MinSize)
	}
	if cfg.MaxSize != "" {
		t.Errorf("expected MaxSize to be empty, got %q", cfg.MaxSize)
	}
	if cfg.Hidden {
		t.Error("expected Hidden to be false")
	}
	if cfg.FollowSymlinks {
		t.Error("expected FollowSymlinks to be false")
	}
	if cfg.Parallel != 0 {
		t.Errorf("expected Parallel to be 0, got %d", cfg.Parallel)
	}
	if cfg.HighContrast {
		t.Error("expected HighContrast to be false")
	}
	if len(cfg.Ignore) != 5 {
		t.Errorf("expected 5 default ignore patterns, got %d", len(cfg.Ignore))
	}

	expectedIgnores := []string{"node_modules", ".git", "*.tmp", ".DS_Store", "Thumbs.db"}
	for i, pattern := range expectedIgnores {
		if i >= len(cfg.Ignore) || cfg.Ignore[i] != pattern {
			t.Errorf("expected ignore pattern %d to be %q, got %q", i, pattern, cfg.Ignore[i])
		}
	}
}

func TestParseSizeValidCases(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
	}{
		{"", -1},
		{"  ", -1},
		{"0", 0},
		{"0B", 0},
		{"1", 1},
		{"1B", 1},
		{"1b", 1},
		{"100B", 100},
		{"1KB", 1024},
		{"1kb", 1024},
		{"1Kb", 1024},
		{"2KB", 2048},
		{"1MB", 1024 * 1024},
		{"10MB", 10 * 1024 * 1024},
		{"1GB", 1024 * 1024 * 1024},
		{"1TB", 1024 * 1024 * 1024 * 1024},
		{" 100 MB ", 100 * 1024 * 1024},
		{"1.5KB", 1536},
		{"2.5MB", int64(2.5 * 1024 * 1024)},
		{"0.5GB", int64(0.5 * 1024 * 1024 * 1024)},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			result, err := ParseSize(tc.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result != tc.expected {
				t.Errorf("expected %d, got %d", tc.expected, result)
			}
		})
	}
}

func TestParseSizeInvalidCases(t *testing.T) {
	tests := []string{
		"abc",
		"1XB",
		"-1KB",
		"1.2.3MB",
		"KB",
		"MB1",
		"1 2 KB",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			_, err := ParseSize(input)
			if err == nil {
				t.Error("expected error, got nil")
			}
		})
	}
}

func TestParseSizeOverflow(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"9 million TB overflow", "9000000TB"},
		{"large GB causing overflow", "9999999999GB"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseSize(tc.input)
			if err == nil {
				t.Error("expected overflow error, got nil")
			}
			if !strings.Contains(err.Error(), "overflow") {
				t.Errorf("expected overflow error, got: %v", err)
			}
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	cfg, warnings, err := Load("/nonexistent/path/config.toml")
	if err != nil {
		t.Fatalf("unexpected error for missing file: %v", err)
	}

	if len(warnings) != 0 {
		t.Errorf("expected no warnings for missing file, got %d", len(warnings))
	}

	if cfg.MinSize != "1B" {
		t.Errorf("expected default MinSize '1B', got %q", cfg.MinSize)
	}
}

func TestLoadValidToml(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.toml")

	content := `
default_paths = ["~/Downloads", "~/Documents"]
ignore = ["*.log", "temp"]
min_size = "100KB"
max_size = "10GB"
hidden = true
follow_symlinks = true
parallel = 8
high_contrast = true
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	cfg, warnings, err := Load(configPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(warnings) != 0 {
		t.Errorf("unexpected warnings: %v", warnings)
	}

	if len(cfg.DefaultPaths) != 2 {
		t.Errorf("expected 2 default paths, got %d", len(cfg.DefaultPaths))
	}

	homeDir, _ := os.UserHomeDir()
	expectedPath := filepath.Join(homeDir, "Downloads")
	if cfg.DefaultPaths[0] != expectedPath {
		t.Errorf("expected first path to be %q (expanded), got %q", expectedPath, cfg.DefaultPaths[0])
	}

	if len(cfg.Ignore) != 2 {
		t.Errorf("expected 2 ignore patterns, got %d", len(cfg.Ignore))
	}

	if cfg.MinSize != "100KB" {
		t.Errorf("expected MinSize '100KB', got %q", cfg.MinSize)
	}
	if cfg.MaxSize != "10GB" {
		t.Errorf("expected MaxSize '10GB', got %q", cfg.MaxSize)
	}
	if !cfg.Hidden {
		t.Error("expected Hidden to be true")
	}
	if !cfg.FollowSymlinks {
		t.Error("expected FollowSymlinks to be true")
	}
	if cfg.Parallel != 8 {
		t.Errorf("expected Parallel 8, got %d", cfg.Parallel)
	}
	if !cfg.HighContrast {
		t.Error("expected HighContrast to be true")
	}
}

func TestLoadMalformedToml(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.toml")

	content := `
this is not valid toml [[[
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	_, _, err := Load(configPath)
	if err == nil {
		t.Error("expected error for malformed TOML, got nil")
	}
}

func TestEnvOverrideNoColor(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.toml")

	content := `high_contrast = false`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	t.Setenv("NO_COLOR", "1")

	cfg, _, err := Load(configPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !cfg.HighContrast {
		t.Error("expected HighContrast to be true when NO_COLOR is set")
	}
}

func TestEnvOverrideParallel(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.toml")

	content := `parallel = 2`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	t.Setenv("DOPPELGONER_PARALLEL", "16")

	cfg, warnings, err := Load(configPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(warnings) != 0 {
		t.Errorf("unexpected warnings: %v", warnings)
	}

	if cfg.Parallel != 16 {
		t.Errorf("expected Parallel to be 16 from env override, got %d", cfg.Parallel)
	}
}

func TestEnvOverrideParallelInvalid(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.toml")

	content := `parallel = 4`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	t.Setenv("DOPPELGONER_PARALLEL", "not-a-number")

	cfg, warnings, err := Load(configPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(warnings) != 1 {
		t.Errorf("expected 1 warning for invalid parallel env, got %d", len(warnings))
	} else {
		if warnings[0].Source != "DOPPELGONER_PARALLEL" {
			t.Errorf("expected warning source 'DOPPELGONER_PARALLEL', got %q", warnings[0].Source)
		}
	}

	if cfg.Parallel != 4 {
		t.Errorf("expected Parallel to remain 4 when env is invalid, got %d", cfg.Parallel)
	}
}

func TestEnvOverrideParallelNegative(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.toml")

	content := `parallel = 4`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	t.Setenv("DOPPELGONER_PARALLEL", "-1")

	cfg, warnings, err := Load(configPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(warnings) != 1 {
		t.Errorf("expected 1 warning for negative parallel env, got %d", len(warnings))
	} else {
		if warnings[0].Source != "DOPPELGONER_PARALLEL" {
			t.Errorf("expected warning source 'DOPPELGONER_PARALLEL', got %q", warnings[0].Source)
		}
		if !strings.Contains(warnings[0].Message, "negative") {
			t.Errorf("expected warning message to mention 'negative', got %q", warnings[0].Message)
		}
	}

	if cfg.Parallel != 4 {
		t.Errorf("expected Parallel to remain 4 when env is negative, got %d", cfg.Parallel)
	}
}

func TestEnvOverrideConfigPath(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "custom-config.toml")

	content := `parallel = 42`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	t.Setenv("DOPPELGONER_CONFIG", configPath)

	cfg, _, err := Load("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Parallel != 42 {
		t.Errorf("expected Parallel to be 42 from DOPPELGONER_CONFIG file, got %d", cfg.Parallel)
	}
}

func TestValidateValidConfig(t *testing.T) {
	cfg := &Config{
		MinSize:  "1KB",
		MaxSize:  "1GB",
		Parallel: 4,
		Ignore:   []string{"*.tmp", "node_modules"},
	}

	if err := cfg.Validate(); err != nil {
		t.Errorf("unexpected validation error: %v", err)
	}
}

func TestValidateMinGreaterThanMax(t *testing.T) {
	cfg := &Config{
		MinSize:  "1GB",
		MaxSize:  "1KB",
		Parallel: 0,
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("expected validation error when min > max")
	}
}

func TestValidateInvalidMinSize(t *testing.T) {
	cfg := &Config{
		MinSize:  "invalid",
		Parallel: 0,
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("expected validation error for invalid min_size")
	}
}

func TestValidateInvalidMaxSize(t *testing.T) {
	cfg := &Config{
		MaxSize:  "invalid",
		Parallel: 0,
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("expected validation error for invalid max_size")
	}
}

func TestValidateNegativeParallel(t *testing.T) {
	cfg := &Config{
		MinSize:  "1B",
		Parallel: -1,
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("expected validation error for negative parallel")
	}
}

func TestValidateInvalidIgnorePattern(t *testing.T) {
	cfg := &Config{
		MinSize:  "1B",
		Parallel: 0,
		Ignore:   []string{"[invalid"},
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("expected validation error for invalid ignore pattern")
	}
}

func TestValidateEmptyDefaultPath(t *testing.T) {
	cfg := &Config{
		MinSize:      "1B",
		Parallel:     0,
		DefaultPaths: []string{"/valid", "", "/also-valid"},
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("expected validation error for empty path in default_paths")
	}
}

func TestMinSizeBytes(t *testing.T) {
	tests := []struct {
		minSize  string
		expected int64
	}{
		{"1B", 1},
		{"1KB", 1024},
		{"", 1},
		{"invalid", 1},
	}

	for _, tc := range tests {
		t.Run(tc.minSize, func(t *testing.T) {
			cfg := &Config{MinSize: tc.minSize}
			result := cfg.MinSizeBytes()
			if result != tc.expected {
				t.Errorf("expected %d, got %d", tc.expected, result)
			}
		})
	}
}

func TestMaxSizeBytes(t *testing.T) {
	tests := []struct {
		maxSize  string
		expected int64
	}{
		{"1GB", 1024 * 1024 * 1024},
		{"", -1},
		{"invalid", -1},
	}

	for _, tc := range tests {
		t.Run(tc.maxSize, func(t *testing.T) {
			cfg := &Config{MaxSize: tc.maxSize}
			result := cfg.MaxSizeBytes()
			if result != tc.expected {
				t.Errorf("expected %d, got %d", tc.expected, result)
			}
		})
	}
}

func TestEffectiveParallel(t *testing.T) {
	tests := []struct {
		name     string
		parallel int
		expected int
	}{
		{"explicit value", 8, 8},
		{"explicit 1", 1, 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &Config{Parallel: tc.parallel}
			result := cfg.EffectiveParallel()
			if result != tc.expected {
				t.Errorf("expected %d, got %d", tc.expected, result)
			}
		})
	}

	t.Run("auto (0)", func(t *testing.T) {
		cfg := &Config{Parallel: 0}
		result := cfg.EffectiveParallel()
		numCPU := runtime.NumCPU()
		expected := numCPU
		if expected > 4 {
			expected = 4
		}
		if result != expected {
			t.Errorf("expected %d (min of numCPU=%d and 4), got %d", expected, numCPU, result)
		}
	})
}

func TestLoadPartialConfigPreservesDefaults(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.toml")

	content := `
min_size = "5MB"
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	cfg, _, err := Load(configPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.MinSize != "5MB" {
		t.Errorf("expected MinSize '5MB', got %q", cfg.MinSize)
	}

	if cfg.Hidden != false {
		t.Error("expected Hidden to remain default (false)")
	}
	if cfg.Parallel != 0 {
		t.Errorf("expected Parallel to remain default (0), got %d", cfg.Parallel)
	}

	if len(cfg.Ignore) != 5 {
		t.Errorf("expected default ignore patterns (5) to be preserved, got %d", len(cfg.Ignore))
	}

	expectedIgnores := []string{"node_modules", ".git", "*.tmp", ".DS_Store", "Thumbs.db"}
	for i, pattern := range expectedIgnores {
		if i >= len(cfg.Ignore) || cfg.Ignore[i] != pattern {
			t.Errorf("expected ignore pattern %d to be %q, got %q", i, pattern, cfg.Ignore[i])
		}
	}
}

func TestValidateUnlimitedMaxSize(t *testing.T) {
	cfg := &Config{
		MinSize:  "1GB",
		MaxSize:  "",
		Parallel: 0,
	}

	err := cfg.Validate()
	if err != nil {
		t.Errorf("unexpected validation error for unlimited max_size: %v", err)
	}
}

func TestParseSizeEdgeCases(t *testing.T) {
	size, err := ParseSize("0TB")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if size != 0 {
		t.Errorf("expected 0 for '0TB', got %d", size)
	}

	size, err = ParseSize("1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if size != 1 {
		t.Errorf("expected 1 for '1' (no suffix), got %d", size)
	}
}

func TestTildePathExpansion(t *testing.T) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		t.Skip("cannot get home directory")
	}

	tests := []struct {
		input    string
		expected string
	}{
		{"~/Downloads", filepath.Join(homeDir, "Downloads")},
		{"~/", homeDir},
		{"/absolute/path", "/absolute/path"},
		{"relative/path", "relative/path"},
		{"~notauser/path", "~notauser/path"},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			result := expandPath(tc.input)
			if result != tc.expected {
				t.Errorf("expected %q, got %q", tc.expected, result)
			}
		})
	}
}

func TestExpandDefaultPaths(t *testing.T) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		t.Skip("cannot get home directory")
	}

	paths := []string{"~/Downloads", "/absolute/path", "relative"}
	result := expandDefaultPaths(paths)

	if len(result) != 3 {
		t.Fatalf("expected 3 paths, got %d", len(result))
	}

	if result[0] != filepath.Join(homeDir, "Downloads") {
		t.Errorf("expected expanded path, got %q", result[0])
	}
	if result[1] != "/absolute/path" {
		t.Errorf("expected unchanged absolute path, got %q", result[1])
	}
	if result[2] != "relative" {
		t.Errorf("expected unchanged relative path, got %q", result[2])
	}

	nilResult := expandDefaultPaths(nil)
	if nilResult != nil {
		t.Error("expected nil for nil input")
	}
}

func TestLoadUnreadableConfigFile(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("test requires non-root user")
	}

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "unreadable.toml")

	content := `parallel = 1`
	if err := os.WriteFile(configPath, []byte(content), 0000); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	_, _, err := Load(configPath)
	if err == nil {
		t.Error("expected error for unreadable config file")
	}
	if !strings.Contains(err.Error(), "permission denied") {
		t.Errorf("expected permission denied error, got: %v", err)
	}
}

func TestLoadWarningStruct(t *testing.T) {
	warning := LoadWarning{
		Source:  "TEST_ENV",
		Message: "test message",
	}

	if warning.Source != "TEST_ENV" {
		t.Errorf("expected Source 'TEST_ENV', got %q", warning.Source)
	}
	if warning.Message != "test message" {
		t.Errorf("expected Message 'test message', got %q", warning.Message)
	}
}

func TestValidateDoesNotDuplicateMaxSizeErrors(t *testing.T) {
	cfg := &Config{
		MinSize:  "1KB",
		MaxSize:  "invalid",
		Parallel: 0,
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("expected validation error")
	}

	errStr := err.Error()
	count := strings.Count(errStr, "invalid max_size")
	if count != 1 {
		t.Errorf("expected exactly 1 'invalid max_size' error, got %d in: %s", count, errStr)
	}
}

func TestValidateBothMinAndMaxInvalid(t *testing.T) {
	cfg := &Config{
		MinSize:  "bad",
		MaxSize:  "invalid",
		Parallel: 0,
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("expected validation error")
	}

	errStr := err.Error()
	if !strings.Contains(errStr, "invalid min_size") {
		t.Errorf("expected 'invalid min_size' error, got: %s", errStr)
	}
	if !strings.Contains(errStr, "invalid max_size") {
		t.Errorf("expected 'invalid max_size' error, got: %s", errStr)
	}
}
