package render

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRenderValues(t *testing.T) {
	tpl := "host={{ .host }}\nuser={{ .user }}\n"
	out, err := Render(tpl, map[string]string{"host": "db.internal", "user": "app"})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	want := "host=db.internal\nuser=app\n"
	if string(out) != want {
		t.Fatalf("Render = %q, want %q", out, want)
	}
}

func TestSwapWritesContent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.conf")

	if err := Swap(path, []byte("password=hunter2\n"), 0o600); err != nil {
		t.Fatalf("Swap: %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(got) != "password=hunter2\n" {
		t.Fatalf("content = %q", got)
	}
}

func TestInstallerInstallsTarget(t *testing.T) {
	dir := t.TempDir()
	inst := &Installer{Root: dir}
	target := Target{
		Name:     "db",
		Path:     filepath.Join(dir, "db.conf"),
		Template: "password={{ .password }}\n",
		Mode:     0o600,
	}
	if err := inst.Install(target, map[string]string{"password": "s3cret"}); err != nil {
		t.Fatalf("Install: %v", err)
	}
	got, err := os.ReadFile(target.Path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(got) != "password=s3cret\n" {
		t.Fatalf("content = %q", got)
	}
}
