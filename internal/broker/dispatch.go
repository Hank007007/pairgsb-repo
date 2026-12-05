package broker

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"sockcustody/internal/peer"
	"sockcustody/internal/policy"
)

// ErrNoPolicy reports that the broker has no policy installed.
var ErrNoPolicy = errors.New("broker: no policy loaded")

// ErrClosed reports that the request arrived on a closed session.
var ErrClosed = errors.New("broker: session closed")

// Request is a single client action.
type Request struct {
	Action string            `json:"action"`
	Args   map[string]string `json:"args,omitempty"`
}

// Response is the broker's answer to a Request.
type Response struct {
	Allowed  bool   `json:"allowed"`
	RuleID   string `json:"rule,omitempty"`
	Reason   string `json:"reason,omitempty"`
	PolicyVs uint64 `json:"policy_version,omitempty"`
}

// Dispatcher authorizes requests and keeps the current policy.
type Dispatcher struct {
	mu      sync.RWMutex
	policy  *policy.Policy
	version uint64
	cache   *Cache
	audit   *AuditLog
}

// NewDispatcher returns a dispatcher with an empty decision cache.
func NewDispatcher(audit *AuditLog, cacheTTL time.Duration) *Dispatcher {
	return &Dispatcher{
		cache: NewCache(cacheTTL),
		audit: audit,
	}
}

// Install replaces the policy and advances the policy version.
func (d *Dispatcher) Install(p *policy.Policy) {
	d.mu.Lock()
	d.version++
	p.Version = d.version
	d.policy = p
	d.mu.Unlock()
	// Every entry was computed under an older policy version and is invalid
	// the moment the version advances, including for long-lived sessions.
	d.cache.Invalidate()
}

// PolicyVersion returns the version of the installed policy.
func (d *Dispatcher) PolicyVersion() uint64 {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.version
}

// Policy returns the installed policy.
func (d *Dispatcher) Policy() *policy.Policy {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.policy
}

// Cache exposes the decision cache for stats.
func (d *Dispatcher) Cache() *Cache { return d.cache }

// Handle authorizes req for sess and records the outcome.
func (d *Dispatcher) Handle(sess *Session, req Request) Response {
	if sess == nil {
		return Response{Allowed: false, Reason: "no session"}
	}
	if req.Action == "" {
		return Response{Allowed: false, Reason: "missing action"}
	}

	dec, err := d.authorize(sess, req.Action)
	if err != nil {
		if d.audit != nil {
			d.audit.Record(Event{
				At:      time.Now(),
				Session: sess.ID(),
				Action:  req.Action,
				// Resolution failed, so the full subject cannot be trusted.
				// Record only the connection pid; the error carries why the
				// identity could not be established (rules 7.1 and 7.2).
				Subject: peer.Subject{Pid: sess.Pid()},
				Allowed: false,
				Reason:  err.Error(),
			})
		}
		return Response{Allowed: false, Reason: err.Error()}
	}

	if d.audit != nil {
		d.audit.Record(Event{
			At:      time.Now(),
			Session: sess.ID(),
			Action:  req.Action,
			Subject: sess.Peer(),
			Allowed: dec.Allowed,
			RuleID:  dec.RuleID,
			Version: dec.Version,
			Reason:  reasonFor(dec),
		})
	}

	return Response{
		Allowed:  dec.Allowed,
		RuleID:   dec.RuleID,
		Reason:   reasonFor(dec),
		PolicyVs: dec.Version,
	}
}

func (d *Dispatcher) authorize(sess *Session, action string) (policy.Decision, error) {
	p := d.Policy()
	if p == nil {
		return policy.Decision{}, ErrNoPolicy
	}

	subj, err := sess.currentSubject()
	if err != nil {
		return policy.Decision{}, err
	}

	key := Key(subj, action)
	key.Version = p.Version
	if dec, ok := d.cache.Lookup(key); ok {
		return dec, nil
	}

	dec := policy.Evaluate(p, action, subj)
	d.cache.Store(key, dec)
	return dec, nil
}

func reasonFor(dec policy.Decision) string {
	if dec.Matched {
		if dec.Allowed {
			return "matched allow rule " + dec.RuleID
		}
		return "matched deny rule " + dec.RuleID
	}
	if dec.Allowed {
		return "policy default allow"
	}
	return "policy default deny"
}

// AuthorizeConn resolves the connection's peer credentials and authorizes
// action, without an existing session. It is used by callers that do not keep
// a session.
func (d *Dispatcher) AuthorizeConn(procs peer.ProcFS, pid int32, uid, gid uint32, action string) (Response, error) {
	subj, err := peer.Resolve(procs, pid, uid, gid)
	if err != nil {
		return Response{Allowed: false, Reason: err.Error()}, err
	}
	p := d.Policy()
	if p == nil {
		return Response{Allowed: false, Reason: ErrNoPolicy.Error()}, ErrNoPolicy
	}
	dec := policy.Evaluate(p, action, subj)
	return Response{
		Allowed:  dec.Allowed,
		RuleID:   dec.RuleID,
		Reason:   reasonFor(dec),
		PolicyVs: dec.Version,
	}, nil
}

// String renders a Response for logging.
func (r Response) String() string {
	if r.Allowed {
		return fmt.Sprintf("allow (%s)", r.Reason)
	}
	return fmt.Sprintf("deny (%s)", r.Reason)
}
