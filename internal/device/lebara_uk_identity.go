package device

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/yibaiba/hideck/internal/esim"
	"github.com/yibaiba/hideck/pkg/logger"
)

const (
	LebaraUKIdentityRecovering = "recovering"
	LebaraUKIdentityWaiting    = "waiting_identity"
	LebaraUKIdentityFailed     = "failed"

	lebaraUKIdentityRecoverMaxRounds = 2
	lebaraUKRecoverBusyRetries       = 3
)

var (
	ErrLebaraUKIdentityRecoverNoParking = errors.New("Lebara profile cannot be disabled and no parking profile is available")
	ErrLebaraUKIdentityRecoverStopped   = errors.New("still 20404 after two cleanup rounds, automatic recovery stopped")
	ErrLebaraUKIdentityNotLebara        = errors.New("current SIM is not a Lebara UK shared SIM")
	ErrLebaraUKIdentityICCIDMismatch    = errors.New("ICCID is not the current Lebara profile")

	lebaraUKIdentityPollInterval = 2 * time.Second
	lebaraUKIdentityStableCount  = 3
	lebaraUKIdentityWaitTimeout  = 90 * time.Second
	lebaraUKProfileCycleSettle   = 10 * time.Second
	lebaraUKSwitchIdleTimeout    = 90 * time.Second
	lebaraUKRecoverBusyRetryWait = 800 * time.Millisecond

	lebaraUKDisableProfileHook func(context.Context, *Worker, string, string) error
	lebaraUKEnableProfileHook  func(context.Context, *Worker, string, string) error
)

type LebaraUKIdentityRecoverSnapshot struct {
	Status   string `json:"status,omitempty"`
	Message  string `json:"message,omitempty"`
	ICCID    string `json:"iccid,omitempty"`
	InFlight bool   `json:"-"`
	Attempts int    `json:"-"`
}

type lebaraUKIdentityRecoverState struct {
	ICCID     string
	Status    string
	Message   string
	Attempts  int
	InFlight  bool
	Manual    bool
	UpdatedAt time.Time
	owner     workerLifecycleOwner
	confirmed policyOwner // Set by the recovery goroutine after the final profile operation.
	ctx       context.Context
	cancel    context.CancelFunc
}

type lebaraUKIdentityRecoverUpdate struct {
	status  string
	message string
}

type lebaraUKParkingProfile struct {
	ICCID  string
	AIDHex string
	Name   string
	Class  string
}

type lebaraUKRecoverPlan struct {
	Mode          string
	TargetICCID   string
	TargetAIDHex  string
	ParkingICCID  string
	ParkingAIDHex string
}

func (p *Pool) LebaraUKIdentityRecoverSnapshot(deviceID string) LebaraUKIdentityRecoverSnapshot {
	if p == nil {
		return LebaraUKIdentityRecoverSnapshot{}
	}
	deviceID = strings.TrimSpace(deviceID)
	p.lebaraRecoverMu.Lock()
	defer p.lebaraRecoverMu.Unlock()
	state := p.lebaraRecover[deviceID]
	if state == nil {
		return LebaraUKIdentityRecoverSnapshot{}
	}
	return LebaraUKIdentityRecoverSnapshot{
		Status:   state.Status,
		Message:  state.Message,
		ICCID:    state.ICCID,
		InFlight: state.InFlight,
		Attempts: state.Attempts,
	}
}

func (p *Pool) lebaraUKRecoverBlocksVoWiFi(deviceID string) bool {
	snap := p.LebaraUKIdentityRecoverSnapshot(deviceID)
	return snap.InFlight || snap.Status == LebaraUKIdentityRecovering || snap.Status == LebaraUKIdentityWaiting
}

func (p *Pool) ScheduleLebaraUKIdentityRecover(w *Worker, iccid string, manual bool) error {
	return p.launchLebaraUKIdentityRecover(w, iccid, manual, false)
}

func (p *Pool) scheduleLebaraUKIdentityRecover(w *Worker, manual bool) {
	_ = p.launchLebaraUKIdentityRecover(w, "", manual, false)
}

