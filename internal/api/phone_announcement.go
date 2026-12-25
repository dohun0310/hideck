package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yibaiba/hideck/internal/mcpserver"
	"github.com/yibaiba/hideck/internal/phone"
)

const announcementInvalidCode = "phone_announcement_invalid"

const mcpAnnouncementSchema = `{"type":"object","required":["device_id","callee","filename","content_base64"],"properties":{` +
	`"device_id":{"type":"string","description":"Phone device ID from hideck_phone_devices"},` +
	`"callee":{"type":"string","pattern":"^\\+?[0-9]{1,32}$"},` +
	`"filename":{"type":"string","description":"Audio file name with a .wav, .amr, .awb or .mp3 extension"},` +
	`"content_base64":{"type":"string","description":"Base64 audio content, at most 16 MiB; playback is truncated to 2 minutes"},` +
	`"listen_seconds":{"type":"integer","minimum":0,"maximum":60,"description":"Seconds to keep the call up after the audio ends; 0 means 5"}` +
	`},"additionalProperties":false}`

// announcementInput is one announcement call request, decoded from either the
// REST multipart form or the MCP tool arguments.
type announcementInput struct {
	DeviceID    string
	Callee      string
	Extension   string
	Audio       []byte
	ListenAfter time.Duration
}

func (input announcementInput) validate() error {
	switch {
	case input.DeviceID == "" || input.Callee == "":
		return errors.New("device_id and callee are required")
	case len(input.Audio) == 0:
		return errors.New("announcement audio is required")
	case len(input.Audio) > maxAutoAnswerAudioBytes:
		return errors.New("announcement audio must not exceed 16 MiB")
	case input.ListenAfter < 0 || input.ListenAfter > phone.MaxAnnouncementListenAfter:
		return errors.New("listen_seconds must be between 0 and 60")
	}
	if _, ok := autoAnswerAudioFormats[input.Extension]; !ok {
		return errors.New("announcement audio must be a WAV, AMR, AMR-WB or MP3 file")
	}
	return nil
}

// handlePhoneAnnouncement places a browserless call: it dials the callee, plays
// the uploaded audio once they answer, records the call and hangs up.
func (s *Server) handlePhoneAnnouncement(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAutoAnswerAudioBytes+(1<<20))
	file, err := c.FormFile("file")
	if err != nil {
		respondAnnouncementInvalid(c, errors.New("choose an audio file of at most 16 MiB"))
		return
	}
	if c.Request.MultipartForm != nil {
		defer c.Request.MultipartForm.RemoveAll()
	}
	listenAfter, err := parseAnnouncementListenSeconds(c.PostForm("listen_seconds"))
	if err != nil {
		respondAnnouncementInvalid(c, err)
		return
	}
	source, err := file.Open()
	if err != nil {
		respondAnnouncementInvalid(c, errors.New("the uploaded audio file could not be read"))
		return
	}
	audio, err := io.ReadAll(io.LimitReader(source, maxAutoAnswerAudioBytes+1))
	_ = source.Close()
	if err != nil {
		respondAnnouncementInvalid(c, errors.New("the uploaded audio file could not be read"))
		return
	}
	s.useAnnouncementCall(c, announcementInput{
		DeviceID: strings.TrimSpace(c.Param("device_id")), Callee: strings.TrimSpace(c.PostForm("callee")),
		Extension: strings.ToLower(filepath.Ext(file.Filename)), Audio: audio, ListenAfter: listenAfter,
	})
}

func parseAnnouncementListenSeconds(value string) (time.Duration, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}
	seconds, err := strconv.Atoi(value)
	if err != nil || seconds < 0 || seconds > int(phone.MaxAnnouncementListenAfter/time.Second) {
		return 0, errors.New("listen_seconds must be between 0 and 60")
	}
	return time.Duration(seconds) * time.Second, nil
}

func respondAnnouncementInvalid(c businessContext, err error) {
	c.JSON(http.StatusBadRequest, gin.H{"status": "error", "code": announcementInvalidCode, "message": err.Error()})
}

