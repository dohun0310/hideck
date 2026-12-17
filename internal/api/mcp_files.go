package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/yibaiba/hideck/internal/esim"

	"github.com/yibaiba/hideck/internal/mbn"
	"github.com/yibaiba/hideck/internal/mcpserver"
)

type mcpFileInput struct {
	Filename    string `json:"filename"`
	Content     string `json:"content_base64"`
	DeviceID    string `json:"device_id"`
	Model       string `json:"model"`
	Firmware    string `json:"firmware"`
	Source      string `json:"source"`
	ContentType string `json:"content_type"`
}

func (s *Server) mcpFileTools() []mcpserver.Tool {
	return []mcpserver.Tool{
		{Name: "hideck_esim_decode_activation", Description: "Decode an eSIM activation code from the base64 content of a QR code image or PDF, using the existing decoder and its 12 MiB limit.", ReadOnly: true, Schema: json.RawMessage(`{"type":"object","required":["filename","content_base64","device_id"],"properties":{"filename":{"type":"string"},"content_base64":{"type":"string"},"content_type":{"type":"string"},"device_id":{"type":"string"}},"additionalProperties":false}`), Execute: s.mcpDecodeActivation},
		{Name: "hideck_phone_auto_answer_audio", Destructive: true, Description: "Upload auto-answer audio (WAV, AMR, AMR-WB, MP3) with the same 16 MiB limit and conversion as the web UI. Provide the file content as base64.", Schema: json.RawMessage(`{"type":"object","required":["filename","content_base64"],"properties":{"filename":{"type":"string"},"content_base64":{"type":"string"}},"additionalProperties":false}`), Execute: s.mcpAutoAnswerAudio},
		{Name: "hideck_contact_import", Destructive: true, Description: "Import contacts from a vcf or csv file. Provide the filename and base64 file content; the web import rules and 8 MiB limit apply.", Schema: json.RawMessage(`{"type":"object","required":["filename","content_base64"],"properties":{"filename":{"type":"string"},"content_base64":{"type":"string"},"device_id":{"type":"string"}},"additionalProperties":false}`), Execute: s.mcpImportContacts},
		{Name: "hideck_mbn_file_upload", Description: "Upload a raw MBN file to the existing file library. Provide base64 file content; server paths are not accepted.", Schema: json.RawMessage(`{"type":"object","required":["filename","content_base64"],"properties":{"filename":{"type":"string"},"content_base64":{"type":"string"},"model":{"type":"string"},"firmware":{"type":"string"},"source":{"type":"string"}},"additionalProperties":false}`), Execute: s.mcpUploadMBN},
		s.mcpAnnouncementTool(),
	}
}
func mcpDecodeFile(raw json.RawMessage) (mcpFileInput, []byte, error) {
	var input mcpFileInput
	if err := json.Unmarshal(raw, &input); err != nil {
		return input, nil, err
	}
	if input.Filename == "" || filepath.Base(input.Filename) != input.Filename || strings.ContainsAny(input.Filename, `\/`) {
		return input, nil, errors.New("filename must be a file name, not a host path")
	}
	content, err := base64.StdEncoding.DecodeString(input.Content)
	if err != nil {
		return input, nil, errors.New("content_base64 must be valid base64 file content")
	}
	return input, content, nil
}
func (s *Server) mcpImportContacts(ctx context.Context, raw json.RawMessage, _ mcpserver.Progress) (mcpserver.Result, error) {
	input, data, err := mcpDecodeFile(raw)
	if err != nil {
		return mcpserver.Result{}, err
	}
	if len(data) > maxContactImportBytes {
		return mcpserver.Result{}, errors.New("import file must not exceed 8MB")
	}
	result, err := s.importContactContent(ctx, contactImportInput{Name: input.Filename, DeviceID: input.DeviceID, Data: data})
	if err != nil {
		var failure *contactImportFailure
		if errors.As(err, &failure) {
			return mcpserver.Result{Failed: true, Data: map[string]any{"status_code": failure.Status, "data": map[string]any{"code": failure.Code, "message": failure.Error()}}}, nil
		}
		return mcpserver.Result{}, err
	}
	return mcpserver.Result{Data: map[string]any{"status_code": http.StatusOK, "data": result}}, nil
}
func (s *Server) mcpUploadMBN(ctx context.Context, raw json.RawMessage, _ mcpserver.Progress) (mcpserver.Result, error) {
	input, data, err := mcpDecodeFile(raw)
	if err != nil {
		return mcpserver.Result{}, err
	}
	if s.pool == nil || s.pool.MBNService() == nil {
		return mcpserver.Result{}, errors.New("MBN service not initialized")
	}
	asset, err := s.pool.MBNService().Upload(ctx, mbn.Asset{Name: input.Filename, Model: input.Model, Firmware: input.Firmware, Source: input.Source}, data)
	if err != nil {
		return mcpserver.Result{}, err
	}
	return mcpserver.Result{Data: map[string]any{"asset": asset}}, nil
}

func (s *Server) mcpAutoAnswerAudio(ctx context.Context, raw json.RawMessage, progress mcpserver.Progress) (mcpserver.Result, error) {
	input, data, err := mcpDecodeFile(raw)
	if err != nil {
		return mcpserver.Result{}, err
	}
	if len(data) > maxAutoAnswerAudioBytes {
		return mcpserver.Result{}, errors.New("auto-answer audio must not exceed 16 MiB")
	}
	call := &businessCall{ctx: ctx, headers: make(http.Header), status: http.StatusOK, progress: progress}
	if !s.requirePhone(call) {
		return mcpBusinessResult(call)
	}
	s.installAutoAnswerContent(call, input.Filename, bytes.NewReader(data))
	return mcpBusinessResult(call)
}

func (s *Server) mcpDecodeActivation(ctx context.Context, raw json.RawMessage, _ mcpserver.Progress) (mcpserver.Result, error) {
	input, data, err := mcpDecodeFile(raw)
	if err != nil {
		return mcpserver.Result{}, err
	}
	if s.pool == nil || s.pool.GetWorker(input.DeviceID) == nil {
		return mcpserver.Result{}, errors.New("device not found")
	}
	if len(data) > maxActivationUploadBytes {
		return mcpserver.Result{}, errors.New("file too large; use another screenshot or a smaller PDF")
	}
	if err := ctx.Err(); err != nil {
		return mcpserver.Result{}, err
	}
	decoded, err := esim.DecodeActivationMedia(data, input.Filename, input.ContentType)
	return mcpserver.Result{Data: map[string]any{"activation": decoded}}, err
}
