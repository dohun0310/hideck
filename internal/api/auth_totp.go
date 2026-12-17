package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yibaiba/hideck/internal/config"
	"github.com/yibaiba/hideck/internal/totp"
	"github.com/yibaiba/hideck/pkg/logger"
)

const totpIssuer = "HiDeck"

// sessionSigningKey binds session tokens to the password and the two-factor
// secret, so changing either one signs out every other session.
func sessionSigningKey(credentials config.WebConfig) []byte {
	if credentials.TOTPSecret == "" {
		return []byte(credentials.Password)
	}
	return []byte(credentials.Password + "\x00" + credentials.TOTPSecret)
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

func (s *Server) setAuthTOTPSecret(secret string) {
	s.authMu.Lock()
	s.auth.TOTPSecret = secret
	s.totpPendingSecret = ""
	s.authMu.Unlock()
}

func (s *Server) handleGetTwoFactor(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"enabled": s.authSnapshot().TOTPSecret != ""})
}

func (s *Server) handleSetupTwoFactor(c *gin.Context) {
	s.authChangeMu.Lock()
	defer s.authChangeMu.Unlock()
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
	if err := config.UpdateWebTOTPSecretInFile(s.configPath, secret); err != nil {
		logger.Error("Failed to save two-factor setting", "err", err)
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Failed to save config: " + err.Error()})
		return
	}
	s.setAuthTOTPSecret(secret)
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
