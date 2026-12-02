// Command aclwarden answers permission questions for a small in-memory tree.
//
// It is a thin wrapper around internal/gateway, useful for exercising the
// decision layer by hand:
//
//	aclwarden -acl /tmp/root.acl -uid 1000 -gid 1000 -groups 27 -path / -want r-x
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"aclwarden/internal/acl"
	"aclwarden/internal/gateway"
	"aclwarden/internal/tree"
)

func main() {
	aclPath := flag.String("acl", "", "path to a text file holding the root ACL")
	uid := flag.Uint("uid", 0, "caller uid")
	gid := flag.Uint("gid", 0, "caller primary gid")
	groups := flag.String("groups", "", "comma-separated supplementary gids")
	user := flag.String("user", "", "caller login name")
	path := flag.String("path", "/", "path to evaluate")
	want := flag.String("want", "r--", "requested permission bits (e.g. rwx)")
	flag.Parse()

	if *aclPath == "" {
		fmt.Fprintln(os.Stderr, "aclwarden: -acl is required")
		os.Exit(2)
	}
	text, err := os.ReadFile(*aclPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "aclwarden: %v\n", err)
		os.Exit(1)
	}
	rootACL, err := acl.Parse(string(text))
	if err != nil {
		fmt.Fprintf(os.Stderr, "aclwarden: %v\n", err)
		os.Exit(1)
	}
	wantPerm, err := acl.ParsePerm(*want)
	if err != nil {
		fmt.Fprintf(os.Stderr, "aclwarden: %v\n", err)
		os.Exit(2)
	}

	cred := acl.Cred{
		UID:    uint32(*uid),
		GID:    uint32(*gid),
		User:   *user,
		Groups: parseGroups(*groups),
	}
	root := tree.NewDir(1, "/", 0, 0, rootACL, nil)
	h := gateway.NewHandler(root)

	dec := h.Handle(gateway.Request{Cred: cred, Path: *path, Want: wantPerm})
	fmt.Printf("path=%s uid=%d gid=%d groups=%v want=%s allowed=%t reason=%s\n",
		*path, cred.UID, cred.GID, cred.Groups, wantPerm, dec.Allowed, dec.Reason)
	if !dec.Allowed {
		os.Exit(1)
	}
}

func parseGroups(s string) []uint32 {
	if s == "" {
		return nil
	}
	var out []uint32
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		var g uint32
		if _, err := fmt.Sscanf(part, "%d", &g); err == nil {
			out = append(out, g)
		}
	}
	return out
}
