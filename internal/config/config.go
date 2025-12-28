// Package config provides configuration loading and parsing for doppelgoner.
package config

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

// Config holds all configuration options for doppelgoner.
// Configuration can be loaded from a TOML file, environment variables,
// or set programmatically. Use Load() to create a Config with proper
// defaults and file/environment overrides applied.
type Config struct {
	DefaultPaths   []string `mapstructure:"default_paths"`
	Ignore         []string `mapstructure:"ignore"`
	MinSize        string   `mapstructure:"min_size"`
	MaxSize        string   `mapstructure:"max_size"`
	Hidden         bool     `mapstructure:"hidden"`
	FollowSymlinks bool     `mapstructure:"follow_symlinks"`
	Parallel       int      `mapstructure:"parallel"`
	HighContrast   bool     `mapstructure:"high_contrast"`
}

// LoadWarning represents a non-fatal issue encountered during configuration loading.
// Warnings indicate that a configuration source was present but could not be
// fully applied (e.g., invalid environment variable value).
type LoadWarning struct {
	Source  string
	Message string
}

var defaultIgnorePatterns = []string{
	"node_modules",
	".git",
	"*.tmp",
	".DS_Store",
	"Thumbs.db",
}

// DefaultConfig returns a new Config with sensible default values.
// The default configuration:
//   - Ignores common junk patterns (node_modules, .git, *.tmp, etc.)
//   - Sets minimum file size to 1 byte (excludes empty files)
//   - Sets no maximum file size limit
//   - Does not scan hidden files
//   - Does not follow symlinks
//   - Uses automatic parallelism (based on CPU count, max 4)
//   - Uses standard contrast (no accessibility mode)
func DefaultConfig() *Config {
	ignoreCopy := make([]string, len(defaultIgnorePatterns))
	copy(ignoreCopy, defaultIgnorePatterns)
	return &Config{
		DefaultPaths:   nil,
		Ignore:         ignoreCopy,
		MinSize:        "1B",
		MaxSize:        "",
		Hidden:         false,
		FollowSymlinks: false,
		Parallel:       0,
		HighContrast:   false,
	}
}

// Load reads configuration from a file and applies environment variable overrides.
// The configuration is loaded in the following order (later sources override earlier):
//  1. Default values
//  2. Config file (path parameter, then DOPPELGONER_CONFIG env, then default location)
//  3. Environment variables (NO_COLOR, DOPPELGONER_PARALLEL)
//
// If path is empty, Load checks DOPPELGONER_CONFIG, then falls back to
// $XDG_CONFIG_HOME/doppelgoner/config.toml (or ~/.config/doppelgoner/config.toml).
//
// Missing config files are not an error; default values are used.
// Malformed config files return an error.
//
// The returned warnings slice contains non-fatal issues such as invalid
// environment variable values that were ignored.
func Load(path string) (*Config, []LoadWarning, error) {
	cfg := DefaultConfig()
	var warnings []LoadWarning

	v := viper.New()
	v.SetConfigType("toml")

	defaultIgnoreCopy := make([]string, len(defaultIgnorePatterns))
	copy(defaultIgnoreCopy, defaultIgnorePatterns)
	v.SetDefault("ignore", defaultIgnoreCopy)
	v.SetDefault("min_size", "1B")
	v.SetDefault("max_size", "")
	v.SetDefault("hidden", false)
	v.SetDefault("follow_symlinks", false)
	v.SetDefault("parallel", 0)
	v.SetDefault("high_contrast", false)

	configPath := path
	if configPath == "" {
		configPath = os.Getenv("DOPPELGONER_CONFIG")
	}

	if configPath == "" {
		configPath = defaultConfigPath()
	}

	if configPath != "" {
		v.SetConfigFile(configPath)
		if err := v.ReadInConfig(); err != nil {
			var configFileNotFoundError viper.ConfigFileNotFoundError
			if !errors.As(err, &configFileNotFoundError) && !os.IsNotExist(err) {
				if os.IsPermission(err) {
					return nil, nil, fmt.Errorf("permission denied reading config file %q: %w", configPath, err)
				}
				return nil, nil, fmt.Errorf("reading config file: %w", err)
			}
		} else {
			if err := v.Unmarshal(cfg); err != nil {
				return nil, nil, fmt.Errorf("parsing config file: %w", err)
			}
		}
	}

	envWarnings := applyEnvOverrides(cfg)
	warnings = append(warnings, envWarnings...)

	cfg.DefaultPaths = expandDefaultPaths(cfg.DefaultPaths)

	return cfg, warnings, nil
}

