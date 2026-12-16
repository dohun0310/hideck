package vowifihost

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/iniwex5/vowifi-go/engine/swu"
	"github.com/iniwex5/vowifi-go/runtimehost"
	"github.com/yibaiba/hideck/pkg/logger"
)

const lifecycleReadyTimeout = 3 * time.Second

type runtimeEnableRequest struct {
	DeviceID     string
	AllowSwitch  bool
	OverrideEPDG string
	Generation   uint64
	Reason       string
}

func (m *Manager) runLifecycleCommand(ctx context.Context, cmd LifecycleCommand) error {
	if m == nil {
		return fmt.Errorf("vowifi host manager is nil")
	}
	switch cmd.Kind {
	case LifecycleCommandEnable:
		return m.enableRuntime(ctx, runtimeEnableRequest{
			DeviceID:     cmd.DeviceID,
			AllowSwitch:  cmd.AllowSwitch,
			OverrideEPDG: cmd.OverrideEPDG,
			Generation:   cmd.Generation,
			Reason:       cmd.Reason,
		})
	case LifecycleCommandDisable:
		healthTargets := m.lifecycleTargetIDs(cmd.DeviceID)
		if m.hostAdapter() == nil {
			return m.disableRuntime(ctx, cmd.DeviceID, cmd.Reason, cmd.RestoreRadio, cmd.RuntimeInvalidated)
		}
		for _, deviceID := range healthTargets {
			m.EndWiFiCallingHealth(deviceID, cmd.Reason)
		}
		return m.disableRuntime(ctx, cmd.DeviceID, cmd.Reason, cmd.RestoreRadio, cmd.RuntimeInvalidated)
	case LifecycleCommandRestart:
		if cmd.Prepare != nil {
			return m.enableWhenReady(ctx, cmd.DeviceID, lifecycleReadyTimeout, cmd.Reason, cmd.OverrideEPDG, cmd.Generation)
		}
		return m.restartRuntime(ctx, cmd.DeviceID, cmd.Generation)
	case LifecycleCommandRecover:
		return m.recoverRuntime(ctx, cmd.DeviceID, cmd.Reason, cmd.Generation, cmd.OverrideEPDG)
	case LifecycleCommandSwitchBegin:
		m.EndWiFiCallingHealth(cmd.DeviceID, "switch")
		_, err := m.teardownForSwitch(ctx, cmd.DeviceID)
		return err
	case LifecycleCommandSwitchEnd:
		if cmd.RestoreRadio {
			return m.enableRuntime(ctx, runtimeEnableRequest{
				DeviceID:    cmd.DeviceID,
				AllowSwitch: true,
				Generation:  cmd.Generation,
				Reason:      "switch_restore",
			})
		}
		return nil
	default:
		return fmt.Errorf("unsupported vowifi lifecycle command kind: %d", int(cmd.Kind))
	}
}

func (m *Manager) lifecycleTargetIDs(deviceID string) []string {
	if deviceID = strings.TrimSpace(deviceID); deviceID != "" {
		return []string{deviceID}
	}
	return m.InstanceIDs()
}

