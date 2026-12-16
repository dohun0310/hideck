package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *Server) handleDeviceMgmtRetryPCSCPIN(c *gin.Context) {
	s.useDeviceMgmtRetryPCSCPIN(c)
}

func (s *Server) useDeviceMgmtRetryPCSCPIN(c businessContext) {
	releaseOperation, allowed := s.acquireBusinessMutation(c)
	if !allowed {
		return
	}
	defer releaseOperation()

	id := deviceIDParam(c)
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "id is required"})
		return
	}
	if s.pool == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "message": "Device service is not ready"})
		return
	}
	if err := s.pool.RetryPCSCPIN(businessRequestContext(c), id); err != nil {
		c.JSON(http.StatusConflict, gin.H{"status": "error", "message": "SIM PIN retry failed: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "message": "Current SIM is allowed to verify the PIN again"})
}
