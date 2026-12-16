package db

import (
	"github.com/yibaiba/hideck/internal/smsnotify"
	"github.com/yibaiba/hideck/pkg/logger"
	"gorm.io/gorm"
)

// smsBinarySummaryBatch bounds the keyset pagination of the rewrite scan.
const smsBinarySummaryBatch = 500

type smsBinarySummaryRow struct {
	ID      uint   `gorm:"column:id"`
	Sender  string `gorm:"column:sender"`
	Content string `gorm:"column:content"`
	ICCID   string `gorm:"column:iccid"`
	Peer    string `gorm:"column:peer"`
}

// MigrateSMSBinarySummaries rewrites received SMS rows that were stored before
// the inbound summarization fix (commit 0b3eaee4) landed, replacing garbled
// binary/WAP push/MMS notification payloads with the readable summary that
// smsnotify.SummarizeBinaryNotification produces for new messages.
//
// The migration is idempotent and conservative:
//   - only received rows (type = 1) are scanned;
//   - multipart fragment-session rows are skipped, because their content is
//     reassembled and compared byte-for-byte on redelivery
//     (reconcileReceivedMultipartSMS content-conflict guard);
//   - a row is updated only when SummarizeBinaryNotification changes its
//     content, so normal text SMS pass through byte-identical;
//   - SummarizeBinaryNotification treats its own summary labels as decoded
//     markers, so a stored summary is a fixed point and re-running the
//     migration after the first pass updates nothing.
//
// Threads whose latest received message was rewritten get their
// sms_contacts.last_content preview rebuilt so the web SMS panel list no
// longer shows the raw bytes either.
func MigrateSMSBinarySummaries(database *gorm.DB) error {
	if database == nil || !database.Migrator().HasTable("sms") {
		return nil
	}
	rewritten := 0
	threads := map[smsContactIdentity]struct{}{}
	var lastID uint
	for {
		var rows []smsBinarySummaryRow
		err := database.Model(&SMS{}).
			Select("id", "sender", "content", "iccid", "peer").
			Where("type = ? AND (fragment_session_key IS NULL OR fragment_session_key = '') AND id > ?",
				smsTypeIncoming, lastID).
			Order("id ASC").
			Limit(smsBinarySummaryBatch).
			Find(&rows).Error
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			break
		}
		for i := range rows {
			row := &rows[i]
			lastID = row.ID
			summarized := smsnotify.SummarizeBinaryNotification(row.Sender, row.Content)
			if summarized == row.Content {
				continue
			}
			if err := database.Model(&SMS{}).
				Where("id = ?", row.ID).
				UpdateColumn("content", summarized).Error; err != nil {
				return err
			}
			rewritten++
			if row.ICCID != "" && row.Peer != "" {
				threads[smsContactIdentity{iccid: CanonicalICCID(row.ICCID), peer: row.Peer}] = struct{}{}
			}
		}
		if len(rows) < smsBinarySummaryBatch {
			break
		}
	}
	if rewritten == 0 {
		return nil
	}
	logger.Sugar.Infof("SMS binary summary migration: rewrote %d garbled received message(s)", rewritten)
	return database.Transaction(func(tx *gorm.DB) error {
		for identity := range threads {
			if _, err := rebuildSMSContactTx(tx, identity.iccid, identity.peer); err != nil {
				return err
			}
		}
		return nil
	})
}
