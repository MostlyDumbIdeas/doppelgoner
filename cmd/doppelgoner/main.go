// doppelgoner is a high-performance, interactive duplicate file finder CLI.
// It identifies duplicate files by content using progressive hashing,
// presents them in an interactive TUI, and allows selective cleanup.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/config"
	"github.com/MostlyDumbIdeas/doppelgoner/internal/logging"
	"github.com/MostlyDumbIdeas/doppelgoner/internal/output"
	"github.com/MostlyDumbIdeas/doppelgoner/internal/scan"
	"github.com/MostlyDumbIdeas/doppelgoner/internal/security"
	"github.com/MostlyDumbIdeas/doppelgoner/internal/ui"
	"github.com/spf13/cobra"
)

const (
	ExitSuccess     = 0
	ExitError       = 1
	ExitInvalidArgs = 2
	ExitInterrupted = 130
)

type cliFlags struct {
	minSize        string
	maxSize        string
	hidden         bool
	followSymlinks bool
	ignore         []string
	jsonOutput     bool
	dryRun         bool
	parallel       int
	noPartial      bool
	progress       bool
	noProgress     bool
	verbose        bool
	highContrast   bool
	configPath     string
}

var flags cliFlags

func main() {
	os.Exit(run())
}

func run() int {
	rootCmd := buildRootCommand()
	if err := rootCmd.Execute(); err != nil {
		var exitErr *exitError
		if errors.As(err, &exitErr) {
			return exitErr.code
		}
		return ExitError
	}
	return ExitSuccess
}

type exitError struct {
	code int
	err  error
}

func (e *exitError) Error() string {
	if e.err != nil {
		return e.err.Error()
	}
	return fmt.Sprintf("exit code %d", e.code)
}

func (e *exitError) Unwrap() error {
	return e.err
}

func buildRootCommand() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "doppelgoner [flags] <path> [path...]",
		Short: "A high-performance duplicate file finder",
		Long: `doppelgoner is a high-performance, interactive duplicate file finder.
It identifies duplicate files by content (not name), presents them in an
interactive interface, and allows users to selectively keep, trash, or delete duplicates.`,
		Example: `  doppelgoner ~/Downloads ~/Documents
  doppelgoner --min-size 1MB --json /data | jq '.groups[].files'
  doppelgoner --ignore "*.tmp" --ignore "node_modules" ~/projects`,
		Version:       Version(),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE:          runMain,
	}

	rootCmd.Flags().StringVarP(&flags.minSize, "min-size", "m", "", "Minimum file size to consider (default \"1B\")")
	rootCmd.Flags().StringVarP(&flags.maxSize, "max-size", "M", "", "Maximum file size to consider (default unlimited)")
	rootCmd.Flags().BoolVarP(&flags.hidden, "hidden", "H", false, "Include hidden files and directories")
	rootCmd.Flags().BoolVarP(&flags.followSymlinks, "follow-symlinks", "L", false, "Follow symbolic links (with cycle detection)")
	rootCmd.Flags().StringArrayVarP(&flags.ignore, "ignore", "i", nil, "Glob patterns to ignore (can be repeated)")
	rootCmd.Flags().BoolVarP(&flags.jsonOutput, "json", "j", false, "Output results as JSON (no TUI)")
	rootCmd.Flags().BoolVarP(&flags.dryRun, "dry-run", "n", false, "Show what would be found without TUI")
	rootCmd.Flags().IntVarP(&flags.parallel, "parallel", "p", 0, "Number of parallel hashers (default auto)")
	rootCmd.Flags().BoolVar(&flags.noPartial, "no-partial", false, "Skip partial hash stage")
	rootCmd.Flags().BoolVar(&flags.progress, "progress", false, "Show progress during scan")
	rootCmd.Flags().BoolVar(&flags.noProgress, "no-progress", false, "Disable progress output")
	rootCmd.Flags().BoolVarP(&flags.verbose, "verbose", "v", false, "Verbose logging to stderr")
	rootCmd.Flags().BoolVar(&flags.highContrast, "high-contrast", false, "Enable high contrast mode")
	rootCmd.Flags().StringVar(&flags.configPath, "config", "", "Path to config file")

	return rootCmd
}

