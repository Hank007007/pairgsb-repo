package apikey

import (
	"encoding/hex"
	"testing"
)

func TestDigestUsesActivePepper(t *testing.T) {
	ring := PepperRing{
		Peppers: []Pepper{
			{Version: 1, Secret: []byte("pepper-one-v1")},
			{Version: 2, Secret: []byte("pepper-two-v2")},
		},
		Active: 2,
	}
	k := Key{Env: "prod", ID: "abcdefgh", Secret: "abcdefghijklmnopqrstuvwxyz234567"}

	digest, version := Digest(ring, k)
	if version != 2 {
		t.Fatalf("Digest version = %d, want active version 2", version)
	}
	want := hex.EncodeToString(digestBare([]byte("pepper-two-v2"), k.Secret))
	if digest != want {
		t.Fatalf("Digest not derived with the active pepper")
	}

	empty := PepperRing{}
	if d, v := Digest(empty, k); d != "" || v != 0 {
		t.Fatalf("Digest on empty ring = %q/%d, want empty/0", d, v)
	}
}

func TestVerifyDigestUsesRecordVersion(t *testing.T) {
	ring := PepperRing{
		Peppers: []Pepper{
			{Version: 1, Secret: []byte("pepper-one-v1")},
			{Version: 2, Secret: []byte("pepper-two-v2")},
		},
		Active: 2,
	}
	v1Key := Key{Env: "prod", ID: "abcdefgh", Secret: "secret-signed-under-pepper-v1!!"}
	v2Key := Key{Env: "prod", ID: "abcdefgh", Secret: "secret-signed-under-pepper-v2!!"}

	v1Ring := PepperRing{Peppers: []Pepper{{Version: 1, Secret: []byte("pepper-one-v1")}}, Active: 1}
	storedV1, _ := Digest(v1Ring, v1Key)
	v2Ring := PepperRing{Peppers: []Pepper{{Version: 2, Secret: []byte("pepper-two-v2")}}, Active: 2}
	storedV2, _ := Digest(v2Ring, v2Key)

	if match, present := VerifyDigest(ring, storedV1, 1, v1Key); !present || !match {
		t.Fatalf("v1 record must still verify after v2 becomes active (present=%v match=%v)", present, match)
	}
	if match, present := VerifyDigest(ring, storedV1, 1, v2Key); !present || match {
		t.Fatalf("wrong secret must not match (present=%v match=%v)", present, match)
	}
	if match, present := VerifyDigest(ring, storedV2, 2, v2Key); !present || !match {
		t.Fatalf("v2 record must verify under v2 (present=%v match=%v)", present, match)
	}

	if match, present := VerifyDigest(ring, storedV2, 3, v2Key); present || match {
		t.Fatalf("retired pepper version must report pepperPresent=false (present=%v match=%v)", present, match)
	}
}
