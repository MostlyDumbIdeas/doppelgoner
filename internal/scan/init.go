package scan

import (
	"github.com/MostlyDumbIdeas/doppelgoner/internal/hash"
)

func init() {
	DefaultHashers = Hashers{
		PartialHash:   hash.PartialHashContext,
		FullHash:      hash.FullHashContext,
		SmallFileHash: hash.SmallFileHashContext,
	}
}