func (p *Pool) launchLebaraUKIdentityRecover(w *Worker, iccid string, manual, fromSwitchFinalize bool) error {
	if p == nil || w == nil {
		return fmt.Errorf("device unavailable")
	}
	if w.EsimMgr == nil {
		return fmt.Errorf("device has no eSIM manager")
	}
	if !manual && !fromSwitchFinalize && p.IsESIMSwitching(w.ID) {
		logger.Info("Lebara cleanup deferred: device is switching SIM", "device", w.ID)
		return nil
	}
	target := normalizeSIMIdentity(iccid)
	if target == "" {
		target = normalizeSIMIdentity(w.CurrentICCID())
	}
	if !p.lebaraUKRecoverICCIDAccepted(w, target) {
		return ErrLebaraUKIdentityICCIDMismatch
	}
	class, err := ClassifyWorkerLebaraUK(w)
	if err != nil {
		return fmt.Errorf("identify Lebara UK state failed: %w", err)
	}
	if class.LiveHome23487 && normalizeSIMIdentityForCompare(w.CurrentICCID()) == normalizeSIMIdentityForCompare(target) {
		p.clearLebaraUKIdentityRecover(w.ID)
		return nil
	}
	if !class.IsLebara && p.pinnedLebaraUKRecoverICCID(w.ID) == "" {
		return ErrLebaraUKIdentityNotLebara
	}
	if !manual && !class.LiveFlipped && p.pinnedLebaraUKRecoverICCID(w.ID) == "" {
		return nil
	}
	run := p.beginLebaraUKIdentityRecoverRun(w, target, manual)
	if run == nil {
		snap := p.LebaraUKIdentityRecoverSnapshot(w.ID)
		if snap.InFlight {
			return nil
		}
		if !manual && snap.Attempts >= lebaraUKIdentityRecoverMaxRounds {
			return ErrLebaraUKIdentityRecoverStopped
		}
		if manual {
			return fmt.Errorf("cannot start UK identity recovery")
		}
		return nil
	}
	go p.runLebaraUKIdentityRecoverState(w, manual, run)
	return nil
}

func (p *Pool) lebaraUKRecoverICCIDAccepted(w *Worker, iccid string) bool {
	target := normalizeSIMIdentityForCompare(iccid)
	if target == "" {
		return false
	}
	if normalizeSIMIdentityForCompare(w.CurrentICCID()) == target {
		return true
	}
	return normalizeSIMIdentityForCompare(p.pinnedLebaraUKRecoverICCID(w.ID)) == target
}

func (p *Pool) pinnedLebaraUKRecoverICCID(deviceID string) string {
	if p == nil {
		return ""
	}
	p.lebaraRecoverMu.Lock()
	defer p.lebaraRecoverMu.Unlock()
	state := p.lebaraRecover[strings.TrimSpace(deviceID)]
	if state == nil {
		return ""
	}
	return state.ICCID
}

func (p *Pool) beginLebaraUKIdentityRecover(w *Worker, iccid string, manual bool) bool {
	return p.beginLebaraUKIdentityRecoverRun(w, iccid, manual) != nil
}

func (p *Pool) beginLebaraUKIdentityRecoverRun(
	w *Worker,
	iccid string,
	manual bool,
) *lebaraUKIdentityRecoverState {
	if p == nil || w == nil {
		return nil
	}
	deviceID := strings.TrimSpace(w.ID)
	pinned := normalizeSIMIdentity(iccid)
	if pinned == "" {
		pinned = normalizeSIMIdentity(w.CurrentICCID())
	}
	p.lebaraRecoverMu.Lock()
	if pinned == "" {
		if state := p.lebaraRecover[deviceID]; state != nil {
			pinned = normalizeSIMIdentity(state.ICCID)
		}
	}
	if deviceID == "" || pinned == "" {
		p.lebaraRecoverMu.Unlock()
		return nil
	}
	if p.lebaraRecover == nil {
		p.lebaraRecover = make(map[string]*lebaraUKIdentityRecoverState)
	}
	state := p.lebaraRecover[deviceID]
	if state != nil && state.InFlight {
		p.lebaraRecoverMu.Unlock()
		return nil
	}
	if state != nil && !manual && normalizeSIMIdentityForCompare(state.ICCID) == normalizeSIMIdentityForCompare(pinned) &&
		state.Attempts >= lebaraUKIdentityRecoverMaxRounds {
		state.Status = LebaraUKIdentityFailed
		state.Message = ErrLebaraUKIdentityRecoverStopped.Error()
		state.UpdatedAt = time.Now()
		p.lebaraRecoverMu.Unlock()
		return nil
	}
	attempts := 0
	if state != nil && normalizeSIMIdentityForCompare(state.ICCID) == normalizeSIMIdentityForCompare(pinned) && !manual {
		attempts = state.Attempts
	}
	if state != nil && state.cancel != nil {
		state.cancel()
	}
	state = &lebaraUKIdentityRecoverState{ICCID: pinned, Attempts: attempts}
	state.ctx, state.cancel = context.WithCancel(p.recoverContext())
	state.owner = workerLifecycleOwner{worker: w, generation: w.generation}
	state.InFlight = true
	state.Manual = manual
	state.Status = LebaraUKIdentityRecovering
	state.Message = "Restoring UK identity"
	state.UpdatedAt = time.Now()
	p.lebaraRecover[deviceID] = state
	p.lebaraRecoverMu.Unlock()
	return state
}

