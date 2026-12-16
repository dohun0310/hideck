package api

import (
	"errors"

	"github.com/yibaiba/hideck/internal/device"
)

var errModemVoiceCallActive = errors.New("Hang up the modem direct call before switching or turning off the phone service")

func (s *Server) checkModemVoiceModeChange(id, nextMode string) error {
	if s.pool == nil || s.pool.ModemVoiceController() == nil {
		return nil
	}
	controller := s.pool.ModemVoiceController()
	if controller.ActiveCall(id) == nil || nextMode == device.PhoneModeModemVoice {
		return nil
	}
	return errModemVoiceCallActive
}
