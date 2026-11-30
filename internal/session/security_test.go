package session_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"passfence/internal/session"
)

func TestSecurityConsumeRetiresChallengeOnVerifyFailure(t *testing.T) {
	store := session.NewStore()
	value, err := store.Issue("user-1", session.PurposeLogin)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	wantErr := errors.New("ceremony verification failed")
	err = store.Consume("user-1", session.PurposeLogin, value, func() error {
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("first Consume error = %v, want verify error", err)
	}

	err = store.Consume("user-1", session.PurposeLogin, value, func() error {
		t.Fatal("verify must not run on replayed challenge")
		return nil
	})
	if !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("replay Consume error = %v, want ErrNotFound", err)
	}
}

func TestSecurityTwoTabsKeepIndependentChallenges(t *testing.T) {
	store := session.NewStore()
	first, err := store.Issue("user-1", session.PurposeLogin)
	if err != nil {
		t.Fatalf("Issue first: %v", err)
	}
	second, err := store.Issue("user-1", session.PurposeLogin)
	if err != nil {
		t.Fatalf("Issue second: %v", err)
	}
	if first == second {
		t.Fatal("two Issue calls returned the same challenge")
	}

	if err := store.Consume("user-1", session.PurposeLogin, first, nil); err != nil {
		t.Fatalf("consume first tab: %v", err)
	}
	if err := store.Consume("user-1", session.PurposeLogin, second, nil); err != nil {
		t.Fatalf("second tab challenge was overwritten: %v", err)
	}
}

func TestSecurityChallengeExpiresAfterTTL(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	store := session.NewStore()
	store.Now = func() time.Time { return now }

	value, err := store.Issue("user-1", session.PurposeLogin)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	store.Now = func() time.Time { return now.Add(session.ChallengeTTL + time.Second) }
	err = store.Consume("user-1", session.PurposeLogin, value, nil)
	if !errors.Is(err, session.ErrExpired) {
		t.Fatalf("expired Consume error = %v, want ErrExpired", err)
	}

	err = store.Consume("user-1", session.PurposeLogin, value, nil)
	if !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("expired challenge was not retired: %v, want ErrNotFound", err)
	}
}

func TestSecurityChallengeWithinTTLAllowed(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	store := session.NewStore()
	store.Now = func() time.Time { return now }
	value, err := store.Issue("user-1", session.PurposeLogin)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	store.Now = func() time.Time { return now.Add(session.ChallengeTTL - time.Second) }
	if err := store.Consume("user-1", session.PurposeLogin, value, nil); err != nil {
		t.Fatalf("Consume within TTL: %v", err)
	}
}

func TestSecurityPurposeAndUserBinding(t *testing.T) {
	store := session.NewStore()
	value, err := store.Issue("user-1", session.PurposeLogin)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if err := store.Consume("user-1", session.PurposeRegister, value, nil); !errors.Is(err, session.ErrPurpose) {
		t.Fatalf("wrong purpose error = %v, want ErrPurpose", err)
	}
	if err := store.Consume("user-2", session.PurposeLogin, value, nil); !errors.Is(err, session.ErrNotFound) {
		t.Fatalf("wrong user error = %v, want ErrNotFound", err)
	}
}

func TestSecurityConcurrentConsumeOnlyOneWins(t *testing.T) {
	store := session.NewStore()
	value, err := store.Issue("user-1", session.PurposeLogin)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	const goroutines = 16
	var wg sync.WaitGroup
	results := make(chan error, goroutines)
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			results <- store.Consume("user-1", session.PurposeLogin, value, nil)
		}()
	}
	wg.Wait()
	close(results)

	successes := 0
	for err := range results {
		if err == nil {
			successes++
		} else if !errors.Is(err, session.ErrNotFound) {
			t.Fatalf("unexpected Consume error: %v", err)
		}
	}
	if successes != 1 {
		t.Fatalf("successful consumes = %d, want exactly 1", successes)
	}
}
