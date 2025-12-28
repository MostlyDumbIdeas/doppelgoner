package scan

import (
	"fmt"
	"time"
)

type FileInfo struct {
	Path            string
	Size            int64
	ModTime         time.Time
	PartialHash     uint64
	FullHash        [32]byte
	IsSuggestedKeep bool
}

type DuplicateGroup struct {
	Hash  [32]byte
	Size  int64
	Files []FileInfo
}

func (g DuplicateGroup) ReclaimableBytes() int64 {
	if len(g.Files) <= 1 {
		return 0
	}
	return g.Size * int64(len(g.Files)-1)
}

type ScanProgress struct {
	Phase          ScanPhase
	FilesScanned   int
	BytesScanned   int64
	CurrentPath    string
	CandidateFiles int
	Groups         int
}

type ScanPhase int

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

type FileAction int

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

type ErrorCategory int

const (
	ErrPermission ErrorCategory = iota
	ErrNotExist
	ErrIO
	ErrTooManyOpen
	ErrNoSpace
	ErrCrossDevice
	ErrInternal
)

func (c ErrorCategory) String() string {
	switch c {
	case ErrPermission:
		return "permission denied"
	case ErrNotExist:
		return "file not found"
	case ErrIO:
		return "I/O error"
	case ErrTooManyOpen:
		return "too many open files"
	case ErrNoSpace:
		return "no space left"
	case ErrCrossDevice:
		return "cross-device operation"
	case ErrInternal:
		return "internal error"
	default:
		return "unknown error"
	}
}

type ScanError struct {
	Path     string
	Category ErrorCategory
	Err      error
	Time     time.Time
}

func (e ScanError) Error() string {
	return fmt.Sprintf("%s: %s: %v", e.Category, e.Path, e.Err)
}

func (e ScanError) Unwrap() error {
	return e.Err
}

type ExecutionError struct {
	Path     string
	Action   FileAction
	Category ErrorCategory
	Err      error
	Time     time.Time
}

func (e ExecutionError) Error() string {
	return fmt.Sprintf("%s %s: %s: %v", e.Action, e.Path, e.Category, e.Err)
}

func (e ExecutionError) Unwrap() error {
	return e.Err
}

type ScanResult struct {
	Groups      []DuplicateGroup
	TotalFiles  int
	TotalSize   int64
	Reclaimable int64
	Errors      []ScanError
	Duration    time.Duration
	Directories int
}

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
