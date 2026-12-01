package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"unicode/utf8"

	"exposieve/internal/model"
	"exposieve/internal/registry"
)

// MaxBodyBytes is the largest request body accepted by the ingest endpoint.
const MaxBodyBytes = 1 << 20

// IngestBatch is the JSON document accepted by POST /v1/ingest.
type IngestBatch struct {
	Tenant  string         `json:"tenant"`
	Samples []model.Sample `json:"samples"`
}

// API wires the endpoints to a registry.
type API struct {
	Registry *registry.Registry
}

// New returns an API backed by reg.
func New(reg *registry.Registry) *API {
	return &API{Registry: reg}
}

// HandleIngest accepts a batch of samples from one tenant.
func (a *API) HandleIngest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	// Size is decided before any decoding: a declared Content-Length over the
	// limit never reads the body, and chunked bodies are read through a capped
	// reader that stops at the limit instead of buffering everything first.
	if r.ContentLength > MaxBodyBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "batch too large")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "batch too large")
			return
		}
		writeError(w, http.StatusBadRequest, "malformed batch")
		return
	}
	// encoding/json silently replaces invalid UTF-8 with U+FFFD, so the byte
	// validity of label values must be enforced before decoding.
	if !utf8.Valid(raw) {
		writeError(w, http.StatusBadRequest, "malformed batch: invalid UTF-8")
		return
	}

	var batch IngestBatch
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&batch); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "batch too large")
			return
		}
		writeError(w, http.StatusBadRequest, "malformed batch")
		return
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, "malformed batch")
		return
	}
	if batch.Tenant == "" {
		writeError(w, http.StatusBadRequest, "tenant is required")
		return
	}
	if len(batch.Samples) == 0 {
		writeError(w, http.StatusBadRequest, "samples is required")
		return
	}

	// Validate the whole batch before touching the registry. Error messages
	// name the failing check and the sample index, never the input itself.
	for i, s := range batch.Samples {
		if err := model.ValidateSample(s); err != nil {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("sample %d rejected: %v", i, err))
			return
		}
		if s.Timestamp == 0 {
			batch.Samples[i].Timestamp = a.Registry.NowMillis()
		}
	}

	if _, err := a.Registry.Add(batch.Tenant, batch.Samples); err != nil {
		writeError(w, http.StatusTooManyRequests, "quota exceeded")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"accepted": len(batch.Samples),
		"tenant":   batch.Tenant,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
