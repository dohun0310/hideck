package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRESTAPIConfigDefaultsOffAndPersistsWithoutOtherChanges(t *testing.T) {
	if (Config{}).RESTAPI.Enabled {
		t.Fatal("REST API keys must default off")
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("server:\n  port: 7575\nmcp:\n  enabled: true\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := UpdateRESTAPIInFile(path, RESTAPIConfig{Enabled: true}); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil || !loaded.RESTAPI.Enabled || !loaded.MCP.Enabled {
		t.Fatalf("state not restored from config: %+v %v", loaded, err)
	}
	if err := UpdateRESTAPIInFile(path, RESTAPIConfig{}); err != nil {
		t.Fatal(err)
	}
	loaded, err = Load(path)
	if err != nil || loaded.RESTAPI.Enabled || !loaded.MCP.Enabled {
		t.Fatalf("disable changed other settings: %+v %v", loaded, err)
	}
	if data, err := os.ReadFile(path); err != nil || !strings.Contains(string(data), "port: 7575") {
		t.Fatalf("config changed unexpectedly: %s %v", data, err)
	}
}
