package service

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"boundarylatch/internal/store"
	"boundarylatch/internal/upload"
)

func newServer(t *testing.T) (*Intake, *Download, string) {
	t.Helper()
	blobRoot := t.TempDir()
	metaRoot := t.TempDir()
	blobs := &store.Blobs{Root: blobRoot}
	meta := &store.Meta{Root: metaRoot}
	intake := &Intake{Blobs: blobs, Meta: meta, Limits: upload.Limits{}}
	download := &Download{Blobs: blobs, Meta: meta}
	return intake, download, blobRoot
}

func multipartBody(t *testing.T, fields map[string]string, files map[string]string) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range fields {
		if err := w.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	for name, content := range files {
		fw, err := w.CreateFormFile("file", name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(fw, content); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return &buf, w.Boundary()
}

func uploadRequest(t *testing.T, body *bytes.Buffer, boundary, tenant string) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/upload", body)
	req.Header.Set("Content-Type", "multipart/form-data; boundary="+boundary)
	req.Header.Set(TenantHeader, tenant)
	return req
}

func TestUploadStoresFileAndMetadata(t *testing.T) {
	intake, download, blobRoot := newServer(t)
	body, boundary := multipartBody(t, map[string]string{"note": "hi"}, map[string]string{"a.txt": "hello"})
	rec := httptest.NewRecorder()
	intake.ServeHTTP(rec, uploadRequest(t, body, boundary, "acme"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	data, err := os.ReadFile(filepath.Join(blobRoot, "acme", "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "hello" {
		t.Fatalf("data = %q", data)
	}

	dl := httptest.NewRecorder()
	download.ServeHTTP(dl, httptest.NewRequest(http.MethodGet,
		"/download?tenant=acme&key=acme/a.txt", nil))
	if dl.Code != http.StatusOK {
		t.Fatalf("download status = %d", dl.Code)
	}
	if got := dl.Body.String(); got != "hello" {
		t.Fatalf("download body = %q", got)
	}
}

func TestUploadRequiresTenant(t *testing.T) {
	intake, _, _ := newServer(t)
	body, boundary := multipartBody(t, nil, map[string]string{"a.txt": "x"})
	req := uploadRequest(t, body, boundary, "")
	rec := httptest.NewRecorder()
	intake.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestDownloadMissing(t *testing.T) {
	_, download, _ := newServer(t)
	rec := httptest.NewRecorder()
	download.ServeHTTP(rec, httptest.NewRequest(http.MethodGet,
		"/download?tenant=acme&key=acme/none.txt", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestUploadSeparatesTenants(t *testing.T) {
	intake, _, blobRoot := newServer(t)
	for _, tenant := range []string{"alpha", "beta"} {
		body, boundary := multipartBody(t, nil, map[string]string{"a.txt": tenant})
		rec := httptest.NewRecorder()
		intake.ServeHTTP(rec, uploadRequest(t, body, boundary, tenant))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status = %d", tenant, rec.Code)
		}
	}
	for _, tenant := range []string{"alpha", "beta"} {
		data, err := os.ReadFile(filepath.Join(blobRoot, tenant, "a.txt"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), tenant) {
			t.Fatalf("%s: data = %q", tenant, data)
		}
	}
}
