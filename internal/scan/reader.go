package scan

import (
	"io"
	"os"
)

// Result is the content read for one file.
type Result struct {
	File FileRef
	// Data is the buffer that will be handed to detectors.
	Data []byte
}

// Run reads every file in refs and returns its content for scanning.
func Run(refs []FileRef, opts Options) ([]Result, error) {
	results := make([]Result, 0, len(refs))
	for _, ref := range refs {
		data, err := readFile(ref.Abs, opts)
		if err != nil {
			return nil, err
		}
		results = append(results, Result{File: ref, Data: data})
	}
	return results, nil
}

// readFile loads a single file completely.
//
// The design permits either a complete read or an explicit "not scanned"
// result once maxFileBytes is exceeded. Reading the whole file is the safer
// choice for CI: truncating silently would hide secrets at the end of a file.
func readFile(path string, _ Options) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return io.ReadAll(f)
}
