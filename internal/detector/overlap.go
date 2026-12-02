package detector

import "sort"

// Resolve merges overlapping candidate spans and orders the result.
//
// Detectors run independently, so the same bytes can be claimed by more than
// one rule (for example a generic assignment and a fixed-format AWS key). For
// each connected group of overlapping spans, the merged span covers every
// claimed byte. Fixed-format rules beat the entropy heuristic; remaining ties
// are broken by detector identifier so the output is deterministic.
func Resolve(secrets []Secret) []Secret {
	out := make([]Secret, len(secrets))
	copy(out, secrets)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Start != out[j].Start {
			return out[i].Start < out[j].Start
		}
		if out[i].End != out[j].End {
			return out[i].End > out[j].End
		}
		return out[i].DetectorID < out[j].DetectorID
	})

	merged := make([]Secret, 0, len(out))
	for i := 0; i < len(out); {
		start, end := out[i].Start, out[i].End
		j := i + 1
		for j < len(out) && out[j].Start < end {
			if out[j].End > end {
				end = out[j].End
			}
			j++
		}
		group := out[i:j]
		if len(group) == 1 {
			merged = append(merged, group[0])
			i = j
			continue
		}

		winner := group[0]
		for _, s := range group[1:] {
			if better(s, winner) {
				winner = s
			}
		}
		winner.Start = start
		winner.End = end
		winner.Match = mergeMatch(group, start, end)
		merged = append(merged, winner)
		i = j
	}
	return merged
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

// mergeMatch reconstructs the text of a merged span from the candidate text
// fragments that cover it.
func mergeMatch(group []Secret, start, end int) string {
	buf := make([]byte, end-start)
	for _, s := range group {
		off := s.Start - start
		n := s.End - s.Start
		if n > len(s.Match) {
			n = len(s.Match)
		}
		if off < 0 || off+n > len(buf) {
			continue
		}
		copy(buf[off:off+n], s.Match[:n])
	}
	return string(buf)
}
