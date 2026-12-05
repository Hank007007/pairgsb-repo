package approval

import (
	"testing"
	"time"
)

// TestVerifyRejectsRetargetedBinding ensures the credential id and version
// are covered by the signature: changing either after signing invalidates it.
func TestVerifyRejectsRetargetedBinding(t *testing.T) {
	pub, priv := testKey(t)
	r := NewRoster()
	r.Add("alice", pub)

	now := time.Date(2025, 3, 1, 12, 0, 0, 0, time.UTC)
	base := Approval{
		Approver:     "alice",
		RequestID:    "req-1",
		CredentialID: "db-root",
		Version:      1,
		IssuedAt:     now,
	}

	tampered := Sign(base, priv)
	tampered.CredentialID = "db-backup"
	if err := r.VerifyApproval(tampered, now); err != ErrBadSignature {
		t.Fatalf("retargeted credential id: err = %v; want %v", err, ErrBadSignature)
	}

	tampered = Sign(base, priv)
	tampered.Version = 2
	if err := r.VerifyApproval(tampered, now); err != ErrBadSignature {
		t.Fatalf("retargeted version: err = %v; want %v", err, ErrBadSignature)
	}
}

// TestVerifyRejectsExpiredApproval enforces the 30-minute validity window
// measured against the server clock.
func TestVerifyRejectsExpiredApproval(t *testing.T) {
	pub, priv := testKey(t)
	r := NewRoster()
	r.Add("alice", pub)

	now := time.Date(2025, 3, 1, 12, 0, 0, 0, time.UTC)
	a := Sign(Approval{
		Approver:     "alice",
		RequestID:    "req-1",
		CredentialID: "db-root",
		Version:      1,
		IssuedAt:     now.Add(-2 * time.Hour),
	}, priv)

	if err := r.VerifyApproval(a, now); err != ErrExpired {
		t.Fatalf("VerifyApproval() = %v; want %v", err, ErrExpired)
	}

	boundary := Sign(Approval{
		Approver:     "alice",
		RequestID:    "req-2",
		CredentialID: "db-root",
		Version:      1,
		IssuedAt:     now.Add(-ValidationWindow),
	}, priv)
	if err := r.VerifyApproval(boundary, now); err != ErrExpired {
		t.Fatalf("boundary VerifyApproval() = %v; want %v", err, ErrExpired)
	}

	fresh := Sign(Approval{
		Approver:     "alice",
		RequestID:    "req-3",
		CredentialID: "db-root",
		Version:      1,
		IssuedAt:     now.Add(-(ValidationWindow - time.Second)),
	}, priv)
	if err := r.VerifyApproval(fresh, now); err != nil {
		t.Fatalf("fresh approval rejected: %v", err)
	}
}

// TestSatisfiedCountsDistinctApprovers ensures repeated submissions by the
// same approver, even with different request ids, count once.
func TestSatisfiedCountsDistinctApprovers(t *testing.T) {
	repeated := []Approval{
		{Approver: "alice", RequestID: "r1"},
		{Approver: "alice", RequestID: "r2"},
	}
	if Satisfied(repeated, 2) {
		t.Fatal("one approver with two requests must not satisfy a quorum of two")
	}

	distinct := append(repeated, Approval{Approver: "bob", RequestID: "r3"})
	if !Satisfied(distinct, 2) {
		t.Fatal("two distinct approvers should satisfy a quorum of two")
	}
}

// TestKeepFreshDropsStaleApprovals ensures old approvals are excluded when an
// unseal is evaluated against the current clock.
func TestKeepFreshDropsStaleApprovals(t *testing.T) {
	now := time.Date(2025, 3, 1, 12, 0, 0, 0, time.UTC)
	approvals := []Approval{
		{Approver: "alice", IssuedAt: now.Add(-time.Minute)},
		{Approver: "bob", IssuedAt: now.Add(-time.Hour)},
	}
	kept := KeepFresh(approvals, now)
	if len(kept) != 1 || kept[0].Approver != "alice" {
		t.Fatalf("KeepFresh() = %+v; want only the fresh approval", kept)
	}
}
