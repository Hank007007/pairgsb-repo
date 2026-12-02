package gateway

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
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
	node, ancestors := h.root.Lookup(req.Path)
	if node == nil {
		return Decision{Allowed: false, Reason: "path not found"}
	}
	key := decisionKey(node, ancestors, req)

	h.mu.Lock()
	h.invalidateOldVersionsLocked(node.ID, node.Version)
	allowed, hit := h.cache[key]
	h.mu.Unlock()
	if hit {
		return Decision{Allowed: allowed, Reason: "cached"}
	}

	allowed = h.authorize(req, node, ancestors)

	h.mu.Lock()
	h.cache[key] = allowed
	h.mu.Unlock()

	if allowed {
		return Decision{Allowed: true, Reason: "permitted"}
	}
	return Decision{Allowed: false, Reason: "permission denied"}
}

// authorize evaluates req against node.
func (h *Handler) authorize(req Request, node *tree.Node, ancestors []*tree.Node) bool {
	for _, dir := range ancestors {
		p := acl.CheckWithGroups(req.Cred, dir.ACL, dir.UID, dir.GID)
		if !p.Has(acl.Exec) {
			return false
		}
	}

	p := acl.CheckWithGroups(req.Cred, node.ACL, node.UID, node.GID)
	return p.Has(req.Want)
}

// decisionKey derives the cache key for a decision.
func decisionKey(node *tree.Node, ancestors []*tree.Node, req Request) string {
	gids := make([]uint32, 0, len(req.Cred.Groups)+1)
	gids = append(gids, req.Cred.GID)
	gids = append(gids, req.Cred.Groups...)
	sort.Slice(gids, func(i, j int) bool { return gids[i] < gids[j] })

	names := append([]string(nil), req.Cred.GroupNames...)
	sort.Strings(names)

	key := fmt.Sprintf("%d:%d:%d:%d:%d:%s:%q:%d:%q",
		node.ID, node.Version, node.UID, node.GID, req.Cred.UID, gidList(gids),
		req.Cred.User, uint8(req.Want), strings.Join(names, "\x00"))
	for _, dir := range ancestors {
		key += fmt.Sprintf("|%d:%d:%d:%d", dir.ID, dir.Version, dir.UID, dir.GID)
	}
	return key
}

func gidList(gids []uint32) string {
	parts := make([]string, len(gids))
	for i, g := range gids {
		parts[i] = strconv.FormatUint(uint64(g), 10)
	}
	return strings.Join(parts, ",")
}

// invalidateOldVersionsLocked drops decisions cached for earlier versions of
// the node whose current version is version.
func (h *Handler) invalidateOldVersionsLocked(nodeID, version uint64) {
	current := fmt.Sprintf("%d:%d:", nodeID, version)
	prefix := fmt.Sprintf("%d:", nodeID)
	for k := range h.cache {
		if strings.HasPrefix(k, prefix) && !strings.HasPrefix(k, current) {
			delete(h.cache, k)
		}
	}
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
