// Command ddlsieve renders a declarative tenant schema into a migration script.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"ddlsieve/internal/dialect"
	"ddlsieve/internal/render"
	"ddlsieve/internal/schema"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "ddlsieve:", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		dialectName = flag.String("dialect", "postgres", "target dialect: postgres or mysql")
		inputPath   = flag.String("in", "-", "path to the JSON schema document, or - for stdin")
		outputPath  = flag.String("out", "-", "path for the generated SQL script, or - for stdout")
	)
	flag.Parse()

	data, err := readInput(*inputPath)
	if err != nil {
		return err
	}

	s, err := schema.Parse(data)
	if err != nil {
		return err
	}
	// Tenant-supplied names are untrusted: the command-line tool always
	// validates them before any SQL is produced.
	s.Strict = true

	d, err := selectDialect(*dialectName)
	if err != nil {
		return err
	}

	script, err := render.Generate(d, s)
	if err != nil {
		return err
	}

	return writeOutput(*outputPath, script)
}

func readInput(path string) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(os.Stdin)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return data, nil
}

func writeOutput(path, script string) error {
	if path == "-" {
		_, err := io.WriteString(os.Stdout, script)
		return err
	}
	if err := os.WriteFile(path, []byte(script), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func selectDialect(name string) (render.Dialect, error) {
	switch name {
	case "postgres":
		return dialect.NewPostgres(), nil
	case "mysql":
		return dialect.NewMySQL(), nil
	default:
		return nil, fmt.Errorf("unsupported dialect %q", name)
	}
}
