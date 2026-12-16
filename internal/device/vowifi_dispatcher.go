package device

import (
	"context"
	"strings"
	"time"

	"github.com/iniwex5/vowifi-go/runtimehost/eventhost"
	"github.com/yibaiba/hideck/internal/smsnotify"
	"github.com/yibaiba/hideck/pkg/logger"
)

type poolVoWiFiRuntimeDispatcher struct {
	pool *Pool
}

func reportVoWiFiSMSPersistence(result chan<- error, persistErr error) {
	if result == nil {
		return
	}
	select {
	case result <- persistErr:
	default:
	}
}

func isCompatVoWiFiIncomingSMSLog(msg string) bool {
	msg = strings.TrimSpace(msg)
	return strings.HasPrefix(msg, "收到新短信 / VoWiFi\n") ||
		strings.Contains(msg, "\n通道    VoWiFi\n") ||
		strings.Contains(msg, "\n通道  VoWiFi\n")
}

func (d poolVoWiFiRuntimeDispatcher) Dispatch(ctx context.Context, e eventhost.Event) {
	if d.pool == nil || e == nil {
		return
	}
	recorder := vowifiSMSHistoryRecorder{pool: d.pool}
	var recordResult vowifiSMSRecordResult
	var receivedOn SMSIdentity
	switch v := e.(type) {
	case eventhost.SMSReceived:
		// One snapshot of the receiving SIM serves observers and notifiers,
		// so a profile switch while the message is stored cannot split them.
		var res vowifiSMSRecordResult
		var err error
		if smsnotify.ShouldSuppressReceivedSMS(v.Content) {
			res = vowifiSMSRecordResult{Suppressed: true}
		} else {
			receivedOn, err = recorder.resolveReceivedEventIdentity(v)
		}
		if err == nil && !res.Suppressed {
			// Storage, observers and the notifier below all read this event.
			v.Time = correctSMSCTimestamp(v.DevID, receivedOn.IMSI, v.Time, time.Now())
			e = v
		}
		if err == nil && !res.Suppressed {
			res, err = recorder.recordReceived(v, receivedOn)
		}
		reportVoWiFiSMSPersistence(v.PersistenceResult, err)
		if err != nil {
			logger.Warn("VoWiFi upper layer failed to store inbound SMS", "device", v.DevID, "sender", v.Sender, "err", err)
		}
		recordResult = res
		if res.Stored && !v.Incomplete {
			d.pool.notifyInboundSMS(InboundSMS{
				DeviceID: v.DevID, ICCID: receivedOn.ICCID, IMSI: receivedOn.IMSI,
				Sender: v.Sender, Content: v.Content, Time: v.Time,
			})
		}
	case eventhost.SMSSent:
		if err := recorder.RecordSent(v); err != nil {
			logger.Warn("VoWiFi upper layer failed to store outbound SMS", "device", v.DevID, "to", v.TargetURI, "err", err)
		}
	case eventhost.LocalNumberLearned:
		if err := recorder.RecordLocalNumberLearned(v); err != nil {
			logger.Warn("VoWiFi upper layer failed to persist own number", "device", v.DevID, "imsi", v.IMSI, "phone", v.Number, "err", err)
		}
	case eventhost.MWIUpdated:
		d.pool.RecordVoWiFiMWI(v.DevID, VoWiFiMWIState{
			MessagesWaiting: v.MessagesWaiting, VoiceNew: v.VoiceNew, VoiceOld: v.VoiceOld,
			Account: v.Account, UpdatedAt: v.Time,
		})
		logger.Info("VoWiFi MWI update", "device", v.DevID, "waiting", v.MessagesWaiting,
			"voice_new", v.VoiceNew, "voice_old", v.VoiceOld)
	case eventhost.CallWaiting:
		d.pool.notifyCallWaiting(v)
	}

	notifier := d.pool.getNotifier()
	if notifier == nil {
		return
	}

	if sms, ok := e.(eventhost.SMSReceived); ok {
		if smsnotify.ShouldSuppressReceivedSMS(sms.Content) {
			logger.Info("VoWiFi SMS filtered (carrier OTA/undecodable binary), not sending notification", "device", sms.DevID, "sender", sms.Sender)
			return
		}
		if recordResult.Duplicate {
			logger.Info("VoWiFi SMS duplicate (database dedup fallback), not sending duplicate notification", "device", sms.DevID, "sender", sms.Sender)
			return
		}
		if receivedOn.ICCID == "" || receivedOn.IMSI == "" {
			logger.Warn("VoWiFi SMS identity incomplete, not sending notification that may mix SIMs", "device", sms.DevID, "sender", sms.Sender)
			return
		}
		notifySMS(notifier, InboundSMS{
			DeviceID: sms.DevID, ICCID: receivedOn.ICCID, IMSI: receivedOn.IMSI,
			Sender: sms.Sender, Content: sms.Content, Time: sms.Time,
		}, "VoWiFi")
	}

	logNotify, ok := e.(eventhost.LogNotify)
	if !ok || strings.TrimSpace(logNotify.Message) == "" || isCompatVoWiFiIncomingSMSLog(logNotify.Message) {
		return
	}
	notifier.NotifyRaw(logNotify.Message)
}

func (p *Pool) notifyCallWaiting(event eventhost.CallWaiting) {
	if p == nil {
		return
	}
	notifier := p.getNotifier()
	if notifier == nil {
		return
	}
	if incoming, ok := notifier.(IncomingCallNotifier); ok {
		incoming.NotifyIncomingCall(event.DevID, event.Caller, event.Callee)
		return
	}
	notifier.NotifyRaw(formatCallWaitingNotify(event.DevID, event.Caller, event.Callee))
}

func formatCallWaitingNotify(deviceID, caller, callee string) string {
	return "Call waiting\nDevice    " + strings.TrimSpace(deviceID) +
		"\nCaller    " + strings.TrimSpace(caller) +
		"\nCallee    " + strings.TrimSpace(callee)
}
