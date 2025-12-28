package hash

import (
	"context"
	"errors"
	"io"
	"os"

	"github.com/cespare/xxhash/v2"
	"github.com/zeebo/blake3"
)

// SmallFileHash computes both partial and full hashes in one read for small files.
func SmallFileHash(path string) (uint64, [32]byte, error) {
	return SmallFileHashContext(context.Background(), path)
}

// SmallFileHashContext computes both partial and full hashes with context support.
func SmallFileHashContext(ctx context.Context, path string) (uint64, [32]byte, error) {
	var partialHash uint64
	var fullHash [32]byte

	err := WithFileLimit(ctx, func() error {
		f, err := os.Open(path) // #nosec G304 -- path comes from trusted walker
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

		data := buf[:n]
		partialHash = xxhash.Sum64(data)

		h := blake3.New()
		_, _ = h.Write(data)
		sum := h.Sum(nil)
		copy(fullHash[:], sum)

		return nil
	})

	if err != nil {
		return 0, [32]byte{}, WrapError(path, err)
	}

	return partialHash, fullHash, nil
}
