package api

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yibaiba/hideck/internal/db"
)

// Browser cursors must remain exactly representable as JavaScript integers.
const smsNotificationCursorBits = 53

func (s *Server) handleSMSNotifications(c *gin.Context) {
	afterID, ok := parseSMSQueryAfterID(c)
	if !ok {
		return
	}
	result, err := db.GetSMSNotifications(c.Request.Context(), afterID)
	if err != nil {
		slog.Error("Failed to query SMS notifications", "err", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "SMS notification query failed; try again later"})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, result)
}

func parseSMSQueryAfterID(c *gin.Context) (*uint, bool) {
	values, present := c.Request.URL.Query()["after_id"]
	if !present {
		return nil, true
	}
	if len(values) != 1 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "after_id can only be provided once"})
		return nil, false
	}
	return parseSMSCursorValue(c, values[0])
}

func parseSMSCursorValue(c *gin.Context, value string) (*uint, bool) {
	parsed, err := strconv.ParseUint(value, 10, smsNotificationCursorBits)
	if err != nil || uint64(uint(parsed)) != parsed {
		c.JSON(http.StatusBadRequest, gin.H{"message": "SMS cursor must be a valid non-negative SMS ID"})
		return nil, false
	}
	id := uint(parsed)
	return &id, true
}
