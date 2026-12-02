package policy

import (
	"testing"
	"time"
)

func TestParseRolePolicyReadsCoreFields(t *testing.T) {
	raw := []byte(`
roles:
  db-readonly:
    backend: primary
    allowed_workloads:
      - db-readonly@ns
      - analytics@team-data
    max_ttl: 3600
    allow_renew: true
    max_leases_per_identity: 3
`)
	role, err := ParseRolePolicy(raw)
	if err != nil {
		t.Fatalf("ParseRolePolicy: %v", err)
	}
	if role.Name != "db-readonly" {
		t.Fatalf("Name = %q, want db-readonly", role.Name)
	}
	if role.Backend != "primary" {
		t.Fatalf("Backend = %q, want primary", role.Backend)
	}
	if role.MaxTTL != time.Hour {
		t.Fatalf("MaxTTL = %s, want 1h", role.MaxTTL)
	}
	if !role.AllowRenew {
		t.Fatal("AllowRenew = false, want true")
	}
	if role.MaxLeasesPerIdentity != 3 {
		t.Fatalf("MaxLeasesPerIdentity = %d, want 3", role.MaxLeasesPerIdentity)
	}
	if len(role.AllowedWorkloads) != 2 {
		t.Fatalf("AllowedWorkloads = %v, want 2 entries", role.AllowedWorkloads)
	}
	if role.Revision == "" {
		t.Fatal("Revision is empty, want a content digest")
	}
}

func TestParseRolePolicyDefaults(t *testing.T) {
	raw := []byte(`
roles:
  reporting:
    allowed_workloads:
      - reporting@ns
    max_ttl: 120
`)
	role, err := ParseRolePolicy(raw)
	if err != nil {
		t.Fatalf("ParseRolePolicy: %v", err)
	}
	if role.Backend != "primary" {
		t.Fatalf("Backend = %q, want default primary", role.Backend)
	}
	if role.AllowRenew {
		t.Fatal("AllowRenew = true, want default false")
	}
	if role.MaxLeasesPerIdentity != 0 {
		t.Fatalf("MaxLeasesPerIdentity = %d, want default 0", role.MaxLeasesPerIdentity)
	}
	if role.MaxTTL != 2*time.Minute {
		t.Fatalf("MaxTTL = %s, want 2m", role.MaxTTL)
	}
}

func TestLoadFilesAndSnapshot(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "roles.yaml", `
revision: "r1"
roles:
  db-readonly:
    allowed_workloads: [db-readonly@ns]
    max_ttl: 3600
    allow_renew: true
`)
	store := NewStore()
	if err := store.LoadDirectory(dir); err != nil {
		t.Fatalf("LoadDirectory: %v", err)
	}
	snap := store.Snapshot()
	if snap.Revision() != "r1" {
		t.Fatalf("Revision = %q, want r1", snap.Revision())
	}
	role, ok := snap.Role("db-readonly")
	if !ok {
		t.Fatal("role db-readonly missing")
	}
	if role.Revision != "r1" {
		t.Fatalf("role revision = %q, want r1", role.Revision)
	}
	if role.MaxTTL != time.Hour {
		t.Fatalf("MaxTTL = %s, want 1h", role.MaxTTL)
	}
	if _, ok := snap.Role("missing"); ok {
		t.Fatal("unexpected role found")
	}
}

func TestLoadDirectoryRejectsMalformedYAML(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "broken.yaml", "roles: [this is not a map")
	store := NewStore()
	if err := store.LoadDirectory(dir); err == nil {
		t.Fatal("LoadDirectory = nil, want parse error")
	}
}

func TestLoadDirectoryMergesDistinctRoles(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a.yaml", "roles:\n  dup:\n    max_ttl: 60\n")
	writeFile(t, dir, "b.yaml", "roles:\n  other:\n    max_ttl: 120\n")
	store := NewStore()
	if err := store.LoadDirectory(dir); err != nil {
		t.Fatalf("LoadDirectory: %v", err)
	}
	if got := store.Snapshot().Names(); len(got) != 2 {
		t.Fatalf("Names = %v, want the two distinct roles", got)
	}
}

func TestLoadDirectoryRejectsDuplicateRoleName(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a.yaml", "roles:\n  dup:\n    max_ttl: 60\n")
	writeFile(t, dir, "b.yaml", "roles:\n  dup:\n    max_ttl: 120\n")
	store := NewStore()
	if err := store.LoadDirectory(dir); err == nil {
		t.Fatal("LoadDirectory = nil, want duplicate-role error")
	}
}
