// Command gateway is the query gateway front end.
//
// It reads a filter document, applies the tenant policy, compiles the filter
// for the storage driver, consults the per-tenant compile cache, and appends
// an audit line for every query.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"dollarveil/internal/audit"
	"dollarveil/internal/cache"
	"dollarveil/internal/filter"
	"dollarveil/internal/query"
)

func main() {
	tenant := flag.String("tenant", "default", "tenant id")
	collection := flag.String("collection", "users", "collection name")
	file := flag.String("filter", "", "path to a filter JSON document (defaults to stdin)")
	flag.Parse()

	policy := filter.Policy{Strict: strictFromEnv()}
	gw := &Gateway{
		Policy: policy,
		Driver: query.TextDriver{},
		Cache:  cache.NewStore(),
	}

	if *file == "" {
		// Read one filter per line from stdin and answer each in turn; the
		// audit trail goes to stderr so answers stay on stdout.
		gw.Audit = audit.NewWriter(os.Stderr)
		if err := serve(gw, *tenant, *collection, os.Stdin); err != nil {
			fmt.Fprintln(os.Stderr, "gateway:", err)
			os.Exit(1)
		}
		return
	}

	raw, err := os.ReadFile(*file)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gateway:", err)
		os.Exit(1)
	}
	gw.Audit = audit.NewWriter(os.Stdout)

	out, err := gw.Handle(*tenant, *collection, raw)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gateway:", err)
		os.Exit(1)
	}
	fmt.Println(out)
}

// serve handles newline-delimited filters read from r.
func serve(gw *Gateway, tenant, collection string, r io.Reader) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		raw := strings.TrimSpace(sc.Text())
		if raw == "" {
			continue
		}
		out, err := gw.Handle(tenant, collection, []byte(raw))
		if err != nil {
			fmt.Fprintln(os.Stderr, "gateway:", err)
			continue
		}
		fmt.Println(out)
	}
	return sc.Err()
}

// strictFromEnv reports whether the tenant policy opts into the strict
// operator set.
func strictFromEnv() bool {
	v, err := strconv.ParseBool(os.Getenv("DOLLARVEIL_STRICT"))
	if err != nil {
		return false
	}
	return v
}

// Gateway wires a tenant policy together with the driver, cache, and audit
// sink.
type Gateway struct {
	Policy filter.Policy
	Driver query.Driver
	Cache  *cache.Store
	Audit  *audit.Writer
}

// Handle processes one query for a tenant.
func (g *Gateway) Handle(tenant, collection string, raw []byte) (string, error) {
	if err := validateScopeName("tenant", tenant); err != nil {
		return "", err
	}
	if err := validateScopeName("collection", collection); err != nil {
		return "", err
	}
	f, err := filter.DecodeFilter(raw)
	if err != nil {
		return "", err
	}
	canonical := filter.Canonical(f)
	key := cache.TenantKey(tenant, collection, canonical)

	if compiled, ok := g.Cache.Get(key); ok {
		if err := g.Audit.Write(tenant, collection, canonical); err != nil {
			return "", err
		}
		return compiled, nil
	}

	compiled, err := query.Compile(g.Driver, f, g.Policy)
	if err != nil {
		return "", err
	}
	if err := g.Audit.Write(tenant, collection, canonical); err != nil {
		return "", err
	}
	g.Cache.Put(key, compiled)
	return compiled, nil
}

// validateScopeName enforces the restricted alphabet for tenant ids and
// collection names (docs/ops.md §7.3). These fields are written verbatim to
// audit lines and used as cache key material, so whitespace or separator
// characters must never reach either sink.
func validateScopeName(field, value string) error {
	if value == "" {
		return fmt.Errorf("%s id must not be empty", field)
	}
	for _, r := range value {
		switch {
		case r >= 'A' && r <= 'Z':
		case r >= 'a' && r <= 'z':
		case r >= '0' && r <= '9':
		case r == '.', r == '_', r == '-':
		default:
			return fmt.Errorf("%s id %q contains characters outside the allowed alphabet A-Za-z0-9._-", field, value)
		}
	}
	return nil
}
