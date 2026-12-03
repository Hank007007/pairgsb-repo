package service

import (
	"errors"
	"mime"
	"net/http"

	"boundarylatch/internal/store"
)

// Download serves stored blobs by key.
type Download struct {
	Blobs *store.Blobs
	Meta  *store.Meta
}

// ServeHTTP handles GET /download?tenant=...&key=...
func (d *Download) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	tenant := r.URL.Query().Get("tenant")
	key := r.URL.Query().Get("key")
	if tenant == "" || key == "" {
		http.Error(w, "missing tenant or key", http.StatusBadRequest)
		return
	}
	rec, err := d.Meta.Load(tenant, key)
	if err != nil {
		if errors.Is(err, store.ErrRecordNotFound) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		http.Error(w, "metadata failure", http.StatusInternalServerError)
		return
	}
	f, err := d.Blobs.Open(tenant, rec.Key)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	defer f.Close()
	contentType := rec.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition",
		mime.FormatMediaType("attachment", map[string]string{"filename": rec.Name}))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, rec.Name, rec.ModTime, f)
}
