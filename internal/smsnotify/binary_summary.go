package smsnotify

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Summary labels produced by SummarizeBinaryNotification itself. They double
// as decoded markers so the summarizer is a fixed point on its own output.
const (
	mmsNotificationSummaryLabel = "[MMS 알림]"
	binaryDataURLSummaryLabel   = "[이진 데이터]"
)

// decodedBinarySummaryMarkers identify content that is already a readable
// binary summary: decoded output of pkg/smscodec (or its vendored copies), or
// a summary produced by SummarizeBinaryNotification itself. Content carrying
// one of these markers must pass through untouched. Treating the produced
// labels as markers also makes SummarizeBinaryNotification idempotent on its
// own output: a stored summary that still mentions e.g. an MMSC URL is never
// re-summarized, which the startup SMS binary summary migration relies on.
var decodedBinarySummaryMarkers = []string{
	"\nraw=",
	"[MMS Notification]",
	mmsNotificationSummaryLabel,
	binaryDataURLSummaryLabel,
	"[SIM OTA 23.048]",
	"[OMA CP",
	"[WAP SI Push]",
	"[WAP SL Push]",
	"[Binary data]",
	"[二进制数据]",
}

// binaryPayloadMarkers are case-insensitive substrings that unambiguously
// identify WAP push / MMS notification payloads, even when parts of the
// payload decoded into readable text.
var binaryPayloadMarkers = []string{
	"application/vnd.wap",
	"x-mms-",
	"mms-message",
	"mmsc",
}

const (
	// binaryControlRatioThreshold is the share of control characters above
	// which an otherwise valid string is treated as garbled binary payload.
	binaryControlRatioThreshold = 0.2
	// binaryMinRunes is the shortest content length the control-character
	// heuristic inspects, and binaryMinControlChars the fewest control
	// characters it may act on, so short texts with one stray control
	// character are never touched.
	binaryMinRunes        = 8
	binaryMinControlChars = 2
	// binaryDetailMaxRunes caps the human-visible preview embedded in the
	// summary; binaryURLMaxRunes caps the MMSC URL fallback.
	binaryDetailMaxRunes = 60
	binaryURLMaxRunes    = 100
)

// SummarizeBinaryNotification replaces a garbled binary/WAP push/MMS
// notification payload with a short readable summary such as
// "[MMS 알림] <sender> — <preview text or MMSC URL>". Normal text SMS and
// content that already carries a decoded classifier summary are returned
// unchanged.
//
// The QMI inbound path (qmimanager.DecodeIncomingSMSPDU) hands the device
// layer only the decoded string, so the byte-level smscodec classifier
// cannot run there; these string heuristics are the conservative fallback
// and complement ShouldSuppressReceivedSMS, which keeps suppressing the
// classified OTA/encrypted packets.
func SummarizeBinaryNotification(sender, content string) string {
	trimmed := strings.TrimSpace(content)
	if trimmed == "" || isDecodedBinarySummary(trimmed) || !looksLikeBinaryPayload(trimmed) {
		return content
	}
	summary := binaryNotificationLabel(trimmed)
	if s := strings.TrimSpace(sender); s != "" {
		summary += " " + s
	}
	if detail := binaryNotificationDetail(trimmed); detail != "" {
		summary += " — " + detail
	}
	// Keep the MMSC content location on its own line so the MMS body can be
	// fetched and rendered later even when the preview shows notice text.
	if u := extractMMSURL(trimmed); u != "" && len(u) <= mmsContentURLMaxBytes && !strings.Contains(summary, u) {
		summary += "\n" + u
	}
	return summary
}

// mmsContentURLMaxBytes bounds the content location kept in a summary.
const mmsContentURLMaxBytes = 512

// ExtractMMSContentURL returns the MMSC content location (the first http(s)
// URL mentioning mms) carried by an MMS notification or by its stored
// summary, or "" when there is none.
func ExtractMMSContentURL(content string) string {
	return extractMMSURL(content)
}

