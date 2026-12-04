package bastion

import (
	"context"
	"errors"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"

	"gatepost/internal/audit"
	"gatepost/internal/ca"
)

// RecheckInterval is how often a session in progress is re-evaluated.
const RecheckInterval = 30 * time.Second

// Runner executes a command on behalf of an established session.
type Runner interface {
	Run(ctx context.Context, command string) error
}

// Session is an established connection whose certificate remains under
// review.
type Session struct {
	Bastion      *Bastion
	Cert         *ssh.Certificate
	Host         string
	Serial       uint64
	User         string
	Role         string
	Source       string
	RequestPTY   bool
	PermitPTY    bool
	ForceCommand string
	Runner       Runner

	// Interval overrides the recheck period; zero means RecheckInterval.
	Interval time.Duration
	// Now overrides the clock; zero means the wall clock.
	Now func() time.Time

	mu       sync.Mutex
	closed   bool
	lastSeen time.Time
	stop     chan struct{}
}

// ErrSessionClosed is returned when operating on a session that was already
// terminated.
var ErrSessionClosed = errors.New("bastion: session already closed")

// OpenSession authorizes req and starts a session for the connection it
// describes.
func (b *Bastion) OpenSession(req Request) (*Session, error) {
	res := b.Authorize(req)
	if !res.Allowed {
		return nil, errors.New("bastion: " + res.Reason)
	}
	cert, err := ca.ParseUserCert(req.Certificate)
	if err != nil {
		return nil, err
	}
	return &Session{
		Bastion:      b,
		Cert:         cert,
		Host:         req.Host,
		Serial:       res.Serial,
		User:         res.User,
		Role:         res.Role,
		Source:       res.Source,
		RequestPTY:   req.RequestPTY,
		PermitPTY:    res.PermitPTY,
		ForceCommand: res.ForceCommand,
	}, nil
}

func (s *Session) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Session) interval() time.Duration {
	if s.Interval > 0 {
		return s.Interval
	}
	return RecheckInterval
}

// Recheck re-validates the session's certificate against the current
// revocation set and validity window.
func (s *Session) Recheck() error {
	if s.Bastion == nil {
		return errors.New("bastion: session has no bastion")
	}
	if s.Cert == nil {
		return errors.New("bastion: session has no certificate")
	}
	if s.Bastion.revoked != nil && s.Bastion.revoked.Contains(SerialKey(s.Serial)) {
		return errors.New("bastion: certificate revoked")
	}
	unixNow := s.now().Unix()
	if s.Cert.ValidBefore != ssh.CertTimeInfinity && int64(s.Cert.ValidBefore) <= unixNow {
		return errors.New("bastion: certificate expired")
	}
	return nil
}

// Serve runs the session event loop until it is closed.
func (s *Session) Serve() error {
	s.mu.Lock()
	if s.stop == nil {
		s.stop = make(chan struct{})
	}
	stop := s.stop
	s.lastSeen = s.now()
	s.mu.Unlock()

	ticker := time.NewTicker(s.interval())
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return ErrSessionClosed
		case <-ticker.C:
			s.heartbeat()
		}
	}
}

// heartbeat records that the session is still carrying traffic.
func (s *Session) heartbeat() {
	s.mu.Lock()
	s.lastSeen = s.now()
	s.mu.Unlock()
	s.Bastion.audit.Record(audit.Event{
		Kind:    "session-heartbeat",
		User:    s.User,
		Role:    s.Role,
		Host:    s.Host,
		Source:  s.Source,
		Serial:  s.Serial,
		Allowed: true,
		Reason:  "session active",
	})
}

// Exec runs command for the session. A force-command carried by the
// certificate replaces whatever the client asked to run.
func (s *Session) Exec(ctx context.Context, command string) error {
	if s.Runner == nil {
		return errors.New("bastion: session has no runner")
	}
	if s.ForceCommand != "" {
		command = s.ForceCommand
	}
	return s.Runner.Run(ctx, command)
}

// Close terminates the session loop.
func (s *Session) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrSessionClosed
	}
	s.closed = true
	if s.stop != nil {
		close(s.stop)
	}
	return nil
}

// Closing reports whether the session has been closed.
func (s *Session) Closing() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed
}
