package ca

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"

	"gatepost/internal/role"
)

// Authority is an in-memory certificate authority.
type Authority struct {
	signer ssh.Signer
	pub    ssh.PublicKey
	maxTTL time.Duration

	mu     sync.Mutex
	serial uint64
}

// New creates a CA backed by a freshly generated ed25519 key pair.
func New(maxTTL time.Duration) (*Authority, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("ca: generate key: %w", err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		return nil, fmt.Errorf("ca: build signer: %w", err)
	}
	pubKey, err := ssh.NewPublicKey(pub)
	if err != nil {
		return nil, fmt.Errorf("ca: build public key: %w", err)
	}
	return &Authority{
		signer: signer,
		pub:    pubKey,
		maxTTL: maxTTL,
	}, nil
}

// PublicKey returns the CA public key.
func (a *Authority) PublicKey() ssh.PublicKey { return a.pub }

// MaxTTL returns the longest certificate lifetime this CA will sign.
func (a *Authority) MaxTTL() time.Duration { return a.maxTTL }

func (a *Authority) nextSerial() uint64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.serial++
	return a.serial
}

// SignRequest describes one approved certificate enrollment.
type SignRequest struct {
	User     string
	Groups   []string
	RoleName string
	Role     role.Role
	// PublicKey is the caller's public key, as accepted by ssh.NewPublicKey.
	PublicKey interface{}
	// TTL is the lifetime the caller asked for.
	TTL time.Duration
	// Principals is the principal list supplied alongside the request.
	Principals []string
	Now        time.Time
}

// SignedCert is the result of a successful signing operation.
type SignedCert struct {
	Cert        *ssh.Certificate
	Wire        []byte
	Authority   ssh.PublicKey
	Fingerprint string
	Serial      uint64
}

// SignUserCert turns an approved enrollment request into a signed user
// certificate.
func (a *Authority) SignUserCert(req SignRequest) (*SignedCert, error) {
	if req.User == "" {
		return nil, fmt.Errorf("ca: sign: empty user")
	}

	userKey, err := ssh.NewPublicKey(req.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("ca: sign: user key: %w", err)
	}

	now := req.Now
	if now.IsZero() {
		now = time.Now()
	}
	ttl := req.TTL
	if ttl <= 0 {
		ttl, err = req.Role.MaxTTLDuration()
		if err != nil {
			return nil, fmt.Errorf("ca: sign: %w", err)
		}
	}

	exp := role.Expand(req.Role, req.User, req.Groups)

	principals := append([]string(nil), req.Principals...)
	if len(principals) == 0 {
		principals = exp.Principals
	}

	critical := map[string]string{}
	if exp.SourceAddress != "" {
		critical["source-address"] = exp.SourceAddress
	}
	if exp.PermitPTY != "" {
		critical["permit-pty"] = exp.PermitPTY
	}
	if exp.ForceCommand != "" {
		critical["force-command"] = exp.ForceCommand
	}

	cert := &ssh.Certificate{
		Key:             userKey,
		CertType:        ssh.UserCert,
		KeyId:           req.User,
		ValidPrincipals: principals,
		ValidAfter:      uint64(now.Unix()),
		ValidBefore:     uint64(now.Add(ttl).Unix()),
		Permissions: ssh.Permissions{
			CriticalOptions: critical,
			Extensions: map[string]string{
				"permit-X11-forwarding":   "",
				"permit-agent-forwarding": "",
			},
		},
	}

	cert.Serial = a.nextSerial()
	if err := cert.SignCert(rand.Reader, a.signer); err != nil {
		return nil, fmt.Errorf("ca: sign: %w", err)
	}

	wire := cert.Marshal()
	return &SignedCert{
		Cert:        cert,
		Wire:        wire,
		Authority:   a.pub,
		Fingerprint: Fingerprint(wire),
		Serial:      cert.Serial,
	}, nil
}

// Fingerprint returns a stable SHA256 digest of a marshalled certificate.
func Fingerprint(wire []byte) string {
	sum := sha256.Sum256(wire)
	return fmt.Sprintf("SHA256:%x", sum)
}
