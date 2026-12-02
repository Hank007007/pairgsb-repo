package gateway

import (
	"errors"
	"fmt"
	"sync"

	"aclwarden/internal/acl"
	"aclwarden/internal/tree"
)

// ErrNotFound is returned when a request names a path that does not exist.
var ErrNotFound = errors.New("gateway: path not found")

// Request is one permission question from a front end.
type Request struct {
	Cred acl.Cred
	Path string
	Want acl.Perm
}

// Decision is the answer to a Request.
type Decision struct {
	Allowed bool
	Reason  string
}

// Handler serves permission questions against a tree, caching decisions.
type Handler struct {
	root  *tree.Node
	mu    sync.Mutex
	cache map[string]bool
}

// NewHandler returns a Handler rooted at root.
func NewHandler(root *tree.Node) *Handler {
	return &Handler{root: root, cache: map[string]bool{}}
}

// Handle answers req.
func (h *Handler) Handle(req Request) Decision {
	node, _ := h.root.Lookup(req.Path)
	if node == nil {
		return Decision{Allowed: false, Reason: "path not found"}
	}
	key := decisionKey(node, req.Want)

	h.mu.Lock()
	allowed, hit := h.cache[key]
	h.mu.Unlock()
	if hit {
		return Decision{Allowed: allowed, Reason: "cached"}
	}

	allowed = h.authorize(req, node)

	h.mu.Lock()
	h.cache[key] = allowed
	h.mu.Unlock()

	if allowed {
		return Decision{Allowed: true, Reason: "permitted"}
	}
	return Decision{Allowed: false, Reason: "permission denied"}
}

// authorize evaluates req against node.
func (h *Handler) authorize(req Request, node *tree.Node) bool {
	p := acl.Check(req.Cred, node.ACL, node.UID, node.GID)
	return p.Has(req.Want)
}

// decisionKey derives the cache key for a decision.
func decisionKey(node *tree.Node, want acl.Perm) string {
	return fmt.Sprintf("%d:%d", node.ID, uint8(want))
}

// Invalidate drops every cached decision for the node with the given id.
func (h *Handler) Invalidate(nodeID uint64) {
	prefix := fmt.Sprintf("%d:", nodeID)
	h.mu.Lock()
	defer h.mu.Unlock()
	for k := range h.cache {
		if len(k) >= len(prefix) && k[:len(prefix)] == prefix {
			delete(h.cache, k)
		}
	}
}

// CacheLen reports the number of cached decisions, for diagnostics.
func (h *Handler) CacheLen() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.cache)
}
