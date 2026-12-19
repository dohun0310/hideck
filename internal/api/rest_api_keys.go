package api

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/yibaiba/hideck/internal/config"
	"github.com/yibaiba/hideck/internal/db"
)

// Only machine-capable REST routes use this middleware. The console,
// authentication settings and credential management keep the session middleware.
func (s *Server) restAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if present, valid := s.restKeyAuthentication(c); present {
			if valid {
				c.Next()
			} else {
				abortUnauthorized(c)
			}
			return
		}
		if s.isAuthenticatedRequest(c, time.Now()) {
			c.Next()
			return
		}
		abortUnauthorized(c)
	}
}

// REST API keys travel as bearer credentials like session tokens; the key
// prefix decides which check applies, so a key never reaches session validation.
func (s *Server) restKeyAuthentication(c *gin.Context) (present, valid bool) {
	secret := s.requestSessionToken(c)
	if !db.IsRESTAPIKey(secret) {
		return false, false
	}
	return true, s.restAPIEnabled() && s.restAPIKeys != nil && s.restAPIKeys.Authenticate(c.Request.Context(), secret)
}

func (s *Server) restAPIEnabled() bool {
	s.restAPIMu.RLock()
	defer s.restAPIMu.RUnlock()
	return s.fullCfg != nil && s.fullCfg.RESTAPI.Enabled
}

func (s *Server) handleRESTAPISettingsGet(c *gin.Context) {
	c.JSON(http.StatusOK, config.RESTAPIConfig{Enabled: s.restAPIEnabled()})
}

func (s *Server) handleRESTAPISettingsPut(c *gin.Context) {
	var req struct {
		Enabled *bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Enabled == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "enabled is a required boolean"})
		return
	}
	s.restAPIMu.Lock()
	defer s.restAPIMu.Unlock()
	if s.fullCfg == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "configuration not initialized"})
		return
	}
	next := config.RESTAPIConfig{Enabled: *req.Enabled}
	if err := config.UpdateRESTAPIInFile(s.configPath, next); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save REST API settings"})
		return
	}
	// Notification settings copy the complete config under this existing lock.
	s.notificationConfigMu.Lock()
	s.fullCfg.RESTAPI = next
	s.notificationConfigMu.Unlock()
	c.JSON(http.StatusOK, next)
}

func abortUnauthorized(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
		"status": "error", "code": "unauthorized", "message": "Unauthorized", "request_id": requestID(c),
	})
}

func (s *Server) registerRESTAPIKeys(web *gin.RouterGroup) {
	web.GET("/settings/rest-api", s.handleRESTAPISettingsGet)
	web.PUT("/settings/rest-api", s.handleRESTAPISettingsPut)
	keys := web.Group("/api-keys", s.requireRESTAPIKeyStore)
	keys.GET("", s.handleRESTAPIKeysList)
	keys.POST("", s.handleRESTAPIKeyCreate)
	keys.DELETE("/:id", s.handleRESTAPIKeyRevoke)
	keys.DELETE("/:id/record", s.handleRESTAPIKeyDelete)
}

func (s *Server) requireRESTAPIKeyStore(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	if s.restAPIKeys == nil {
		c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "REST API key storage unavailable"})
		return
	}
	c.Next()
}

func (s *Server) handleRESTAPIKeysList(c *gin.Context) {
	keys, err := s.restAPIKeys.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list REST API keys"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"keys": keys})
}

func (s *Server) handleRESTAPIKeyCreate(c *gin.Context) {
	var req struct {
		Name string `json:"name"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > 80 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "enter a key name of 1 to 80 characters"})
		return
	}
	key, secret, err := s.restAPIKeys.Create(c.Request.Context(), name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create a REST API key"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"key": key, "secret": secret})
}

func (s *Server) handleRESTAPIKeyRevoke(c *gin.Context) {
	respondRESTAPIKeyChange(c, s.restAPIKeys.Revoke(c.Request.Context(), c.Param("id")), "active REST API key not found", "could not revoke the REST API key")
}

func (s *Server) handleRESTAPIKeyDelete(c *gin.Context) {
	respondRESTAPIKeyChange(c, s.restAPIKeys.Delete(c.Request.Context(), c.Param("id")), "REST API key not found", "could not delete the REST API key")
}

func respondRESTAPIKeyChange(c *gin.Context, err error, notFound, failed string) {
	switch {
	case errors.Is(err, db.ErrRESTAPIKeyNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": notFound})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": failed})
	default:
		c.Status(http.StatusNoContent)
	}
}