func (p *Pool) runLebaraUKIdentityRecover(w *Worker, manual bool) {
	if p == nil || w == nil {
		return
	}
	run := p.currentLebaraUKIdentityRecover(w.ID)
	if run == nil || run.owner.worker != w || run.owner.generation != w.generation {
		return
	}
	p.runLebaraUKIdentityRecoverState(w, manual, run)
}

func (p *Pool) runLebaraUKIdentityRecoverState(w *Worker, manual bool, run *lebaraUKIdentityRecoverState) {
	if p == nil || w == nil {
		return
	}
	deviceID := strings.TrimSpace(w.ID)
	defer func() {
		if rec := recover(); rec != nil {
			logger.Error("Lebara cleanup panicked",
				"event", "LEBARA_UK_IDENTITY_RECOVER_PANIC",
				"device", deviceID,
				"panic", rec)
			p.finishLebaraUKIdentityRecoverFailedForRun(deviceID, run, fmt.Errorf("eSIM operation panicked"))
		}
		p.lebaraRecoverMu.Lock()
		if state := p.lebaraRecover[deviceID]; state != nil && state == run {
			state.InFlight = false
			state.UpdatedAt = time.Now()
		}
		p.lebaraRecoverMu.Unlock()
		p.broadcastVoWiFiStateChange(deviceID)
	}()
	if !p.lebaraUKIdentityRecoverRunCurrent(run) {
		return
	}

	class, _ := ClassifyWorkerLebaraUK(w)
	if !p.runLebaraUKIdentityOwnerEffect(run, true, func() {
		p.stopLebaraUKFlippedVoWiFi(w, class)
		p.enforceLebaraUKRadioOff(w, "lebara_uk_identity_recover")
	}) {
		return
	}
	p.broadcastVoWiFiStateChange(deviceID)
	if err := p.waitLebaraUKSwitchIdle(deviceID); err != nil {
		p.finishLebaraUKIdentityRecoverFailedForRun(deviceID, run, err)
		return
	}
	if !p.lebaraUKIdentityRecoverRunCurrent(run) {
		return
	}

	rounds := 1
	if !manual {
		rounds = lebaraUKIdentityRecoverMaxRounds
	}
	var lastErr error
	for round := 1; round <= rounds; round++ {
		p.addLebaraUKIdentityRecoverAttemptForRun(deviceID, run)
		lastErr = p.recoverLebaraUKIdentityOnceForRun(w, run)
		if lastErr == nil {
			p.finishLebaraUKIdentityRecoverSuccessForRun(w, run)
			return
		}
		if !p.lebaraUKIdentityRecoverRunCurrent(run) {
			return
		}
		logger.Warn("Lebara UK identity cleanup round failed",
			"event", "LEBARA_UK_IDENTITY_RECOVER_ROUND_FAILED",
			"device", deviceID,
			"round", round,
			"iccid", maskICCIDForLog(p.pinnedLebaraUKRecoverICCID(deviceID)),
			"err", lastErr)
		p.setLebaraUKIdentityRecoverStatusForRun(deviceID, run, lebaraUKIdentityRecoverUpdate{
			status:  LebaraUKIdentityRecovering,
			message: lastErr.Error(),
		})
	}
	p.finishLebaraUKIdentityRecoverFailedForRun(deviceID, run, lastErr)
}

func (p *Pool) recoverLebaraUKIdentityOnce(w *Worker) error {
	if w == nil {
		return fmt.Errorf("device has no eSIM manager")
	}
	return p.recoverLebaraUKIdentityOnceForRun(w, p.currentLebaraUKIdentityRecover(w.ID))
}