func runMain(cmd *cobra.Command, args []string) error {
	if security.IsRunningAsRoot() {
		fmt.Fprintln(os.Stderr, "WARNING: Running as root is not recommended.")
		fmt.Fprintln(os.Stderr, "Files deleted by root cannot easily be recovered.")
		fmt.Fprintln(os.Stderr, "Consider running as a regular user instead.")
		fmt.Fprintln(os.Stderr)
	}

	if flags.verbose {
		logging.SetEnabled(true)
		logging.SetLevel(logging.LevelDebug)
		logging.Debug("verbose logging enabled", nil)
	}

	cfg, warnings, err := loadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		logging.Error("failed to load config", map[string]string{"error": err.Error()})
		return &exitError{code: ExitError, err: err}
	}

	if flags.verbose {
		for _, w := range warnings {
			fmt.Fprintf(os.Stderr, "Warning: %s: %s\n", w.Source, w.Message)
			logging.Warn("config warning", map[string]string{"source": w.Source, "message": w.Message})
		}
	}

	applyFlagsToConfig(cmd, cfg)

	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "Configuration error: %v\n", err)
		cmd.SilenceUsage = false
		return &exitError{code: ExitInvalidArgs, err: fmt.Errorf("invalid configuration")}
	}

	paths := args
	if len(paths) == 0 {
		paths = cfg.DefaultPaths
	}
	if len(paths) == 0 {
		fmt.Fprintln(os.Stderr, "Error: no paths specified")
		cmd.SilenceUsage = false
		return &exitError{code: ExitInvalidArgs, err: fmt.Errorf("no paths specified")}
	}

	if err := validatePaths(paths); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		cmd.SilenceUsage = false
		return &exitError{code: ExitInvalidArgs, err: err}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	interrupted := make(chan struct{})
	setupSignalHandler(ctx, cancel, interrupted)

	var progress chan scan.ScanProgress
	var wg sync.WaitGroup
	if shouldShowProgress() {
		progress = make(chan scan.ScanProgress, 100)
		wg.Add(1)
		go func() {
			defer wg.Done()
			displayProgress(progress)
		}()
	}

	logging.Info("starting scan", map[string]string{
		"paths": strings.Join(paths, ", "),
	})

	result, err := scan.Scan(ctx, cfg, paths, progress)
	if progress != nil {
		close(progress)
	}
	wg.Wait()

	select {
	case <-interrupted:
		logging.Info("scan interrupted by signal", nil)
		return &exitError{code: ExitInterrupted}
	default:
	}

	if err != nil {
		if ctx.Err() == context.Canceled {
			fmt.Fprintln(os.Stderr, "\nScan interrupted")
			logging.Info("scan canceled", nil)
			return &exitError{code: ExitInterrupted}
		}
		fmt.Fprintf(os.Stderr, "Scan error: %v\n", err)
		logging.Error("scan failed", map[string]string{"error": err.Error()})
		return &exitError{code: ExitError, err: err}
	}

	logging.Info("scan completed", map[string]string{
		"total_files":  fmt.Sprintf("%d", result.TotalFiles),
		"groups":       fmt.Sprintf("%d", len(result.Groups)),
		"reclaimable":  fmt.Sprintf("%d", result.Reclaimable),
		"scan_errors":  fmt.Sprintf("%d", len(result.Errors)),
		"duration_ms":  fmt.Sprintf("%d", result.Duration.Milliseconds()),
	})

	for _, e := range result.Errors {
		logging.LogScanError(e.Path, e.Category.String(), e.Err)
	}

	if flags.jsonOutput {
		return output.WriteJSON(os.Stdout, result, Version())
	}

	if flags.dryRun {
		return output.WriteText(os.Stdout, result)
	}

	return launchTUI(result, cfg)
}

