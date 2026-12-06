package approval

import (
	"errors"
	"testing"
	"time"
)

func TestVerifyBindsApprovalToCredentialAndVersion(t *testing.T) {
	pub, priv := testKey(t)
	r := NewRoster()
	r.Add("alice", pub)

	now := time.Date(2025, 3, 1, 12, 0, 0, 0, time.UTC)
	a := Sign(Approval{
		Approver:     "alice",
		RequestID:    "req-1",
		CredentialID: "db-root",
		Version:      1,
		IssuedAt:     now,
	}, priv)

	tampered := a
	tampered.CredentialID = "db-backup"
	if err := r.VerifyApproval(tampered, now); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("changed credential: err = %v; want %v", err, ErrBadSignature)
	}

	tampered = a
	tampered.Version = 2
	if err := r.VerifyApproval(tampered, now); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("changed version: err = %v; want %v", err, ErrBadSignature)
	}
}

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
		IssuedAt:     now.Add(-31 * time.Minute),
	}, priv)
	if err := r.VerifyApproval(a, now); !errors.Is(err, ErrExpired) {
		t.Fatalf("err = %v; want %v", err, ErrExpired)
	}

	a.IssuedAt = now.Add(-29 * time.Minute)
	a = Sign(a, priv)
	if err := r.VerifyApproval(a, now); err != nil {
		t.Fatalf("29-minute-old approval rejected: %v", err)
	}
}

func TestSatisfiedCountsDistinctApproversOnly(t *testing.T) {
	approvals := []Approval{
		{Approver: "alice", RequestID: "r1"},
		{Approver: "alice", RequestID: "r2"},
	}
	if Satisfied(approvals, 2) {
		t.Fatal("same approver using two request ids must not satisfy a quorum of two")
	}
	if !Satisfied(approvals, 1) {
		t.Fatal("one distinct approver should satisfy a quorum of one")
	}
}
