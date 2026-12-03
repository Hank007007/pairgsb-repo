// Command backfill rewrites account lookup keys to the index format used by
// the live service.
//
// Usage:
//
//	go run ./cmd/backfill -data ./data/accounts.json
//
// The command is idempotent: running it against an already-current index
// leaves every key unchanged.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"foldlatch.example/ident/internal/store"
)

func main() {
	dataPath := flag.String("data", "data/accounts.json", "path to the account index file")
	flag.Parse()

	if err := run(*dataPath, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "backfill:", err)
		os.Exit(1)
	}
}

// oldNormalize reproduces the normalization used by the index before the
// current key format was introduced.
func oldNormalize(s string) string {
	s = strings.TrimSpace(s)
	return strings.ToLower(s)
}

func run(path string, out io.Writer) error {
	st, err := store.LoadFile(path)
	if err != nil {
		return err
	}
	keys := st.Keys()
	rewritten := 0
	for _, oldKey := range keys {
		acc, ok := st.Get(oldKey)
		if !ok {
			continue
		}
		local, domain := acc.Local, acc.Domain
		if local == "" && domain == "" {
			local, domain, _ = strings.Cut(oldKey, "@")
		}
		newKey := oldNormalize(local) + "@" + oldNormalize(domain)
		if newKey == oldKey {
			continue
		}
		if err := st.ReplaceKey(oldKey, newKey); err != nil {
			return fmt.Errorf("rewrite %q: %w", oldKey, err)
		}
		rewritten++
	}
	if err := st.SaveFile(path); err != nil {
		return err
	}
	fmt.Fprintf(out, "backfill: %d accounts, %d keys rewritten\n", len(keys), rewritten)
	return nil
}
