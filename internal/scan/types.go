// Package scan provides duplicate file detection via progressive hashing.
package scan

import (
	"fmt"
	"time"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/errors"
)

// FileInfo holds metadata and hash values for a single file.
type FileInfo struct {
	Path            string
	Size            int64
	ModTime         time.Time
	PartialHash     uint64
	FullHash        [32]byte
	IsSuggestedKeep bool
}

// DuplicateGroup represents files that share identical content.
type DuplicateGroup struct {
	Hash  [32]byte
	Size  int64
	Files []FileInfo
}

// ReclaimableBytes returns the space that can be freed by deleting all but one copy.
func (g DuplicateGroup) ReclaimableBytes() int64 {
	if len(g.Files) <= 1 {
		return 0
	}
	return g.Size * int64(len(g.Files)-1)
}

// ScanProgress reports the current state of a scan operation.
type ScanProgress struct {
	Phase          ScanPhase
	FilesScanned   int
	BytesScanned   int64
	CurrentPath    string
	CandidateFiles int
	Groups         int
}

// ScanPhase represents the current stage of the duplicate detection pipeline.
type ScanPhase int

// Scan phases from enumeration through completion.
const (
	PhaseEnumerating ScanPhase = iota
	PhaseGroupingSize
	PhasePartialHash
	PhaseFullHash
	PhaseComplete
)

func (p ScanPhase) String() string {
	switch p {
	case PhaseEnumerating:
		return "Enumerating files"
	case PhaseGroupingSize:
		return "Grouping by size"
	case PhasePartialHash:
		return "Partial hashing"
	case PhaseFullHash:
		return "Full hashing"
	case PhaseComplete:
		return "Complete"
	default:
		return "Unknown"
	}
}

// FileAction specifies what to do with a duplicate file.
type FileAction int

// File action constants for keep, trash, and delete operations.
const (
	ActionKeep FileAction = iota
	ActionTrash
	ActionDelete
)

func (a FileAction) String() string {
	switch a {
	case ActionKeep:
		return "KEEP"
	case ActionTrash:
		return "TRASH"
	case ActionDelete:
		return "DELETE"
	default:
		return "UNKNOWN"
	}
}

// ErrorCategory is an alias for errors.Category for scan-specific error handling.
type ErrorCategory = errors.Category

// Error category constants for POSIX-aligned error classification.
const (
	ErrPermission  = errors.ErrPermission
	ErrNotExist    = errors.ErrNotExist
	ErrIO          = errors.ErrIO
	ErrTooManyOpen = errors.ErrTooManyOpen
	ErrNoSpace     = errors.ErrNoSpace
	ErrCrossDevice = errors.ErrCrossDevice
	ErrInternal    = errors.ErrInternal
)

// ScanError is an alias for errors.ScanError for scan-specific error wrapping.
type ScanError = errors.ScanError

// ExecutionError wraps errors that occur during file removal operations.
type ExecutionError struct {
	Path     string
	Action   FileAction
	Category ErrorCategory
	Err      error
	Time     time.Time
}

func (e ExecutionError) Error() string {
	return fmt.Sprintf("%s: %s: %s: %v", e.Category, e.Path, e.Action, e.Err)
}

func (e ExecutionError) Unwrap() error {
	return e.Err
}

// ScanResult holds the output of a complete duplicate scan.
type ScanResult struct {
	Groups      []DuplicateGroup
	TotalFiles  int
	TotalSize   int64
	Reclaimable int64
	Errors      []ScanError
	Duration    time.Duration
	Directories int
}

// ExecutionProgress tracks the state of file removal operations.
type ExecutionProgress struct {
	Total        int
	Completed    int
	Trashed      int
	Deleted      int
	Errors       int
	Current      string
	TrashedBytes int64
	DeletedBytes int64
	TotalBytes   int64
}
