package api

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yibaiba/hideck/internal/esim"
)

const maxActivationUploadBytes = 12 << 20

func (s *Server) handleEsimDecodeActivation(c *gin.Context) {
	id := deviceIDParam(c)
	if s.pool.GetWorker(id) == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Device not found"})
		return
	}
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Upload a QR code image or PDF"})
		return
	}
	if file.Size > maxActivationUploadBytes {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File is too large; use another screenshot or a smaller PDF"})
		return
	}
	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot read the uploaded file"})
		return
	}
	defer src.Close()
	data, err := io.ReadAll(io.LimitReader(src, maxActivationUploadBytes+1))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot read the uploaded file"})
		return
	}
	decoded, err := esim.DecodeActivationMedia(data, file.Filename, file.Header.Get("Content-Type"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, decoded)
}
