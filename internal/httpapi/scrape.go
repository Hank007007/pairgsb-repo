package httpapi

import (
	"mime"
	"net/http"
	"strconv"
	"strings"

	"exposieve/internal/exposition"
)

const (
	textContentType        = "text/plain; version=0.0.4; charset=utf-8"
	openMetricsContentType = "application/openmetrics-text; version=1.0.0; charset=utf-8"

	openMetricsMediaType = "application/openmetrics-text"
)

// NewMux returns an http.Handler serving the ingest and scrape endpoints.
func NewMux(api *API) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/ingest", api.HandleIngest)
	mux.HandleFunc("/metrics", api.HandleScrape)
	return mux
}

// HandleScrape renders the registry for one Prometheus scraper.
func (a *API) HandleScrape(w http.ResponseWriter, r *http.Request) {
	series := a.Registry.Series()
	body := exposition.RenderText(series)
	contentType := textContentType
	if wantsOpenMetrics(r.Header.Get("Accept")) {
		body = exposition.RenderOpenMetrics(series)
		contentType = openMetricsContentType
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusOK)
	w.Write(body)
}

// wantsOpenMetrics reports whether the Accept header asks for OpenMetrics.
// Any listed media type matching application/openmetrics-text after its
// parameters are stripped selects OpenMetrics; quality values are ignored.
func wantsOpenMetrics(accept string) bool {
	if accept == "" {
		return false
	}
	for _, part := range strings.Split(accept, ",") {
		mediaType, _, err := mime.ParseMediaType(strings.TrimSpace(part))
		if err != nil {
			continue
		}
		if mediaType == openMetricsMediaType {
			return true
		}
	}
	return false
}
