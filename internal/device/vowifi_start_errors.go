package device

import (
	"errors"
	"strings"
	"time"

	"github.com/iniwex5/vowifi-go/runtimehost"
	"github.com/iniwex5/vowifi-go/runtimehost/carrier"
	"github.com/yibaiba/hideck/internal/apduarbiter"
	"github.com/yibaiba/hideck/internal/backend"
	"github.com/yibaiba/hideck/internal/vowifihost"
	"github.com/yibaiba/hideck/pkg/logger"
)

func logVoWiFiFailureSummary(traceID, deviceID, stage, errorClass, reason string, retryable bool, nextRetry time.Duration) {
	if strings.TrimSpace(errorClass) == "" {
		errorClass = "unknown"
	}
	logger.Warn("VoWiFi failure summary",
		"trace_id", traceID,
		"device", deviceID,
		"stage", stage,
		"error_class", errorClass,
		"reason", reason,
		"retryable", retryable,
		"next_retry", nextRetry.String())
}

func (p *Pool) handleVoWiFiStartupError(traceID, deviceID, runtimeEPDGOverride string, generation uint64, enableStart time.Time, w *Worker, state runtimehost.State, err error) error {
	defer p.clearVoWiFiStartupStateAndBroadcast(deviceID)
	if errors.Is(err, apduarbiter.ErrAPDUBusy) {
		logger.Debug("VoWiFi start hit APDU busy, waiting for short backoff recovery",
			"trace_id", traceID,
			"device", deviceID,
			"err", err)
		p.scheduleVoWiFiAPDUBusyRecover(deviceID, runtimeEPDGOverride, generation)
		p.restoreNetworkAfterVoWiFiStartupFailure(traceID, deviceID, w)
		logger.Debug("EnableVoWiFi finished (APDU busy)", "trace_id", traceID, "device", deviceID, "cost_ms", time.Since(enableStart).Milliseconds())
		return err
	}

	logger.Error("VoWiFi start failed", "trace_id", traceID, "device", deviceID, "err", err)
	retryable := shouldRetryVoWiFiAutoStart(err)
	nextRetry := vowifihost.DesiredRecoverDelay(0)
	if !retryable {
		nextRetry = 0
	}
	logVoWiFiFailureSummary(traceID, deviceID, "startup", state.LastErrorClass, err.Error(), retryable, nextRetry)
	p.restoreNetworkAfterVoWiFiStartupFailure(traceID, deviceID, w)
	logger.Debug("EnableVoWiFi finished (failed)", "trace_id", traceID, "device", deviceID, "cost_ms", time.Since(enableStart).Milliseconds())
	return err
}

func (p *Pool) restoreNetworkAfterVoWiFiStartupFailure(traceID, deviceID string, w *Worker) {
	if w == nil {
		return
	}
	// Read and consume under the config lock: API requests write these fields.
	p.mu.Lock()
	restore := w.restoreNetworkAfterVoWiFi
	w.restoreNetworkAfterVoWiFi = false
	p.mu.Unlock()
	nc := w.NetworkController()
	if nc == nil || !restore || w.Backend == nil {
		return
	}
	blocked, guardErr := p.guardLebaraUKRadioRestore(w, "vowifi_start_failed")
	if guardErr != nil {
		logger.Warn("restoring data after VoWiFi start failure aborted", "trace_id", traceID, "device", deviceID, "err", guardErr)
	}
	if blocked {
		return
	}
	// Read after the Lebara check, right before the radio comes back.
	if !PhoneModeCampsOnCell(p.workerConfig(w).PhoneMode) {
		return
	}
	w.setCellularRadioSuppressed(false)
	if restoreErr := w.Backend.SetOperatingMode(p.ctx, backend.ModeOnline); restoreErr != nil {
		logger.Warn("restore radio failed", "trace_id", traceID, "device", deviceID, "err", restoreErr)
	}
	time.Sleep(500 * time.Millisecond)
	if connectErr := w.StartNetwork(); connectErr != nil {
		logger.Warn("restore data connection failed", "trace_id", traceID, "device", deviceID, "err", connectErr)
	}
}

func shouldRetryVoWiFiAutoStart(err error) bool {
	if err == nil {
		return false
	}
	return !carrier.IsVoWiFiPolicyBlockedError(err) && !IsLebaraUKPolicyError(err) && !errors.Is(err, ErrModemVoiceSoftwareIMS)
}

func (p *Pool) scheduleVoWiFiAPDUBusyRecover(deviceID, overrideEPDG string, generation uint64) {
	if p == nil {
		return
	}
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return
	}
	for _, delay := range []time.Duration{3 * time.Second, 5 * time.Second, 10 * time.Second} {
		delay := delay
		go func() {
			timer := time.NewTimer(delay)
			defer timer.Stop()
			select {
			case <-p.ctx.Done():
				return
			case <-timer.C:
			}
			if p.IsVoWiFiActive(deviceID) {
				return
			}
			if err := p.voWiFiHost().Recover(p.ctx, vowifihost.LifecycleRecoverRequest{
				DeviceID:     deviceID,
				Reason:       "apdu_busy",
				OverrideEPDG: strings.TrimSpace(overrideEPDG),
				Generation:   generation,
			}); err != nil {
				logger.Debug("VoWiFi APDU busy short backoff recovery submit failed", "device", deviceID, "delay", delay.String(), "err", err)
			}
		}()
	}
}
