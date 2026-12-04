package httpapi

import (
	"net/http"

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
	email, err := naming.ParseEmail(req.Email)
	if err != nil {
		return http.StatusUnprocessableEntity, errorBody{Error: "invalid", Detail: err.Error()}
	}
	if err := naming.ValidateEmailDomain(email.Domain, partners); err != nil {
		return http.StatusUnprocessableEntity, errorBody{Error: "domain_not_allowed", Detail: err.Error()}
	}

	handle := ""
	if req.Handle != "" {
		if err := naming.ValidateHandle(req.Handle); err != nil {
			return http.StatusUnprocessableEntity, errorBody{Error: "invalid", Detail: err.Error()}
		}
		if naming.IsReserved(req.Handle) {
			return http.StatusUnprocessableEntity, errorBody{Error: "reserved", Detail: "handle is reserved"}
		}
		handle = naming.NormalizeHandle(req.Handle)
	}

	inv := s.Store.AddInvite(&store.Invite{
		Email:      email.String(),
		Normalized: email.String(),
		Handle:     handle,
	})
	return http.StatusCreated, inviteResponse{
		ID:     inv.ID,
		Email:  inv.Normalized,
		Handle: inv.Handle,
		Status: inv.Status,
	}
}
