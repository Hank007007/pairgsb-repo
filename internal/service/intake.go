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
	reader.SetLimits(multipart.Limits{
		MaxParts:    resolved.MaxParts,
		MaxPartSize: resolved.MaxPartSize,
		MaxTotal:    resolved.MaxTotal,
	})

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
			if isQuotaError(err) {
				http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "storage failure", http.StatusInternalServerError)
			return
		}
		contentType, err := sniffContentType(in.Blobs, tenant, key)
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
			ContentType: contentType,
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

func isQuotaError(err error) bool {
	return errors.Is(err, multipart.ErrTooManyParts) ||
		errors.Is(err, multipart.ErrPartTooLarge) ||
		errors.Is(err, multipart.ErrTotalTooLarge)
}

// sniffAllowList is the set of content types that may be stored and served
// on download; anything else is stored as application/octet-stream.
var sniffAllowList = map[string]bool{
	"text/plain":               true,
	"image/png":                true,
	"image/jpeg":               true,
	"image/gif":                true,
	"application/pdf":          true,
	"application/zip":          true,
	"application/octet-stream": true,
}

// sniffContentType determines the stored type of a blob from its bytes. The
// client-supplied part Content-Type is a hint only and is not used here.
func sniffContentType(blobs *store.Blobs, tenant, key string) (string, error) {
	f, err := blobs.Open(tenant, key)
	if err != nil {
		return "", err
	}
	defer f.Close()
	buf := make([]byte, 512)
	n, err := f.Read(buf)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	base, _, err := mime.ParseMediaType(http.DetectContentType(buf[:n]))
	if err != nil {
		return "application/octet-stream", nil
	}
	if sniffAllowList[base] {
		return base, nil
	}
	return "application/octet-stream", nil
}

func mapError(err error) string {
	switch {
	case isQuotaError(err),
		errors.Is(err, multipart.ErrUnsupportedCharset):
		return err.Error()
	default:
		return "malformed upload"
	}
}

func statusFor(err error) int {
	switch {
	case isQuotaError(err):
		return http.StatusRequestEntityTooLarge
	case errors.Is(err, multipart.ErrUnsupportedCharset):
		return http.StatusUnsupportedMediaType
	default:
		return http.StatusBadRequest
	}
}
