package notify

import (
	"strings"

	"github.com/yibaiba/hideck/internal/phone"
)

// NotifyAutoAnswerRecording publishes the recording produced by a headless
// automatic answer. Channels without media support still receive the text.
func (m *Manager) NotifyAutoAnswerRecording(notification phone.AutoAnswerRecordingNotification) {
	if m == nil || m.channelCount() == 0 {
		return
	}
	deviceID := strings.TrimSpace(notification.DeviceID)
	peer := strings.TrimSpace(notification.Peer)
	recordingPath := strings.TrimSpace(notification.RecordingPath)
	recordingName := strings.TrimSpace(notification.RecordingName)
	if recordingPath == "" || recordingName == "" {
		return
	}
	region := m.phoneNumberRegion(deviceID)
	fields := []string{"Auto-answer recording", "Device    " + m.deviceLabel(deviceID)}
	fields = append(fields, phoneIdentityFieldsWithRegion("Caller", peer, region)...)
	fields = append(fields, "Recording    "+recordingName)
	ctx := NotificationContext{
		Event: "call_recording", Title: "Auto-answer recording", Text: strings.Join(fields, "\n"),
		DeviceID: deviceID, DeviceName: m.resolveDeviceName(deviceID), Number: peer, Timestamp: notification.At,
	}
	fillPhoneIdentityWithRegion(&ctx, peer, region)
	m.broadcastWithAttachments(ctx, []CommandAttachment{{
		Type: "audio", Recording: recordingName, ContentType: "audio/mpeg",
		Path: recordingPath, Codec: "MP3",
	}})
}
