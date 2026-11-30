package apikey

import "testing"

func TestDigest(t *testing.T) {
	ring := PepperRing{
		Peppers: []Pepper{{Version: 1, Secret: []byte("pepper-one")}},
		Active:  1,
	}
	k := Key{Env: "prod", ID: "h7k2m9qz", Secret: "a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6"}

	got, version := Digest(ring, k)
	const want = "8bf5fd33d8244f3c0a146cb3e86d757358ed159a013514143f0bdfb14572af9b"
	if got != want {
		t.Fatalf("Digest = %q, want %q", got, want)
	}
	if version != 1 {
		t.Fatalf("version = %d, want 1", version)
	}
}

func TestDigestBound(t *testing.T) {
	pepper := []byte("pepper-one")
	a := digestBound(pepper, "prod", "h7k2m9qz", "a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6")
	b := digestBound(pepper, "prod", "h7k2m9qz", "a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6")
	if string(a) != string(b) {
		t.Fatalf("digestBound is not deterministic")
	}
	c := digestBound(pepper, "dev", "h7k2m9qz", "a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6")
	if string(a) == string(c) {
		t.Fatalf("env is not bound into the digest")
	}
	d := digestBound(pepper, "prod", "h7k2m9qy", "a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6")
	if string(a) == string(d) {
		t.Fatalf("id is not bound into the digest")
	}
}
