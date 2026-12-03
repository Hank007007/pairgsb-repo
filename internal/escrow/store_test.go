package escrow

import (
	"sync"
	"testing"
)

func TestSealIncrementsVersion(t *testing.T) {
	s := NewStore()
	v1, err := s.Seal("db-root", "one")
	if err != nil {
		t.Fatal(err)
	}
	v2, err := s.Seal("db-root", "two")
	if err != nil {
		t.Fatal(err)
	}
	if v1 != 1 || v2 != 2 {
		t.Fatalf("versions = %d, %d; want 1, 2", v1, v2)
	}
}

func TestSealIsolatesCredentials(t *testing.T) {
	s := NewStore()
	if _, err := s.Seal("a", "secret-a"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Seal("b", "secret-b"); err != nil {
		t.Fatal(err)
	}
	a, err := s.Version("a", 1)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.Version("b", 1)
	if err != nil {
		t.Fatal(err)
	}
	if a.Secret != "secret-a" || b.Secret != "secret-b" {
		t.Fatalf("secrets crossed over: %q %q", a.Secret, b.Secret)
	}
}

func TestVersionNotFound(t *testing.T) {
	s := NewStore()
	if _, err := s.Seal("db-root", "x"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Version("db-root", 2); err == nil {
		t.Fatal("expected error for missing version")
	}
	if _, err := s.Version("nope", 1); err == nil {
		t.Fatal("expected error for missing credential")
	}
}

func TestVersionsStartSealed(t *testing.T) {
	s := NewStore()
	if _, err := s.Seal("db-root", "x"); err != nil {
		t.Fatal(err)
	}
	v, err := s.Version("db-root", 1)
	if err != nil {
		t.Fatal(err)
	}
	if v.State != StateSealed {
		t.Fatalf("state = %q; want %q", v.State, StateSealed)
	}
}

func TestSealConcurrent(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.Seal("db-root", "x"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if _, err := s.Version("db-root", 8); err != nil {
		t.Fatalf("expected 8 versions: %v", err)
	}
}
