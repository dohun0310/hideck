package api

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yibaiba/hideck/internal/config"
	"github.com/yibaiba/hideck/internal/totp"
	"github.com/yibaiba/hideck/pkg/logger"
)

const totpIssuer = "HiDeck"

// Use a new signing domain so no token issued before this migration can
// become valid again when recovering a legacy two-factor configuration.
func sessionSigningKey(credentials config.WebConfig) []byte {
	return []byte("hideck-session-v2\x00" + credentials.Password + "\x00" + credentials.TOTPSecret + "\x00" + credentials.SessionGeneration)
}

// The caller holds authChangeMu: a session authenticated by middleware may
// have been invalidated while the request waited for the mutation lock.
func (s *Server) requireCurrentSession(c *gin.Context) bool {
	if s.isAuthenticatedRequest(c, time.Now()) {
		return true
	}
	c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "code": "unauthorized", "message": "Sign in again"})
	return false
}

// consumeTOTPCode accepts a code once; later steps only, so a code seen on the
// wire cannot be replayed. The caller holds authChangeMu.
func (s *Server) consumeTOTPCode(secret, code string, now time.Time) bool {
	s.authMu.Lock()
	defer s.authMu.Unlock()
	step, ok := totp.Match(secret, code, now, s.totpLastStep)
	if ok {
		s.totpLastStep = step
	}
	return ok
}

func (s *Server) setAuthTOTPSecret(secret, sessionGeneration string) {
	s.authMu.Lock()
	s.auth.TOTPSecret = secret
	s.auth.SessionGeneration = sessionGeneration
	if secret == "" {
		s.totpLastStep = 0
	}
	s.totpPendingSecret = ""
	s.authMu.Unlock()
}

func (s *Server) handleGetTwoFactor(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"enabled": s.authSnapshot().TOTPSecret != ""})
}

func (s *Server) handleSetupTwoFactor(c *gin.Context) {
	s.authChangeMu.Lock()
	defer s.authChangeMu.Unlock()
	if !s.requireCurrentSession(c) {
		return
	}
	credentials := s.authSnapshot()
	if credentials.TOTPSecret != "" {
		c.JSON(http.StatusConflict, gin.H{"status": "error", "code": "totp_already_enabled", "message": "Two-factor login is already on"})
		return
	}
	secret, err := totp.NewSecret()
	if err != nil {
		logger.Error("Failed to generate two-factor secret", "err", err)
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Could not start two-factor setup"})
		return
	}
	s.authMu.Lock()
	s.totpPendingSecret = secret
	s.authMu.Unlock()
	c.JSON(http.StatusOK, gin.H{
		"secret":           secret,
		"provisioning_uri": totp.ProvisioningURI(secret, totpIssuer, credentials.Username),
	})
}

func (s *Server) handleEnableTwoFactor(c *gin.Context) {
	var req struct {
		Code string `json:"code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Invalid parameters"})
		return
	}
	s.authChangeMu.Lock()
	defer s.authChangeMu.Unlock()
	if !s.requireCurrentSession(c) {
		return
	}
	s.authMu.RLock()
	pending := s.totpPendingSecret
	s.authMu.RUnlock()
	if pending == "" {
		c.JSON(http.StatusConflict, gin.H{"status": "error", "code": "totp_setup_required", "message": "Start two-factor setup first"})
		return
	}
	if !s.consumeTOTPCode(pending, req.Code, time.Now()) {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "code": "invalid_totp", "message": "The authenticator code is incorrect"})
		return
	}
	s.saveTwoFactorSecret(c, pending, "Two-factor login enabled")
}

func (s *Server) handleDisableTwoFactor(c *gin.Context) {
	var req struct {
		Password string `json:"password"`
		Code     string `json:"code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Invalid parameters"})
		return
	}
	s.authChangeMu.Lock()
	defer s.authChangeMu.Unlock()
	if !s.requireCurrentSession(c) {
		return
	}
	credentials := s.authSnapshot()
	if credentials.TOTPSecret == "" {
		c.JSON(http.StatusConflict, gin.H{"status": "error", "code": "totp_not_enabled", "message": "Two-factor login is already off"})
		return
	}
	if !checkPassword(credentials.Password, req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "code": "invalid_password", "message": "Current password is incorrect"})
		return
	}
	if !s.consumeTOTPCode(credentials.TOTPSecret, strings.TrimSpace(req.Code), time.Now()) {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "code": "invalid_totp", "message": "The authenticator code is incorrect or already used"})
		return
	}
	s.saveTwoFactorSecret(c, "", "Two-factor login disabled")
}

// saveTwoFactorSecret persists the change and returns a fresh token, because
// the new signing key invalidates the caller's current session.
func (s *Server) saveTwoFactorSecret(c *gin.Context, secret, message string) {
	var randomGeneration [32]byte
	if _, err := rand.Read(randomGeneration[:]); err != nil {
		logger.Error("Failed to generate session generation", "err", err)
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Could not change two-factor authentication"})
		return
	}
	generation := hex.EncodeToString(randomGeneration[:])
	if err := config.UpdateWebTOTPSecretInFile(s.configPath, secret, generation); err != nil {
		logger.Error("Failed to save two-factor setting", "err", err)
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Failed to save config: " + err.Error()})
		return
	}
	s.setAuthTOTPSecret(secret, generation)
	token, exp, err := s.issueSessionToken()
	if err != nil {
		logger.Error("Failed to issue new login token", "err", err)
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Setting saved, but issuing a new session failed; log in again"})
		return
	}
	logger.Info(message, "ip", c.ClientIP())
	c.JSON(http.StatusOK, gin.H{
		"status":     "ok",
		"enabled":    secret != "",
		"token":      token,
		"expires_at": exp.Format(time.RFC3339),
	})
}
