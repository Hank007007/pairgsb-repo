// Package service exposes the breakseal HTTP API.
package service

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"breakseal/internal/approval"
	"breakseal/internal/audit"
	"breakseal/internal/escrow"
)

// Config holds the dependencies of a Server.
type Config struct {
	Store     *escrow.Store
	Approvals *escrow.ApprovalStore
	Roster    *approval.Roster
	Audit     audit.Sink
	// Required is the number of distinct approvers needed to unseal.
	Required int
	// Now may be overridden in tests; defaults to time.Now.
	Now func() time.Time
	// Logger receives operational messages. May be nil.
	Logger *log.Logger
}

// Server implements the breakseal HTTP API.
type Server struct {
	cfg Config
	mux *http.ServeMux
}

// New builds a Server and registers its routes.
func New(cfg Config) *Server {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Logger == nil {
		cfg.Logger = log.Default()
	}
	s := &Server{cfg: cfg, mux: http.NewServeMux()}
	s.mux.HandleFunc("POST /v1/escrows", s.handleSeal)
	s.mux.HandleFunc("POST /v1/escrows/unseal", s.handleUnseal)
	s.mux.HandleFunc("POST /v1/approvals", s.handleSubmitApproval)
	return s
}

// Handler returns the root handler.
func (s *Server) Handler() http.Handler { return s.mux }

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// authenticatedApprover returns the identity carried by the client
// certificate of the current connection, or "" if there is none.
func authenticatedApprover(r *http.Request) string {
	if r.TLS == nil || len(r.TLS.PeerCertificates) == 0 {
		return ""
	}
	leaf := r.TLS.PeerCertificates[0]
	return leaf.Subject.CommonName
}

type sealRequest struct {
	ID     string `json:"id"`
	Secret string `json:"secret"`
}

func (s *Server) handleSeal(w http.ResponseWriter, r *http.Request) {
	var req sealRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" || req.Secret == "" {
		writeError(w, http.StatusBadRequest, "id and secret are required")
		return
	}
	version, err := s.cfg.Store.Seal(req.ID, req.Secret)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not seal credential")
		return
	}
	if err := audit.RecordSeal(s.cfg.Audit, authenticatedApprover(r), req.ID, version); err != nil {
		s.cfg.Logger.Printf("audit: %v", err)
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": req.ID, "version": version})
}

type submitApprovalRequest struct {
	Token        string `json:"token"`
	CredentialID string `json:"credential_id"`
	Version      int    `json:"version"`
}

func (s *Server) handleSubmitApproval(w http.ResponseWriter, r *http.Request) {
	var req submitApprovalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	tok, err := approval.Decode(req.Token)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid approval token")
		return
	}
	if err := s.cfg.Roster.VerifyApproval(tok, s.cfg.Now()); err != nil {
		s.cfg.Logger.Printf("approval rejected for %q: %v", tok.Approver, err)
		writeError(w, http.StatusForbidden, "approval rejected")
		return
	}
	actor := authenticatedApprover(r)
	if actor == "" || actor != tok.Approver {
		s.cfg.Logger.Printf("approval rejected: client %q does not match approver %q", actor, tok.Approver)
		writeError(w, http.StatusForbidden, "approval rejected")
		return
	}
	if req.CredentialID != tok.CredentialID || req.Version != tok.Version {
		s.cfg.Logger.Printf("approval rejected: request binding %s#%d does not match token %s#%d",
			req.CredentialID, req.Version, tok.CredentialID, tok.Version)
		writeError(w, http.StatusBadRequest, "approval does not match escrow binding")
		return
	}
	if _, err := s.cfg.Store.Version(tok.CredentialID, tok.Version); err != nil {
		writeError(w, http.StatusNotFound, "unknown escrow version")
		return
	}
	if s.cfg.Approvals == nil {
		writeError(w, http.StatusInternalServerError, "approval store not configured")
		return
	}
	s.cfg.Approvals.Add(tok)
	if err := audit.RecordApproval(s.cfg.Audit, tok.Approver, tok.CredentialID, tok.Version, tok.RequestID); err != nil {
		s.cfg.Logger.Printf("audit: %v", err)
	}
	s.cfg.Logger.Printf("approval recorded from %s for %s#%d", tok.Approver, tok.CredentialID, tok.Version)
	writeJSON(w, http.StatusCreated, map[string]any{"recorded": true})
}

type unsealRequest struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
}

func (s *Server) handleUnseal(w http.ResponseWriter, r *http.Request) {
	actor := authenticatedApprover(r)
	var req unsealRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" || req.Version <= 0 {
		s.recordUnsealRejected(actor, req.ID, req.Version, "invalid request")
		writeError(w, http.StatusBadRequest, "id and version are required")
		return
	}
	if _, err := s.cfg.Store.Version(req.ID, req.Version); err != nil {
		s.recordUnsealRejected(actor, req.ID, req.Version, "unknown escrow version")
		writeError(w, http.StatusNotFound, "unknown escrow version")
		return
	}
	var approvals []approval.Approval
	if s.cfg.Approvals != nil {
		approvals = s.cfg.Approvals.List(req.ID, req.Version)
	}
	now := s.cfg.Now()
	valid := make([]approval.Approval, 0, len(approvals))
	for _, a := range approvals {
		if err := s.cfg.Roster.VerifyApproval(a, now); err != nil {
			continue
		}
		valid = append(valid, a)
	}
	if !approval.Satisfied(valid, s.cfg.Required) {
		s.cfg.Logger.Printf("unseal of %s#%d denied: quorum not met", req.ID, req.Version)
		s.recordUnsealRejected(actor, req.ID, req.Version, "quorum not met")
		writeError(w, http.StatusForbidden, "quorum not met")
		return
	}
	secret, err := s.cfg.Store.Consume(req.ID, req.Version)
	if err != nil {
		switch {
		case errors.Is(err, escrow.ErrAlreadyUsed):
			s.recordUnsealRejected(actor, req.ID, req.Version, "version already used")
			writeError(w, http.StatusConflict, "version already used")
		default:
			s.recordUnsealRejected(actor, req.ID, req.Version, "unknown escrow version")
			writeError(w, http.StatusNotFound, "unknown escrow version")
		}
		return
	}
	if s.cfg.Audit != nil {
		if err := audit.RecordUnseal(s.cfg.Audit, actor, req.ID, req.Version, ""); err != nil {
			s.cfg.Logger.Printf("audit: %v", err)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"credential": secret})
}

func (s *Server) recordUnsealRejected(actor, id string, version int, reason string) {
	if s.cfg.Audit == nil {
		return
	}
	if err := audit.RecordUnsealRejected(s.cfg.Audit, actor, id, version, reason); err != nil {
		s.cfg.Logger.Printf("audit: %v", err)
	}
}
