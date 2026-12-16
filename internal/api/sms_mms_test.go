package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yibaiba/hideck/internal/config"
	"github.com/yibaiba/hideck/internal/db"
	"github.com/yibaiba/hideck/internal/mms"
)

func TestSMSMessageMMSHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	previous := db.DB
	if err := db.Init(filepath.Join(t.TempDir(), "mms.db")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.DB = previous })

	// m-retrieve-conf, multipart.mixed: text/plain "hi" + image/jpeg.
	pdu := []byte{0x8C, 0x84, 0x84, 0xA3, 0x02, 0x01, 0x02, 0x83, 'h', 'i', 0x01, 0x02, 0x9E, 0xFF, 0xD8}
	var hits int
	mmsc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits++
		_, _ = w.Write(pdu)
	}))
	defer mmsc.Close()

	now := time.Now()
	for _, message := range []db.SMS{
		{ID: 7, ICCID: "card-a", IMSI: "imsi", Peer: "sender", Type: 1, Timestamp: now,
			Content: "[MMS 알림] sender — 안내\n" + mmsc.URL + "/mms/abc"},
		{ID: 8, ICCID: "card-a", IMSI: "imsi", Peer: "sender", Type: 1, Timestamp: now, Content: "plain text"},
	} {
		if err := db.DB.Create(&message).Error; err != nil {
			t.Fatal(err)
		}
	}

	service := mms.NewService(t.TempDir())
	service.NewTransport = func(string) http.RoundTripper { return http.DefaultTransport }
	server := &Server{auth: config.WebConfig{Username: "admin", Password: "secret"}}
	server.SetMMSService(service)
	router := gin.New()
	server.registerMMSRoutes(router.Group("/api", server.authMiddleware()))
	token := testSessionToken(t, "secret", time.Now().Add(time.Hour))

	get := func(path string, auth bool) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if auth {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	if rec := get("/api/sms/messages/7/mms", false); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d", rec.Code)
	}
	if rec := get("/api/sms/messages/8/mms", true); rec.Code != http.StatusNotFound {
		t.Fatalf("plain sms status = %d", rec.Code)
	}
	rec := get("/api/sms/messages/7/mms", true)
	if rec.Code != http.StatusOK {
		t.Fatalf("mms status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Parts []mmsPartView `json:"parts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Parts) != 2 || body.Parts[0].Text != "hi" || body.Parts[1].ContentType != "image/jpeg" || body.Parts[1].Index != 1 {
		t.Fatalf("parts = %+v", body.Parts)
	}

	image := get("/api/sms/messages/7/mms/parts/1", true)
	if image.Code != http.StatusOK || image.Header().Get("Content-Type") != "image/jpeg" ||
		image.Header().Get("X-Content-Type-Options") != "nosniff" || image.Body.String() != "\xFF\xD8" {
		t.Fatalf("image part = %d %v %q", image.Code, image.Header(), image.Body.String())
	}
	if rec := get("/api/sms/messages/7/mms/parts/0", true); rec.Code != http.StatusNotFound {
		t.Fatalf("text part served as image: %d", rec.Code)
	}
	if hits != 1 {
		t.Fatalf("MMSC hits = %d, want 1 (cached)", hits)
	}
}
