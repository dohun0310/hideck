package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yibaiba/hideck/internal/config"
	"github.com/yibaiba/hideck/internal/notify"
)

type testEmailRequest struct {
	Enabled     bool     `json:"enabled"`
	UseSSL      bool     `json:"use_ssl"`
	SMTPHost    string   `json:"smtp_host"`
	SMTPPort    int      `json:"smtp_port"`
	Username    string   `json:"username"`
	Password    string   `json:"password"`
	FromAddress string   `json:"from_address"`
	ToAddresses []string `json:"to_addresses"`
}

func (s *Server) handleTestEmailNotification(c *gin.Context) {
	var req testEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid parameters"})
		return
	}

	if !req.Enabled {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Enable Email before testing"})
		return
	}

	toAddrs := make([]string, 0, len(req.ToAddresses))
	for _, a := range req.ToAddresses {
		trimmed := strings.TrimSpace(a)
		if trimmed == "" {
			continue
		}
		toAddrs = append(toAddrs, trimmed)
	}

	if len(toAddrs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "At least one valid recipient address is required"})
		return
	}

	ch, err := notify.NewEmailChannel(config.EmailConfig{
		Enabled:     true,
		UseSSL:      req.UseSSL,
		SMTPHost:    strings.TrimSpace(req.SMTPHost),
		SMTPPort:    req.SMTPPort,
		Username:    strings.TrimSpace(req.Username),
		Password:    strings.TrimSpace(req.Password),
		FromAddress: strings.TrimSpace(req.FromAddress),
		ToAddresses: toAddrs,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to initialize Email test sender: " + err.Error()})
		return
	}

	now := time.Now()
	ctx := notify.NotificationContext{
		Event:      "Test",
		Text:       "This is a test email notification from HiDeck. If you received it, your email settings are correct!",
		DeviceID:   "test_device_001",
		DeviceName: "Test device",
		Timestamp:  now,
	}

	sendErr := ch.SendWithContext(ctx)
	if sendErr != nil {
		c.JSON(http.StatusOK, gin.H{
			"ok":      false,
			"message": "Failed to send test email: " + sendErr.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ok":      true,
		"message": "Test email sent",
	})
}
