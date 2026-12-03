package broker

import (
	"sync"

	"sockcustody/internal/peer"
	"sockcustody/internal/policy"
)

// Session is the broker's view of one connected client. Connections are
// accepted by the server package, which hands the session to the dispatcher;
// the subject is captured when the session is created.
type Session struct {
	mu       sync.Mutex
	id       uint64
	subject  peer.Subject
	procs    peer.ProcFS
	closed   bool
	requests uint64
}

// NewSession creates a session for a peer whose credentials were reported as
// pid/uid/gid by the connection.
func NewSession(id uint64, procs peer.ProcFS, pid int32, uid, gid uint32) (*Session, error) {
	if procs == nil {
		procs = peer.OSProcFS{}
	}
	subj, err := peer.Resolve(procs, pid, uid, gid)
	if err != nil {
		return nil, err
	}
	return &Session{
		id:      id,
		subject: subj,
		procs:   procs,
	}, nil
}

// ID returns the session identifier.
func (s *Session) ID() uint64 { return s.id }

// Peer returns a copy of the subject captured for the session.
func (s *Session) Peer() peer.Subject {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneSubject(s.subject)
}

// Pid returns the pid of the peer process.
func (s *Session) Pid() int32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.subject.Pid
}

// Close marks the session closed.
func (s *Session) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
}

// currentSubject reads the peer's credentials from procfs now.
func (s *Session) currentSubject() (peer.Subject, error) {
	s.mu.Lock()
	procs := s.procs
	pid := s.subject.Pid
	uid := s.subject.Uid
	gid := s.subject.Gid
	s.mu.Unlock()

	return peer.Resolve(procs, pid, uid, gid)
}

// revalidate resolves the peer's credentials afresh from procfs and evaluates
// action against them under p.
func (s *Session) revalidate(p *policy.Policy, action string) (peer.Subject, policy.Decision, error) {
	subj, err := s.currentSubject()
	if err != nil {
		return peer.Subject{}, policy.Decision{}, err
	}
	return subj, policy.Evaluate(p, action, subj), nil
}

func cloneSubject(s peer.Subject) peer.Subject {
	out := s
	if s.Groups != nil {
		out.Groups = append([]uint32(nil), s.Groups...)
	}
	return out
}