func loadConfig() (*config.Config, []config.LoadWarning, error) {
	return config.Load(flags.configPath)
}

func applyFlagsToConfig(cmd *cobra.Command, cfg *config.Config) {
	if cmd.Flags().Changed("min-size") {
		cfg.MinSize = flags.minSize
	}
	if cmd.Flags().Changed("max-size") {
		cfg.MaxSize = flags.maxSize
	}
	if cmd.Flags().Changed("hidden") {
		cfg.Hidden = flags.hidden
	}
	if cmd.Flags().Changed("follow-symlinks") {
		cfg.FollowSymlinks = flags.followSymlinks
	}
	if cmd.Flags().Changed("ignore") {
		cfg.Ignore = append(cfg.Ignore, flags.ignore...)
	}
	if cmd.Flags().Changed("parallel") {
		cfg.Parallel = flags.parallel
	}
	if cmd.Flags().Changed("high-contrast") {
		cfg.HighContrast = flags.highContrast
	}
}

func validatePaths(paths []string) error {
	var pathErrors []string

	for _, path := range paths {
		expandedPath := expandPath(path)
		absPath, err := filepath.Abs(expandedPath)
		if err != nil {
			pathErrors = append(pathErrors, fmt.Sprintf("%s: %v", path, err))
			continue
		}

		info, err := os.Stat(absPath)
		if err != nil {
			switch {
			case os.IsNotExist(err):
				pathErrors = append(pathErrors, fmt.Sprintf("%s: path does not exist", path))
			case os.IsPermission(err):
				pathErrors = append(pathErrors, fmt.Sprintf("%s: permission denied", path))
			default:
				pathErrors = append(pathErrors, fmt.Sprintf("%s: %v", path, err))
			}
			continue
		}

		if !info.IsDir() {
			pathErrors = append(pathErrors, fmt.Sprintf("%s: not a directory", path))
			continue
		}

		if err := checkReadable(absPath); err != nil {
			pathErrors = append(pathErrors, fmt.Sprintf("%s: %v", path, err))
		}
	}

	if len(pathErrors) > 0 {
		return fmt.Errorf("path validation failed:\n  %s", strings.Join(pathErrors, "\n  "))
	}

	return nil
}

func checkReadable(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsPermission(err) {
			return fmt.Errorf("permission denied")
		}
		return err
	}
	_ = f.Close()

	_, err = os.ReadDir(path)
	if err != nil {
		var pe *fs.PathError
		if errors.As(err, &pe) {
			if os.IsPermission(pe.Err) {
				return fmt.Errorf("cannot read directory contents: permission denied")
			}
		}
		return fmt.Errorf("cannot read directory contents: %w", err)
	}

	return nil
}

func expandPath(p string) string {
	if strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

func setupSignalHandler(ctx context.Context, cancel context.CancelFunc, interrupted chan struct{}) {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		select {
		case sig := <-sigChan:
			if flags.verbose {
				fmt.Fprintf(os.Stderr, "\nReceived signal: %v\n", sig)
			}
			cancel()
			close(interrupted)
		case <-ctx.Done():
			signal.Stop(sigChan)
			return
		}
	}()
}

func shouldShowProgress() bool {
	if flags.noProgress {
		return false
	}
	if flags.progress {
		return true
	}
	if flags.jsonOutput {
		return false
	}
	return isTerminal(os.Stderr.Fd())
}

func displayProgress(progress <-chan scan.ScanProgress) {
	for p := range progress {
		fmt.Fprintf(os.Stderr, "\r%s: %d files scanned",
			p.Phase.String(), p.FilesScanned)
	}
	fmt.Fprintln(os.Stderr)
}

func launchTUI(result *scan.ScanResult, cfg *config.Config) error {
	return ui.Run(result, cfg)
}
