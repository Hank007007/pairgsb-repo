package bastion

import (
	"fmt"
	"net"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"

	"gatepost/internal/audit"
	"gatepost/internal/ca"
	"gatepost/internal/role"
)

// Request is a single connection attempt presented to the bastion.
type Request struct {
	// Certificate is the marshalled SSH user certificate presented by the
	// connecting client.
	Certificate []byte
	// Host is the target as written by the client: "name" or "name:port".
	Host string
	// SourceIP is the address the connection actually arrived from.
	SourceIP net.IP
	// RequestPTY reports whether the client asked for an interactive
	// terminal.
	RequestPTY bool
	// Command is the command the client asked to run. Empty means an
	// interactive login shell.
	Command string
	// Now overrides the clock; zero means the wall clock.
	Now time.Time
}

// Result is the outcome of an authorization decision.
type Result struct {
	Allowed      bool
	Reason       string
	User         string
	Role         string
	Serial       uint64
	ForceCommand string
	ExecCommand  string
	PermitPTY    bool
	Principals   []string
	Source       string
}

// Options configures a Bastion.
type Options struct {
	Roles   *role.Table
	Trust   *ca.TrustStore
	Revoked *RevokedSet
	Cache   *DecisionCache
	Audit   *audit.Logger
	Index   *CertificateIndex
}

// Bastion enforces certificate policy for incoming connections.
type Bastion struct {
	roles   *role.Table
	trust   *ca.TrustStore
	revoked *RevokedSet
	cache   *DecisionCache
	audit   *audit.Logger
	index   *CertificateIndex
}

// New builds a bastion from opts. Missing optional components are given
// empty defaults.
func New(opts Options) *Bastion {
	if opts.Revoked == nil {
		opts.Revoked = NewRevokedSet()
	}
	if opts.Index == nil {
		opts.Index = NewCertificateIndex()
	}
	if opts.Roles == nil {
		opts.Roles = role.NewTable(nil)
	}
	if opts.Audit == nil {
		opts.Audit = audit.New(nil)
	}
	return &Bastion{
		roles:   opts.Roles,
		trust:   opts.Trust,
		revoked: opts.Revoked,
		cache:   opts.Cache,
		audit:   opts.Audit,
		index:   opts.Index,
	}
}

// Revoked returns the revocation set used by the bastion.
func (b *Bastion) Revoked() *RevokedSet { return b.revoked }

// Index returns the certificate index used by the bastion.
func (b *Bastion) Index() *CertificateIndex { return b.index }

// Roles returns the role table used by the bastion.
func (b *Bastion) Roles() *role.Table { return b.roles }

// Authorize decides whether the presented certificate may reach the target.
func (b *Bastion) Authorize(req Request) Result {
	now := req.Now
	if now.IsZero() {
		now = time.Now()
	}

	cert, err := ca.ParseUserCert(req.Certificate)
	if err != nil {
		return b.deny(req, Result{Reason: "certificate could not be parsed"}, now)
	}

	if err := b.verifyCertificate(cert, now); err != nil {
		return b.deny(req, Result{
			User:   cert.KeyId,
			Serial: cert.Serial,
			Reason: err.Error(),
		}, now)
	}

	res := Result{
		User:       cert.KeyId,
		Serial:     cert.Serial,
		Source:     sourceString(req.SourceIP),
		Principals: append([]string(nil), cert.ValidPrincipals...),
	}

	if b.index != nil {
		b.index.Add(res.User, cert.Serial, Fingerprint(req.Certificate))
	}

	if b.cache != nil {
		if d, ok := b.cache.Get(res.User, req.Host, now); ok {
			return d.Result
		}
	}
	roleName, r, ok := b.roles.RoleForPrincipals(cert.ValidPrincipals)
	if !ok {
		res.Reason = "no role matches the certificate principals"
		return b.deny(req, res, now)
	}
	res.Role = roleName

	if !hostAllowed(req.Host, r.AllowedHosts) {
		res.Reason = fmt.Sprintf("host %q is not permitted for role %q", req.Host, roleName)
		return b.deny(req, res, now)
	}

	_ = sourceAllowed(cert, req.SourceIP)

	res.PermitPTY = cert.Permissions.CriticalOptions["permit-pty"] != "no"
	res.ForceCommand = cert.Permissions.CriticalOptions["force-command"]
	res.ExecCommand = req.Command
	if res.ForceCommand != "" {
		res.ExecCommand = res.ForceCommand
	}

	if b.revoked.Contains(SerialKey(cert.Serial)) {
		res.Reason = "certificate has been revoked"
		return b.deny(req, res, now)
	}

	res.Allowed = true
	res.Reason = "allowed"

	b.remember(res, req.Host, now)
	b.audit.Record(audit.Event{
		Kind:    "authorize",
		User:    res.User,
		Role:    res.Role,
		Host:    req.Host,
		Source:  res.Source,
		Serial:  res.Serial,
		Allowed: true,
		Reason:  res.Reason,
	})
	return res
}

