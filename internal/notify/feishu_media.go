//go:build !(linux && arm)

package notify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	lark "github.com/larksuite/oapi-sdk-go/v3"
	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
	"github.com/yibaiba/hideck/pkg/logger"
)

const feishuFileMaxSize = 30 * 1024 * 1024

type feishuMediaAPI interface {
	Upload(ctx context.Context, filename, fileType string, durationMs int, body io.Reader) (string, error)
	SendMedia(ctx context.Context, chatID, fileKey, msgType string) error
}

type feishuSendPlan struct {
	path     string
	filename string
	fileType string
	msgType  string
	duration int
}

type feishuSDKMedia struct {
	client *lark.Client
}

func (f *FeishuChannel) deliverCommandResult(msg *larkim.EventMessage, text string, attachments []CommandAttachment) {
	f.replyToMessage(msg, text)
	if len(attachments) == 0 {
		return
	}
	var notes []string
	for _, attachment := range attachments {
		if err := f.sendRecording(msg, attachment); err != nil {
			logger.Warn("failed to send Feishu recording", "err", err)
			notes = append(notes, err.Error())
		}
	}
	if len(notes) > 0 {
		f.replyToMessage(msg, "Recording delivery failed\nReason    "+strings.Join(notes, "; "))
	}
}

func (f *FeishuChannel) sendRecording(msg *larkim.EventMessage, attachment CommandAttachment) error {
	if f == nil {
		return errors.New("Feishu channel is not initialized")
	}
	chatID := feishuMessageChatID(msg)
	if chatID == "" && len(f.chatIDs) > 0 {
		chatID = f.chatIDs[0]
	}
	if chatID == "" {
		return errors.New("Feishu conversation is missing a Chat ID")
	}
	return f.sendRecordingToChat(chatID, attachment)
}

func (f *FeishuChannel) SendNotificationWithAttachments(ctx NotificationContext, attachments []CommandAttachment) error {
	chatIDs := f.notificationChatIDs()
	if len(chatIDs) == 0 {
		return errors.New("Feishu has no bound Chat ID yet; send this bot a message first")
	}
	var sendErrors []error
	for _, chatID := range chatIDs {
		for _, attachment := range attachments {
			if err := f.sendRecordingToChat(chatID, attachment); err != nil {
				sendErrors = append(sendErrors, err)
			}
		}
		if err := f.sendToChat(chatID, ctx.Text); err != nil {
			sendErrors = append(sendErrors, err)
		}
	}
	return errors.Join(sendErrors...)
}

func (f *FeishuChannel) sendRecordingToChat(chatID string, attachment CommandAttachment) error {
	plan, err := f.prepareFeishuSend(attachment)
	if err != nil {
		return err
	}
	file, err := os.Open(plan.path)
	if err != nil {
		return fmt.Errorf("failed to open Feishu recording: %w", err)
	}
	defer file.Close()
	media := f.media
	if media == nil {
		media = feishuSDKMedia{client: f.client}
	}
	fileKey, err := media.Upload(context.Background(), plan.filename, plan.fileType, plan.duration, file)
	if err != nil {
		return err
	}
	return media.SendMedia(context.Background(), strings.TrimSpace(chatID), fileKey, plan.msgType)
}

func (f *FeishuChannel) prepareFeishuSend(attachment CommandAttachment) (feishuSendPlan, error) {
	path, name, err := feishuRecordingFile(attachment)
	if err != nil {
		return feishuSendPlan{}, err
	}
	// Official Feishu voice bubbles only accept opus. The existing recording
	// stack (lame / AMR) cannot encode opus, so keep the playable file card.
	if strings.EqualFold(filepath.Ext(path), ".opus") {
		return feishuSendPlan{
			path: path, filename: replaceAudioExtension(filepath.Base(name), ".opus"),
			fileType: larkim.FileTypeOpus, msgType: "audio",
		}, nil
	}
	return feishuSendPlan{
		path: path, filename: name, fileType: larkim.FileTypeStream, msgType: "file",
	}, nil
}

func replaceAudioExtension(name, ext string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "recording" + ext
	}
	return strings.TrimSuffix(name, filepath.Ext(name)) + ext
}

func feishuRecordingFile(attachment CommandAttachment) (string, string, error) {
	candidates := []struct {
		path string
		name string
	}{
		{strings.TrimSpace(attachment.Path), strings.TrimSpace(attachment.Recording)},
		{strings.TrimSpace(attachment.SourcePath), ""},
	}
	for _, candidate := range candidates {
		if candidate.path == "" {
			continue
		}
		info, err := os.Stat(candidate.path)
		if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 {
			continue
		}
		if info.Size() > feishuFileMaxSize {
			return "", "", fmt.Errorf("recording size %d exceeds the Feishu 30 MiB limit", info.Size())
		}
		name := candidate.name
		if name == "" {
			name = filepath.Base(candidate.path)
		}
		return candidate.path, name, nil
	}
	return "", "", errors.New("recording file is unavailable")
}

func feishuMessageChatID(msg *larkim.EventMessage) string {
	if msg == nil || msg.ChatId == nil {
		return ""
	}
	return strings.TrimSpace(*msg.ChatId)
}

func (m feishuSDKMedia) Upload(ctx context.Context, filename, fileType string, durationMs int, body io.Reader) (string, error) {
	if m.client == nil {
		return "", errors.New("Feishu client is not initialized")
	}
	filename = strings.TrimSpace(filename)
	if filename == "" {
		filename = "recording.bin"
	}
	fileType = strings.TrimSpace(fileType)
	if fileType == "" {
		fileType = larkim.FileTypeStream
	}
	builder := larkim.NewCreateFileReqBodyBuilder().
		FileType(fileType).
		FileName(filename).
		File(body)
	if durationMs > 0 {
		builder = builder.Duration(durationMs)
	}
	req := larkim.NewCreateFileReqBuilder().Body(builder.Build()).Build()
	resp, err := m.client.Im.File.Create(ctx, req)
	if err != nil {
		return "", fmt.Errorf("failed to upload Feishu recording: %w", err)
	}
	if !resp.Success() || resp.Data == nil || strings.TrimSpace(ptrText(resp.Data.FileKey)) == "" {
		return "", fmt.Errorf("failed to upload Feishu recording: %s", feishuAPIError(resp.Code, resp.Msg))
	}
	return strings.TrimSpace(*resp.Data.FileKey), nil
}

func (m feishuSDKMedia) SendMedia(ctx context.Context, chatID, fileKey, msgType string) error {
	if m.client == nil {
		return errors.New("Feishu client is not initialized")
	}
	msgType = strings.TrimSpace(msgType)
	if msgType == "" {
		msgType = "file"
	}
	content, err := json.Marshal(map[string]string{"file_key": fileKey})
	if err != nil {
		return err
	}
	req := larkim.NewCreateMessageReqBuilder().
		ReceiveIdType("chat_id").
		Body(larkim.NewCreateMessageReqBodyBuilder().
			ReceiveId(chatID).
			MsgType(msgType).
			Content(string(content)).
			Build()).
		Build()
	resp, err := m.client.Im.Message.Create(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to send Feishu recording: %w", err)
	}
	if !resp.Success() {
		return fmt.Errorf("failed to send Feishu recording: %s", feishuAPIError(resp.Code, resp.Msg))
	}
	return nil
}

func feishuAPIError(code int, message string) string {
	message = strings.TrimSpace(message)
	if message == "" {
		return fmt.Sprintf("Feishu API error %d", code)
	}
	return fmt.Sprintf("Feishu API error %d: %s", code, message)
}

func ptrText(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
