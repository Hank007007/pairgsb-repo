package scan

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Options controls which files are considered part of a scan.
type Options struct {
	// Root is the directory to walk.
	Root string
	// Exclude holds slash-separated path prefixes that must not be visited.
	Exclude []string
	// MaxBytes is the configured per-file cap. Files are read completely so
	// that oversized files are never silently truncated.
	MaxBytes int64
}

// DefaultOptions returns the baseline traversal settings.
func DefaultOptions(root string) Options {
	return Options{
		Root:     root,
		Exclude:  []string{".git", "node_modules", "vendor"},
		MaxBytes: 1 << 20,
	}
}

// FileRef identifies one candidate file found during traversal.
type FileRef struct {
	// Path is slash-separated and relative to the scan root.
	Path string
	// Abs is the absolute filesystem path.
	Abs string
}

// keyExtensions and keyNames are text-shaped credential stores that must be
// scanned even if they have no extension or look binary.
var keyExtensions = map[string]bool{
	".pem":      true,
	".key":      true,
	".crt":      true,
	".ppk":      true,
	".p12":      true,
	".pfx":      true,
	".jks":      true,
	".keystore": true,
	".tfvars":   true,
	".tfstate":  true,
}

var keyNames = map[string]bool{
	".env":        true,
	"id_rsa":      true,
	"id_ed25519":  true,
	".npmrc":      true,
	".pypirc":     true,
	".netrc":      true,
	"credentials": true,
}

// Walk yields every file that should be scanned under opts.Root.
//
// Directories listed in opts.Exclude are pruned. Symlinks are not followed.
func Walk(opts Options) ([]FileRef, error) {
	root, err := filepath.Abs(opts.Root)
	if err != nil {
		return nil, err
	}
	var refs []FileRef
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if d.IsDir() {
			if excluded(rel, opts.Exclude) {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		if excluded(rel, opts.Exclude) {
			return nil
		}
		if !shouldScan(path, readHead(path, 1024), opts) {
			return nil
		}
		refs = append(refs, FileRef{Path: rel, Abs: path})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(refs, func(i, j int) bool { return refs[i].Path < refs[j].Path })
	return refs, nil
}

// excluded reports whether rel matches an exclude prefix.
func excluded(rel string, patterns []string) bool {
	for _, p := range patterns {
		p = strings.TrimSuffix(filepath.ToSlash(p), "/")
		if p == "" {
			continue
		}
		if rel == p || strings.HasPrefix(rel, p+"/") {
			return true
		}
	}
	return false
}

// readHead returns at most n bytes from the beginning of path.
func readHead(path string, n int) []byte {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	buf := make([]byte, n)
	m, _ := f.Read(buf)
	return buf[:m]
}

// shouldScan decides whether a regular file is a scanning candidate.
//
// Text files are not filtered by extension: missing or unknown extensions must
// still be scanned. Binary files are skipped unless their name marks them as a
// credential store.
func shouldScan(path string, head []byte, _ Options) bool {
	if isKeyFile(path) {
		return true
	}
	for _, b := range head {
		if b == 0 {
			return false
		}
	}
	return true
}

// isKeyFile reports whether path has a recognized credential-store name or
// extension.
func isKeyFile(path string) bool {
	base := strings.ToLower(filepath.Base(path))
	if keyNames[base] || strings.HasPrefix(base, ".env.") {
		return true
	}
	return keyExtensions[strings.ToLower(filepath.Ext(path))]
}
