// Command leafctl is a small front end around the leafcustody packages. It
// creates a demo CA, issues a leaf for a requested SAN, writes the material
// to disk and then runs the renewal daemon until interrupted.
package main

import (
	"context"
	"crypto/tls"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"leafcustody/internal/ca"
	"leafcustody/internal/rotate"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "leafctl: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	dir := flag.String("dir", "./material", "material directory")
	san := flag.String("san", "api.corp.internal", "DNS name to request")
	allow := flag.String("allow", "*.corp.internal", "SAN whitelist pattern")
	ttl := flag.Duration("ttl", 10*time.Minute, "leaf lifetime")
	renewBefore := flag.Duration("renew-before", 3*time.Minute, "renewal lead time")
	interval := flag.Duration("interval", 10*time.Second, "lifetime check interval")
	flag.Parse()

	authority, err := ca.NewCA("leafcustody demo CA")
	if err != nil {
		return err
	}
	whitelist := ca.NewWhitelist(*allow)

	issue := func(ttl time.Duration) (*tls.Certificate, []byte, error) {
		leaf, err := authority.Issue(whitelist, ca.Identity{
			DNSNames: []string{*san},
			TTL:      ttl,
		})
		if err != nil {
			return nil, nil, err
		}
		return leaf, authority.CertPEM(), nil
	}

	daemon, err := rotate.New(rotate.Config{
		Dir:         *dir,
		Issue:       issue,
		TTL:         *ttl,
		RenewBefore: *renewBefore,
		Interval:    *interval,
		Logf: func(format string, args ...any) {
			fmt.Fprintf(os.Stderr, "leafctl: "+format+"\n", args...)
		},
	})
	if err != nil {
		return err
	}
	if err := daemon.Ensure(); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "leafctl: material written to %s\n", *dir)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return daemon.Run(ctx)
}
