package hash

import (
	"context"
	"io"
	"os"

	"github.com/cespare/xxhash/v2"
)

func PartialHash(path string) (uint64, error) {
	return PartialHashContext(context.Background(), path)
}

func PartialHashContext(ctx context.Context, path string) (uint64, error) {
	var result uint64

	err := WithFileLimit(ctx, func() error {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()

		bufPtr := partialBufPool.Get().(*[]byte)
		defer partialBufPool.Put(bufPtr)
		buf := *bufPtr

		n, err := io.ReadFull(f, buf)
		if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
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
