package hash

import (
	"context"
	"io"
	"os"

	"github.com/zeebo/blake3"
)

func FullHash(path string) ([32]byte, error) {
	return FullHashContext(context.Background(), path)
}

func FullHashContext(ctx context.Context, path string) ([32]byte, error) {
	var result [32]byte

	err := WithFileLimit(ctx, func() error {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()

		h := blake3.New()
		bufPtr := fullBufPool.Get().(*[]byte)
		defer fullBufPool.Put(bufPtr)
		buf := *bufPtr

		for {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}

			n, err := f.Read(buf)
			if n > 0 {
				h.Write(buf[:n])
			}
			if err == io.EOF {
				break
			}
			if err != nil {
				return err
			}
		}

		sum := h.Sum(nil)
		copy(result[:], sum)
		return nil
	})

	if err != nil {
		return [32]byte{}, WrapError(path, err)
	}

	return result, nil
}
