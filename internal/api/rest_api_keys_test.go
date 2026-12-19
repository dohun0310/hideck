package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/yibaiba/hideck/internal/config"
	"github.com/yibaiba/hideck/internal/db"
	"github.com/yibaiba/hideck/internal/mcpserver"
	"gorm.io/gorm"
)

func TestRESTAPIKeyLifecycleAndSessionBoundary(t *testing.T) {
	s, _, configPath := twoFactorTestServer(t)
	database, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "credentials.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := database.AutoMigrate(&db.RESTAPIKey{}, &mcpserver.Token{}); err != nil {
		t.Fatal(err)
	}
	s.restAPIKeys = db.NewRESTAPIKeyStore(database)
	s.mcpTokens = mcpserver.NewTokens(db.NewMCPTokenStore(database))
	_, mcpSecret, err := s.mcpTokens.Create(t.Context(), "test MCP client")
	if err != nil {
		t.Fatal(err)
	}
	session, _, err := s.issueSessionToken()
	if err != nil {
		t.Fatal(err)
	}
	s.fullCfg = &config.Config{}
	router := s.newRouter()
	request := func(method, path, bearer, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if bearer != "" {
			r.Header.Set("Authorization", "Bearer "+bearer)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: status %d, want %d", method, strings.SplitN(path, "?", 2)[0], w.Code, want)
		}
		return w
	}

	request(http.MethodPost, "/api/api-keys", "", `{"name":"automation"}`, http.StatusUnauthorized)
	created := request(http.MethodPost, "/api/api-keys", session, `{"name":"  automation  "}`, http.StatusCreated)
	var payload struct {
		Key    db.RESTAPIKey `json:"key"`
		Secret string        `json:"secret"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &payload); err != nil || payload.Key.ID == "" || payload.Key.Name != "automation" || !strings.HasPrefix(payload.Secret, "hideck_api_") {
		t.Fatal("key creation did not return valid metadata and a one-time secret")
	}
	if created.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("key creation response can be cached")
	}
	var stored db.RESTAPIKey
	if err := database.First(&stored, "id = ?", payload.Key.ID).Error; err != nil || len(stored.Digest) != 64 || stored.Digest == payload.Secret {
		t.Fatal("stored key is not a digest")
	}
	listed := request(http.MethodGet, "/api/api-keys", session, "", http.StatusOK)
	if strings.Contains(listed.Body.String(), payload.Secret) || strings.Contains(listed.Body.String(), stored.Digest) {
		t.Fatal("key list disclosed secret material")
	}
	// Like MCP, REST API keys are off until enabled, while web sessions keep working.
	if s.restAPIEnabled() {
		t.Fatal("REST API keys must default off")
	}
	request(http.MethodGet, "/api/system/time", payload.Secret, "", http.StatusUnauthorized)
	request(http.MethodGet, "/api/system/time", session, "", http.StatusOK)
	if !strings.Contains(request(http.MethodGet, "/api/settings/rest-api", session, "", http.StatusOK).Body.String(), `"enabled":false`) {
		t.Fatal("settings do not report the disabled state")
	}
	request(http.MethodPut, "/api/settings/rest-api", session, `{}`, http.StatusBadRequest)
	request(http.MethodPut, "/api/settings/rest-api", session, `{"enabled":true}`, http.StatusOK)
	if data, err := os.ReadFile(configPath); err != nil || !strings.Contains(string(data), "rest_api:") || !strings.Contains(string(data), "enabled: true") || !strings.Contains(string(data), "username: admin") {
		t.Fatalf("toggle not persisted without other changes: %s %v", data, err)
	}

	// A new store (as after restarting the server) reads the same persisted keys.
	s.restAPIKeys = db.NewRESTAPIKeyStore(database)
	request(http.MethodGet, "/api/system/time", payload.Secret, "", http.StatusOK)
	request(http.MethodGet, "/api/settings/system", payload.Secret, "", http.StatusOK)
	request(http.MethodGet, "/api/settings/rest-api", payload.Secret, "", http.StatusUnauthorized)
	request(http.MethodPut, "/api/settings/rest-api", payload.Secret, `{"enabled":false}`, http.StatusUnauthorized)
	request(http.MethodGet, "/api/system/time", session, "", http.StatusOK)
	request(http.MethodGet, "/api/system/time", mcpSecret, "", http.StatusUnauthorized)
	request(http.MethodGet, "/api/system/time", "hideck_api_not-a-real-key", "", http.StatusUnauthorized)

	raw := gin.New()
	raw.GET("/api/system/time", s.restAuthMiddleware(), s.handleSystemTime)
	serve := func(r *http.Request) int {
		w := httptest.NewRecorder()
		raw.ServeHTTP(w, r)
		return w.Code
	}
	legacy := httptest.NewRequest(http.MethodGet, "/api/system/time", nil)
	legacy.Header.Set("X-API-Key", payload.Secret)
	if serve(legacy) != http.StatusUnauthorized {
		t.Fatal("the removed X-API-Key header is still accepted")
	}
	query := httptest.NewRequest(http.MethodGet, "/api/system/time", nil)
	params := query.URL.Query()
	params.Set("key", payload.Secret)
	query.URL.RawQuery = params.Encode()
	if serve(query) != http.StatusUnauthorized {
		t.Fatal("key in query string was accepted")
	}
	raw.POST("/api/rotateip", func(c *gin.Context) {
		if s.authorizeRotate(c, "", "", time.Now()) {
			c.Status(http.StatusNoContent)
		}
	})
	rotate := httptest.NewRequest(http.MethodPost, "/api/rotateip", nil)
	rotate.Header.Set("Authorization", "Bearer "+payload.Secret)
	if serve(rotate) != http.StatusNoContent {
		t.Fatal("REST key was rejected by IP rotation authorization")
	}
	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "/api/api-keys"}, {http.MethodPost, "/api/api-keys"},
		{http.MethodDelete, "/api/api-keys/" + payload.Key.ID}, {http.MethodDelete, "/api/api-keys/" + payload.Key.ID + "/record"},
		{http.MethodPost, "/api/settings/password"},
		{http.MethodPost, "/api/settings/two-factor/setup"}, {http.MethodPut, "/api/settings/disclaimer"},
		{http.MethodPost, "/api/mcp/tokens"}, {http.MethodPut, "/api/settings/mcp"},
		{http.MethodPost, "/api/system/uninstall"},
		{http.MethodPost, "/api/system/update/apply"},
	} {
		request(route.method, route.path, payload.Secret, `{}`, http.StatusUnauthorized)
	}

	// Revoking keeps the record, like MCP tokens, but the key stops working at once.
	request(http.MethodDelete, "/api/api-keys/"+payload.Key.ID, session, "", http.StatusNoContent)
	request(http.MethodGet, "/api/system/time", payload.Secret, "", http.StatusUnauthorized)
	var revoked struct {
		Keys []db.RESTAPIKey `json:"keys"`
	}
	if err := json.Unmarshal(request(http.MethodGet, "/api/api-keys", session, "", http.StatusOK).Body.Bytes(), &revoked); err != nil ||
		len(revoked.Keys) != 1 || revoked.Keys[0].ID != payload.Key.ID || revoked.Keys[0].RevokedAt == nil {
		t.Fatal("revoked key is not listed as revoked")
	}
	request(http.MethodDelete, "/api/api-keys/"+payload.Key.ID, session, "", http.StatusNotFound)

	// Deleting removes the record of a revoked key.
	request(http.MethodDelete, "/api/api-keys/"+payload.Key.ID+"/record", payload.Secret, "", http.StatusUnauthorized)
	request(http.MethodDelete, "/api/api-keys/"+payload.Key.ID+"/record", session, "", http.StatusNoContent)
	var remaining int64
	if err := database.Model(&db.RESTAPIKey{}).Where("id = ?", payload.Key.ID).Count(&remaining).Error; err != nil || remaining != 0 {
		t.Fatal("deleted key record still exists")
	}
	request(http.MethodDelete, "/api/api-keys/"+payload.Key.ID+"/record", session, "", http.StatusNotFound)

	// Deleting also works on an active key and stops it immediately.
	var active struct {
		Key    db.RESTAPIKey `json:"key"`
		Secret string        `json:"secret"`
	}
	if err := json.Unmarshal(request(http.MethodPost, "/api/api-keys", session, `{"name":"second"}`, http.StatusCreated).Body.Bytes(), &active); err != nil {
		t.Fatal(err)
	}
	request(http.MethodGet, "/api/system/time", active.Secret, "", http.StatusOK)
	request(http.MethodDelete, "/api/api-keys/"+active.Key.ID+"/record", session, "", http.StatusNoContent)
	request(http.MethodGet, "/api/system/time", active.Secret, "", http.StatusUnauthorized)
	if strings.Contains(request(http.MethodGet, "/api/api-keys", session, "", http.StatusOK).Body.String(), active.Key.ID) {
		t.Fatal("deleted key is still listed")
	}
	request(http.MethodGet, "/api/system/time", session, "", http.StatusOK)

	// Turning the API off stops every key at once without touching web sessions.
	var third struct {
		Secret string `json:"secret"`
	}
	if err := json.Unmarshal(request(http.MethodPost, "/api/api-keys", session, `{"name":"third"}`, http.StatusCreated).Body.Bytes(), &third); err != nil {
		t.Fatal(err)
	}
	request(http.MethodGet, "/api/system/time", third.Secret, "", http.StatusOK)
	request(http.MethodPut, "/api/settings/rest-api", session, `{"enabled":false}`, http.StatusOK)
	request(http.MethodGet, "/api/system/time", third.Secret, "", http.StatusUnauthorized)
	request(http.MethodGet, "/api/system/time", session, "", http.StatusOK)
	request(http.MethodGet, "/api/api-keys", session, "", http.StatusOK)
}
