package api

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/yibaiba/hideck/internal/db"
	"github.com/yibaiba/hideck/internal/mms"
	"github.com/yibaiba/hideck/internal/smsnotify"
	"github.com/yibaiba/hideck/pkg/mmsenc"
)

const smsTypeIncoming = 1

// SetMMSService injects the MMS retrieval service.
func (s *Server) SetMMSService(service *mms.Service) {
	s.mms = service
}

func (s *Server) registerMMSRoutes(api *gin.RouterGroup) {
	api.GET("/sms/messages/:id/mms", s.handleSMSMessageMMS)
	api.GET("/sms/messages/:id/mms/parts/:index", s.handleSMSMessageMMSPart)
}

type mmsPartView struct {
	Index       int    `json:"index"`
	ContentType string `json:"content_type"`
	Name        string `json:"name,omitempty"`
	Size        int    `json:"size"`
	Text        string `json:"text,omitempty"`
}

// imageTypes are the part types served to the browser as images.
var mmsImageTypes = map[string]bool{
	"image/jpeg": true, "image/png": true, "image/gif": true,
	"image/webp": true, "image/bmp": true,
}

func (s *Server) handleSMSMessageMMS(c *gin.Context) {
	msg, ok := s.loadSMSMessageMMS(c)
	if !ok {
		return
	}
	parts := make([]mmsPartView, 0, len(msg.Parts))
	for i, part := range msg.Parts {
		view := mmsPartView{Index: i, ContentType: part.ContentType, Name: part.Name, Size: len(part.Data)}
		switch {
		case part.IsText():
			view.Text = part.Text()
		case mmsImageTypes[part.ContentType]:
		default:
			continue
		}
		parts = append(parts, view)
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{
		"from": msg.From, "subject": msg.Subject, "date": msg.Date, "parts": parts,
	})
}

func (s *Server) handleSMSMessageMMSPart(c *gin.Context) {
	index, err := strconv.Atoi(c.Param("index"))
	if err != nil || index < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": "mms_invalid_part", "message": "invalid part index"})
		return
	}
	msg, ok := s.loadSMSMessageMMS(c)
	if !ok {
		return
	}
	if index >= len(msg.Parts) || !mmsImageTypes[msg.Parts[index].ContentType] {
		c.JSON(http.StatusNotFound, gin.H{"code": "mms_invalid_part", "message": "image part not found"})
		return
	}
	part := msg.Parts[index]
	c.Header("Cache-Control", "private, max-age=86400")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Security-Policy", "default-src 'none'")
	c.Data(http.StatusOK, part.ContentType, part.Data)
}

// loadSMSMessageMMS resolves the stored notification and returns its MMS
// body, writing the error response itself when it fails.
func (s *Server) loadSMSMessageMMS(c *gin.Context) (*mmsenc.Message, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, smsNotificationCursorBits)
	if err != nil || id == 0 || uint64(uint(id)) != id {
		c.JSON(http.StatusBadRequest, gin.H{"code": "mms_invalid_id", "message": "invalid message id"})
		return nil, false
	}
	if s.mms == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"code": "mms_unavailable", "message": "MMS service is not available"})
		return nil, false
	}
	message, err := db.GetSMSByID(c.Request.Context(), uint(id))
	if errors.Is(err, db.ErrSMSNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"code": "mms_not_found", "message": "message not found"})
		return nil, false
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "mms_load_failed", "message": "failed to load message"})
		return nil, false
	}
	contentURL := smsnotify.ExtractMMSContentURL(message.Content)
	if message.Type != smsTypeIncoming || contentURL == "" {
		c.JSON(http.StatusNotFound, gin.H{"code": "mms_no_content_location", "message": "message has no MMS content location"})
		return nil, false
	}
	msg, err := s.mms.Get(c.Request.Context(), uint(id), contentURL, s.mmsInterface(message.ICCID))
	if err != nil {
		slog.Warn("MMS retrieval failed", "id", id, "err", err)
		c.JSON(http.StatusBadGateway, gin.H{"code": "mms_fetch_failed", "message": err.Error()})
		return nil, false
	}
	return msg, true
}

// mmsInterface returns the network interface of the modem holding the SIM,
// or "" (default route) when it is unknown.
func (s *Server) mmsInterface(iccid string) string {
	if s.pool == nil {
		return ""
	}
	info, ok := s.smsDeviceInfoByICCID()[iccid]
	if !ok || info.id == "" {
		return ""
	}
	if worker := s.pool.GetWorker(info.id); worker != nil {
		if iface := strings.TrimSpace(worker.Config.Interface); iface != "" {
			return iface
		}
		return worker.ID
	}
	return ""
}
