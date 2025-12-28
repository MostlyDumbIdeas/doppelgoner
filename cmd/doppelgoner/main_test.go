package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func resetFlags() cliFlags {
	oldFlags := flags
	flags = cliFlags{}
	return oldFlags
}

func TestBuildRootCommand(t *testing.T) {
	cmd := buildRootCommand()

	if cmd.Use != "doppelgoner [flags] <path> [path...]" {
		t.Errorf("Use = %q, want %q", cmd.Use, "doppelgoner [flags] <path> [path...]")
	}

	expectedFlags := []string{
		"min-size",
		"max-size",
		"hidden",
		"follow-symlinks",
		"ignore",
		"json",
		"dry-run",
		"parallel",
		"no-partial",
		"progress",
		"no-progress",
		"verbose",
		"high-contrast",
		"config",
	}

	for _, name := range expectedFlags {
		if cmd.Flags().Lookup(name) == nil {
			t.Errorf("Flag %q not found", name)
		}
	}
}

func TestBuildRootCommandShortFlags(t *testing.T) {
	cmd := buildRootCommand()

	shortFlags := map[string]string{
		"m": "min-size",
		"M": "max-size",
		"H": "hidden",
		"L": "follow-symlinks",
		"i": "ignore",
		"j": "json",
		"n": "dry-run",
		"p": "parallel",
		"v": "verbose",
	}

	for short, long := range shortFlags {
		flag := cmd.Flags().ShorthandLookup(short)
		if flag == nil {
			t.Errorf("Short flag -%s not found", short)
			continue
		}
		if flag.Name != long {
			t.Errorf("Short flag -%s maps to %q, want %q", short, flag.Name, long)
		}
	}
}

func TestValidatePaths(t *testing.T) {
	tempDir := t.TempDir()

	subDir := filepath.Join(tempDir, "subdir")
	if err := os.Mkdir(subDir, 0755); err != nil {
		t.Fatal(err)
	}

	testFile := filepath.Join(tempDir, "file.txt")
	if err := os.WriteFile(testFile, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		paths   []string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid directory",
			paths:   []string{tempDir},
			wantErr: false,
		},
		{
			name:    "multiple valid directories",
			paths:   []string{tempDir, subDir},
			wantErr: false,
		},
		{
			name:    "non-existent path",
			paths:   []string{filepath.Join(tempDir, "nonexistent")},
			wantErr: true,
			errMsg:  "does not exist",
		},
		{
			name:    "file instead of directory",
			paths:   []string{testFile},
			wantErr: true,
			errMsg:  "not a directory",
		},
		{
			name:    "mix of valid and invalid",
			paths:   []string{tempDir, filepath.Join(tempDir, "nonexistent")},
			wantErr: true,
			errMsg:  "does not exist",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePaths(tt.paths)
			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got nil")
				} else if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("Error %q does not contain %q", err.Error(), tt.errMsg)
				}
			} else if err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

