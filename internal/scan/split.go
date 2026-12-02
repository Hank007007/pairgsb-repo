package scan

import (
	"io"
)

// SplitWholeInput returns a split function that emits the entire input as one
// token. It is the buffer-level counterpart to the line splitter and keeps
// the reader's output byte-for-byte identical to the file content.
func SplitWholeInput(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}
	if atEOF {
		return len(data), data, nil
	}
	return 0, nil, nil
}

// readAll is kept as a thin wrapper so callers and tests share one code path
// for consuming a reader.
func readAll(r io.Reader) ([]byte, error) {
	return io.ReadAll(r)
}