func (p *Pool) recoverLebaraUKIdentityOnceForRun(w *Worker, run *lebaraUKIdentityRecoverState) error {
	if w == nil || w.EsimMgr == nil {
		return fmt.Errorf("device has no eSIM manager")
	}
	ctx := p.recoverContext()
	if run != nil && run.ctx != nil {
		ctx = run.ctx
	}
	if run != nil && !p.lebaraUKIdentityRecoverRunCurrent(run) {
		return context.Canceled
	}
	targetICCID := normalizeSIMIdentity(p.pinnedLebaraUKRecoverICCID(w.ID))
	if run != nil {
		targetICCID = normalizeSIMIdentity(run.ICCID)
	}
	if targetICCID == "" {
		targetICCID = normalizeSIMIdentity(w.CurrentICCID())
	}
	if targetICCID == "" {
		return fmt.Errorf("current ICCID unavailable")
	}

	groups := w.EsimMgr.CachedProfileGroups()
	disablingNotAllowed, pprKnown := w.EsimMgr.LookupProfilePPR(targetICCID)
	if !pprKnown {
		loaded, err := w.EsimMgr.GetProfiles()
		if err != nil {
			logger.Warn("Lebara cleanup failed to read profile list", "device", w.ID, "err", err)
		} else {
			groups = loaded
			disablingNotAllowed, pprKnown = w.EsimMgr.LookupProfilePPR(targetICCID)
		}
	}
	if run != nil && !p.lebaraUKIdentityRecoverRunCurrent(run) {
		return context.Canceled
	}
	plan, err := planLebaraUKIdentityRecover(groups, targetICCID, disablingNotAllowed, pprKnown)
	if err != nil {
		return err
	}

	p.setLebaraUKIdentityRecoverStatusForRun(w.ID, run, lebaraUKIdentityRecoverUpdate{
		status:  LebaraUKIdentityRecovering,
		message: "Resetting eSIM profile",
	})
	switch plan.Mode {
	case "self_cycle":
		if err := p.lebaraUKDisableProfile(ctx, w, plan.TargetICCID, plan.TargetAIDHex); err != nil {
			if plan.ParkingICCID == "" {
				return err
			}
			logger.Warn("Lebara same-profile disable failed, using parking profile",
				"device", w.ID, "err", err)
			plan.Mode = "parking"
		} else {
			if err := p.waitLebaraUKSwitchIdle(w.ID); err != nil {
				logger.Warn("timed out waiting for SIM switch after Lebara disable, still trying to re-enable",
					"device", w.ID, "err", err)
			}
			p.sleepLebaraUKSettle(ctx)
			if err := p.lebaraUKEnableProfile(ctx, w, plan.TargetICCID, plan.TargetAIDHex); err != nil {
				retryErr := p.lebaraUKEnableProfile(ctx, w, plan.TargetICCID, plan.TargetAIDHex)
				if retryErr != nil && plan.ParkingICCID != "" {
					logger.Warn("Lebara re-enable failed, trying to pull back via parking profile",
						"device", w.ID, "err", retryErr)
					if parkErr := p.lebaraUKSwitchThroughParking(ctx, w, plan); parkErr != nil {
						return parkErr
					}
				} else if retryErr != nil {
					return retryErr
				}
			}
		}
	}
	if plan.Mode == "parking" {
		if err := p.lebaraUKSwitchThroughParking(ctx, w, plan); err != nil {
			return err
		}
	}

	if err := p.waitLebaraUKSwitchIdle(w.ID); err != nil {
		return err
	}
	if run != nil && !p.lebaraUKIdentityRecoverRunCurrent(run) {
		return context.Canceled
	}
	p.setLebaraUKIdentityRecoverStatusForRun(w.ID, run, lebaraUKIdentityRecoverUpdate{
		status:  LebaraUKIdentityWaiting,
		message: "Waiting for UK IMSI to stabilize",
	})
	return p.confirmRecoveredLebara(ctx, w, run)
}

func (p *Pool) lebaraUKSwitchThroughParking(ctx context.Context, w *Worker, plan lebaraUKRecoverPlan) error {
	if plan.ParkingICCID == "" {
		return ErrLebaraUKIdentityRecoverNoParking
	}
	if err := p.lebaraUKEnableProfile(ctx, w, plan.ParkingICCID, plan.ParkingAIDHex); err != nil {
		return err
	}
	if err := p.waitLebaraUKSwitchIdle(w.ID); err != nil {
		return err
	}
	p.sleepLebaraUKSettle(ctx)
	if err := p.lebaraUKEnableProfile(ctx, w, plan.TargetICCID, plan.TargetAIDHex); err != nil {
		if retryErr := p.lebaraUKEnableProfile(ctx, w, plan.TargetICCID, plan.TargetAIDHex); retryErr != nil {
			return retryErr
		}
	}
	return nil
}