func isDecodedBinarySummary(content string) bool {
	for _, marker := range decodedBinarySummaryMarkers {
		if strings.Contains(content, marker) {
			return true
		}
	}
	return false
}

func looksLikeBinaryPayload(content string) bool {
	lowered := strings.ToLower(content)
	for _, marker := range binaryPayloadMarkers {
		if strings.Contains(lowered, marker) {
			return true
		}
	}
	if !utf8.ValidString(content) {
		return true
	}
	if utf8.RuneCountInString(content) < binaryMinRunes {
		return false
	}
	return controlCharacterCount(content) >= binaryMinControlChars &&
		controlCharacterRatio(content) > binaryControlRatioThreshold
}

func controlCharacterCount(content string) int {
	count := 0
	for _, r := range content {
		if unicode.IsControl(r) && r != '	' && r != '\n' && r != '\r' {
			count++
		}
	}
	return count
}

func controlCharacterRatio(content string) float64 {
	total, control := 0, 0
	for _, r := range content {
		total++
		if unicode.IsControl(r) && r != '\t' && r != '\n' && r != '\r' {
			control++
		}
	}
	if total == 0 {
		return 0
	}
	return float64(control) / float64(total)
}

func binaryNotificationLabel(content string) string {
	if strings.Contains(strings.ToLower(content), "mms") {
		return "[MMS 알림]"
	}
	return "[이진 데이터]"
}

// binaryNotificationDetail prefers human-visible notice text (a fragment
// containing spaces), then the MMSC URL, then any qualifying fragment.
func binaryNotificationDetail(content string) string {
	bestNatural, bestAny := "", ""
	for _, run := range printableFragments(content) {
		if !qualifiesAsPreview(run) {
			continue
		}
		if utf8.RuneCountInString(run) > utf8.RuneCountInString(bestAny) {
			bestAny = run
		}
		if !strings.HasPrefix(run, "http") && strings.Contains(run, " ") &&
			utf8.RuneCountInString(run) > utf8.RuneCountInString(bestNatural) {
			bestNatural = run
		}
	}
	if bestNatural != "" {
		return truncateRunes(strings.Join(strings.Fields(bestNatural), " "), binaryDetailMaxRunes)
	}
	if u := extractMMSURL(content); u != "" {
		return truncateRunes(u, binaryURLMaxRunes)
	}
	if bestAny != "" {
		return truncateRunes(strings.Join(strings.Fields(bestAny), " "), binaryDetailMaxRunes)
	}
	return ""
}

// printableFragments splits the payload on control characters and invalid
// bytes, keeping spaces inside each run.
func printableFragments(content string) []string {
	var fragments []string
	var current strings.Builder
	flush := func() {
		if current.Len() > 0 {
			fragments = append(fragments, current.String())
			current.Reset()
		}
	}
	for _, r := range content {
		if r == utf8.RuneError || (!unicode.IsPrint(r) && r != ' ') {
			flush()
			continue
		}
		current.WriteRune(r)
	}
	flush()
	return fragments
}

func qualifiesAsPreview(run string) bool {
	if utf8.RuneCountInString(run) < 4 {
		return false
	}
	for _, r := range run {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

// extractMMSURL returns the first http(s) URL mentioning mms, which is how
// MMS notification payloads reference the MMSC.
func extractMMSURL(content string) string {
	for start := 0; start < len(content); start++ {
		var prefixLen int
		switch {
		case strings.HasPrefix(content[start:], "https://"):
			prefixLen = len("https://")
		case strings.HasPrefix(content[start:], "http://"):
			prefixLen = len("http://")
		default:
			continue
		}
		end := start + prefixLen
		for end < len(content) && isURLByte(content[end]) {
			end++
		}
		candidate := strings.TrimRight(content[start:end], ".,;:!?)]}>\"'")
		if strings.Contains(strings.ToLower(candidate), "mms") {
			return candidate
		}
	}
	return ""
}

func isURLByte(b byte) bool {
	return b > 0x20 && b < 0x7f
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}
