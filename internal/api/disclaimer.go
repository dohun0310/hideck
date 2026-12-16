package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yibaiba/hideck/internal/db"
	"github.com/yibaiba/hideck/pkg/logger"
)

const (
	disclaimerVersion       = "1"
	disclaimerReadOperation = "read"
	disclaimerSaveOperation = "save"
)

// The confirmation gate exists per UI language, so the server accepts the
// phrase in any supported locale (zh source, ko, en).
const disclaimerConfirmationText = "I agree and confirm"

var disclaimerConfirmationTexts = []string{
	"我同意并确认",
	"동의하고 확인합니다",
	"I agree and confirm",
}

func isAcceptedConfirmation(text string) bool {
	for _, candidate := range disclaimerConfirmationTexts {
		if text == candidate {
			return true
		}
	}
	return false
}

type disclaimerAcceptanceStore interface {
	Status(context.Context, string) (time.Time, bool, error)
	Accept(context.Context, string, time.Time) (time.Time, error)
}

type disclaimerStatusPayload struct {
	Accepted   bool       `json:"accepted"`
	AcceptedAt *time.Time `json:"accepted_at"`
	Version    string     `json:"version"`
}

type acceptDisclaimerRequest struct {
	Confirmation string `json:"confirmation"`
}

func (s *Server) disclaimerAcceptance(ctx context.Context) (time.Time, bool, error) {
	if s.disclaimerAcceptances == nil {
		return time.Time{}, false, db.ErrDisclaimerDatabaseUnavailable
	}
	return s.disclaimerAcceptances.Status(ctx, disclaimerVersion)
}

func (s *Server) handleGetDisclaimerStatus(c *gin.Context) {
	acceptedAt, accepted, err := s.disclaimerAcceptance(c.Request.Context())
	if err != nil {
		writeDisclaimerStoreError(c, disclaimerReadOperation, err)
		return
	}
	c.JSON(http.StatusOK, disclaimerStatus(accepted, acceptedAt))
}

func (s *Server) handleAcceptDisclaimer(c *gin.Context) {
	var request acceptDisclaimerRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "code": "disclaimer_invalid_params", "message": "Invalid request body."})
		return
	}
	if !isAcceptedConfirmation(request.Confirmation) {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "code": "disclaimer_confirmation_mismatch", "message": "Confirmation text does not match."})
		return
	}
	store := s.disclaimerAcceptances
	if store == nil {
		writeDisclaimerStoreError(c, disclaimerSaveOperation, db.ErrDisclaimerDatabaseUnavailable)
		return
	}
	acceptedAt, err := store.Accept(c.Request.Context(), disclaimerVersion, time.Now().UTC())
	if err != nil {
		writeDisclaimerStoreError(c, disclaimerSaveOperation, err)
		return
	}
	c.JSON(http.StatusOK, disclaimerStatus(true, acceptedAt))
}

func disclaimerStatus(accepted bool, acceptedAt time.Time) disclaimerStatusPayload {
	payload := disclaimerStatusPayload{Accepted: accepted, Version: disclaimerVersion}
	if accepted {
		acceptedAt = acceptedAt.UTC()
		payload.AcceptedAt = &acceptedAt
	}
	return payload
}

func writeDisclaimerStoreError(c *gin.Context, operation string, err error) {
	logger.Error("Disclaimer database operation failed", "operation", operation, "err", err)
	status := http.StatusInternalServerError
	code := "disclaimer_read_failed"
	message := "Could not load the disclaimer status."
	if operation == disclaimerSaveOperation {
		code = "disclaimer_save_failed"
		message = "Could not save the disclaimer status."
	}
	if errors.Is(err, db.ErrDisclaimerDatabaseUnavailable) {
		status = http.StatusServiceUnavailable
		code = "disclaimer_db_unavailable"
		message = "The disclaimer database is not initialized."
	}
	c.JSON(status, gin.H{"status": "error", "code": code, "message": message})
}
