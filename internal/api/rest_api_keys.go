package api

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/yibaiba/hideck/internal/db"
)

const restAPIKeyHeader = "X-API-Key"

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

func (s *Server) restKeyAuthentication(c *gin.Context) (present, valid bool) {
	values := c.Request.Header.Values(restAPIKeyHeader)
	if len(values) == 0 {
		return false, false
	}
	return true, len(values) == 1 && s.restAPIKeys != nil && s.restAPIKeys.Authenticate(c.Request.Context(), values[0])
}

func abortUnauthorized(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
		"status": "error", "code": "unauthorized", "message": "Unauthorized", "request_id": requestID(c),
	})
}

func (s *Server) registerRESTAPIKeys(web *gin.RouterGroup) {
	keys := web.Group("/api-keys", s.requireRESTAPIKeyStore)
	keys.GET("", s.handleRESTAPIKeysList)
	keys.POST("", s.handleRESTAPIKeyCreate)
	keys.DELETE("/:id", s.handleRESTAPIKeyRevoke)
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
	err := s.restAPIKeys.Revoke(c.Request.Context(), c.Param("id"))
	switch {
	case errors.Is(err, db.ErrRESTAPIKeyNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "active REST API key not found"})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not revoke the REST API key"})
	default:
		c.Status(http.StatusNoContent)
	}
}
