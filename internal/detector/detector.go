package detector

// Secret is a single candidate finding produced by one detector over one
// buffer. Offsets are byte offsets into the scanned buffer, half-open:
// the matched text is buf[Start:End].
type Secret struct {
	DetectorID string
	RuleName   string
	Start      int
	End        int
	// Match is the raw matched text. It is never written to reports; only
	// used for hashing and entropy decisions.
	Match string
	// Entropy records the score that justified a high-entropy finding.
	Entropy float64
}

// Detector is the common interface implemented by every rule source.
//
// A detector receives the full buffer plus an index of line starts and
// returns every candidate it can find. Detectors must not drop overlapping
// candidates themselves; the scan pipeline resolves those later.
type Detector interface {
	ID() string
	Scan(data []byte, lines LineIndex) []Secret
}

// LineIndex maps byte offsets to 1-based line and column numbers.
type LineIndex struct {
	starts []int
}

// NewLineIndex records the byte offset at which each line begins. Line 1
// starts at offset 0; every '\n' starts a new line. A trailing newline does
// not create an extra empty line entry beyond the final offset.
func NewLineIndex(data []byte) LineIndex {
	starts := []int{0}
	for i, b := range data {
		if b == '\n' {
			starts = append(starts, i+1)
		}
	}
	return LineIndex{starts: starts}
}

// LineCol converts a byte offset into 1-based line and column numbers.
// Columns count bytes, not runes.
func (li LineIndex) LineCol(offset int) (line, col int) {
	if offset < 0 {
		offset = 0
	}
	lo, hi := 0, len(li.starts)-1
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if li.starts[mid] <= offset {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return lo + 1, offset - li.starts[lo] + 1
}