func (m *Manager) enableRuntime(ctx context.Context, req runtimeEnableRequest) (retErr error) {
	adapter := m.hostAdapter()
	if adapter == nil {
		return fmt.Errorf("vowifi host adapter is not configured")
	}
	deviceID := strings.TrimSpace(req.DeviceID)
	if deviceID == "" {
		return fmt.Errorf("vowifi enable device_id is empty")
	}
	if !req.AllowSwitch && adapter.IsSwitching(deviceID) {
		return fmt.Errorf("device %s is switching SIM, VoWiFi start not allowed yet", deviceID)
	}

	traceID := runtimehost.NewTraceID()
	baseCtx := hostContext(ctx, adapter)
	startCtx := runtimehost.WithTraceID(baseCtx, traceID)
	startedAt := time.Now()

	startClaim, err := m.beginRuntimeStart(startCtx, deviceID)
	if err != nil {
		return err
	}
	if startClaim.Active {
		// Stopped never turns back, so checking after the claim also covers a
		// Stop that raced it.
		if inst := m.RuntimeStore().Instance(deviceID); inst != nil && inst.Stopped() {
			return fmt.Errorf("old VoWiFi task for device %s is still exiting; cannot start now", deviceID)
		}
		return nil
	}
	if startClaim.Starting {
		return fmt.Errorf("VoWiFi for device %s is already starting", deviceID)
	}
	if !startClaim.Accepted {
		return fmt.Errorf("failed to claim VoWiFi start for device %s", deviceID)
	}
	startupEpoch := startClaim.Epoch
	startFinalized := false
	defer func() {
		if !startFinalized {
			m.FailStart(deviceID, startupEpoch, runtimehost.State{}, retErr)
		}
	}()

	preparedStart, err := m.PrepareStart(startCtx, deviceID, traceID, req.OverrideEPDG)
	if startCtx.Err() != nil || !m.ShouldRun(deviceID, startupEpoch) {
		return context.Canceled
	}
	if err != nil {
		return err
	}
	generation := m.ensureLifecycleGeneration(deviceID, req.Generation, req.Reason)
	modemIface := preparedStart.Modem
	if modemIface == nil {
		return fmt.Errorf("VoWiFi modem adapter for device %s is not ready", deviceID)
	}
	initialState := preparedStart.StartupState
	m.RecordStartupStateForEpoch(deviceID, startupEpoch, initialState)
	stateMu := m.stateLock(deviceID)
	stateMu.Lock()
	if startCtx.Err() != nil || !m.ShouldRun(deviceID, startupEpoch) {
		stateMu.Unlock()
		return context.Canceled
	}
	beforeStart := m.BeforeStart(deviceID, modemIface, preparedStart.Proxy)
	stateMu.Unlock()

	result, err := m.StartRuntime(startCtx, RuntimeStartRequest{
		DeviceID:      deviceID,
		TraceID:       traceID,
		Epoch:         startupEpoch,
		StartedAt:     startedAt,
		Prepared:      preparedStart,
		Modem:         modemIface,
		VoiceGateway:  m.voiceGateway,
		Dataplane:     runtimehost.DataplanePolicy{Mode: swu.DataplaneModeUserspace},
		DeliveryStore: m.deliveryStore,
		Dispatch:      m.dispatcher,
		BeforeStart:   beforeStart,
		TunnelFactory: preparedStart.TunnelFactory,
	})
	if err != nil {
		if startCtx.Err() != nil || !m.ShouldRun(deviceID, startupEpoch) {
			if errors.Is(err, runtimehost.ErrCleanupFailed) {
				logger.Error("cancelled VoWiFi start exited, but local cleanup failed", "trace_id", traceID, "device", deviceID, "err", err)
			} else {
				logger.Info("cancelled VoWiFi start exited", "trace_id", traceID, "device", deviceID, "cost_ms", time.Since(startedAt).Milliseconds())
			}
			return context.Canceled
		}
		state, ok := m.State(deviceID)
		if !ok {
			state = initialState
		}
		return adapter.HandleStartupError(StartupErrorRequest{
			TraceID:             traceID,
			DeviceID:            deviceID,
			RuntimeEPDGOverride: strings.TrimSpace(req.OverrideEPDG),
			Generation:          generation,
			StartedAt:           startedAt,
			State:               state,
			Err:                 err,
		})
	}

	if result.Stale {
		startFinalized = true
		logger.Info("VoWiFi start completed but the runtime was superseded by a newer one; closed the old instance",
			"trace_id", traceID,
			"device", deviceID,
			"generation", generation,
			"cost_ms", time.Since(startedAt).Milliseconds())
		return nil
	}

	startFinalized = true
	logger.Info("VoWiFi SWu tunnel established; waiting for IMS registration",
		"trace_id", traceID, "device", deviceID, "cost_ms", time.Since(startedAt).Milliseconds())
	logger.Debug("EnableVoWiFi entered the background IMS registration phase",
		"trace_id", traceID, "device", deviceID, "cost_ms", time.Since(startedAt).Milliseconds())
	return nil
}

func (m *Manager) disableRuntime(ctx context.Context, reasonDeviceID, reason string, restoreRadio, skipInvalidate bool) error {
	adapter := m.hostAdapter()
	if adapter == nil {
		return fmt.Errorf("vowifi host adapter is not configured")
	}
	if ctx == nil {
		ctx = hostContext(nil, adapter)
	}
	if strings.TrimSpace(reason) == "" {
		reason = "disable"
	}

	var devIDs []string
	if target := strings.TrimSpace(reasonDeviceID); target != "" {
		devIDs = []string{target}
	} else {
		devIDs = m.InstanceIDs()
	}

	var disableErr error
	for _, devID := range devIDs {
		stopped, err := m.teardownSession(ctx, devID, TeardownOptions{
			Reason:         reason,
			RestoreSMS:     true,
			SkipInvalidate: skipInvalidate,
		})
		if err != nil {
			disableErr = errors.Join(disableErr, err)
			if !IsCleanupOnlyError(err) {
				// The old runner may still own the SIM and modem: leave SMS mode
				// and radio untouched; a later disable restores them.
				continue
			}
		}
		if !stopped {
			logger.Info("VoWiFi instance not found; running forced recovery", "device", devID, "reason", reason, "restore_radio", restoreRadio)
			adapter.RestoreSMSMode(devID)
		}
		if restoreRadio {
			if err := adapter.RestoreRadioAfterVoWiFi(devID); err != nil {
				logger.Warn("failed to restore radio after disabling VoWiFi", "device", devID, "reason", reason, "err", err)
			}
		}
		logger.Info("VoWiFi disabled and QMI/AT SMS polling resumed; radio/data were not restored automatically", "device", devID, "reason", reason)
	}
	return disableErr
}