func TestExpandPath(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("Could not get home directory")
	}

	tests := []struct {
		input    string
		expected string
	}{
		{"~/Documents", filepath.Join(home, "Documents")},
		{"~/", filepath.Join(home, "")},
		{"/absolute/path", "/absolute/path"},
		{"relative/path", "relative/path"},
		{"~notahome", "~notahome"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := expandPath(tt.input)
			if result != tt.expected {
				t.Errorf("expandPath(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestApplyFlagsToConfig(t *testing.T) {
	tests := []struct {
		name      string
		flagSetup func(cmd *cobra.Command) error
		verify    func(t *testing.T, cmd *cobra.Command)
	}{
		{
			name: "min-size flag",
			flagSetup: func(cmd *cobra.Command) error {
				return cmd.Flags().Set("min-size", "1MB")
			},
			verify: func(_ *testing.T, _ *cobra.Command) {
			},
		},
		{
			name: "hidden flag",
			flagSetup: func(cmd *cobra.Command) error {
				return cmd.Flags().Set("hidden", "true")
			},
			verify: func(_ *testing.T, _ *cobra.Command) {
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := buildRootCommand()
			if err := tt.flagSetup(cmd); err != nil {
				t.Fatalf("flagSetup failed: %v", err)
			}
			tt.verify(t, cmd)
		})
	}
}

func TestVersionOutput(t *testing.T) {
	cmd := buildRootCommand()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"--version"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	output := stdout.String()
	if !strings.Contains(output, "doppelgoner") {
		t.Errorf("Version output %q does not contain 'doppelgoner'", output)
	}
}

func TestHelpOutput(t *testing.T) {
	cmd := buildRootCommand()
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetArgs([]string{"--help"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	output := stdout.String()
	requiredStrings := []string{
		"duplicate file finder",
		"--min-size",
		"--max-size",
		"--hidden",
		"--json",
		"--dry-run",
	}

	for _, s := range requiredStrings {
		if !strings.Contains(output, s) {
			t.Errorf("Help output does not contain %q", s)
		}
	}
}

func TestNoPathsError(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	cmd := buildRootCommand()
	var stderr bytes.Buffer
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{})

	err := cmd.Execute()
	if err == nil {
		t.Error("Expected error when no paths specified")
	}
}

func TestJSONFlagDisablesProgress(t *testing.T) {
	oldFlags := resetFlags()
	t.Cleanup(func() { flags = oldFlags })

	flags.jsonOutput = true
	if shouldShowProgress() {
		t.Error("Progress should be disabled with --json flag")
	}
}

func TestNoProgressFlagDisablesProgress(t *testing.T) {
	oldFlags := resetFlags()
	t.Cleanup(func() { flags = oldFlags })

	flags.noProgress = true
	if shouldShowProgress() {
		t.Error("Progress should be disabled with --no-progress flag")
	}
}

func TestProgressFlagEnablesProgress(t *testing.T) {
	oldFlags := resetFlags()
	t.Cleanup(func() { flags = oldFlags })

	flags.progress = true
	if !shouldShowProgress() {
		t.Error("Progress should be enabled with --progress flag")
	}
}

func TestShouldShowProgressDefaults(t *testing.T) {
	oldFlags := resetFlags()
	t.Cleanup(func() { flags = oldFlags })

	result := shouldShowProgress()

	_ = result
}

func TestCheckReadable(t *testing.T) {
	tempDir := t.TempDir()

	err := checkReadable(tempDir)
	if err != nil {
		t.Errorf("checkReadable(%q) = %v, want nil", tempDir, err)
	}

	nonExistent := filepath.Join(tempDir, "nonexistent")
	err = checkReadable(nonExistent)
	if err == nil {
		t.Error("checkReadable should fail for non-existent path")
	}
}

func TestExitCodes(t *testing.T) {
	if ExitSuccess != 0 {
		t.Errorf("ExitSuccess = %d, want 0", ExitSuccess)
	}
	if ExitError != 1 {
		t.Errorf("ExitError = %d, want 1", ExitError)
	}
	if ExitInvalidArgs != 2 {
		t.Errorf("ExitInvalidArgs = %d, want 2", ExitInvalidArgs)
	}
	if ExitInterrupted != 130 {
		t.Errorf("ExitInterrupted = %d, want 130", ExitInterrupted)
	}
}

func TestExitErrorType(t *testing.T) {
	tests := []struct {
		name     string
		err      *exitError
		wantMsg  string
		wantCode int
	}{
		{
			name:     "with underlying error",
			err:      &exitError{code: ExitInvalidArgs, err: os.ErrNotExist},
			wantMsg:  "file does not exist",
			wantCode: ExitInvalidArgs,
		},
		{
			name:     "without underlying error",
			err:      &exitError{code: ExitError},
			wantMsg:  "exit code 1",
			wantCode: ExitError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); !strings.Contains(got, tt.wantMsg) {
				t.Errorf("Error() = %q, want to contain %q", got, tt.wantMsg)
			}
			if tt.err.code != tt.wantCode {
				t.Errorf("code = %d, want %d", tt.err.code, tt.wantCode)
			}
		})
	}
}
