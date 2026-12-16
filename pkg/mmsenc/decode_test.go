package mmsenc

import (
	"bytes"
	"testing"
	"time"
)

func uintvar(v int) []byte {
	if v < 0x80 {
		return []byte{byte(v)}
	}
	var out []byte
	out = append(out, byte(v&0x7F))
	v >>= 7
	for v > 0 {
		out = append([]byte{byte(v&0x7F) | 0x80}, out...)
		v >>= 7
	}
	return out
}

func withLength(b []byte) []byte {
	if len(b) < 31 {
		return append([]byte{byte(len(b))}, b...)
	}
	return append(append([]byte{31}, uintvar(len(b))...), b...)
}

func cstr(s string) []byte { return append([]byte(s), 0) }

func part(headers, data []byte) []byte {
	out := append(uintvar(len(headers)), uintvar(len(data))...)
	out = append(out, headers...)
	return append(out, data...)
}

func sampleRetrieveConf() []byte {
	var pdu []byte
	pdu = append(pdu, 0x8C, 0x84)    // X-Mms-Message-Type: m-retrieve-conf
	pdu = append(pdu, 0x98)          // X-Mms-Transaction-Id
	pdu = append(pdu, cstr("T1")...) //
	pdu = append(pdu, 0x8D, 0x92)    // X-Mms-MMS-Version 1.2
	pdu = append(pdu, 0x89)          // From
	pdu = append(pdu, withLength(append([]byte{0x80}, cstr("01012345678/TYPE=PLMN")...))...)
	pdu = append(pdu, 0x96) // Subject (utf-8)
	pdu = append(pdu, withLength(append([]byte{0xEA}, cstr("안녕")...))...)
	pdu = append(pdu, 0x85, 0x04, 0x65, 0x00, 0x00, 0x00) // Date
	ct := []byte{0xB3}                                    // application/vnd.wap.multipart.related
	ct = append(ct, 0x8A)
	ct = append(ct, cstr("<smil>")...)
	ct = append(ct, 0x89)
	ct = append(ct, cstr("application/smil")...)
	pdu = append(pdu, 0x84)
	pdu = append(pdu, withLength(ct)...)

	smilHeaders := append(cstr("application/smil"), 0xC0)
	smilHeaders = append(smilHeaders, cstr("\"<smil>")...)
	textHeaders := withLength([]byte{0x83, 0x81, 0xEA})
	textHeaders = append(textHeaders, 0x8E)
	textHeaders = append(textHeaders, cstr("text.txt")...)
	imageHeaders := withLength(append([]byte{0x9E, 0x85}, cstr("a.jpg")...))
	eucHeaders := withLength([]byte{0x83, 0x81, 0xA6}) // charset EUC-KR (38)

	pdu = append(pdu, uintvar(4)...)
	pdu = append(pdu, part(smilHeaders, []byte("<smil></smil>"))...)
	pdu = append(pdu, part(textHeaders, []byte("안녕하세요 MMS"))...)
	pdu = append(pdu, part(imageHeaders, []byte{0xFF, 0xD8, 0xFF, 0xE0})...)
	pdu = append(pdu, part(eucHeaders, []byte{0xB0, 0xA1})...)
	return pdu
}

func TestDecodeRetrieveConf(t *testing.T) {
	msg, err := Decode(sampleRetrieveConf())
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if msg.MessageType != MessageTypeRetrieveConf {
		t.Fatalf("message type = 0x%x", msg.MessageType)
	}
	if msg.From != "01012345678" {
		t.Fatalf("from = %q", msg.From)
	}
	if msg.Subject != "안녕" {
		t.Fatalf("subject = %q", msg.Subject)
	}
	if want := time.Unix(0x65000000, 0).UTC(); !msg.Date.Equal(want) {
		t.Fatalf("date = %v, want %v", msg.Date, want)
	}
	if msg.ContentType != "application/vnd.wap.multipart.related" {
		t.Fatalf("content type = %q", msg.ContentType)
	}
	if len(msg.Parts) != 4 {
		t.Fatalf("parts = %d, want 4", len(msg.Parts))
	}
	smil, text, image, euc := msg.Parts[0], msg.Parts[1], msg.Parts[2], msg.Parts[3]
	if smil.ContentType != "application/smil" || smil.ContentID != "smil" {
		t.Fatalf("smil part = %+v", smil)
	}
	if !text.IsText() || text.Text() != "안녕하세요 MMS" || text.Name != "text.txt" {
		t.Fatalf("text part = %+v (%q)", text, text.Text())
	}
	if !image.IsImage() || image.ContentType != "image/jpeg" || image.Name != "a.jpg" ||
		!bytes.Equal(image.Data, []byte{0xFF, 0xD8, 0xFF, 0xE0}) {
		t.Fatalf("image part = %+v", image)
	}
	if euc.Text() != "가" {
		t.Fatalf("EUC-KR text = %q", euc.Text())
	}
}

func TestDecodeRejectsTruncatedMultipart(t *testing.T) {
	pdu := sampleRetrieveConf()
	if _, err := Decode(pdu[:len(pdu)-3]); err == nil {
		t.Fatal("truncated multipart must fail")
	}
}

func TestDecodeNotificationContentLocation(t *testing.T) {
	var pdu []byte
	pdu = append(pdu, 0x8C, 0x82, 0x98)
	pdu = append(pdu, cstr("63vQCFH000DGV00")...)
	pdu = append(pdu, 0x8D, 0x92, 0x83)
	pdu = append(pdu, cstr("http://s-mmsc.ktfwing.com:9083/63vQCFH000DGV00")...)
	msg, err := Decode(pdu)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if msg.MessageType != MessageTypeNotificationInd || msg.ContentLocation != "http://s-mmsc.ktfwing.com:9083/63vQCFH000DGV00" {
		t.Fatalf("notification = %+v", msg)
	}
}
