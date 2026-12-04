package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"filterfork-mediacmd/internal/render"
)

func newTestServer() *server {
	return &server{
		outRoot: "out",
		cache:   render.NewCache(),
		timeout: time.Second,
	}
}

func postThumbnail(t *testing.T, srv *server, body string) (int, response) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/thumbnail", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	srv.handleThumbnail(rec, req)

	var got response
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("response body %q is not JSON: %v", rec.Body.String(), err)
	}
	return rec.Code, got
}

func TestThumbnailRejectsInvalidRequestsWith400(t *testing.T) {
	srv := newTestServer()
	bodies := []string{
		`{"source_key":"uploads/clip.mov","preset":"nope","format":"mp4","resolution":"1280x720"}`,
		`{"source_key":"uploads/clip.mov","preset":"standard","format":"gif","resolution":"1280x720"}`,
		`{"source_key":"uploads/clip.mov","preset":"standard","format":"mp4","resolution":"abc"}`,
		`{"source_key":"uploads/clip.mov","preset":"standard","format":"mp4","resolution":"1920x1080x2"}`,
		`{"source_key":"uploads/clip.mov","preset":"standard","format":"mp4","resolution":"1280x720","bitrate":"8Mbit"}`,
		`{"source_key":"uploads/clip.mov","preset":"standard","format":"mp4","resolution":"1280x720","watermark":"a,b'c"}`,
		`{"source_key":"../output/x.mov","preset":"standard","format":"mp4","resolution":"1280x720"}`,
	}
	for _, body := range bodies {
		status, got := postThumbnail(t, srv, body)
		if status != http.StatusBadRequest {
			t.Errorf("body %s: status = %d, want 400", body, status)
		}
		if got.Error == "" {
			t.Errorf("body %s: missing error message", body)
		}
	}
}

func TestThumbnailRejectsMalformedJSONWith400(t *testing.T) {
	srv := newTestServer()
	status, got := postThumbnail(t, srv, "{not json")
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", status)
	}
	if !strings.Contains(got.Error, "invalid request body") {
		t.Fatalf("error = %q, want an invalid request body message", got.Error)
	}
}
