package detector

import "sort"

// Resolve orders candidate spans so that downstream consumers see a stable
// sequence. Detectors run independently, so the same bytes can be claimed by
// more than one rule (for example a fixed-format AWS key also being a long
// base64-like run).
//
// The returned slice is ordered: shorter start offsets first; ties prefer the
// span that begins earlier and then the longer span.
func Resolve(secrets []Secret) []Secret {
	out := make([]Secret, len(secrets))
	copy(out, secrets)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Start != out[j].Start {
			return out[i].Start < out[j].Start
		}
		return out[i].End < out[j].End
	})
	return out
}

// Overlaps reports whether two spans share at least one byte.
func Overlaps(a, b Secret) bool {
	return a.Start < b.End && b.Start < a.End
}

// mergeCandidates combines findings that describe the same secret so the
// pipeline can report one entry per location. It is used when the same
// detector flags identical text at the same span.
func mergeCandidates(secrets []Secret) []Secret {
	if len(secrets) < 2 {
		return secrets
	}
	buckets := make(map[[2]int]Secret, len(secrets))
	for _, s := range secrets {
		key := [2]int{s.Start, s.End}
		if existing, ok := buckets[key]; ok {
			if better(existing, s) {
				continue
			}
		}
		buckets[key] = s
	}
	out := make([]Secret, 0, len(buckets))
	for _, s := range buckets {
		out = append(out, s)
	}
	return out
}

// better reports whether a is preferred over b when both claim the same span.
// Fixed-format rules are more specific than the entropy heuristic, so they
// win; otherwise the earlier detector identifier wins for determinism.
func better(a, b Secret) bool {
	if (a.DetectorID == "high-entropy") != (b.DetectorID == "high-entropy") {
		return a.DetectorID != "high-entropy"
	}
	return a.DetectorID < b.DetectorID
}
