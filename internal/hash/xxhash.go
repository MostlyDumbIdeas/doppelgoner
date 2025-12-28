package hash

import (
	"context"
	"errors"
	"io"
	"os"

	"github.com/cespare/xxhash/v2"
)

// PartialHash computes the xxHash64 of the first 8KB of a file.
func PartialHash(path string) (uint64, error) {
	return PartialHashContext(context.Background(), path)
}

// PartialHashContext computes the xxHash64 of the first 8KB with context support.
func PartialHashContext(ctx context.Context, path string) (uint64, error) {
	var result uint64

	err := WithFileLimit(ctx, func() error {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()

		bufPtr := partialBufPool.Get().(*[]byte)
		defer partialBufPool.Put(bufPtr)
		buf := *bufPtr

		n, err := io.ReadFull(f, buf)
		if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
			return err
		}

		result = xxhash.Sum64(buf[:n])
		return nil
	})

	if err != nil {
		return 0, WrapError(path, err)
	}

	return result, nil
}
