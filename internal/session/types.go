package session

import (
	"time"
)

// Header is the decoded envelope header.
type Header struct {
	KID    string   `json:"kid"`
	Issuer string   `json:"iss"`
	Alg    string   `json:"alg"`
	Crit   []string `json:"crit,omitempty"`
}

// Session is the authenticated view of a token handed to downstream services.
type Session struct {
	Subject   string
	Tenant    string
	Issuer    string
	KeyID     string
	IssuedAt  time.Time
	ExpiresAt time.Time
	NotBefore time.Time
	Claims    map[string]any
}
