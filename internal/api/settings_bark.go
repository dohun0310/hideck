package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yibaiba/hideck/internal/config"
	"github.com/yibaiba/hideck/internal/notify"
)

type testBarkRequest struct {
	Enabled bool     `json:"enabled"`
	URLs    []string `json:"urls"`
	Group   string   `json:"group"`
	Icon    string   `json:"icon"`
	Level   string   `json:"level"`
}

type testBarkResponse struct {
	OK         bool     `json:"ok"`
	Message    string   `json:"message"`
	FailedURLs []string `json:"failed_urls,omitempty"`
}

func (s *Server) handleTestBarkNotification(c *gin.Context) {
	var req testBarkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid parameters"})
		return
	}

	if !req.Enabled {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Enable Bark before testing"})
		return
	}

	urls := make([]string, 0, len(req.URLs))
	for _, u := range req.URLs {
		trimmed := strings.TrimSpace(u)
		if trimmed == "" {
			continue
		}
		urls = append(urls, trimmed)
	}
	if len(urls) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "At least one valid Bark URL is required"})
		return
	}

	ch, err := notify.NewBarkChannel(config.BarkConfig{
		Enabled: true,
		URLs:    urls,
		Group:   strings.TrimSpace(req.Group),
		Icon:    strings.TrimSpace(req.Icon),
		Level:   strings.TrimSpace(req.Level),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to initialize Bark test sender: " + err.Error()})
		return
	}
	if ch == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Bark test sender is not initialized"})
		return
	}
	defer ch.Close()

	now := time.Now()
	ctx := notify.NotificationContext{
		Event:      "bark_test",
		Text:       "This is a Bark test notification",
		DeviceID:   "test_device_001",
		DeviceName: "Test device",
		Timestamp:  now,
	}

	result, sendErr := ch.SendWithContextDetailed(ctx)
	if sendErr != nil {
		c.JSON(http.StatusOK, testBarkResponse{
			OK:         false,
			Message:    "Failed to send test notification: " + sendErr.Error(),
			FailedURLs: result.FailedURLs,
		})
		return
	}

	c.JSON(http.StatusOK, testBarkResponse{
		OK:      true,
		Message: "Test notification sent",
	})
}
