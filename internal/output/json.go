// Package output provides formatters for scan results in JSON and text formats.
package output

import (
	"encoding/hex"
	"encoding/json"
	"io"
	"time"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/scan"
)

type jsonOutput struct {
	Version string        `json:"version"`
	Scanned scannedInfo   `json:"scanned"`
	Groups  []groupOutput `json:"groups"`
	Summary summaryOutput `json:"summary"`
	Errors  []errorOutput `json:"errors"`
}

type scannedInfo struct {
	Directories int   `json:"directories"`
	Files       int   `json:"files"`
	Bytes       int64 `json:"bytes"`
	DurationMs  int64 `json:"duration_ms"`
}

type groupOutput struct {
	Hash  string       `json:"hash"`
	Size  int64        `json:"size"`
	Count int          `json:"count"`
	Files []fileOutput `json:"files"`
}

type fileOutput struct {
	Path            string `json:"path"`
	Modified        string `json:"modified"`
	IsSuggestedKeep bool   `json:"is_suggested_keep"`
}

type summaryOutput struct {
	DuplicateGroups  int   `json:"duplicate_groups"`
	DuplicateFiles   int   `json:"duplicate_files"`
	ReclaimableBytes int64 `json:"reclaimable_bytes"`
}

type errorOutput struct {
	Path     string `json:"path"`
	Category string `json:"category"`
	Message  string `json:"message"`
	Time     string `json:"time"`
}

// WriteJSON writes the scan result to w as formatted JSON.
func WriteJSON(w io.Writer, result *scan.ScanResult, version string) error {
	output := buildJSONOutput(result, version)
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(output)
}

func buildJSONOutput(result *scan.ScanResult, version string) jsonOutput {
	groups := make([]groupOutput, 0, len(result.Groups))
	var totalDuplicateFiles int

	for _, g := range result.Groups {
		files := make([]fileOutput, 0, len(g.Files))
		for _, f := range g.Files {
			files = append(files, fileOutput{
				Path:            f.Path,
				Modified:        f.ModTime.Format(time.RFC3339),
				IsSuggestedKeep: f.IsSuggestedKeep,
			})
		}
		groups = append(groups, groupOutput{
			Hash:  hex.EncodeToString(g.Hash[:]),
			Size:  g.Size,
			Count: len(g.Files),
			Files: files,
		})
		totalDuplicateFiles += len(g.Files)
	}

	errs := make([]errorOutput, 0, len(result.Errors))
	for _, e := range result.Errors {
		errs = append(errs, errorOutput{
			Path:     e.Path,
			Category: e.Category.String(),
			Message:  e.Err.Error(),
			Time:     e.Time.Format(time.RFC3339),
		})
	}

	return jsonOutput{
		Version: version,
		Scanned: scannedInfo{
			Directories: result.Directories,
			Files:       result.TotalFiles,
			Bytes:       result.TotalSize,
			DurationMs:  result.Duration.Milliseconds(),
		},
		Groups: groups,
		Summary: summaryOutput{
			DuplicateGroups:  len(result.Groups),
			DuplicateFiles:   totalDuplicateFiles,
			ReclaimableBytes: result.Reclaimable,
		},
		Errors: errs,
	}
}
