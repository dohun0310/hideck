package device

import (
	"strings"
	"testing"
	"time"

	"github.com/yibaiba/hideck/pkg/smscodec"
)

// garbledQMIKMMSNotification mimics the KT MMS notification payload as the QMI
// inbound path delivers it: the raw WSP bytes have been stringified by
// qmimanager.DecodeIncomingSMSPDU without binary classification.
func garbledQMIKMMSNotification() string {
	return "\x12\x04\x36\x33\x76\x51\x43\x46\x48\x30\x30\x30\x44\x47\x56\x30\x30" +
		"\x00\x83http://s-mmsc.ktfwing.com:9083/mmsc\x00" +
		"\x1a[안내] 명의도용방지 서비스\x04\x05"
}

func newBinarySummaryTestWorker(t *testing.T) (*Worker, *smsIdentityStoreStub) {
	t.Helper()
	pool, store := smsTestPool("wwan0", SMSIdentity{ICCID: "iccid-bin", IMSI: "imsi-bin"})
	worker := &Worker{ID: "wwan0", Pool: pool, reassembler: smscodec.NewReassembler()}
	setWorkerSMSIdentity(worker, SMSIdentity{ICCID: "iccid-bin", IMSI: "imsi-bin"})
	pool.workers[worker.ID] = worker
	return worker, store
}

func TestProcessSMSWithIdentityStoresReadableSummaryForGarbledMMSNotification(t *testing.T) {
	worker, store := newBinarySummaryTestWorker(t)
	garbled := garbledQMIKMMSNotification()

	if err := worker.processSMSWithIdentity(SMSIdentity{ICCID: "iccid-bin", IMSI: "imsi-bin"}, inboundSMSRecord{
		Sender: "01012345678", Content: garbled, Timestamp: time.Now(),
	}); err != nil {
		t.Fatalf("processSMSWithIdentity() error = %v", err)
	}
	if len(store.saved) != 1 {
		t.Fatalf("saved = %d, want 1", len(store.saved))
	}
	content := store.saved[0].message.Content
	if content == garbled {
		t.Fatal("garbled MMS notification was stored verbatim")
	}
	if !strings.HasPrefix(content, "[MMS 알림] 01012345678 — ") {
		t.Fatalf("stored content is not a readable summary: %q", content)
	}
	if !strings.Contains(content, "명의도용방지") {
		t.Fatalf("stored summary lost the readable fragment: %q", content)
	}
}

func TestProcessSMSWithIdentityKeepsNormalSMSUntouched(t *testing.T) {
	worker, store := newBinarySummaryTestWorker(t)
	normal := "normal text message 12345"

	if err := worker.processSMSWithIdentity(SMSIdentity{ICCID: "iccid-bin", IMSI: "imsi-bin"}, inboundSMSRecord{
		Sender: "10086", Content: normal, Timestamp: time.Now(),
	}); err != nil {
		t.Fatalf("processSMSWithIdentity() error = %v", err)
	}
	if len(store.saved) != 1 || store.saved[0].message.Content != normal {
		t.Fatalf("saved = %+v, want content %q", store.saved, normal)
	}
}

func TestProcessSMSWithIdentityKeepsDecodedBinarySummariesUntouched(t *testing.T) {
	worker, store := newBinarySummaryTestWorker(t)
	// Content already classified by smscodec.DecodeDeliverTPDU must survive.
	decoded := "[MMS Notification]\ndest_port=2948\nurl=http://mms.example.com\nraw=0102030405"

	if err := worker.processSMSWithIdentity(SMSIdentity{ICCID: "iccid-bin", IMSI: "imsi-bin"}, inboundSMSRecord{
		Sender: "mmsc", Content: decoded, Timestamp: time.Now(),
	}); err != nil {
		t.Fatalf("processSMSWithIdentity() error = %v", err)
	}
	if len(store.saved) != 1 || store.saved[0].message.Content != decoded {
		t.Fatalf("saved = %+v, want decoded summary %q", store.saved, decoded)
	}
}
