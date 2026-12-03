package broker

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"net"
	"sync"

	"sockcustody/internal/peer"
)

// Server accepts client connections and answers one request at a time. A
// connection is authorized as a single session: credentials are read when the
// connection is accepted and the session is used for that connection.
type Server struct {
	disp   *Dispatcher
	procs  peer.ProcFS
	nextID uint64
	mu     sync.Mutex
}

// NewServer returns a server that authorizes requests through disp and reads
// process data from procs.
func NewServer(disp *Dispatcher, procs peer.ProcFS) *Server {
	if procs == nil {
		procs = peer.OSProcFS{}
	}
	return &Server{disp: disp, procs: procs}
}

// Serve accepts connections until l is closed. Each accepted connection is
// handled on its own goroutine.
func (s *Server) Serve(l net.Listener) error {
	for {
		conn, err := l.Accept()
		if err != nil {
			return err
		}
		s.mu.Lock()
		s.nextID++
		id := s.nextID
		s.mu.Unlock()
		go s.handleConn(conn, id)
	}
}

func (s *Server) handleConn(conn net.Conn, sessionID uint64) {
	defer conn.Close()

	unixConn, ok := conn.(*net.UnixConn)
	if !ok {
		return
	}
	pid, uid, gid, err := peer.ConnCred(unixConn)
	if err != nil {
		return
	}

	sess, err := NewSession(sessionID, s.procs, pid, uid, gid)
	if err != nil {
		return
	}
	defer sess.Close()

	dec := json.NewDecoder(bufio.NewReader(conn))
	enc := json.NewEncoder(conn)
	for {
		var req Request
		if err := dec.Decode(&req); err != nil {
			if errors.Is(err, io.EOF) {
				return
			}
			return
		}
		resp := s.disp.Handle(sess, req)
		if err := enc.Encode(resp); err != nil {
			return
		}
	}
}
