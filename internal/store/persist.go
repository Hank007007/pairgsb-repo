package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type fileState struct {
	Accounts []*Account `json:"accounts"`
}

// LoadFile reads an account index from a JSON file. A missing file yields an
// empty store.
func LoadFile(path string) (*Store, error) {
	s := New()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			s.path = path
			return s, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		s.path = path
		return s, nil
	}
	var st fileState
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	for _, acc := range st.Accounts {
		if acc == nil || acc.Key == "" {
			continue
		}
		cp := *acc
		s.accounts[cp.Key] = &cp
	}
	s.path = path
	return s, nil
}

// SaveFile writes the account index to a JSON file, creating parent
// directories as needed.
func (s *Store) SaveFile(path string) error {
	s.mu.RLock()
	accounts := make([]*Account, 0, len(s.accounts))
	for _, acc := range s.accounts {
		cp := *acc
		accounts = append(accounts, &cp)
	}
	s.mu.RUnlock()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(fileState{Accounts: accounts}, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
