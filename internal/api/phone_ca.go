package api

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

func (s *Server) handlePhoneCACertificate(c *gin.Context) {
	path := strings.TrimSpace(s.phoneCACertificate)
	if path == "" {
		c.JSON(http.StatusNotFound, gin.H{
			"status": "error", "message": "A trusted certificate is in use; there is no local CA to download",
		})
		return
	}
	file, err := os.Open(path)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Local CA certificate is unavailable"})
		return
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil || !stat.Mode().IsRegular() {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Failed to read local CA certificate"})
		return
	}
	c.Header("Content-Type", "application/x-x509-ca-cert")
	c.Header("Content-Disposition", `attachment; filename="hideck-local-ca.crt"`)
	http.ServeContent(c.Writer, c.Request, "hideck-local-ca.crt", stat.ModTime(), file)
}
