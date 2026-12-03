package httpapi

import (
	"net/http"
	"strings"

	"foldlatch.example/ident/internal/naming"
	"foldlatch.example/ident/internal/store"
)

type inviteRequest struct {
	Email  string `json:"email"`
	Handle string `json:"handle"`
}

type inviteResponse struct {
	ID     string `json:"id"`
	Email  string `json:"email"`
	Handle string `json:"handle,omitempty"`
	Status string `json:"status"`
}

// Invite implements partner invitations. An invitation may carry a proposed
// handle; when it does, the handle is held for the invitee until acceptance.
func (s *Server) Invite(req inviteRequest, partners []string) (int, any) {
	if err := validateEmailLoosely(req.Email); err != nil {
		return http.StatusUnprocessableEntity, errorBody{Error: "invalid", Detail: err.Error()}
	}
	handle := ""
	if req.Handle != "" {
		if err := validateInviteHandle(req.Handle); err != nil {
			return http.StatusUnprocessableEntity, errorBody{Error: "invalid", Detail: err.Error()}
		}
		handle = naming.NormalizeHandle(req.Handle)
	}

	inv := s.Store.AddInvite(&store.Invite{
		Email:      req.Email,
		Normalized: strings.ToLower(req.Email),
		Handle:     handle,
	})
	return http.StatusCreated, inviteResponse{
		ID:     inv.ID,
		Email:  inv.Normalized,
		Handle: inv.Handle,
		Status: inv.Status,
	}
}

// validateEmailLoosely checks that an address is shaped like an email. The
// partner allowlist is applied when the invitation is accepted.
func validateEmailLoosely(email string) error {
	email = strings.TrimSpace(email)
	if !strings.Contains(email, "@") {
		return errBadEmail
	}
	return nil
}

// validateInviteHandle checks the shape of a proposed handle for an
// invitation.
func validateInviteHandle(handle string) error {
	if strings.TrimSpace(handle) == "" {
		return errEmptyHandle
	}
	if len([]rune(handle)) > naming.MaxHandleRunes {
		return errHandleTooLong
	}
	return nil
}

type inviteError string

func (e inviteError) Error() string { return string(e) }

const (
	errBadEmail      inviteError = "email address is not well formed"
	errEmptyHandle   inviteError = "handle must not be empty"
	errHandleTooLong inviteError = "handle is too long"
)
