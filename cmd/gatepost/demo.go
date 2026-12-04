package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/crypto/ssh"

	"gatepost/internal/bastion"
	"gatepost/internal/ca"
	"gatepost/internal/role"
)

// cmdDemo walks a sequence of enrollments, authorizations, a revocation and a
// session, and prints what each component returns.
func cmdDemo() error {
	a, err := ca.New(2 * time.Hour)
	if err != nil {
		return err
	}
	table := role.NewTable(demoRoles())
	trust := ca.NewTrustStore(a.PublicKey())
	revoked := bastion.NewRevokedSet()
	cache := bastion.NewDecisionCache(time.Hour)
	b := bastion.New(bastion.Options{
		Roles:   table,
		Trust:   trust,
		Revoked: revoked,
		Cache:   cache,
	})

	now := time.Now()

	fmt.Println("== enrollment ==")
	short, err := issueDemo(a, table, "alice", []string{"payments"}, "developer", 10*time.Minute, nil, now)
	if err != nil {
		return err
	}
	fmt.Printf("requested ttl=%s lifetime=%s\n", 10*time.Minute, lifetime(short.Cert))
	fmt.Printf("role=developer principals=%v source-address=%q permit-pty=%q\n",
		short.Cert.ValidPrincipals,
		short.Cert.Permissions.CriticalOptions["source-address"],
		short.Cert.Permissions.CriticalOptions["permit-pty"])

	long, err := issueDemo(a, table, "alice", []string{"payments"}, "developer", 8*time.Hour, nil, now)
	if err != nil {
		return err
	}
	fmt.Printf("requested ttl=%s lifetime=%s (role max 1h, ca max 2h)\n", 8*time.Hour, lifetime(long.Cert))

	custom, err := issueDemo(a, table, "alice", []string{"payments"}, "developer", 10*time.Minute, []string{"ops-prod"}, now)
	if err != nil {
		return err
	}
	fmt.Printf("requested principals=[ops-prod] certificate principals=%v\n", custom.Cert.ValidPrincipals)

	fmt.Println("\n== authorization ==")
	user, err := issueDemo(a, table, "alice", []string{"payments"}, "developer", 10*time.Minute, nil, now)
	if err != nil {
		return err
	}
	show("dev-db", b.Authorize(bastion.Request{
		Certificate: user.Wire, Host: "dev-db", SourceIP: net.ParseIP("10.20.1.5"), Now: now,
	}))
	show("dev-db-evil:22", b.Authorize(bastion.Request{
		Certificate: user.Wire, Host: "dev-db-evil:22", SourceIP: net.ParseIP("10.20.1.5"), Now: now,
	}))
	show("dev-db:2222", b.Authorize(bastion.Request{
		Certificate: user.Wire, Host: "dev-db:2222", SourceIP: net.ParseIP("10.20.1.5"), Now: now,
	}))
	show("dev-db from 192.0.2.77", b.Authorize(bastion.Request{
		Certificate: user.Wire, Host: "dev-db", SourceIP: net.ParseIP("192.0.2.77"), Now: now,
	}))
	show("prod-db:22 with asserted principal", b.Authorize(bastion.Request{
		Certificate: custom.Wire, Host: "prod-db:22", SourceIP: net.ParseIP("192.0.2.77"), Now: now,
	}))

	rogue, err := ca.New(time.Hour)
	if err != nil {
		return err
	}
	forged, err := issueDemo(rogue, table, "mallory", []string{"payments"}, "developer", 10*time.Minute, nil, now)
	if err != nil {
		return err
	}
	show("dev-db, foreign issuer", b.Authorize(bastion.Request{
		Certificate: forged.Wire, Host: "dev-db", SourceIP: net.ParseIP("10.20.1.5"), Now: now,
	}))

	fmt.Println("\n== revocation ==")
	n := b.Index().RevokeUser("alice", revoked, "account disabled")
	fmt.Printf("revoked certificates=%d revocation version=%d\n", n, revoked.Version())
	show("dev-db after RevokeUser", b.Authorize(bastion.Request{
		Certificate: user.Wire, Host: "dev-db", SourceIP: net.ParseIP("10.20.1.5"), Now: now,
	}))

	fmt.Println("\n== session ==")
	sess, err := b.OpenSession(bastion.Request{
		Certificate: user.Wire, Host: "dev-db", SourceIP: net.ParseIP("10.20.1.5"), Now: now,
	})
	if err != nil {
		return err
	}
	sess.Interval = 20 * time.Millisecond
	go func() { _ = sess.Serve() }()
	time.Sleep(300 * time.Millisecond)
	fmt.Printf("recheck period=%s session closed after revocation=%t\n", sess.Interval, sess.Closing())
	_ = sess.Close()

	fmt.Println("\n== cache ==")
	fresh, err := issueDemo(a, table, "bob", []string{"payments"}, "developer", 10*time.Minute, nil, now)
	if err != nil {
		return err
	}
	show("bob dev-db from 10.20.1.5", b.Authorize(bastion.Request{
		Certificate: fresh.Wire, Host: "dev-db", SourceIP: net.ParseIP("10.20.1.5"), Now: now,
	}))
	show("bob dev-db from 203.0.113.9", b.Authorize(bastion.Request{
		Certificate: fresh.Wire, Host: "dev-db", SourceIP: net.ParseIP("203.0.113.9"), Now: now,
	}))

	if err := demoRoleReload(table, a, b, now); err != nil {
		return err
	}
	return nil
}

