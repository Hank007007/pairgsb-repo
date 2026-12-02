package scan

import (
	"bufio"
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

// readFile loads a single file up to the configured limit.
func readFile(path string, opts Options) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var src io.Reader = f
	if opts.MaxBytes > 0 {
		src = io.LimitReader(f, opts.MaxBytes)
	}

	sc := bufio.NewScanner(src)
	sc.Buffer(make([]byte, 64*1024), 8*1024*1024)
	sc.Split(SplitWholeInput)

	var data []byte
	for sc.Scan() {
		data = append(data, sc.Bytes()...)
	}
	return data, nil
}
