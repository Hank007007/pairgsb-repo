package detector

import "testing"

func TestRegexDetectorFindsAWSKey(t *testing.T) {
	const key = "AKIAIOSFODNN7EXAMPLE"
	data := []byte("aws_access_key_id = " + key + "\n")

	d := NewRegexDetector(DefaultRules()...)
	got := d.Scan(data, NewLineIndex(data))

	var aws []Secret
	for _, s := range got {
		if s.DetectorID == "aws-access-key" {
			aws = append(aws, s)
		}
	}
	if len(aws) != 1 {
		t.Fatalf("got %d aws findings, want 1: %+v", len(aws), got)
	}
	if aws[0].Match != key {
		t.Errorf("match = %q, want %q", aws[0].Match, key)
	}
	if aws[0].Start != 20 || aws[0].End != 20+len(key) {
		t.Errorf("span = [%d,%d), want [20,%d)", aws[0].Start, aws[0].End, 20+len(key))
	}
}

func TestRegexDetectorFindsPrivateKeyHeader(t *testing.T) {
	data := []byte("-----BEGIN RSA PRIVATE KEY-----\nMIIE...\n")
	d := NewRegexDetector(DefaultRules()...)
	got := d.Scan(data, NewLineIndex(data))

	found := false
	for _, s := range got {
		if s.DetectorID == "private-key" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected a private-key finding, got %+v", got)
	}
}

func TestLineIndexLineCol(t *testing.T) {
	data := []byte("first\nsecond line\n")
	li := NewLineIndex(data)

	line, col := li.LineCol(0)
	if line != 1 || col != 1 {
		t.Errorf("offset 0 = %d:%d, want 1:1", line, col)
	}
	line, col = li.LineCol(6)
	if line != 2 || col != 1 {
		t.Errorf("offset 6 = %d:%d, want 2:1", line, col)
	}
	line, col = li.LineCol(13)
	if line != 2 || col != 8 {
		t.Errorf("offset 13 = %d:%d, want 2:8", line, col)
	}
}

func TestEntropyDetectorFindsRandomBase64(t *testing.T) {
	// A base64-encoded 32-byte value, embedded in an assignment.
	const value = "VXOteEI+vSwyTJbB4DIZ+znBS+jcUPKt+Q5n8u6uGEo="
	data := []byte("token = " + value + "\n")

	d := NewEntropyDetector(DefaultEntropyConfig())
	got := d.Scan(data, NewLineIndex(data))

	var hits []Secret
	for _, s := range got {
		if s.DetectorID == "high-entropy" && s.Match == value {
			hits = append(hits, s)
		}
	}
	if len(hits) != 1 {
		t.Fatalf("got %d entropy findings for %q, want 1", len(hits), value)
	}
}

func TestShannonBitsUniformBytes(t *testing.T) {
	// Four distinct bytes, each appearing twice: exactly two bits per byte.
	data := []byte{0, 1, 2, 3, 0, 1, 2, 3}
	got := ShannonBits(data)
	if got < 1.9999 || got > 2.0001 {
		t.Errorf("ShannonBits = %v, want 2", got)
	}
}

func TestShannonBitsEmpty(t *testing.T) {
	if got := ShannonBits(nil); got != 0 {
		t.Errorf("ShannonBits(nil) = %v, want 0", got)
	}
}
