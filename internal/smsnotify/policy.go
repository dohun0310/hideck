package smsnotify

import "strings"

// Marker lists hold the English marker pkg/smscodec emits today plus the
// legacy Chinese marker that SMS rows stored before the translation, and the
// vendored third_party decoders, still carry. Keep both forms.
var (
	omaCPSummaryMarkers = []string{
		"[OMA CP carrier provisioning SMS]",
		"[OMA CP 运营商配置短信]",
	}
	possiblyEncryptedMarkers = []string{
		"security=possibly_encrypted",
		"security=可能加密",
	}
	// legacyUndecodableMarker only appears in previously stored content.
	legacyUndecodableMarker = "加密/不可解码"
)

func containsAny(content string, markers []string) bool {
	for _, marker := range markers {
		if strings.Contains(content, marker) {
			return true
		}
	}
	return false
}

func ShouldSuppressReceivedSMS(content string) bool {
	content = strings.TrimSpace(content)
	if content == "" {
		return false
	}
	if strings.Contains(content, "[SIM OTA 23.048]") {
		return true
	}
	if containsAny(content, omaCPSummaryMarkers) && strings.Contains(content, "wbxml_decode=failed") {
		return true
	}
	if containsAny(content, possiblyEncryptedMarkers) {
		return true
	}
	if strings.Contains(content, "decrypt=not_attempted") {
		return true
	}
	if strings.Contains(content, legacyUndecodableMarker) {
		return true
	}
	return false
}

func ShouldSuppressSMSNotification(content string) bool {
	return ShouldSuppressReceivedSMS(content)
}
