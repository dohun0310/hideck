package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureDefaultFileCreatesLoadableConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.yaml")

	created, password, err := EnsureDefaultFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !created || len(password) != generatedPasswordLength {
		t.Fatalf("created=%v password length=%d", created, len(password))
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, want 0600", info.Mode().Perm())
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Web.Password != password || cfg.Web.Username != "admin" {
		t.Fatalf("web credentials not loaded: %+v", cfg.Web)
	}
	if cfg.Server.Port != ":7575" || cfg.Server.HTTPSEnabled {
		t.Fatalf("server = %+v", cfg.Server)
	}
}

func TestEnsureDefaultFileKeepsExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	const original = "server:\n  port: 9000\n"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}

	created, password, err := EnsureDefaultFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if created || password != "" {
		t.Fatalf("created=%v password=%q", created, password)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != original {
		t.Fatalf("file changed: %q", data)
	}
}

func TestEnsureDefaultFileReportsUnwritableParent(t *testing.T) {
	parent := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(parent, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err := EnsureDefaultFile(filepath.Join(parent, "config.yaml"))
	if err == nil {
		t.Fatal("expected an error when the parent path is a file")
	}
}
