package db

import (
	"strings"
	"testing"
	"time"
)

// garbledStoredMMSNotification mimics a garbled binary/MMS notification body
// as stored by the inbound path before commit 0b3eaee4: raw payload bytes
// stringified with a few readable fragments (MMSC URL, Korean notice text).
func garbledStoredMMSNotification() string {
	return "\x12\x04\x36\x33\x76\x51\x43\x46\x48\x30\x30\x30\x44\x47\x56\x30\x30" +
		"\x00\x83http://s-mmsc.ktfwing.com:9083/mmsc\x00" +
		"\x1a[안내] 명의도용방지 서비스\x04\x05"
}

func seedStoredSMS(t *testing.T, sms SMS) SMS {
	t.Helper()
	if err := DB.Create(&sms).Error; err != nil {
		t.Fatalf("seed sms: %v", err)
	}
	return sms
}

func storedSMSContent(t *testing.T, id uint) string {
	t.Helper()
	var content string
	if err := DB.Model(&SMS{}).Select("content").Where("id = ?", id).Scan(&content).Error; err != nil {
		t.Fatalf("read sms content: %v", err)
	}
	return content
}

func TestMigrateSMSBinarySummariesRewritesGarbledRowsAndIsIdempotent(t *testing.T) {
	openTestDB(t)
	base := time.Date(2026, 9, 5, 8, 0, 0, 0, time.UTC)
	// Canonical ICCID: MigrateSMSCanonicalICCID has already normalized stored
	// rows before this migration runs in Init.
	const iccid = "8944000000000000701"
	garbled := garbledStoredMMSNotification()
	normal := "正常文本消息，一切正常。Your verification code is 123456."

	// Thread "+8210": the garbled row is the latest message, so the contact
	// preview must be rebuilt to the readable summary as well.
	normalRow := seedStoredSMS(t, SMS{
		IMSI: "IMSI_BINARY_SUMMARY", ICCID: iccid, Peer: "+8210", Sender: "10086",
		Content: normal, Type: 1, Status: 1, Timestamp: base,
	})
	garbledRow := seedStoredSMS(t, SMS{
		IMSI: "IMSI_BINARY_SUMMARY", ICCID: iccid, Peer: "+8210", Sender: "01012345678",
		Content: garbled, Type: 1, Status: 1, Timestamp: base.Add(time.Second),
	})
	// Outbound row with the same garbled body: the migration only rewrites
	// received messages.
	outboundRow := seedStoredSMS(t, SMS{
		IMSI: "IMSI_BINARY_SUMMARY", ICCID: iccid, Peer: "+8299",
		Sender: "01055559999", Recipient: "01012345678",
		Content: garbled, Type: 2, Status: 2, Timestamp: base.Add(2 * time.Second),
	})
	// Multipart fragment-session row: content is compared byte-for-byte on
	// redelivery (reconcileReceivedMultipartSMS), so it must stay untouched.
	fragmentRow := seedStoredSMS(t, SMS{
		IMSI: "IMSI_BINARY_SUMMARY", ICCID: iccid, Peer: "+8220", Sender: "2948",
		Content: garbled, Type: 1, Status: 1, Timestamp: base.Add(3 * time.Second),
		FragmentSessionKey: "atsms:parts:group:x:1",
	})
	// Already-stored readable summary: must be a fixed point.
	storedSummary := "[MMS 알림] 01012345678 — [안내] 명의도용방지 서비스"
	summaryRow := seedStoredSMS(t, SMS{
		IMSI: "IMSI_BINARY_SUMMARY", ICCID: iccid, Peer: "+8230", Sender: "01012345678",
		Content: storedSummary, Type: 1, Status: 1, Timestamp: base.Add(4 * time.Second),
	})

	if err := DB.Create(&SMSContact{
		IMSI: "IMSI_BINARY_SUMMARY", ICCID: iccid, Peer: "+8210",
		LastSMSID: garbledRow.ID, LastTimestamp: garbledRow.Timestamp,
		LastContent: garbled, LastType: 1,
	}).Error; err != nil {
		t.Fatalf("seed contact: %v", err)
	}

	if err := MigrateSMSBinarySummaries(DB); err != nil {
		t.Fatalf("first migration run: %v", err)
	}

	rewritten := storedSMSContent(t, garbledRow.ID)
	if rewritten == garbled {
		t.Fatal("garbled received row was not rewritten")
	}
	if !strings.HasPrefix(rewritten, "[MMS 알림] 01012345678 — ") {
		t.Fatalf("rewritten content is not a readable summary: %q", rewritten)
	}
	if !strings.Contains(rewritten, "명의도용방지") {
		t.Fatalf("rewritten summary lost the readable fragment: %q", rewritten)
	}
	if got := storedSMSContent(t, normalRow.ID); got != normal {
		t.Fatalf("normal text row was modified: %q", got)
	}
	if got := storedSMSContent(t, outboundRow.ID); got != garbled {
		t.Fatalf("outbound row was modified: %q", got)
	}
	if got := storedSMSContent(t, fragmentRow.ID); got != garbled {
		t.Fatalf("multipart fragment-session row was modified: %q", got)
	}
	if got := storedSMSContent(t, summaryRow.ID); got != storedSummary {
		t.Fatalf("already-stored summary was modified: %q", got)
	}

	// The web SMS panel contact-list preview must be readable as well.
	var contact SMSContact
	if err := DB.Where("iccid = ? AND peer = ?", iccid, "+8210").First(&contact).Error; err != nil {
		t.Fatalf("load contact: %v", err)
	}
	if contact.LastContent == garbled {
		t.Fatalf("contact preview still shows garbled bytes: %q", contact.LastContent)
	}
	if !strings.HasPrefix(contact.LastContent, "[MMS 알림] 01012345678 — ") {
		t.Fatalf("contact preview is not a readable summary: %q", contact.LastContent)
	}

	snapshot := map[uint]string{
		garbledRow.ID: rewritten, normalRow.ID: normal, outboundRow.ID: garbled,
		fragmentRow.ID: garbled, summaryRow.ID: storedSummary,
	}
	if err := MigrateSMSBinarySummaries(DB); err != nil {
		t.Fatalf("second migration run: %v", err)
	}
	for id, want := range snapshot {
		if got := storedSMSContent(t, id); got != want {
			t.Fatalf("second run changed row %d: %q -> %q", id, want, got)
		}
	}
	var contactAfter SMSContact
	if err := DB.Where("iccid = ? AND peer = ?", iccid, "+8210").First(&contactAfter).Error; err != nil {
		t.Fatalf("reload contact: %v", err)
	}
	if contactAfter.LastContent != contact.LastContent {
		t.Fatalf("second run changed contact preview: %q -> %q", contact.LastContent, contactAfter.LastContent)
	}
}

func TestMigrateSMSBinarySummariesNoopOnCleanDatabase(t *testing.T) {
	openTestDB(t)
	if err := MigrateSMSBinarySummaries(DB); err != nil {
		t.Fatalf("migration on empty table: %v", err)
	}
	if err := MigrateSMSBinarySummaries(nil); err != nil {
		t.Fatalf("migration with nil database: %v", err)
	}
}
