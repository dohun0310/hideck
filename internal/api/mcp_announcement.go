package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/yibaiba/hideck/internal/mcpserver"
	"github.com/yibaiba/hideck/internal/phone"
)

const mcpAnnouncementSchema = `{"type":"object","required":["device_id","callee","filename","content_base64"],"properties":{` +
	`"device_id":{"type":"string","description":"Phone device ID from hideck_phone_devices"},` +
	`"callee":{"type":"string","pattern":"^\\+?[0-9]{1,32}$"},` +
	`"filename":{"type":"string","description":"Audio file name with a .wav, .amr, .awb or .mp3 extension"},` +
	`"content_base64":{"type":"string","description":"Base64 audio content, at most 16 MiB; playback is truncated to 2 minutes"},` +
	`"listen_seconds":{"type":"integer","minimum":0,"maximum":60,"description":"Seconds to keep the call up after the audio ends; 0 means 5"}` +
	`},"additionalProperties":false}`

func (s *Server) mcpAnnouncementTool() mcpserver.Tool {
	return mcpserver.Tool{
		Name: "hideck_phone_announce", Destructive: true,
		Description: "Place an announcement call without a browser: dial the callee, play the uploaded audio once they answer, " +
			"record the call, and hang up after the listen window. Unanswered calls end after 60 seconds. Outbound call limits apply.",
		Schema:  json.RawMessage(mcpAnnouncementSchema),
		Execute: s.mcpPhoneAnnounce,
	}
}

type mcpAnnouncementInput struct {
	DeviceID    string
	Callee      string
	Extension   string
	Audio       []byte
	ListenAfter time.Duration
}

func decodeMCPAnnouncement(raw json.RawMessage) (mcpAnnouncementInput, error) {
	file, audio, err := mcpDecodeFile(raw)
	if err != nil {
		return mcpAnnouncementInput{}, err
	}
	var fields struct {
		Callee        string `json:"callee"`
		ListenSeconds int    `json:"listen_seconds"`
	}
	if err := json.Unmarshal(raw, &fields); err != nil {
		return mcpAnnouncementInput{}, err
	}
	input := mcpAnnouncementInput{
		DeviceID: strings.TrimSpace(file.DeviceID), Callee: strings.TrimSpace(fields.Callee),
		Extension: strings.ToLower(filepath.Ext(file.Filename)), Audio: audio,
		ListenAfter: time.Duration(fields.ListenSeconds) * time.Second,
	}
	switch {
	case input.DeviceID == "" || input.Callee == "":
		return input, errors.New("device_id and callee are required")
	case len(audio) == 0:
		return input, errors.New("content_base64 must contain audio")
	case len(audio) > maxAutoAnswerAudioBytes:
		return input, errors.New("announcement audio must not exceed 16 MiB")
	case input.ListenAfter < 0 || input.ListenAfter > phone.MaxAnnouncementListenAfter:
		return input, errors.New("listen_seconds must be between 0 and 60")
	}
	if _, ok := autoAnswerAudioFormats[input.Extension]; !ok {
		return input, errors.New("announcement audio must be a WAV, AMR, AMR-WB or MP3 file")
	}
	return input, nil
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
	release, allowed := s.acquireBusinessMutation(call)
	if !allowed {
		return mcpBusinessResult(call)
	}
	defer release()
	if !s.requirePhone(call) {
		return mcpBusinessResult(call)
	}
	if s.pool != nil {
		if err := s.pool.PrepareCellularCall(ctx, input.DeviceID); err != nil {
			s.respondPhoneError(call, err)
			return mcpBusinessResult(call)
		}
	}
	audioPath, cleanup, err := s.stageAnnouncementAudio(input)
	if err != nil {
		return mcpserver.Result{}, err
	}
	defer cleanup()
	view, err := s.phone.StartAnnouncementCall(phone.AnnouncementRequest{
		DeviceID: input.DeviceID, Callee: input.Callee, AudioPath: audioPath, ListenAfter: input.ListenAfter,
	})
	if err != nil {
		s.respondPhoneError(call, err)
		return mcpBusinessResult(call)
	}
	call.JSON(http.StatusAccepted, view)
	return mcpBusinessResult(call)
}

// stageAnnouncementAudio writes the upload next to the auto-answer audio and
// converts it to the prompt WAV. The returned cleanup removes both files; the
// call keeps its own decoded copy.
func (s *Server) stageAnnouncementAudio(input mcpAnnouncementInput) (string, func(), error) {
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
