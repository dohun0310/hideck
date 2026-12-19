package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/yibaiba/hideck/internal/db"
	"github.com/yibaiba/hideck/internal/mcpserver"
	"gorm.io/gorm"
)

func TestRESTAPIKeyLifecycleAndSessionBoundary(t *testing.T) {
	s, _, _ := twoFactorTestServer(t)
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
	router := s.newRouter()
	request := func(method, path, token, key, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		if key != "" {
			r.Header.Set("X-API-Key", key)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: status %d, want %d", method, strings.SplitN(path, "?", 2)[0], w.Code, want)
		}
		return w
	}

	request(http.MethodPost, "/api/api-keys", "", "", `{"name":"automation"}`, http.StatusUnauthorized)
	created := request(http.MethodPost, "/api/api-keys", session, "", `{"name":"  automation  "}`, http.StatusCreated)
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
	listed := request(http.MethodGet, "/api/api-keys", session, "", "", http.StatusOK)
	if strings.Contains(listed.Body.String(), payload.Secret) || strings.Contains(listed.Body.String(), stored.Digest) {
		t.Fatal("key list disclosed secret material")
	}
	// A new store (as after restarting the server) reads the same persisted keys.
	s.restAPIKeys = db.NewRESTAPIKeyStore(database)
	request(http.MethodGet, "/api/system/time", "", payload.Secret, "", http.StatusOK)
	request(http.MethodGet, "/api/settings/system", "", payload.Secret, "", http.StatusOK)
	request(http.MethodPut, "/api/settings/system", "", payload.Secret, `{}`, http.StatusServiceUnavailable)
	request(http.MethodGet, "/api/system/time", session, "", "", http.StatusOK)
	request(http.MethodGet, "/api/system/time", payload.Secret, "", "", http.StatusUnauthorized)
	request(http.MethodGet, "/api/system/time", "", mcpSecret, "", http.StatusUnauthorized)
	request(http.MethodGet, "/api/system/time", "", session, "", http.StatusUnauthorized)
	query := httptest.NewRequest(http.MethodGet, "/api/system/time", nil)
	params := query.URL.Query()
	params.Set("key", payload.Secret)
	query.URL.RawQuery = params.Encode()
	withoutAccessLog := gin.New()
	withoutAccessLog.GET("/api/system/time", s.restAuthMiddleware(), s.handleSystemTime)
	writer := httptest.NewRecorder()
	withoutAccessLog.ServeHTTP(writer, query)
	if writer.Code != http.StatusUnauthorized {
		t.Fatal("key in query string was accepted")
	}
	duplicate := httptest.NewRequest(http.MethodGet, "/api/system/time", nil)
	duplicate.Header.Add(restAPIKeyHeader, payload.Secret)
	duplicate.Header.Add(restAPIKeyHeader, payload.Secret)
	writer = httptest.NewRecorder()
	withoutAccessLog.ServeHTTP(writer, duplicate)
	if writer.Code != http.StatusUnauthorized {
		t.Fatal("duplicate key headers were accepted")
	}
	withoutAccessLog.POST("/api/rotateip", func(c *gin.Context) {
		if s.authorizeRotate(c, "", "", time.Now()) {
			c.Status(http.StatusNoContent)
		}
	})
	rotate := httptest.NewRequest(http.MethodPost, "/api/rotateip", nil)
	rotate.Header.Set(restAPIKeyHeader, payload.Secret)
	writer = httptest.NewRecorder()
	withoutAccessLog.ServeHTTP(writer, rotate)
	if writer.Code != http.StatusNoContent {
		t.Fatal("REST key was rejected by IP rotation authorization")
	}
	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "/api/api-keys"}, {http.MethodPost, "/api/api-keys"},
		{http.MethodDelete, "/api/api-keys/" + payload.Key.ID}, {http.MethodPost, "/api/settings/password"},
		{http.MethodPost, "/api/settings/two-factor/setup"}, {http.MethodPut, "/api/settings/disclaimer"},
		{http.MethodPost, "/api/mcp/tokens"}, {http.MethodPut, "/api/settings/mcp"},
		{http.MethodPost, "/api/system/uninstall"},
		{http.MethodPost, "/api/system/update/apply"},
	} {
		request(route.method, route.path, "", payload.Secret, `{}`, http.StatusUnauthorized)
	}
	request(http.MethodDelete, "/api/api-keys/"+payload.Key.ID, session, "", "", http.StatusNoContent)
	request(http.MethodGet, "/api/system/time", "", payload.Secret, "", http.StatusUnauthorized)
	request(http.MethodGet, "/api/system/time", session, "", "", http.StatusOK)
	request(http.MethodDelete, "/api/api-keys/"+payload.Key.ID, session, "", "", http.StatusNotFound)
}
