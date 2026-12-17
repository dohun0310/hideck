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
	"github.com/yibaiba/hideck/internal/config"
	"github.com/yibaiba/hideck/internal/totp"
)

func twoFactorTestServer(t *testing.T) (*Server, http.Handler, string) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	configPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(configPath, []byte("web:\n  username: admin\n  password: correct-horse-battery\nserver:\n  port: \"7575\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := &Server{
		auth:          config.WebConfig{Username: "admin", Password: "correct-horse-battery", PasswordSource: config.WebPasswordSourceConfigFile},
		configPath:    configPath,
		loginAttempts: make(map[string]loginAttempt),
	}
	return s, s.newRouter(), configPath
}

func postJSON(t *testing.T, router http.Handler, path, token, body string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.RemoteAddr = "192.0.2.10:1234"
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	payload := map[string]any{}
	_ = json.Unmarshal(recorder.Body.Bytes(), &payload)
	return recorder, payload
}

func currentCode(t *testing.T, secret string, offset int64) string {
	t.Helper()
	code, err := totp.Code(secret, totp.Step(time.Now())+offset)
	if err != nil {
		t.Fatal(err)
	}
	return code
}

func TestTwoFactorEnableRequiresCodeAtLoginAndPersists(t *testing.T) {
	s, router, configPath := twoFactorTestServer(t)
	oldToken, _, err := s.issueSessionToken()
	if err != nil {
		t.Fatal(err)
	}

	recorder, setup := postJSON(t, router, "/api/settings/two-factor/setup", oldToken, `{}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("setup status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	secret, _ := setup["secret"].(string)
	if secret == "" || !strings.HasPrefix(setup["provisioning_uri"].(string), "otpauth://totp/HiDeck:admin?") {
		t.Fatalf("unexpected setup payload %v", setup)
	}

	if recorder, _ := postJSON(t, router, "/api/settings/two-factor/enable", oldToken, `{"code":"000000"}`); recorder.Code != http.StatusBadRequest {
		t.Fatalf("wrong code status=%d", recorder.Code)
	}
	recorder, enabled := postJSON(t, router, "/api/settings/two-factor/enable", oldToken, `{"code":"`+currentCode(t, secret, -1)+`"}`)
	if recorder.Code != http.StatusOK || enabled["enabled"] != true {
		t.Fatalf("enable status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	newToken, _ := enabled["token"].(string)
	if !s.isSessionTokenValid(newToken, time.Now()) || s.isSessionTokenValid(oldToken, time.Now()) {
		t.Fatal("enabling two-factor login must replace the existing session")
	}
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "totp_secret: "+secret) || !strings.Contains(string(data), "port: \"7575\"") {
		t.Fatalf("config not persisted correctly:\n%s", data)
	}

	recorder, payload := postJSON(t, router, "/api/auth/login", "", `{"username":"admin","password":"correct-horse-battery"}`)
	if recorder.Code != http.StatusUnauthorized || payload["code"] != "totp_required" {
		t.Fatalf("password-only login status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	recorder, payload = postJSON(t, router, "/api/auth/login", "", `{"username":"admin","password":"correct-horse-battery","totp_code":"000000"}`)
	if recorder.Code != http.StatusUnauthorized || payload["code"] != "invalid_totp" {
		t.Fatalf("wrong code login status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	code := currentCode(t, secret, 0)
	recorder, payload = postJSON(t, router, "/api/auth/login", "", `{"username":"admin","password":"correct-horse-battery","totp_code":"`+code+`"}`)
	if recorder.Code != http.StatusOK || payload["token"] == "" {
		t.Fatalf("login with code status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	recorder, payload = postJSON(t, router, "/api/auth/login", "", `{"username":"admin","password":"correct-horse-battery","totp_code":"`+code+`"}`)
	if recorder.Code != http.StatusUnauthorized || payload["code"] != "invalid_totp" {
		t.Fatalf("replayed code status=%d body=%s", recorder.Code, recorder.Body.String())
	}

	recorder, payload = postJSON(t, router, "/api/rotateip", "", `{"username":"admin","password":"correct-horse-battery"}`)
	if recorder.Code != http.StatusUnauthorized || payload["code"] != "totp_enabled" {
		t.Fatalf("password-only rotate status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestTwoFactorDisableNeedsPasswordAndCode(t *testing.T) {
	s, router, configPath := twoFactorTestServer(t)
	priorToken, _, err := s.issueSessionToken()
	if err != nil {
		t.Fatal(err)
	}
	secret, err := totp.NewSecret()
	if err != nil {
		t.Fatal(err)
	}
	if err := config.UpdateWebTOTPSecretInFile(configPath, secret, ""); err != nil {
		t.Fatal(err)
	}
	s.setAuthTOTPSecret(secret, "")
	token, _, err := s.issueSessionToken()
	if err != nil {
		t.Fatal(err)
	}

	if recorder, _ := postJSON(t, router, "/api/settings/two-factor/disable", token, `{"password":"wrong","code":"`+currentCode(t, secret, 0)+`"}`); recorder.Code != http.StatusUnauthorized {
		t.Fatalf("wrong password status=%d", recorder.Code)
	}
	recorder, payload := postJSON(t, router, "/api/settings/two-factor/disable", token, `{"password":"correct-horse-battery","code":"`+currentCode(t, secret, 0)+`"}`)
	if recorder.Code != http.StatusOK || payload["enabled"] != false {
		t.Fatalf("disable status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if s.isSessionTokenValid(priorToken, time.Now()) || s.isSessionTokenValid(token, time.Now()) {
		t.Fatal("a session from before the two-factor change is valid after disabling it")
	}
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "totp_secret") || !strings.Contains(string(data), "username: admin") ||
		s.authSnapshot().SessionGeneration == "" || !strings.Contains(string(data), "session_generation: "+s.authSnapshot().SessionGeneration) {
		t.Fatalf("secret not removed cleanly:\n%s", data)
	}
	recorder, _ = postJSON(t, router, "/api/auth/login", "", `{"username":"admin","password":"correct-horse-battery"}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("password-only login after disable status=%d", recorder.Code)
	}
}

func TestTwoFactorMutationRechecksSession(t *testing.T) {
	s, _, _ := twoFactorTestServer(t)
	token, _, err := s.issueSessionToken()
	if err != nil {
		t.Fatal(err)
	}
	s.totpPendingSecret = "pending"
	s.setAuthPassword("changed-password")
	if s.totpPendingSecret != "" {
		t.Error("password change did not clear pending enrollment")
	}
	for _, handler := range []gin.HandlerFunc{s.handleSetupTwoFactor, s.handleEnableTwoFactor, s.handleDisableTwoFactor} {
		router := gin.New()
		router.POST("/mutation", handler)
		recorder, _ := postJSON(t, router, "/mutation", token, `{}`)
		if recorder.Code != http.StatusUnauthorized {
			t.Errorf("handler accepted a stale session: status=%d", recorder.Code)
		}
	}
}

func TestChangePasswordKeepsTwoFactorSecret(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(configPath, []byte("web:\n  username: admin\n  password: old\n  totp_secret: GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := config.UpdateWebCredentialsInFile(configPath, "admin", "$2a$10$hash"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "totp_secret: GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ") {
		t.Fatalf("password change dropped the two-factor secret:\n%s", data)
	}
}
