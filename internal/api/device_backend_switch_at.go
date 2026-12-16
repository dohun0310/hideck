package api

import (
	"fmt"
	"strings"
	"time"

	"github.com/yibaiba/hideck/internal/modem"
)

const backendSwitchATTimeout = 5 * time.Second

func (s *backendSwitchService) applyHardwareMode(atPort, target string) (int, bool, error) {
	if strings.TrimSpace(atPort) == "" {
		return -1, false, fmt.Errorf("device has no AT port to verify")
	}
	session, err := s.openAT(atPort)
	if err != nil {
		return -1, false, fmt.Errorf("open AT port %s: %w", atPort, err)
	}
	closed := false
	defer func() {
		if !closed {
			_ = session.Close()
		}
	}()

	queryResponse, err := executeBackendSwitchAT(session, "AT+QCFG=\"usbnet\"?", backendSwitchATTimeout)
	if err != nil {
		return -1, false, err
	}
	currentMode, err := modem.ParseUSBNetMode(queryResponse)
	if err != nil {
		return -1, false, err
	}
	targetMode := usbNetModeForBackend(target)
	if currentMode != 0 && currentMode != 2 {
		return currentMode, false, fmt.Errorf("device reported unknown USBNET mode %d; refusing to guess", currentMode)
	}

	changed := currentMode != targetMode
	if changed {
		command := fmt.Sprintf("AT+QCFG=\"usbnet\",%d", targetMode)
		if _, err := executeBackendSwitchAT(session, command, backendSwitchATTimeout); err != nil {
			return currentMode, false, err
		}
		if _, err := executeBackendSwitchAT(session, "AT+CFUN=1,1", backendSwitchATTimeout); err != nil {
			return currentMode, true, err
		}
	}
	if err := session.Close(); err != nil {
		return currentMode, changed, fmt.Errorf("close AT port: %w", err)
	}
	closed = true
	return targetMode, changed, nil
}

func executeBackendSwitchAT(session manualATSession, command string, timeout time.Duration) (string, error) {
	response, err := session.Execute(command, timeout)
	if err != nil {
		return response, fmt.Errorf("run %s: %w", command, err)
	}
	upper := strings.ToUpper(response)
	if strings.Contains(upper, "ERROR") || !strings.Contains(upper, "OK") {
		return response, fmt.Errorf("%s did not return OK: %q", command, strings.TrimSpace(response))
	}
	return response, nil
}
