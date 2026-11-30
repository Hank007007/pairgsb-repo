package session_test

import (
	"testing"

	"passfence/internal/session"
)

func TestIssueAndConsume(t *testing.T) {
	store := session.NewStore()
	value, err := store.Issue("user-1", session.PurposeLogin)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if value == "" {
		t.Fatal("Issue returned an empty challenge")
	}

	verified := false
	err = store.Consume("user-1", session.PurposeLogin, value, func() error {
		verified = true
		return nil
	})
	if err != nil {
		t.Fatalf("Consume: %v", err)
	}
	if !verified {
		t.Fatal("verify callback was not invoked")
	}
}

func TestConsumeRejectsWrongValue(t *testing.T) {
	store := session.NewStore()
	if _, err := store.Issue("user-1", session.PurposeLogin); err != nil {
		t.Fatalf("Issue: %v", err)
	}
	err := store.Consume("user-1", session.PurposeLogin, "not-the-value", nil)
	if err != session.ErrMismatch {
		t.Fatalf("Consume error = %v, want ErrMismatch", err)
	}
}