// Profile operations above intentionally change the SIM generation. Pin the
// final one before waiting for the home identity to stabilize.
func (p *Pool) confirmRecoveredLebara(ctx context.Context, w *Worker, run *lebaraUKIdentityRecoverState) error {
	if !p.lebaraUKIdentityRecoverRunCurrent(run) {
		return context.Canceled
	}
	t := p.policyTransitionFor(w.ID)
	t.Lock()
	before := capturePolicyOwner(w, t)
	t.Unlock()
	if err := p.waitLebaraUKHomeIdentity(ctx, w, run.ICCID); err != nil {
		return err
	}
	id, err := readSwitchIdentity(ctx, w)
	if err != nil {
		return err
	}
	if normalizeSIMIdentityForCompare(id.iccid) != normalizeSIMIdentityForCompare(run.ICCID) {
		return ErrLebaraUKIdentityICCIDMismatch
	}
	if !IsLebaraUKHomeIMSI(id.imsi) {
		if IsLebaraUKFlippedIMSI(id.imsi) {
			return NewLebaraUKFlippedIMSIError(id.imsi)
		}
		return fmt.Errorf("Lebara identity has not returned to 23487 yet")
	}
	t.Lock()
	defer t.Unlock()
	if !p.lebaraUKIdentityRecoverRunCurrent(run) || p.IsESIMSwitching(w.ID) || t.switchEpoch != before.switchEpoch {
		return errPolicyOwnerChanged
	}
	w.cacheMu.Lock()
	defer w.cacheMu.Unlock()
	cur := &w.state.Identity
	if cur.Generation != before.identityGeneration || (cur.ICCID != "" && normalizeSIMIdentityForCompare(cur.ICCID) != normalizeSIMIdentityForCompare(id.iccid)) ||
		(cur.IMSI != before.imsi && cur.IMSI != id.imsi) {
		return errPolicyOwnerChanged
	}
	run.confirmed = w.publishConfirmedIdentityLocked(id, t.switchEpoch, "lebara_uk_identity_recover")
	return nil
}

func (p *Pool) finishLebaraUKIdentityRecoverSuccessForRun(w *Worker, run *lebaraUKIdentityRecoverState) {
	if w == nil || !p.lebaraUKIdentityRecoverRunCurrent(run) || run.confirmed.worker != w {
		return
	}
	if !p.clearLebaraUKIdentityRecoverRun(w.ID, run) {
		return
	}
	const reason = "lebara_uk_identity_recovered"
	defer p.broadcastVoWiFiStateChange(w.ID)
	if p.policyResolver != nil {
		res := p.applyPolicyOwned(policyApplyRequest{owner: run.confirmed, reason: reason})
		if res.pending != nil {
			res = res.pending.wait()
		}
		if policyLeftUnapplied(res) {
			logger.Warn("card policy not applied after Lebara identity recovery", "device", w.ID, "reason", res.Reason, "err", res.Err)
		}
		return
	}
	var start voWiFiReadyStart
	if !p.runLebaraUKIdentityOwnerEffect(run, false, func() {
		p.enforceLebaraUKRadioOff(w, reason)
		cfg := p.workerConfig(w)
		if cfg.VoWiFiEnabled && !UsesModemPhoneControl(cfg.PhoneMode) {
			p.clearDesiredVoWiFiRecoverState(w.ID)
			start = p.captureVoWiFiReadyStart(w)
		}
	}) || start.owner.worker == nil {
		return
	}
	if err := p.enableVoWiFiWhenReady(start, 5*time.Second, reason); err != nil {
		logger.Warn("starting VoWiFi after Lebara identity recovery failed", "device", w.ID, "err", err)
	}
}

func (p *Pool) finishLebaraUKIdentityRecoverFailedForRun(deviceID string, run *lebaraUKIdentityRecoverState, err error) {
	message := "UK identity recovery failed"
	if err != nil {
		message = err.Error()
	}
	p.lebaraRecoverMu.Lock()
	updated := false
	if state := p.lebaraRecover[deviceID]; state != nil && (run == nil || state == run) {
		if state.cancel != nil {
			state.cancel()
		}
		state.InFlight = false
		state.Status = LebaraUKIdentityFailed
		state.Message = message
		state.UpdatedAt = time.Now()
		updated = true
	}
	p.lebaraRecoverMu.Unlock()
	if !updated {
		return
	}
	logger.Warn("Lebara UK identity cleanup failed, keeping profile and leaving VoWiFi off",
		"event", "LEBARA_UK_IDENTITY_RECOVER_FAILED",
		"device", deviceID,
		"err", err)
	p.broadcastVoWiFiStateChange(deviceID)
}

