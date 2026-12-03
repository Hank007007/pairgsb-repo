package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os/exec"
	"time"

	"filterfork-mediacmd/internal/profile"
	"filterfork-mediacmd/internal/render"
)

type server struct {
	outRoot string
	cache   *render.Cache
	timeout time.Duration
}

type response struct {
	Output string `json:"output,omitempty"`
	Error  string `json:"error,omitempty"`
}

func (s *server) writeJSON(w http.ResponseWriter, status int, body response) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("write response: %v", err)
	}
}

func (s *server) handleThumbnail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeJSON(w, http.StatusMethodNotAllowed, response{Error: "method not allowed"})
		return
	}

	var req profile.Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeJSON(w, http.StatusBadRequest, response{Error: "invalid request body"})
		return
	}

	if err := profile.ValidateProfile(req); err != nil {
		s.writeJSON(w, http.StatusBadRequest, response{Error: err.Error()})
		return
	}

	outPath, err := render.OutputPath(s.outRoot, req.SourceKey, req.Format)
	if err != nil {
		s.writeJSON(w, http.StatusBadRequest, response{Error: err.Error()})
		return
	}

	key := render.DedupeKey(req)
	if cached, ok := s.cache.Get(key); ok {
		s.writeJSON(w, http.StatusOK, response{Output: cached})
		return
	}

	argv := render.BuildThumbnailArgv(req, outPath)

	ctx, cancel := context.WithTimeout(r.Context(), s.timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	if output, err := cmd.CombinedOutput(); err != nil {
		log.Printf("thumbnail command failed: %v: %s", err, output)
		s.writeJSON(w, http.StatusBadGateway, response{Error: "thumbnail render failed"})
		return
	}

	s.cache.Put(key, outPath)
	s.writeJSON(w, http.StatusOK, response{Output: outPath})
}

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	outRoot := flag.String("out", "output", "output root directory")
	timeout := flag.Duration("timeout", 30*time.Second, "per-request render timeout")
	flag.Parse()

	srv := &server{
		outRoot: *outRoot,
		cache:   render.NewCache(),
		timeout: *timeout,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/thumbnail", srv.handleThumbnail)

	log.Printf("listening on %s", *addr)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatal(err)
	}
}
