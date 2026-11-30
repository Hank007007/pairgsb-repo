package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"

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

	var batch IngestBatch
	if err := json.NewDecoder(r.Body).Decode(&batch); err != nil {
		writeError(w, http.StatusBadRequest, "malformed batch")
		return
	}
	if r.ContentLength > MaxBodyBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "batch too large")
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

	accepted := 0
	for _, s := range batch.Samples {
		if detail, err := validateSample(s); err != nil {
			if accepted > 0 {
				writeJSON(w, http.StatusOK, map[string]string{
					"status": "partial",
					"detail": detail,
				})
				return
			}
			writeError(w, http.StatusBadRequest, detail)
			return
		}
		if _, err := a.Registry.Add(batch.Tenant, []model.Sample{s}); err != nil {
			writeError(w, http.StatusTooManyRequests, "quota exceeded")
			return
		}
		accepted++
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"accepted": accepted,
		"tenant":   batch.Tenant,
	})
}

func validateSample(s model.Sample) (string, error) {
	if err := model.ValidateMetricName(s.Name); err != nil {
		return fmt.Sprintf("batch rejected: %v %q", err, s.Name), err
	}
	for _, l := range s.Labels {
		if err := model.ValidateLabelName(l.Name); err != nil {
			return fmt.Sprintf("batch rejected: %v %q", err, l.Name), err
		}
		if err := model.ValidateLabelValue(l.Value); err != nil {
			return fmt.Sprintf("batch rejected: %v %q", err, l.Value), err
		}
	}
	return "", nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
