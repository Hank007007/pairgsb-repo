package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gatepost/internal/audit"
	"gatepost/internal/role"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "gatepost:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return usage()
	}
	switch args[0] {
	case "roles":
		return cmdRoles(args[1:])
	case "demo":
		return cmdDemo()
	case "help", "-h", "--help":
		return usage()
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func usage() error {
	fmt.Fprintf(os.Stderr, `usage: gatepost <command> [flags]

commands:
  roles    print the loaded role table and its revision
  demo     walk through enrollment, authorization, revocation and a session
`)
	return nil
}

func cmdRoles(args []string) error {
	fs := flag.NewFlagSet("roles", flag.ContinueOnError)
	path := fs.String("config", filepath.Join("config", "roles.json"), "path to the role table")
	reloads := fs.Int("reload", 0, "number of times to reload the table")
	if err := fs.Parse(args); err != nil {
		return err
	}
	table, err := role.Load(*path)
	if err != nil {
		return err
	}
	for i := 0; i < *reloads; i++ {
		if err := table.Reload(*path); err != nil {
			return err
		}
	}
	log := audit.New(os.Stdout)
	log.Record(audit.Event{
		Kind:    "roles",
		Allowed: true,
		Reason:  fmt.Sprintf("loaded %d roles at revision %d", len(table.Names()), table.Version()),
	})
	for _, name := range table.Names() {
		r, _ := table.Get(name)
		ttl, err := r.MaxTTLDuration()
		if err != nil {
			ttl = time.Duration(0)
		}
		fmt.Printf("%s\tttl=%s\tpty=%t\thosts=%v\n", name, ttl, r.AllowPTY, r.AllowedHosts)
	}
	return nil
}