func defaultConfigPath() string {
	var configDir string

	if xdgConfigHome := os.Getenv("XDG_CONFIG_HOME"); xdgConfigHome != "" {
		configDir = xdgConfigHome
	} else {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		configDir = filepath.Join(homeDir, ".config")
	}

	return filepath.Join(configDir, "doppelgoner", "config.toml")
}

func applyEnvOverrides(cfg *Config) []LoadWarning {
	var warnings []LoadWarning

	if os.Getenv("NO_COLOR") != "" {
		cfg.HighContrast = true
	}

	if parallelStr := os.Getenv("DOPPELGONER_PARALLEL"); parallelStr != "" {
		p, err := strconv.Atoi(parallelStr)
		switch {
		case err != nil:
			warnings = append(warnings, LoadWarning{
				Source:  "DOPPELGONER_PARALLEL",
				Message: fmt.Sprintf("invalid integer value %q, using config file or default", parallelStr),
			})
		case p < 0:
			warnings = append(warnings, LoadWarning{
				Source:  "DOPPELGONER_PARALLEL",
				Message: fmt.Sprintf("negative value %d not allowed, using config file or default", p),
			})
		default:
			cfg.Parallel = p
		}
	}

	return warnings
}

// expandPath expands a leading tilde to the user's home directory.
func expandPath(p string) string {
	if strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

func expandDefaultPaths(paths []string) []string {
	if paths == nil {
		return nil
	}
	result := make([]string, len(paths))
	for i, p := range paths {
		result[i] = expandPath(p)
	}
	return result
}

var sizePattern = regexp.MustCompile(`(?i)^\s*(\d+(?:\.\d+)?)\s*(B|KB|MB|GB|TB)?\s*$`)

// Size constants for parsing human-readable size strings.
const (
	KB int64 = 1024
	MB int64 = 1024 * KB
	GB int64 = 1024 * MB
	TB int64 = 1024 * GB
)

// ParseSize parses a human-readable size string into bytes.
//
// Supported formats:
//   - Empty string or whitespace: returns -1 (meaning unlimited/unset)
//   - Numeric value with optional suffix: "100", "1KB", "2.5MB", "1GB", "1TB"
//   - Case-insensitive suffixes: "1kb" == "1KB"
//   - Leading/trailing whitespace is ignored
//
// Return value conventions:
//   - Positive value: the parsed size in bytes
//   - Zero: explicitly specified zero size (e.g., "0B")
//   - -1: unlimited/unset (empty input string)
//
// Precision note: Floating-point values are converted to int64 after
// multiplication. For very large sizes with decimal components (e.g., "1.5TB"),
// there may be minor precision loss due to float64 representation limits.
// For exact large sizes, prefer integer values (e.g., "1536GB" instead of "1.5TB").
//
// Examples:
//
//	ParseSize("")      // returns -1, nil (unlimited)
//	ParseSize("100")   // returns 100, nil
//	ParseSize("1KB")   // returns 1024, nil
//	ParseSize("1.5MB") // returns 1572864, nil
//	ParseSize("-1KB")  // returns 0, error (negative not allowed)
func ParseSize(s string) (int64, error) {
	s = strings.TrimSpace(s)

	if s == "" {
		return -1, nil
	}

	matches := sizePattern.FindStringSubmatch(s)
	if matches == nil {
		return 0, fmt.Errorf("invalid size format: %q", s)
	}

	valueStr := matches[1]
	suffix := strings.ToUpper(matches[2])

	value, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid numeric value: %q", valueStr)
	}

	if value < 0 {
		return 0, fmt.Errorf("size cannot be negative: %q", s)
	}

	var multiplier int64
	switch suffix {
	case "", "B":
		multiplier = 1
	case "KB":
		multiplier = KB
	case "MB":
		multiplier = MB
	case "GB":
		multiplier = GB
	case "TB":
		multiplier = TB
	default:
		return 0, fmt.Errorf("unknown size suffix: %q", suffix)
	}

	maxSafe := float64(math.MaxInt64) / float64(multiplier)
	if value > maxSafe {
		return 0, fmt.Errorf("size overflow: %q exceeds maximum representable size", s)
	}

	result := int64(value * float64(multiplier))

	if result < 0 {
		return 0, fmt.Errorf("size overflow: %q", s)
	}

	return result, nil
}