// demoRoleReload rewrites a copy of the role table, reloads the live table and
// repeats an authorization for a host that the new revision no longer permits.
func demoRoleReload(table *role.Table, a *ca.Authority, b *bastion.Bastion, now time.Time) error {
	dir, err := os.MkdirTemp("", "gatepost-demo")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "roles.json")
	body := `{"version":2,"roles":{"developer":{"principal_templates":["{user}","team-{group}"],"allowed_hosts":["other-*:22"],"max_ttl":"1h","allow_pty":true,"source_cidrs":["10.20.0.0/16"]}}}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		return err
	}

	swap, err := issueDemo(a, table, "carol", []string{"payments"}, "developer", 10*time.Minute, nil, now)
	if err != nil {
		return err
	}
	show("carol dev-db before reload", b.Authorize(bastion.Request{
		Certificate: swap.Wire, Host: "dev-db", SourceIP: net.ParseIP("10.20.1.5"), Now: now,
	}))
	if err := table.Reload(path); err != nil {
		return err
	}
	fmt.Printf("reloaded table revision=%d\n", table.Version())
	show("carol dev-db after reload", b.Authorize(bastion.Request{
		Certificate: swap.Wire, Host: "dev-db", SourceIP: net.ParseIP("10.20.1.5"), Now: now,
	}))
	show("carol other-db after reload", b.Authorize(bastion.Request{
		Certificate: swap.Wire, Host: "other-db", SourceIP: net.ParseIP("10.20.1.5"), Now: now,
	}))
	return nil
}

func demoRoles() map[string]role.Role {
	return map[string]role.Role{
		"developer": {
			PrincipalTemplates: []string{"{user}", "team-{group}"},
			AllowedHosts:       []string{"dev-*:22"},
			MaxTTL:             "1h",
			AllowPTY:           true,
			SourceCIDRs:        []string{"10.20.0.0/16"},
		},
		"sre": {
			PrincipalTemplates:  []string{"{user}", "ops-{group}"},
			AllowedHosts:        []string{"prod-*:22"},
			MaxTTL:              "30m",
			AllowPTY:            false,
			DefaultForceCommand: "/usr/local/bin/gatepost-readonly",
			SourceCIDRs:         []string{"10.30.0.0/16"},
		},
	}
}

func issueDemo(a *ca.Authority, table *role.Table, user string, groups []string, roleName string, ttl time.Duration, principals []string, now time.Time) (*ca.SignedCert, error) {
	r, ok := table.Get(roleName)
	if !ok {
		return nil, fmt.Errorf("role %q not found", roleName)
	}
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	return a.SignUserCert(ca.SignRequest{
		User:       user,
		Groups:     groups,
		RoleName:   roleName,
		Role:       r,
		PublicKey:  pub,
		TTL:        ttl,
		Principals: principals,
		Now:        now,
	})
}

func show(label string, res bastion.Result) {
	fmt.Printf("%-36s user=%s role=%s allowed=%t reason=%q source=%s\n",
		label, res.User, res.Role, res.Allowed, res.Reason, res.Source)
}

func lifetime(cert *ssh.Certificate) time.Duration {
	return time.Duration(cert.ValidBefore-cert.ValidAfter) * time.Second
}
