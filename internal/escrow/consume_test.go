package escrow

import (
	"errors"
	"sync"
	"testing"
)

func TestConsumeIsOneShot(t *testing.T) {
	s := NewStore()
	if _, err := s.Seal("db-root", "s3cret"); err != nil {
		t.Fatal(err)
	}
	secret, err := s.Consume("db-root", 1)
	if err != nil {
		t.Fatal(err)
	}
	if secret != "s3cret" {
		t.Fatalf("secret = %q; want %q", secret, "s3cret")
	}
	if _, err := s.Consume("db-root", 1); !errors.Is(err, ErrAlreadyUsed) {
		t.Fatalf("second consume: err = %v; want %v", err, ErrAlreadyUsed)
	}
	v, err := s.Version("db-root", 1)
	if err != nil {
		t.Fatal(err)
	}
	if v.State != StateUsed {
		t.Fatalf("state = %q; want %q", v.State, StateUsed)
	}
}

func TestConsumeConcurrentOnlyOneSucceeds(t *testing.T) {
	s := NewStore()
	if _, err := s.Seal("db-root", "s3cret"); err != nil {
		t.Fatal(err)
	}

	const workers = 16
	var wg sync.WaitGroup
	successes := make(chan string, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			secret, err := s.Consume("db-root", 1)
			if err == nil {
				successes <- secret
				return
			}
			if !errors.Is(err, ErrAlreadyUsed) {
				t.Errorf("consume: %v", err)
			}
		}()
	}
	wg.Wait()
	close(successes)

	if got := len(successes); got != 1 {
		t.Fatalf("successful consumes = %d; want 1", got)
	}
}
