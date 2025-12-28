// Package trash provides platform-specific implementations for moving files
// to the system trash/recycle bin.
//
// Cross-Device Cleanup Warning: On Linux, when trashing files across
// filesystems (cross-device), the file is copied to the trash directory
// then deleted from the source. If the process is interrupted mid-copy
// (e.g., crash, signal, power loss), partial copies may remain in the
// trash directory. These partial copies are not automatically cleaned up.
package trash

import (
	"fmt"
	"time"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/errors"
)

// Trasher provides an interface for moving files to the system trash.
type Trasher interface {
	Trash(path string) (trashPath string, err error)
	Supported() bool
}

// Error wraps trash operation errors with path and category metadata.
type Error struct {
	Path     string
	Category errors.Category
	Err      error
	Time     time.Time
}

func (e Error) Error() string {
	return fmt.Sprintf("%s: %s: %v", e.Category, e.Path, e.Err)
}

func (e Error) Unwrap() error {
	return e.Err
}

// NewError creates a trash Error with the current timestamp.
func NewError(path string, category errors.Category, err error) Error {
	return Error{
		Path:     path,
		Category: category,
		Err:      err,
		Time:     time.Now(),
	}
}
