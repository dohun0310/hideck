package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/yibaiba/hideck/internal/config"
	"github.com/yibaiba/hideck/pkg/logger"

	"github.com/gin-gonic/gin"
)

type systemSettingsPayload struct {
	OpenWRTDynamicInterfaces bool `json:"openwrt_dynamic_interfaces"`
}

func (s *Server) handleGetSystemSettings(c *gin.Context) {
	enabled := false
	if s.pool != nil {
		enabled = s.pool.OpenWRTDynamicInterfacesEnabled()
	} else if s.fullCfg != nil {
		s.systemConfigMu.RLock()
		enabled = s.fullCfg.System.OpenWRTDynamicInterfaces
		s.systemConfigMu.RUnlock()
	}
	c.JSON(http.StatusOK, systemSettingsPayload{OpenWRTDynamicInterfaces: enabled})
}

func (s *Server) handleUpdateSystemSettings(c *gin.Context) {
	var request systemSettingsPayload
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Invalid parameters"})
		return
	}
	if s.pool == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "message": "Device pool is not initialized"})
		return
	}

	previous := s.pool.OpenWRTDynamicInterfacesEnabled()
	if err := s.pool.ConfigureOpenWRTDynamicInterfaces(c.Request.Context(), request.OpenWRTDynamicInterfaces); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": err.Error()})
		return
	}
	system := config.SystemConfig{}
	if s.fullCfg != nil {
		s.systemConfigMu.RLock()
		system = s.fullCfg.System
		s.systemConfigMu.RUnlock()
	}
	system.OpenWRTDynamicInterfaces = request.OpenWRTDynamicInterfaces
	if err := config.UpdateSystemInFile(s.configPath, system); err != nil {
		rollbackErr := rollbackOpenWRTSetting(s, previous)
		logger.Error("Failed to write OpenWrt dynamic interface mapping config", "err", err, "rollback_err", rollbackErr)
		message := "Failed to write config file: " + err.Error()
		if rollbackErr != nil {
			message += "; runtime rollback failed: " + rollbackErr.Error()
		}
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": message})
		return
	}
	if s.fullCfg != nil {
		s.systemConfigMu.Lock()
		s.fullCfg.System = system
		s.systemConfigMu.Unlock()
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "applied": true})
}

func rollbackOpenWRTSetting(s *Server, enabled bool) error {
	if s == nil || s.pool == nil {
		return errors.New("Device pool is not initialized")
	}
	return s.pool.ConfigureOpenWRTDynamicInterfaces(context.Background(), enabled)
}