func (p *Pool) waitLebaraUKHomeIdentity(ctx context.Context, worker *Worker, targetICCID string) error {
	if worker == nil {
		return fmt.Errorf("worker is nil")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	timeout := lebaraUKIdentityWaitTimeout
	if timeout <= 0 {
		timeout = 90 * time.Second
	}
	interval := lebaraUKIdentityPollInterval
	if interval <= 0 {
		interval = 2 * time.Second
	}
	need := lebaraUKIdentityStableCount
	if need <= 0 {
		need = 3
	}
	target := normalizeSIMIdentityForCompare(targetICCID)
	if target == "" {
		target = normalizeSIMIdentityForCompare(worker.CurrentICCID())
	}
	deadline := time.Now().Add(timeout)
	consecutive := 0
	lastIMSI := ""
	var lastErr error
	for {
		readCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		iccid, imsi, err := readLebaraUKLiveIdentity(readCtx, worker)
		cancel()
		lastErr = err
		imsi = strings.TrimSpace(imsi)
		iccidKey := normalizeSIMIdentityForCompare(iccid)
		iccidOK := target != "" && iccidKey == target
		if err == nil && iccidOK && IsLebaraUKHomeIMSI(imsi) {
			if lastIMSI != "" && lastIMSI != imsi {
				consecutive = 1
			} else {
				consecutive++
			}
			lastIMSI = imsi
			if consecutive >= need {
				logger.Info("Lebara UK identity stable",
					"event", "LEBARA_UK_IDENTITY_STABLE",
					"device", worker.ID,
					"iccid", maskICCIDForLog(iccid),
					"imsi_prefix", LebaraUKHomeIMSIPrefix)
				return nil
			}
		} else {
			consecutive = 0
			lastIMSI = imsi
			if IsLebaraUKFlippedIMSI(imsi) {
				logger.Warn("Lebara identity still 20404, waiting",
					"device", worker.ID,
					"iccid", maskICCIDForLog(iccid))
			}
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			if IsLebaraUKFlippedIMSI(imsi) {
				return NewLebaraUKFlippedIMSIError(imsi)
			}
			if lastErr != nil {
				return fmt.Errorf("timed out waiting for Lebara UK identity: %w", lastErr)
			}
			return fmt.Errorf("timed out waiting for Lebara UK identity")
		}
		sleep := interval
		if sleep > remaining {
			sleep = remaining
		}
		timer := time.NewTimer(sleep)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-p.doneCh():
			timer.Stop()
			return fmt.Errorf("device pool stopped")
		case <-timer.C:
		}
	}
}

func (p *Pool) doneCh() <-chan struct{} {
	if p == nil || p.ctx == nil {
		return nil
	}
	return p.ctx.Done()
}

func (p *Pool) recoverContext() context.Context {
	if p != nil && p.ctx != nil {
		return p.ctx
	}
	return context.Background()
}

