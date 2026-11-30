package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"exposieve/internal/registry"
)

func newTestAPI() (*API, *http.ServeMux) {
	api := New(registry.New(registry.NewQuota(1000)))
	return api, NewMux(api)
}

func push(t *testing.T, mux *http.ServeMux, batch map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(batch)
	if err != nil {
		t.Fatalf("marshal batch: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/ingest", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestIngestCounterThenScrape(t *testing.T) {
	_, mux := newTestAPI()

	rec := push(t, mux, map[string]any{
		"tenant": "payments",
		"samples": []map[string]any{{
			"name":      "orders_total",
			"type":      "counter",
			"help":      "orders accepted",
			"labels":    map[string]string{"region": "eu-west"},
			"value":     42,
			"timestamp": 1735689600123,
		}},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("ingest status = %d, body = %s", rec.Code, rec.Body.String())
	}

	scrape := httptest.NewRecorder()
	mux.ServeHTTP(scrape, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if scrape.Code != http.StatusOK {
		t.Fatalf("scrape status = %d", scrape.Code)
	}
	body := scrape.Body.String()
	if !strings.Contains(body, "orders_total{") || !strings.Contains(body, "} 42") {
		t.Fatalf("scrape body missing the pushed sample: %q", body)
	}
	if !strings.Contains(body, `tenant="payments"`) {
		t.Fatalf("scrape body missing the tenant label: %q", body)
	}
}
