package notify

import "testing"

func TestNotificationTitleByEvent(t *testing.T) {
	tests := []struct {
		event string
		want  string
	}{
		{event: "sms_received", want: "New SMS"},
		{event: "incoming_call", want: "Incoming call"},
		{event: "call_missed", want: "Missed call"},
		{event: "call_rejected", want: "Call rejected"},
		{event: "call_busy", want: "Busy"},
		{event: "call_failed", want: "Call failed"},
		{event: "call_completed", want: "Call ended"},
		{event: "call_ended", want: "Call ended"},
		{event: "ip_rotated", want: "Public IP rotated"},
		{event: "wecom_test", want: "Notification test"},
		{event: "", want: "HiDeck notification"},
	}
	for _, test := range tests {
		if got := notificationTitle(test.event); got != test.want {
			t.Fatalf("notificationTitle(%q) = %q, want %q", test.event, got, test.want)
		}
	}
}

func TestNotificationContextUsesExplicitTitle(t *testing.T) {
	ctx := NotificationContext{Event: "call_completed", Title: "Remote party hung up"}
	if got := ctx.NotificationTitle(); got != "Remote party hung up" {
		t.Fatalf("title = %q", got)
	}
}

func TestWeComTemplateTitleFollowsCallResult(t *testing.T) {
	values := weComTemplateValues(NotificationContext{
		Event: "call_missed",
		Title: "Missed call",
		Text:  "Missed call\nDevice    wwan1\nCaller    18599996654",
	})
	if values["title"] != "Missed call" {
		t.Fatalf("wecom title = %q", values["title"])
	}
}
