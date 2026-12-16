package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/yibaiba/hideck/internal/db"
	"github.com/yibaiba/hideck/internal/device"
	"github.com/yibaiba/hideck/pkg/smscodec"

	"github.com/yibaiba/hideck/pkg/logger"

	"github.com/gin-gonic/gin"
)

func (s *Server) useSendSMS(c businessContext) {
	releaseOperation, allowed := s.acquireBusinessMutation(c)
	if !allowed {
		return
	}
	defer releaseOperation()

	type SendSMSRequest struct {
		DeviceID string `json:"device_id"`
		IMSI     string `json:"imsi"`
		ICCID    string `json:"iccid"`
		Phone    string `json:"phone" binding:"required"`
		Message  string `json:"message" binding:"required"`
		Encoding string `json:"encoding"`
	}

	var req SendSMSRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Invalid parameters: " + err.Error()})
		return
	}

	encoding, err := smscodec.NormalizeSMSEncoding(req.Encoding)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Invalid SMS encoding parameters: " + err.Error()})
		return
	}
	worker, status, msg := s.resolveSMSSendWorker(req.DeviceID, req.IMSI, req.ICCID)
	if status != 0 {
		c.JSON(status, gin.H{"status": "error", "message": msg})
		return
	}
	deviceID := worker.ID
	sendOpts := smscodec.SubmitOptions{Encoding: encoding}

	messageID := ""
	partsTotal := 1
	deliveryState := "acked"

	// A multi-part send can outlast the server's write deadline. Preserve a
	// fresh write window for the result without changing modem timeouts.
	var responseController *http.ResponseController
	if rest, ok := c.(*gin.Context); ok {
		controller := http.NewResponseController(rest.Writer)
		if err := controller.SetWriteDeadline(time.Time{}); err == nil {
			responseController = controller
		} else if !errors.Is(err, http.ErrNotSupported) {
			logger.Warn("Failed to clear write deadline while waiting for SMS send", "err", err)
		}
	}
	selector := device.SMSIdentity{ICCID: db.CanonicalICCID(req.ICCID), IMSI: strings.TrimSpace(req.IMSI)}
	routed, err := s.pool.SendRoutedSMSForIdentity(businessRequestContext(c), worker, req.Phone, req.Message, sendOpts, selector)
	if responseController != nil {
		if err := responseController.SetWriteDeadline(time.Now().Add(managedHTTPWriteTimeout)); err != nil && !errors.Is(err, http.ErrNotSupported) {
			logger.Warn("Failed to restore write deadline for SMS response", "err", err)
		}
	}
	if errors.Is(err, device.ErrSMSSelectorMismatch) {
		c.JSON(http.StatusConflict, gin.H{"status": "error", "message": err.Error()})
		return
	}
	if respondOutboundLimit(c, err) {
		return
	}
	if routed.Outcome.PartsTotal > 0 {
		partsTotal = routed.Outcome.PartsTotal
	}
	if strings.TrimSpace(routed.Outcome.DeliveryState) != "" {
		deliveryState = strings.TrimSpace(routed.Outcome.DeliveryState)
	}
	messageID = strings.TrimSpace(routed.Outcome.MessageID)
	if err != nil {
		if routed.Via == device.RoutedSMSViaCS &&
			(deliveryState == db.SMSDeliveryStateUnknown || deliveryState == db.SMSDeliveryStatePartialAck) {
			if persistErr := saveRoutedSMSRecord(routedSMSRecord{
				Identity: routed.Identity, Sender: worker.ID, Recipient: req.Phone,
				Content: req.Message, Status: db.SMSStatusSubmitUnconfirmed,
			}); persistErr != nil {
				logger.Warn("Failed to store record of unconfirmed SMS submission", "device", deviceID, "err", persistErr)
			}
			message := "SMS send result unknown; do not resend the whole message"
			if deliveryState == db.SMSDeliveryStatePartialAck {
				message = fmt.Sprintf("Only %d/%d SMS parts confirmed submitted; do not resend the whole message", routed.PartsConfirmed, partsTotal)
			} else if routed.PartsConfirmed > 0 {
				message = fmt.Sprintf("%d/%d SMS parts confirmed submitted, overall result unknown; do not resend the whole message", routed.PartsConfirmed, partsTotal)
			}
			c.JSON(http.StatusAccepted, gin.H{
				"status":          "uncertain",
				"message":         message,
				"device":          deviceID,
				"phone":           req.Phone,
				"destination":     routed.Destination,
				"message_id":      messageID,
				"parts_total":     partsTotal,
				"parts_confirmed": routed.PartsConfirmed,
				"delivery_state":  deliveryState,
			})
			return
		}
		if routed.Via == device.RoutedSMSViaVoWiFi || routed.FellBackToCS {
			deliveryState = "failed"
			recordErr := device.RecordVoWiFiSMSSendFailure(s.pool, device.VoWiFiSMSSendFailure{
				DeviceID: deviceID, Target: req.Phone, Content: req.Message,
				Identity: routed.Identity, IdentityRead: routed.IdentityRead, At: time.Now(),
			})
			if recordErr != nil {
				logger.Warn("Failed to store VoWiFi SMS send failure record", "device", deviceID, "err", recordErr)
			}
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":         "error",
				"message":        "VoWiFi SMS send failed: " + err.Error(),
				"device":         deviceID,
				"phone":          req.Phone,
				"destination":    routed.Destination,
				"message_id":     messageID,
				"parts_total":    partsTotal,
				"delivery_state": deliveryState,
			})
			return
		}
		if persistErr := saveRoutedSMSRecord(routedSMSRecord{
			Identity: routed.Identity, Sender: worker.ID, Recipient: req.Phone,
			Content: req.Message, Status: 3,
		}); persistErr != nil {
			logger.Warn("Failed to store SMS send failure record", "device", deviceID, "err", persistErr)
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":      "error",
			"message":     "Send failed: " + err.Error(),
			"device":      deviceID,
			"phone":       req.Phone,
			"destination": routed.Destination,
		})
		return
	}
	if routed.Via == device.RoutedSMSViaCS {
		if routed.FellBackToCS {
			deliveryState = "acked"
		}
		if persistErr := saveRoutedSMSRecord(routedSMSRecord{
			Identity: routed.Identity, Sender: worker.ID, Recipient: req.Phone,
			Content: req.Message, Status: 2,
		}); persistErr != nil {
			logger.Warn("SMS sent but storing it failed", "device", deviceID, "err", persistErr)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"status":         "ok",
		"message":        "SMS submitted",
		"device":         deviceID,
		"phone":          req.Phone,
		"destination":    routed.Destination,
		"message_id":     messageID,
		"parts_total":    partsTotal,
		"delivery_state": deliveryState,
	})
}

func (s *Server) useSMSDelivery(c businessContext) {
	messageID := strings.TrimSpace(c.Param("message_id"))
	if messageID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "message_id is required"})
		return
	}
	if s.pool == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "message": "Service is not ready"})
		return
	}
	services := s.pool.GetAllVoWiFiApps()
	for _, svc := range services {
		if svc == nil {
			continue
		}
		status, err := svc.GetSMSDeliveryStatusContext(businessRequestContext(c), messageID)
		if err != nil {
			continue
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "delivery": status})
		return
	}
	c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "No matching SMS delivery record found"})
}
