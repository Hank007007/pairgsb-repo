// Command run demonstrates sealbox end to end: it reads the sample manifests
// under fixtures/, renders the env file for each tenant, and prints the masked
// view exported to the console.
//
// Usage:
//
//	go run ./demo/run [fixture-dir]
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"sealbox/internal/envelope"
	"sealbox/internal/pipeline"
)

// tenantACL is the set of principals allowed to read each tenant's secrets in
// the demo environment.
var tenantACL = map[string][]string{
	"acme":   {"team-platform", "team-web"},
	"globex": {"team-globex"},
}

func main() {
	root := "fixtures"
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	manifests, err := filepath.Glob(filepath.Join(root, "*", "manifest.json"))
	if err != nil || len(manifests) == 0 {
		fmt.Fprintf(os.Stderr, "sealbox demo: no manifests under %s\n", root)
		os.Exit(1)
	}
	for _, path := range manifests {
		if err := runOne(path); err != nil {
			fmt.Fprintf(os.Stderr, "sealbox demo: %s: %v\n", filepath.Base(filepath.Dir(path)), err)
			os.Exit(1)
		}
	}
}

func runOne(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	m, err := pipeline.ParseManifest(data)
	if err != nil {
		return err
	}
	acl := tenantACL[m.Tenant]
	res, err := pipeline.Run(envelope.FixtureKey(), acl, m)
	if err != nil {
		return err
	}
	fmt.Printf("== %s (path %s, version %d) env ==\n", m.Tenant, m.Path, m.Version)
	fmt.Print(res.Env)
	fmt.Printf("== %s masked view ==\n", m.Tenant)
	fmt.Print(res.View)
	return nil
}