// Validate checks that all configuration values are valid and consistent.
// It returns an error containing all validation issues found, or nil if valid.
//
// Validation rules:
//   - min_size and max_size must be valid size strings if set
//   - min_size cannot exceed max_size (when both are set)
//   - parallel must be non-negative (0 means auto-detect)
//   - ignore patterns must be valid filepath.Match patterns
//   - default_paths entries cannot be empty strings
func (c *Config) Validate() error {
	var errs []string

	var minBytes, maxBytes int64 = -1, -1
	var minErr, maxErr error

	if c.MinSize != "" {
		minBytes, minErr = ParseSize(c.MinSize)
		if minErr != nil {
			errs = append(errs, fmt.Sprintf("invalid min_size: %v", minErr))
		} else if minBytes < 0 {
			errs = append(errs, "min_size cannot be unlimited")
		}
	}

	if c.MaxSize != "" {
		maxBytes, maxErr = ParseSize(c.MaxSize)
		if maxErr != nil {
			errs = append(errs, fmt.Sprintf("invalid max_size: %v", maxErr))
		}
	}

	if minErr == nil && maxErr == nil && minBytes >= 0 && maxBytes >= 0 && minBytes > maxBytes {
		errs = append(errs, fmt.Sprintf("min_size (%s) cannot be greater than max_size (%s)", c.MinSize, c.MaxSize))
	}

	if c.Parallel < 0 {
		errs = append(errs, fmt.Sprintf("parallel must be non-negative, got %d", c.Parallel))
	}

	for i, pattern := range c.Ignore {
		if _, err := filepath.Match(pattern, "test"); err != nil {
			errs = append(errs, fmt.Sprintf("invalid ignore pattern at index %d: %v", i, err))
		}
	}

	for i, path := range c.DefaultPaths {
		if path == "" {
			errs = append(errs, fmt.Sprintf("empty path at default_paths index %d", i))
		}
	}

	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}

	return nil
}

// MinSizeBytes returns the minimum file size in bytes.
func (c *Config) MinSizeBytes() int64 {
	bytes, err := ParseSize(c.MinSize)
	if err != nil || bytes < 0 {
		return 1
	}
	return bytes
}

// MaxSizeBytes returns the maximum file size in bytes, or -1 for unlimited.
func (c *Config) MaxSizeBytes() int64 {
	bytes, err := ParseSize(c.MaxSize)
	if err != nil {
		return -1
	}
	return bytes
}

// EffectiveParallel returns the configured parallelism or a sensible default.
func (c *Config) EffectiveParallel() int {
	if c.Parallel == 0 {
		numCPU := runtime.NumCPU()
		if numCPU > 4 {
			return 4
		}
		return numCPU
	}
	return c.Parallel
}
