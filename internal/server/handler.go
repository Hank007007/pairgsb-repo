// Package server wires the HTTP entry point of proxident: it reads the caller
// identity, evaluates policy and forwards allowed requests.
package server

import (
	"log"
	"net/http"
	"strings"

	"proxident/internal/identity"
	"proxident/internal/policy"
	"proxident/internal/proxy"
)

// Config holds the collaborators the handler needs.
type Config struct {
	// Store is the live policy store.
	Store *policy.Store
	// Engine evaluates requests.
	Engine *proxy.Engine
	// Forwarder proxies allowed requests to the application.
	Forwarder *proxy.Forwarder
	// Verifier validates user JWTs. It may be nil, in which case user tokens
	// are not accepted.
	Verifier *identity.Verifier
	// AllowAnonymous permits requests that carry no workload identity.
	AllowAnonymous bool
	// Logger receives diagnostics. It may be nil.
	Logger *log.Logger
}

// Handler is the proxident HTTP entry point.
type Handler struct {
	cfg Config
}

// New builds a Handler from cfg.
func New(cfg Config) *Handler {
	if cfg.Logger == nil {
		cfg.Logger = log.Default()
	}
	return &Handler{cfg: cfg}
}

// ServeHTTP handles one inbound request.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ident := identity.FromHeader(r)
	if ident.Workload == "" && !h.cfg.AllowAnonymous {
		http.Error(w, "unauthenticated", http.StatusUnauthorized)
		return
	}

	if token := bearerToken(r); token != "" && h.cfg.Verifier != nil {
		user, err := h.cfg.Verifier.Verify(token)
		if err != nil {
			h.cfg.Logger.Printf("proxident: user token rejected: %v", err)
		} else {
			ident.User = user.User
			ident.Roles = user.Roles
		}
	}

	decision, err := h.cfg.Engine.Decide(ident, r.Method, r.URL.EscapedPath())
	if err != nil {
		http.Error(w, "decision failed", http.StatusInternalServerError)
		return
	}
	if decision.Result != proxy.Allow {
		http.Error(w, decision.Reason, http.StatusForbidden)
		return
	}

	h.cfg.Forwarder.ServeHTTP(w, r, ident)
}

func bearerToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if auth == "" {
		return ""
	}
	const prefix = "Bearer "
	if !strings.HasPrefix(auth, prefix) {
		return ""
	}
	return strings.TrimSpace(auth[len(prefix):])
}