func (m *Manager) restartRuntime(ctx context.Context, deviceID string, generation uint64) error {
	adapter := m.hostAdapter()
	if adapter == nil {
		return fmt.Errorf("vowifi host adapter is not configured")
	}
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return fmt.Errorf("vowifi restart device_id is empty")
	}
	if !adapter.WorkerExists(deviceID) {
		return fmt.Errorf("device %s not found; cannot restart VoWiFi", deviceID)
	}

	logger.Info("preparing to restart the VoWiFi tunnel...", "device", deviceID)
	if err := m.disableRuntime(ctx, deviceID, "restart", false, false); err != nil {
		if !IsCleanupOnlyError(err) {
			return fmt.Errorf("VoWiFi restart failed; old task not stopped: %w", err)
		}
		logger.Error("VoWiFi restart: old task exited but local cleanup failed; continuing start", "device", deviceID, "err", err)
	}
	if err := m.enableWhenReady(ctx, deviceID, lifecycleReadyTimeout, "restart", "", generation); err != nil {
		return fmt.Errorf("VoWiFi restart failed: %w", err)
	}
	logger.Info("VoWiFi restart completed", "device", deviceID)
	return nil
}

func (m *Manager) recoverRuntime(ctx context.Context, deviceID, reason string, generation uint64, overrideEPDG string) error {
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return fmt.Errorf("vowifi recover device_id is empty")
	}
	if strings.TrimSpace(reason) == "" {
		reason = "recover"
	}
	if inst := m.RuntimeStore().Instance(deviceID); inst != nil && inst.Stopped() {
		return fmt.Errorf("VoWiFi recovery failed (%s): old task for device %s is still exiting", reason, deviceID)
	}
	if m.Active(deviceID) || m.Starting(deviceID) {
		logger.Debug("VoWiFi recovery skipped: runtime still active or starting", "device", deviceID, "reason", reason)
		return nil
	}
	if _, err := m.teardownSession(ctx, deviceID, TeardownOptions{Reason: reason, RestoreSMS: true}); err != nil {
		if !IsCleanupOnlyError(err) {
			return fmt.Errorf("VoWiFi recovery failed (%s); old task not stopped: %w", reason, err)
		}
		logger.Error("VoWiFi recovery: old task exited but local cleanup failed; continuing start", "device", deviceID, "reason", reason, "err", err)
	}
	if err := m.enableWhenReady(ctx, deviceID, lifecycleReadyTimeout, reason, overrideEPDG, generation); err != nil {
		return fmt.Errorf("VoWiFi recovery failed (%s): %w", reason, err)
	}
	return nil
}

func (m *Manager) enableWhenReady(ctx context.Context, deviceID string, timeout time.Duration, reason, overrideEPDG string, generation uint64) error {
	adapter := m.hostAdapter()
	if adapter == nil {
		return fmt.Errorf("vowifi host adapter is not configured")
	}
	if generation == 0 {
		logger.Debug("VoWiFi ready-enable received zero generation; runtime fallback may allocate one", "device", strings.TrimSpace(deviceID), "reason", strings.TrimSpace(reason))
	}
	if err := adapter.WaitQMICoreReady(deviceID, timeout); err != nil {
		return fmt.Errorf("waiting for device %s QMI Core readiness failed (%s): %w", deviceID, reason, err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := adapter.WaitWorkerReady(deviceID, timeout); err != nil {
		return fmt.Errorf("waiting for device %s readiness failed (%s): %w", deviceID, reason, err)
	}
	return m.enableRuntime(ctx, runtimeEnableRequest{
		DeviceID:     deviceID,
		OverrideEPDG: overrideEPDG,
		Generation:   generation,
		Reason:       reason,
	})
}

func (m *Manager) ensureLifecycleGeneration(deviceID string, generation uint64, reason string) uint64 {
	if generation != 0 {
		return generation
	}
	fallback := m.NextLifecycleGeneration(deviceID)
	logger.Debug("VoWiFi start is missing a lifecycle generation; using the fallback generation", "device", strings.TrimSpace(deviceID), "reason", strings.TrimSpace(reason), "generation", fallback)
	return fallback
}

func hostContext(ctx context.Context, adapter Adapter) context.Context {
	if ctx != nil {
		return ctx
	}
	if adapter != nil {
		if adapterCtx := adapter.Context(); adapterCtx != nil {
			return adapterCtx
		}
	}
	return context.Background()
}
