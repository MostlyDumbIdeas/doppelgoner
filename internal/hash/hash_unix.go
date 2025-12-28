//go:build !windows

package hash

import (
	"github.com/MostlyDumbIdeas/doppelgoner/internal/errors"
)

func isTooManyFilesError(err error) bool {
	return errors.IsTooManyFilesError(err)
}
