package httpapi

import (
	"net/http"
	"strconv"

	"exposieve/internal/exposition"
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
	body := exposition.RenderText(a.Registry.Series())
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusOK)
	w.Write(body)
}
