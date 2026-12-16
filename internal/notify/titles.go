package notify

import "strings"

func (c NotificationContext) NotificationTitle() string {
	if title := strings.TrimSpace(c.Title); title != "" {
		return title
	}
	return notificationTitle(c.Event)
}

func notificationTitle(event string) string {
	switch strings.ToLower(strings.TrimSpace(event)) {
	case "sms_received":
		return "New SMS"
	case "incoming_call":
		return "Incoming call"
	case "call_missed":
		return "Missed call"
	case "call_rejected":
		return "Call rejected"
	case "call_busy":
		return "Busy"
	case "call_failed":
		return "Call failed"
	case "call_completed", "call_ended":
		return "Call ended"
	case "ip_rotated":
		return "Public IP rotated"
	case "wecom_test", "bark_test", "webhook_test":
		return "Notification test"
	default:
		return "HiDeck notification"
	}
}

func callResultTitle(status, reason string) string {
	switch strings.ToLower(strings.TrimSpace(reason)) {
	case "local_hangup":
		return "Hung up"
	case "remote_bye", "remote_hangup":
		return "Remote party hung up"
	case "local_reject", "rejected":
		return "Call rejected"
	case "remote_cancel":
		return "Missed call"
	case "device_busy", "busy":
		return "Busy"
	}
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "completed":
		return "Call ended"
	case "missed":
		return "Missed call"
	case "rejected":
		return "Call rejected"
	case "busy":
		return "Busy"
	case "failed":
		return "Call failed"
	}
	if title := strings.TrimSpace(status); title != "" {
		return title
	}
	return "Call ended"
}

func notificationLines(title string, fields ...string) string {
	var b strings.Builder
	b.WriteString(strings.TrimSpace(title))
	for i := 0; i+1 < len(fields); i += 2 {
		key := strings.TrimSpace(fields[i])
		value := strings.TrimSpace(fields[i+1])
		if key == "" || value == "" {
			continue
		}
		b.WriteByte('\n')
		b.WriteString(key)
		b.WriteString("    ")
		b.WriteString(value)
	}
	return b.String()
}
