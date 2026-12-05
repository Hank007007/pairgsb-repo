package escrow

import (
	"errors"
	"sync"
	"testing"
)

func TestConsumeIsOneShot(t *testing.T) {
	s := NewStore()
	number, err := s.Seal("db-root", "s3cret")
	if err != nil {
		t.Fatal(err)
	}

	first, err := s.Consume("db-root", number)
	if err != nil {
		t.Fatalf("first Consume() = %v; want nil", err)
	}
	if first.Secret != "s3cret" || first.State != StateUsed {
		t.Fatalf("first Consume() = %+v; want the secret and used state", first)
	}

	if _, err := s.Consume("db-root", number); !errors.Is(err, ErrAlreadyUsed) {
		t.Fatalf("second Consume() = %v; want %v", err, ErrAlreadyUsed)
	}
	if _, err := s.Consume("missing", number); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Consume() missing id = %v; want %v", err, ErrNotFound)
	}
}

func TestConsumeConcurrentSingleWinner(t *testing.T) {
	s := NewStore()
	number, err := s.Seal("db-root", "s3cret")
	if err != nil {
		t.Fatal(err)
	}

	const n = 32
	var wg sync.WaitGroup
	results := make(chan error, n)
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			_, err := s.Consume("db-root", number)
			results <- err
		}()
	}
	wg.Wait()
	close(results)

	successes, refused := 0, 0
	for err := range results {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, ErrAlreadyUsed):
			refused++
		default:
			t.Fatalf("unexpected Consume() error: %v", err)
		}
	}
	if successes != 1 || refused != n-1 {
		t.Fatalf("successes = %d, refused = %d; want 1 and %d", successes, refused, n-1)
	}
}
