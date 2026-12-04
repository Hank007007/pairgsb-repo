package proxy

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"

	"proxident/internal/identity"
)

// Header names written to the downstream application. These are a deployment
// contract with the upstream side and must not be renamed.
const (
	HeaderXFCC       = "x-forwarded-client-cert"
	HeaderIdentity   = "x-proxident-identity"
	HeaderUser       = "x-proxident-user"
	HeaderClientHint = "x-client-id"
)

// Forwarder proxies allowed requests to the local application.
type Forwarder struct {
	proxy *httputil.ReverseProxy
}

// NewForwarder builds a Forwarder that sends requests to target.
func NewForwarder(target *url.URL) *Forwarder {
	rp := httputil.NewSingleHostReverseProxy(target)
	return &Forwarder{proxy: rp}
}

// ServeHTTP writes the identity headers for ident and forwards r upstream.
func (f *Forwarder) ServeHTTP(w http.ResponseWriter, r *http.Request, ident identity.Identity) {
	writeIdentity(r, ident)
	f.proxy.ServeHTTP(w, r)
}

// XFCCValue renders the downstream identity header value for ident.
func XFCCValue(ident identity.Identity) string {
	return fmt.Sprintf("By=%s", ident.Workload)
}

func writeIdentity(r *http.Request, ident identity.Identity) {
	r.Header.Add(HeaderXFCC, XFCCValue(ident))
	r.Header.Set(HeaderIdentity, ident.Workload)
	if ident.User != "" {
		r.Header.Set(HeaderUser, ident.User)
	}
}
