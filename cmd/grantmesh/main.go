// Command grantmesh runs a small authorization service over the schema and
// tuple store in this repository.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"grantmesh/internal/check"
	"grantmesh/internal/schema"
	"grantmesh/internal/tuple"
)

func main() {
	schemaPath := flag.String("schema", "schema/grants.schema", "path to the schema file")
	scriptPath := flag.String("script", "", "optional script file of commands, one per line")
	flag.Parse()

	s, err := schema.LoadFile(*schemaPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load schema: %v\n", err)
		os.Exit(1)
	}
	checker := check.New(s, tuple.NewStore())
	fmt.Printf("grantmesh ready: %d types, maxDepth=%d, schema version=%s\n", len(s.Types), s.MaxDepth, s.Version)

	in := os.Stdin
	if *scriptPath != "" {
		f, err := os.Open(*scriptPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "open script: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		in = f
	}

	sc := bufio.NewScanner(in)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if err := runLine(checker, line); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
		}
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "read input: %v\n", err)
		os.Exit(1)
	}
}

func runLine(c *check.Checker, line string) error {
	fields := strings.Fields(line)
	switch fields[0] {
	case "write":
		if len(fields) != 4 {
			return fmt.Errorf("usage: write <object> <relation> <subject>")
		}
		o, err := tuple.ParseObject(fields[1])
		if err != nil {
			return err
		}
		sub, err := tuple.ParseSubject(fields[3])
		if err != nil {
			return err
		}
		t := tuple.Tuple{Object: o, Relation: fields[2], Subject: sub}
		if err := c.Write(t); err != nil {
			return err
		}
		fmt.Printf("ok write %s (tuple version=%d)\n", t, c.Store.Version())
		return nil

	case "delete":
		if len(fields) != 4 {
			return fmt.Errorf("usage: delete <object> <relation> <subject>")
		}
		o, err := tuple.ParseObject(fields[1])
		if err != nil {
			return err
		}
		sub, err := tuple.ParseSubject(fields[3])
		if err != nil {
			return err
		}
		t := tuple.Tuple{Object: o, Relation: fields[2], Subject: sub}
		removed := c.Remove(t)
		fmt.Printf("ok delete %s removed=%v (tuple version=%d)\n", t, removed, c.Store.Version())
		return nil

	case "check":
		if len(fields) != 4 {
			return fmt.Errorf("usage: check <object> <permission> <subject>")
		}
		o, err := tuple.ParseObject(fields[1])
		if err != nil {
			return err
		}
		sub, err := tuple.ParseSubject(fields[3])
		if err != nil {
			return err
		}
		allowed, err := c.Check(check.Request{Object: o, Permission: fields[2], Subject: sub})
		if err != nil {
			return err
		}
		fmt.Printf("ok check %s %s %s -> %v\n", fields[1], fields[2], fields[3], allowed)
		return nil

	case "version":
		fmt.Printf("ok version tuple=%d schema=%s\n", c.Store.Version(), c.Schema.Version)
		return nil

	case "quit", "exit":
		os.Exit(0)
		return nil

	default:
		return fmt.Errorf("unknown command %q", fields[0])
	}
}