// useAnnouncementCall is shared by REST and MCP. The device_id path parameter
// (or MCP argument) scopes the business mutation lock like other dial paths.
func (s *Server) useAnnouncementCall(c businessContext, input announcementInput) {
	if err := input.validate(); err != nil {
		respondAnnouncementInvalid(c, err)
		return
	}
	release, allowed := s.acquireBusinessMutation(c)
	if !allowed {
		return
	}
	defer release()
	if !s.requirePhone(c) {
		return
	}
	if s.pool != nil {
		if err := s.pool.PrepareCellularCall(businessRequestContext(c), input.DeviceID); err != nil {
			s.respondPhoneError(c, err)
			return
		}
	}
	audioPath, cleanup, err := s.stageAnnouncementAudio(input)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "code": announcementInvalidCode, "message": err.Error()})
		return
	}
	defer cleanup()
	view, err := s.phone.StartAnnouncementCall(phone.AnnouncementRequest{
		DeviceID: input.DeviceID, Callee: input.Callee, AudioPath: audioPath, ListenAfter: input.ListenAfter,
	})
	if err != nil {
		s.respondPhoneError(c, err)
		return
	}
	c.JSON(http.StatusAccepted, view)
}

// stageAnnouncementAudio writes the upload next to the auto-answer audio and
// converts it to the prompt WAV. The returned cleanup removes both files; the
// call keeps its own decoded copy.
func (s *Server) stageAnnouncementAudio(input announcementInput) (string, func(), error) {
	directory := filepath.Dir(s.autoAnswerAudioPath())
	if err := os.MkdirAll(directory, 0o750); err != nil {
		return "", nil, err
	}
	source, err := os.CreateTemp(directory, ".announcement-*"+input.Extension)
	if err != nil {
		return "", nil, err
	}
	sourcePath, convertedPath := source.Name(), source.Name()+".wav"
	cleanup := func() {
		_ = os.Remove(sourcePath)
		_ = os.Remove(convertedPath)
	}
	_, writeErr := source.Write(input.Audio)
	if err := errors.Join(writeErr, source.Close()); err != nil {
		cleanup()
		return "", nil, err
	}
	if err := s.phone.ConvertAnnouncementAudio(sourcePath, convertedPath); err != nil {
		cleanup()
		return "", nil, errors.New("announcement audio conversion failed: " + err.Error())
	}
	return convertedPath, cleanup, nil
}

func (s *Server) mcpAnnouncementTool() mcpserver.Tool {
	return mcpserver.Tool{
		Name: "hideck_phone_announce", Destructive: true,
		Description: "Place an announcement call without a browser: dial the callee, play the uploaded audio once they answer, " +
			"record the call, and hang up after the listen window. Unanswered calls end after 60 seconds. Outbound call limits apply.",
		Schema:  json.RawMessage(mcpAnnouncementSchema),
		Execute: s.mcpPhoneAnnounce,
	}
}

func decodeMCPAnnouncement(raw json.RawMessage) (announcementInput, error) {
	file, audio, err := mcpDecodeFile(raw)
	if err != nil {
		return announcementInput{}, err
	}
	var fields struct {
		Callee        string `json:"callee"`
		ListenSeconds int    `json:"listen_seconds"`
	}
	if err := json.Unmarshal(raw, &fields); err != nil {
		return announcementInput{}, err
	}
	if fields.ListenSeconds < 0 || fields.ListenSeconds > int(phone.MaxAnnouncementListenAfter/time.Second) {
		return announcementInput{}, errors.New("listen_seconds must be between 0 and 60")
	}
	input := announcementInput{
		DeviceID: strings.TrimSpace(file.DeviceID), Callee: strings.TrimSpace(fields.Callee),
		Extension: strings.ToLower(filepath.Ext(file.Filename)), Audio: audio,
		ListenAfter: time.Duration(fields.ListenSeconds) * time.Second,
	}
	return input, input.validate()
}

func (s *Server) mcpPhoneAnnounce(ctx context.Context, raw json.RawMessage, progress mcpserver.Progress) (mcpserver.Result, error) {
	input, err := decodeMCPAnnouncement(raw)
	if err != nil {
		return mcpserver.Result{}, err
	}
	deviceArgument, err := json.Marshal(input.DeviceID)
	if err != nil {
		return mcpserver.Result{}, err
	}
	call := &businessCall{
		ctx: ctx, headers: make(http.Header), status: http.StatusOK, progress: progress,
		arguments: map[string]json.RawMessage{"device_id": deviceArgument},
	}
	s.useAnnouncementCall(call, input)
	return mcpBusinessResult(call)
}