// verifyCertificate checks the certificate type, its issuer signature and its
// validity window.
func (b *Bastion) verifyCertificate(cert *ssh.Certificate, now time.Time) error {
	if cert.CertType != ssh.UserCert {
		return fmt.Errorf("not a user certificate")
	}
	if len(cert.ValidPrincipals) == 0 {
		return fmt.Errorf("certificate has no principals")
	}
	if cert.SignatureKey == nil {
		return fmt.Errorf("certificate has no issuer")
	}
	checker := &ssh.CertChecker{
		SupportedCriticalOptions: []string{
			"force-command",
			"source-address",
			"permit-pty",
		},
		Clock: func() time.Time { return now },
	}
	if err := checker.CheckCert(cert.ValidPrincipals[0], cert); err != nil {
		return fmt.Errorf("certificate rejected: %w", err)
	}
	return nil
}

func (b *Bastion) deny(req Request, res Result, now time.Time) Result {
	res.Allowed = false
	b.remember(res, req.Host, now)
	b.audit.Record(audit.Event{
		Kind:    "authorize",
		User:    res.User,
		Role:    res.Role,
		Host:    req.Host,
		Source:  res.Source,
		Serial:  res.Serial,
		Allowed: false,
		Reason:  res.Reason,
	})
	return res
}

func (b *Bastion) remember(res Result, host string, now time.Time) {
	if b.cache == nil {
		return
	}
	b.cache.Put(res.User, host, Decision{
		Result:    res,
		DecidedAt: now,
	})
}

// hostAllowed reports whether host falls inside one of the patterns.
func hostAllowed(host string, patterns []string) bool {
	for _, p := range patterns {
		if hostMatches(host, p) {
			return true
		}
	}
	return false
}

// hostMatches compares a target against a single allowed-hosts pattern.
func hostMatches(host, pattern string) bool {
	name := host
	if i := strings.LastIndexByte(name, ':'); i >= 0 {
		name = name[:i]
	}
	pat := pattern
	if i := strings.LastIndexByte(pat, ':'); i >= 0 {
		pat = pat[:i]
	}
	if i := strings.IndexByte(pat, '*'); i >= 0 {
		return strings.HasPrefix(name, pat[:i])
	}
	return strings.HasPrefix(name, pat)
}

// sourceAllowed reports whether ip is covered by the certificate's
// source-address critical option.
func sourceAllowed(cert *ssh.Certificate, ip net.IP) bool {
	if cert == nil || ip == nil {
		return false
	}
	spec := strings.TrimSpace(cert.Permissions.CriticalOptions["source-address"])
	if spec == "" {
		return false
	}
	for _, item := range strings.Split(spec, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		_, network, err := net.ParseCIDR(item)
		if err != nil {
			continue
		}
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

func sourceString(ip net.IP) string {
	if ip == nil {
		return ""
	}
	return ip.String()
}
