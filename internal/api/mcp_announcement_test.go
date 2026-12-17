package api

import (
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"
)

func TestDecodeMCPAnnouncementAcceptsAudioAndListenWindow(t *testing.T) {
	raw := json.RawMessage(`{"device_id":"dev-1","callee":"01000000000","filename":"notice.mp3","content_base64":"` +
		base64.StdEncoding.EncodeToString([]byte("audio")) + `","listen_seconds":12}`)
	input, err := decodeMCPAnnouncement(raw)
	if err != nil {
		t.Fatal(err)
	}
	if input.DeviceID != "dev-1" || input.Callee != "01000000000" || input.Extension != ".mp3" ||
		string(input.Audio) != "audio" || input.ListenAfter != 12*time.Second {
		t.Fatalf("decoded announcement = %+v", input)
	}
}

func TestDecodeMCPAnnouncementRejectsInvalidInput(t *testing.T) {
	audio := base64.StdEncoding.EncodeToString([]byte("audio"))
	cases := map[string]string{
		"missing device":   `{"callee":"010","filename":"a.wav","content_base64":"` + audio + `"}`,
		"missing callee":   `{"device_id":"dev-1","filename":"a.wav","content_base64":"` + audio + `"}`,
		"host path":        `{"device_id":"dev-1","callee":"010","filename":"../a.wav","content_base64":"` + audio + `"}`,
		"unsupported type": `{"device_id":"dev-1","callee":"010","filename":"a.txt","content_base64":"` + audio + `"}`,
		"empty audio":      `{"device_id":"dev-1","callee":"010","filename":"a.wav","content_base64":""}`,
		"listen too long":  `{"device_id":"dev-1","callee":"010","filename":"a.wav","content_base64":"` + audio + `","listen_seconds":61}`,
		"negative listen":  `{"device_id":"dev-1","callee":"010","filename":"a.wav","content_base64":"` + audio + `","listen_seconds":-1}`,
		"invalid base64":   `{"device_id":"dev-1","callee":"010","filename":"a.wav","content_base64":"%%%"}`,
	}
	for name, raw := range cases {
		if _, err := decodeMCPAnnouncement(json.RawMessage(raw)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
