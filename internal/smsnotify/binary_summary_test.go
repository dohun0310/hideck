package smsnotify

import (
	"strings"
	"testing"
)

// garbledKMMSNotification mimics a KT MMS notification payload as delivered by
// the QMI inbound path: raw WSP/MMS-Notification bytes stringified without
// binary classification, with a few readable fragments (transaction id, MMSC
// URL, Korean notice text) embedded in control characters.
func garbledKMMSNotification() string {
	return "\x12\x04\x36\x33\x76\x51\x43\x46\x48\x30\x30\x30\x44\x47\x56\x30\x30" +
		"\x00\x83http://s-mmsc.ktfwing.com:9083/mmsc\x00" +
		"\x1a[안내] 명의도용방지 서비스\x04\x05"
}

func TestSummarizeBinaryNotificationReplacesGarbledMMSNotification(t *testing.T) {
	got := SummarizeBinaryNotification("01012345678", garbledKMMSNotification())
	if got == garbledKMMSNotification() {
		t.Fatal("garbled MMS notification must not pass through unchanged")
	}
	if !strings.HasPrefix(got, "[MMS 알림] 01012345678 — ") {
		t.Fatalf("unexpected summary format: %q", got)
	}
	if !strings.Contains(got, "명의도용방지") {
		t.Fatalf("summary should keep the readable notice fragment: %q", got)
	}
	for _, r := range got {
		if r < 0x20 && r != '\t' && r != '\n' {
			t.Fatalf("summary still contains control characters: %q", got)
		}
	}
}

func TestSummarizeBinaryNotificationKeepsContentLocationLine(t *testing.T) {
	got := SummarizeBinaryNotification("01012345678", garbledKMMSNotification())
	const url = "http://s-mmsc.ktfwing.com:9083/mmsc"
	if !strings.HasSuffix(got, "\n"+url) {
		t.Fatalf("summary should end with the content location line: %q", got)
	}
	if ExtractMMSContentURL(got) != url {
		t.Fatalf("content location not recoverable from summary %q", got)
	}
	if again := SummarizeBinaryNotification("01012345678", got); again != got {
		t.Fatalf("summary is not a fixed point: %q -> %q", got, again)
	}
}

func TestSummarizeBinaryNotificationFallsBackToMMSCLink(t *testing.T) {
	content := "\x01\x02\x03\x04\x05\x06\x07\x08\x09http://s-mmsc.ktfwing.com:9083/mmsc\x0a\x0b\x0c\x0d"
	got := SummarizeBinaryNotification("", content)
	if !strings.HasPrefix(got, "[MMS 알림]") {
		t.Fatalf("unexpected summary format: %q", got)
	}
	if !strings.Contains(got, "s-mmsc.ktfwing.com") {
		t.Fatalf("summary should keep the MMSC URL: %q", got)
	}
}

func TestSummarizeBinaryNotificationLeavesNormalText(t *testing.T) {
	cases := []string{
		"正常文本消息，一切正常。",
		"Your verification code is 123456.",
		"MMS를 수신하려면 설정을 확인하세요.",
		"명의도용방지 서비스 안내: http://example.com/notice",
		"short",
		"",
		"   ",
	}
	for _, content := range cases {
		if got := SummarizeBinaryNotification("10086", content); got != content {
			t.Fatalf("normal text %q was modified to %q", content, got)
		}
	}
}

func TestSummarizeBinaryNotificationLeavesDecodedSummaries(t *testing.T) {
	cases := []string{
		"[MMS Notification]\ndest_port=2948\nurl=http://mms.example.com\nraw=0102030405",
		"[SIM OTA 23.048]\nspi=0x1122\ndecrypt=not_attempted\nsecurity=可能加密\nraw=00112233",
		"[OMA CP 运营商配置短信]\n📋 NAPDEF\nraw=0102030405",
		"[二进制数据]\nraw=deadbeef",
		"[OMA CP carrier provisioning SMS]\n📋 NAPDEF\nraw=0102030405",
		"[Binary data]\nraw=deadbeef",
		"[Binary data]",
		"[二进制数据]",
	}
	for _, content := range cases {
		if got := SummarizeBinaryNotification("10086", content); got != content {
			t.Fatalf("decoded summary %q was modified to %q", content, got)
		}
	}
}

func TestSummarizeBinaryNotificationFlagsControlCharHeavyPayload(t *testing.T) {
	content := "\x01\x02\x03\x04\x05\x06\x07\x08abc"
	got := SummarizeBinaryNotification("svc", content)
	if !strings.HasPrefix(got, "[이진 데이터] svc") {
		t.Fatalf("unexpected summary format: %q", got)
	}
	if strings.Contains(got, "\x01") {
		t.Fatalf("summary still contains control characters: %q", got)
	}
}

func TestSummarizeBinaryNotificationFlagsInvalidUTF8(t *testing.T) {
	content := "hello \xff\xfe world\x00\x01"
	got := SummarizeBinaryNotification("svc", content)
	if got == content {
		t.Fatal("invalid UTF-8 payload must be summarized")
	}
	if !strings.HasPrefix(got, "[이진 데이터]") {
		t.Fatalf("unexpected summary format: %q", got)
	}
}

func TestSummarizeBinaryNotificationKeepsMultiLineText(t *testing.T) {
	content := "line one\nline two\n\x03"
	if got := SummarizeBinaryNotification("svc", content); got != content {
		t.Fatalf("multi-line text with a single control char was modified to %q", got)
	}
}
