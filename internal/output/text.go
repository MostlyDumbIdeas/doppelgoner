package output

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/scan"
)

// WriteText writes the scan result to w as human-readable text.
func WriteText(w io.Writer, result *scan.ScanResult) error {
	if len(result.Groups) == 0 {
		_, err := fmt.Fprintln(w, "No duplicates found.")
		return err
	}

	_, err := fmt.Fprintf(w, "Found %d duplicate groups (%s reclaimable)\n\n",
		len(result.Groups), formatBytes(result.Reclaimable))
	if err != nil {
		return err
	}

	for i, g := range result.Groups {
		_, err := fmt.Fprintf(w, "Group %d - %d files - %s each (%s reclaimable)\n",
			i+1, len(g.Files), formatBytes(g.Size), formatBytes(g.ReclaimableBytes()))
		if err != nil {
			return err
		}

		for _, f := range g.Files {
			marker := " "
			if f.IsSuggestedKeep {
				marker = "*"
			}
			relPath := shortenPath(f.Path)
			_, err := fmt.Fprintf(w, "  %s %s  (%s)\n",
				marker, relPath, f.ModTime.Format(time.DateOnly))
			if err != nil {
				return err
			}
		}
		_, err = fmt.Fprintln(w)
		if err != nil {
			return err
		}
	}

	_, err = fmt.Fprintf(w, "Summary: %d files scanned, %d duplicate groups, %s reclaimable\n",
		result.TotalFiles, len(result.Groups), formatBytes(result.Reclaimable))
	if err != nil {
		return err
	}

	if len(result.Errors) > 0 {
		_, err = fmt.Fprintf(w, "\n%d errors encountered during scan.\n", len(result.Errors))
	}

	return err
}

func formatBytes(b int64) string {
	const (
		KB = 1024
		MB = 1024 * KB
		GB = 1024 * MB
		TB = 1024 * GB
	)

	switch {
	case b >= TB:
		return fmt.Sprintf("%.1f TB", float64(b)/float64(TB))
	case b >= GB:
		return fmt.Sprintf("%.1f GB", float64(b)/float64(GB))
	case b >= MB:
		return fmt.Sprintf("%.1f MB", float64(b)/float64(MB))
	case b >= KB:
		return fmt.Sprintf("%.1f KB", float64(b)/float64(KB))
	default:
		return fmt.Sprintf("%d B", b)
	}
}

func shortenPath(path string) string {
	home := homeDir()
	if home == "" {
		return path
	}
	if path == home {
		return "~"
	}
	homeWithSep := home + string(filepath.Separator)
	if strings.HasPrefix(path, homeWithSep) {
		return "~" + path[len(home):]
	}
	return path
}

func homeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home
}
