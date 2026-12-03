// Command identd serves the account identity API.
package main

import (
	"flag"
	"log"
	"net/http"
	"strings"

	"foldlatch.example/ident/internal/httpapi"
	"foldlatch.example/ident/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	dataPath := flag.String("data", "", "optional path to the account index file")
	partners := flag.String("partners", "partner.com,example.org", "comma-separated partner domains")
	flag.Parse()

	var st *store.Store
	if *dataPath != "" {
		loaded, err := store.LoadFile(*dataPath)
		if err != nil {
			log.Fatal(err)
		}
		st = loaded
	} else {
		st = store.New()
	}

	srv := &httpapi.Server{Store: st, Partners: splitList(*partners)}
	log.Printf("identd listening on %s", *addr)
	if err := http.ListenAndServe(*addr, srv.Mux()); err != nil {
		log.Fatal(err)
	}
}

func splitList(s string) []string {
	parts := strings.Split(s, ",")
	out := parts[:0]
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
