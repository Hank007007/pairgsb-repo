package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"foldlatch.example/ident/internal/naming"
	"foldlatch.example/ident/internal/store"
)

type registerResponse struct {
	Handle  string `json:"handle"`
	Key     string `json:"key"`
	Display string `json:"display_name"`
}

// Register implements handle registration.
func (s *Server) Register(req registerRequest, partners []string) (int, any) {
	handle := req.Handle
	if err := naming.ValidateHandle(handle); err != nil {
		return http.StatusUnprocessableEntity, errorBody{Error: "invalid", Detail: err.Error()}
	}
	if naming.IsReserved(handle) {
		return http.StatusUnprocessableEntity, errorBody{Error: "reserved", Detail: "handle is reserved"}
	}

	local, domain, err := splitEmail(req.Email)
	if err != nil {
		return http.StatusUnprocessableEntity, errorBody{Error: "invalid", Detail: err.Error()}
	}
	if err := naming.ValidateEmailDomain(domain, partners); err != nil {
		return http.StatusUnprocessableEntity, errorBody{Error: "domain_not_allowed", Detail: err.Error()}
	}

	acc := &store.Account{
		Key:         naming.LookupKey(handle, naming.AccountDomain),
		Local:       handle,
		Domain:      naming.AccountDomain,
		Handle:      naming.NormalizeHandle(handle),
		DisplayName: req.DisplayName,
		Email:       local + "@" + naming.CanonicalDomain(domain),
	}
	if err := s.Store.Put(acc); err != nil {
		if errors.Is(err, store.ErrExists) {
			return http.StatusConflict, errorBody{Error: "conflict", Detail: "handle is already taken"}
		}
		return http.StatusInternalServerError, errorBody{Error: "internal", Detail: "could not store account"}
	}
	if err := s.Store.Save(); err != nil {
		return http.StatusInternalServerError, errorBody{Error: "internal", Detail: "could not persist account"}
	}
	return http.StatusCreated, registerResponse{
		Handle:  acc.Handle,
		Key:     acc.Key,
		Display: acc.DisplayName,
	}
}

// splitEmail splits an address into local part and domain.
func splitEmail(email string) (string, string, error) {
	if strings.Count(email, "@") != 1 {
		return "", "", errors.New("email must contain exactly one @")
	}
	local, domain, _ := strings.Cut(email, "@")
	if local == "" {
		return "", "", errors.New("email local part must not be empty")
	}
	if domain == "" {
		return "", "", errors.New("email domain must not be empty")
	}
	return local, domain, nil
}