func readLebaraUKLiveIdentity(ctx context.Context, w *Worker) (iccid, imsi string, err error) {
	if w == nil {
		return "", "", fmt.Errorf("worker is nil")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if reader, ok := w.Backend.(liveSIMIdentityReader); ok {
		liveICCID, iccidErr := reader.GetICCIDLive(ctx)
		liveIMSI, imsiErr := reader.GetIMSILive(ctx)
		if imsiErr != nil {
			return strings.TrimSpace(liveICCID), strings.TrimSpace(liveIMSI), imsiErr
		}
		return strings.TrimSpace(liveICCID), strings.TrimSpace(liveIMSI), iccidErr
	}
	if w.Backend != nil {
		liveIMSI, imsiErr := w.Backend.GetIMSI(ctx)
		return w.CurrentICCID(), strings.TrimSpace(liveIMSI), imsiErr
	}
	return w.CurrentICCID(), w.GetCachedIMSI(), nil
}

func planLebaraUKIdentityRecover(groups []esim.EUICCProfiles, lebaraICCID string, disablingNotAllowed, pprKnown bool) (lebaraUKRecoverPlan, error) {
	target := normalizeSIMIdentityForCompare(lebaraICCID)
	plan := lebaraUKRecoverPlan{TargetICCID: strings.TrimSpace(lebaraICCID)}
	if item, aid, ok := findCachedProfile(groups, target); ok {
		plan.TargetICCID = item.ICCID
		plan.TargetAIDHex = aid
	}
	if parking, ok := pickLebaraUKParkingProfile(groups, target); ok {
		plan.ParkingICCID = parking.ICCID
		plan.ParkingAIDHex = parking.AIDHex
	}
	if pprKnown && !disablingNotAllowed {
		plan.Mode = "self_cycle"
		return plan, nil
	}
	if plan.ParkingICCID != "" {
		plan.Mode = "parking"
		return plan, nil
	}
	if !pprKnown {
		return plan, fmt.Errorf("cannot confirm Profile Policy Rules and no parking profile available")
	}
	return plan, ErrLebaraUKIdentityRecoverNoParking
}

func pickLebaraUKParkingProfile(groups []esim.EUICCProfiles, lebaraICCID string) (lebaraUKParkingProfile, bool) {
	target := normalizeSIMIdentityForCompare(lebaraICCID)
	var (
		best      lebaraUKParkingProfile
		bestScore int
		found     bool
	)
	homeAID := ""
	for _, group := range groups {
		for _, profile := range group.Profiles {
			if normalizeSIMIdentityForCompare(profile.ICCID) == target {
				homeAID = strings.ToUpper(strings.TrimSpace(group.AIDHex))
				break
			}
		}
	}
	for _, group := range groups {
		aid := strings.TrimSpace(group.AIDHex)
		sameAID := homeAID != "" && strings.EqualFold(aid, homeAID)
		for _, profile := range group.Profiles {
			if profile.State == 1 {
				continue
			}
			if normalizeSIMIdentityForCompare(profile.ICCID) == target {
				continue
			}
			iccid := strings.TrimSpace(profile.ICCID)
			if iccid == "" {
				continue
			}
			if profileNameLooksLikeLebaraUK(profile.Name) || profileNameLooksLikeLebaraUK(profile.ServiceProviderName) {
				continue
			}
			score := 1
			if sameAID {
				score += 100
			}
			class := strings.ToLower(strings.TrimSpace(profile.ClassText))
			switch class {
			case "provisioning":
				score += 40
			case "test":
				score += 30
			}
			if !found || score > bestScore {
				best = lebaraUKParkingProfile{
					ICCID:  iccid,
					AIDHex: aid,
					Name:   profile.Name,
					Class:  profile.ClassText,
				}
				bestScore = score
				found = true
			}
		}
	}
	return best, found
}

func findCachedProfile(groups []esim.EUICCProfiles, iccid string) (esim.ProfileItem, string, bool) {
	target := normalizeSIMIdentityForCompare(iccid)
	if target == "" {
		return esim.ProfileItem{}, "", false
	}
	for _, group := range groups {
		for _, profile := range group.Profiles {
			if normalizeSIMIdentityForCompare(profile.ICCID) == target {
				return profile, group.AIDHex, true
			}
		}
	}
	return esim.ProfileItem{}, "", false
}

func (p *Pool) lebaraUKDisableProfile(ctx context.Context, w *Worker, iccid, aidHex string) error {
	return p.lebaraUKProfileOp(ctx, w, iccid, aidHex, true)
}

func (p *Pool) lebaraUKEnableProfile(ctx context.Context, w *Worker, iccid, aidHex string) error {
	return p.lebaraUKProfileOp(ctx, w, iccid, aidHex, false)
}

func (p *Pool) lebaraUKProfileOp(ctx context.Context, w *Worker, iccid, aidHex string, disable bool) error {
	var lastErr error
	for attempt := 0; attempt <= lebaraUKRecoverBusyRetries; attempt++ {
		if attempt > 0 {
			timer := time.NewTimer(lebaraUKRecoverBusyRetryWait)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
		var err error
		if disable {
			if lebaraUKDisableProfileHook != nil {
				err = lebaraUKDisableProfileHook(ctx, w, iccid, aidHex)
			} else if w != nil && w.EsimMgr != nil {
				err = w.EsimMgr.DisableProfile(ctx, iccid, aidHex)
			} else {
				err = fmt.Errorf("device has no eSIM manager")
			}
		} else {
			if lebaraUKEnableProfileHook != nil {
				err = lebaraUKEnableProfileHook(ctx, w, iccid, aidHex)
			} else if w != nil && w.EsimMgr != nil {
				err = w.EsimMgr.SwitchProfile(ctx, iccid, aidHex)
			} else {
				err = fmt.Errorf("device has no eSIM manager")
			}
		}
		if err == nil || !errors.Is(err, esim.ErrOperationInProgress) {
			return err
		}
		lastErr = err
	}
	return lastErr
}

func (p *Pool) waitLebaraUKSwitchIdle(deviceID string) error {
	timeout := lebaraUKSwitchIdleTimeout
	if timeout <= 0 {
		timeout = 90 * time.Second
	}
	deadline := time.Now().Add(timeout)
	for {
		if p == nil || !p.IsESIMSwitching(deviceID) {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("timed out waiting for eSIM switch to finish")
		}
		timer := time.NewTimer(200 * time.Millisecond)
		select {
		case <-p.doneCh():
			timer.Stop()
			return fmt.Errorf("device pool stopped")
		case <-timer.C:
		}
	}
}

func (p *Pool) sleepLebaraUKSettle(ctx context.Context) {
	delay := lebaraUKProfileCycleSettle
	if delay <= 0 {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-p.doneCh():
	case <-timer.C:
	}
}

func (p *Pool) clearLebaraUKIdentityRecover(deviceID string) {
	p.clearLebaraUKIdentityRecoverRun(deviceID, nil)
}

func (p *Pool) clearLebaraUKIdentityRecoverRun(deviceID string, run *lebaraUKIdentityRecoverState) bool {
	if p == nil {
		return false
	}
	deviceID = strings.TrimSpace(deviceID)
	p.lebaraRecoverMu.Lock()
	state := p.lebaraRecover[deviceID]
	if state == nil || (run != nil && state != run) {
		p.lebaraRecoverMu.Unlock()
		return false
	}
	if state.cancel != nil {
		state.cancel()
	}
	delete(p.lebaraRecover, deviceID)
	p.lebaraRecoverMu.Unlock()
	return true
}

func (p *Pool) currentLebaraUKIdentityRecover(deviceID string) *lebaraUKIdentityRecoverState {
	if p == nil {
		return nil
	}
	p.lebaraRecoverMu.Lock()
	defer p.lebaraRecoverMu.Unlock()
	return p.lebaraRecover[strings.TrimSpace(deviceID)]
}

func (p *Pool) lebaraUKIdentityRecoverRunCurrent(run *lebaraUKIdentityRecoverState) bool {
	if p == nil || run == nil || run.owner.worker == nil || (run.ctx != nil && run.ctx.Err() != nil) {
		return false
	}
	p.lebaraRecoverMu.Lock()
	current := p.lebaraRecover[run.owner.worker.ID] == run
	p.lebaraRecoverMu.Unlock()
	return current && p.workerLifecycleOwnerCurrent(run.owner)
}

func (p *Pool) runLebaraUKIdentityOwnerEffect(
	run *lebaraUKIdentityRecoverState,
	requireActiveRun bool,
	effect func(),
) bool {
	if p == nil || run == nil || run.owner.worker == nil || effect == nil {
		return false
	}
	transition := p.policyTransitionFor(run.owner.worker.ID)
	transition.Lock()
	defer transition.Unlock()
	if !p.workerLifecycleOwnerCurrent(run.owner) {
		return false
	}
	if !requireActiveRun && (run.confirmed.worker != run.owner.worker || p.validatePolicyOwner(run.confirmed, transition) != nil) {
		return false
	}
	if requireActiveRun && (!p.lebaraUKIdentityRecoverRunCurrent(run) ||
		normalizeSIMIdentityForCompare(run.ICCID) != normalizeSIMIdentityForCompare(run.owner.worker.CurrentICCID())) {
		return false
	}
	effect()
	return true
}

func (p *Pool) cancelLebaraUKIdentityRecover(deviceID string) {
	p.clearLebaraUKIdentityRecover(deviceID)
}

func (p *Pool) addLebaraUKIdentityRecoverAttemptForRun(deviceID string, run *lebaraUKIdentityRecoverState) {
	p.lebaraRecoverMu.Lock()
	if state := p.lebaraRecover[deviceID]; state != nil && (run == nil || state == run) {
		state.Attempts++
		state.UpdatedAt = time.Now()
	}
	p.lebaraRecoverMu.Unlock()
}

func (p *Pool) setLebaraUKIdentityRecoverStatusForRun(
	deviceID string,
	run *lebaraUKIdentityRecoverState,
	update lebaraUKIdentityRecoverUpdate,
) {
	p.lebaraRecoverMu.Lock()
	if state := p.lebaraRecover[deviceID]; state != nil && (run == nil || state == run) {
		state.Status = update.status
		state.Message = update.message
		state.UpdatedAt = time.Now()
	}
	p.lebaraRecoverMu.Unlock()
	p.broadcastVoWiFiStateChange(deviceID)
}

func maskICCIDForLog(iccid string) string {
	iccid = strings.TrimSpace(iccid)
	if iccid == "" {
		return ""
	}
	if len(iccid) <= 4 {
		return "****"
	}
	return "…" + iccid[len(iccid)-4:]
}
