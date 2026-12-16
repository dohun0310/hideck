package device

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/yibaiba/hideck/internal/config"
	"github.com/yibaiba/hideck/internal/modemvoice/audio"
)

// Resolve from the live management port, not a saved interface or USB path.
// The port uses the device's AT queue, so no competing serial reader is opened.
func (port *modemVoicePort) resolveNativePCM(ctx context.Context) (audio.Endpoint, error) {
	response, err := port.ExecuteATContext(ctx, "AT+CGSN", 2*time.Second)
	if err != nil {
		return audio.Endpoint{}, err
	}
	imei, err := parseADBModemIMEI(response)
	if err != nil {
		return audio.Endpoint{}, err
	}
	if !config.IMEIMatches(port.worker.Config.ModemIMEI, imei) {
		return audio.Endpoint{}, errors.New("modem live IMEI mismatch, cannot open sound card")
	}
	modems, err := DiscoverCompatibleModems()
	if err != nil {
		return audio.Endpoint{}, err
	}
	usb, err := voiceUSBForATPort(modems, port.worker.ResolvedATPort())
	if err != nil {
		return audio.Endpoint{}, err
	}
	if modemUACUnusable(usb) {
		return audio.Endpoint{}, errors.New("modem USB sound card unavailable (opening it would break QMI), refusing native audio")
	}
	return audio.ResolveUSBPCM(usb)
}

func voiceUSBForATPort(modems []CompatibleModem, atPort string) (string, error) {
	paths := make(map[string]struct{})
	for _, modem := range modems {
		if modemOwnsATPort(modem, atPort) && modem.USBPath != "" {
			paths[modem.USBPath] = struct{}{}
		}
	}
	if len(paths) != 1 {
		return "", fmt.Errorf("management port maps to %d USB devices, cannot locate modem sound card", len(paths))
	}
	for path := range paths {
		return path, nil
	}
	return "", errors.New("cannot locate the modem USB device")
}
