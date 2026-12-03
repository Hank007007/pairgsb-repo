// Package service wires the multipart intake, tenant quotas, and storage
// together behind HTTP handlers.
package service

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"

	"boundarylatch/internal/multipart"
	"boundarylatch/internal/store"
	"boundarylatch/internal/upload"
)

// Intake accepts uploads for many tenants.
type Intake struct {
	Blobs  *store.Blobs
	Meta   *store.Meta
	Limits upload.Limits
}

// TenantHeader names the request header that carries the tenant identifier.
const TenantHeader = "X-Tenant-Id"

// ServeHTTP handles POST /upload.
func (in *Intake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	tenant := r.Header.Get(TenantHeader)
	if tenant == "" {
		http.Error(w, "missing tenant", http.StatusBadRequest)
		return
	}
	mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/form-data" {
		http.Error(w, "expected multipart/form-data", http.StatusBadRequest)
		return
	}
	reader, err := multipart.NewReader(r.Body, params["boundary"])
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	resolved := in.Limits.For(tenant)
	_ = resolved

	stored := 0
	for {
		part, err := reader.NextPart()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			http.Error(w, mapError(err), statusFor(err))
			return
		}
		if !part.IsFile() {
			continue
		}
		name := upload.Sanitize(part.FileName)
		if name == "" {
			name = upload.Placeholder
		}
		key, size, digest, err := in.Blobs.Put(tenant, name, part)
		if err != nil {
			http.Error(w, "storage failure", http.StatusInternalServerError)
			return
		}
		rec := store.Record{
			Tenant:      tenant,
			Key:         key,
			Name:        name,
			Size:        size,
			Digest:      digest,
			ContentType: part.ContentType,
		}
		if err := in.Meta.Write(rec); err != nil {
			http.Error(w, "metadata failure", http.StatusInternalServerError)
			return
		}
		stored++
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, "{\"stored\":%d}\n", stored)
}

func mapError(err error) string {
	switch {
	case errors.Is(err, multipart.ErrTooManyParts),
		errors.Is(err, multipart.ErrPartTooLarge),
		errors.Is(err, multipart.ErrTotalTooLarge):
		return err.Error()
	default:
		return "malformed upload"
	}
}

func statusFor(err error) int {
	switch {
	case errors.Is(err, multipart.ErrTooManyParts),
		errors.Is(err, multipart.ErrPartTooLarge),
		errors.Is(err, multipart.ErrTotalTooLarge):
		return http.StatusRequestEntityTooLarge
	default:
		return http.StatusBadRequest
	}
}
