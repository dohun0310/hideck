package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yibaiba/hideck/internal/config"
	"github.com/yibaiba/hideck/internal/notify"
)

type testWebhookRequest struct {
	Enabled         bool              `json:"enabled"`
	URLs            []string          `json:"urls"`
	Secret          string            `json:"secret"`
	TimeoutMs       int               `json:"timeout_ms"`
	RetryMax        int               `json:"retry_max"`
	TextTemplate    string            `json:"text_template"`
	PayloadTemplate string            `json:"payload_template"`
	Headers         map[string]string `json:"headers,omitempty"`
}

type testWebhookResponse struct {
	OK         bool     `json:"ok"`
	Message    string   `json:"message"`
	FailedURLs []string `json:"failed_urls,omitempty"`
}

func (s *Server) handleTestWebhookNotification(c *gin.Context) {
	var req testWebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid parameters"})
		return
	}

	if !req.Enabled {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Enable Webhook before testing"})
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
		c.JSON(http.StatusBadRequest, gin.H{"message": "At least one valid Webhook URL is required"})
		return
	}

	if req.TimeoutMs < 1000 || req.TimeoutMs > 60000 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "timeout_ms must be between 1000 and 60000"})
		return
	}
	if req.RetryMax < 0 || req.RetryMax > 10 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "retry_max must be between 0 and 10"})
		return
	}
	if err := notify.ValidateWebhookPayloadTemplate(req.PayloadTemplate); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	ch, err := notify.NewWebhookChannel(config.WebhookConfig{
		Enabled:         true,
		URLs:            urls,
		Secret:          strings.TrimSpace(req.Secret),
		TimeoutMs:       req.TimeoutMs,
		RetryMax:        req.RetryMax,
		TextTemplate:    req.TextTemplate,
		PayloadTemplate: req.PayloadTemplate,
		Headers:         req.Headers,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to initialize Webhook test sender: " + err.Error()})
		return
	}
	if ch == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Webhook test sender is not initialized"})
		return
	}
	defer ch.Close()

	now := time.Now()
	ctx := notify.NotificationContext{
		Event:      "webhook_test",
		Text:       "This is a Webhook test notification",
		DeviceID:   "test_device_001",
		DeviceName: "Test device",
		Timestamp:  now,
	}

	result, sendErr := ch.SendWithContextDetailed(ctx)
	if sendErr != nil {
		c.JSON(http.StatusOK, testWebhookResponse{
			OK:         false,
			Message:    "Failed to send test notification: " + sendErr.Error(),
			FailedURLs: result.FailedURLs,
		})
		return
	}

	c.JSON(http.StatusOK, testWebhookResponse{
		OK:      true,
		Message: "Test notification sent",
	})
}
