package envelope

import (
	"bytes"
	"compress/zlib"
	"errors"
	"io"
)

// Limits bounds the resources a single payload may consume.
type Limits struct {
	// MaxCompressed is the largest accepted compressed payload, in bytes.
	// Zero disables the limit.
	MaxCompressed int
	// MaxInflated is the largest accepted inflated payload, in bytes.
	// Zero disables the limit.
	MaxInflated int
}

// DefaultLimits are used when the caller does not provide its own budget.
var DefaultLimits = Limits{
	MaxCompressed: 64 << 10,
	MaxInflated:   1 << 20,
}

var (
	ErrCompressedTooLarge = errors.New("envelope: compressed payload exceeds limit")
	ErrInflatedTooLarge   = errors.New("envelope: inflated payload exceeds limit")
	ErrInvalidZlib        = errors.New("envelope: payload is not a zlib stream")
)

// Decompress inflates a zlib payload and enforces the configured budget.
func Decompress(data []byte, lim Limits) ([]byte, error) {
	if lim.MaxCompressed > 0 && len(data) > lim.MaxCompressed {
		return nil, ErrCompressedTooLarge
	}
	zr, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, ErrInvalidZlib
	}
	defer zr.Close()

	var src io.Reader = zr
	if lim.MaxInflated > 0 && lim.MaxInflated < maxInt {
		src = &io.LimitedReader{R: zr, N: int64(lim.MaxInflated) + 1}
	}
	out, err := io.ReadAll(src)
	if err != nil {
		return nil, ErrInvalidZlib
	}
	if lim.MaxInflated > 0 && len(out) > lim.MaxInflated {
		return nil, ErrInflatedTooLarge
	}
	return out, nil
}

const maxInt = int(^uint(0) >> 1)
