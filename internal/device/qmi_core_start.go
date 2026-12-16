package device

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/yibaiba/hideck/pkg/logger"
)

const qmiCoreStartupInlineBudget = 1500 * time.Millisecond
const qmiCoreRetryAttemptBudget = 15 * time.Second

type qmiCoreStartResult struct {
	err   error
	retry bool
	abort bool
}

func runQMIStartCoreAttempt(parent context.Context, startCore func(context.Context) error, budget time.Duration) qmiCoreStartResult {
	if parent == nil {
		parent = context.Background()
	}
	if budget <= 0 {
		budget = qmiCoreStartupInlineBudget
	}
	ctx, cancel := context.WithTimeout(parent, budget)
	defer cancel()

	err := startCore(ctx)
	if err == nil {
		return qmiCoreStartResult{}
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return qmiCoreStartResult{err: err, retry: true}
	}
	if qmiStartCoreFailureShouldAbortWorker(err.Error()) {
		return qmiCoreStartResult{err: err, abort: true}
	}
	return qmiCoreStartResult{err: err, retry: true}
}

func runQMIStartCoreRetryAttempt(parent context.Context, startCore func(context.Context) error, budget time.Duration) error {
	if parent == nil {
		parent = context.Background()
	}
	if budget <= 0 {
		budget = qmiCoreRetryAttemptBudget
	}
	ctx, cancel := context.WithTimeout(parent, budget)
	defer cancel()
	return startCore(ctx)
}

func (p *Pool) startQMICoreWithStartupBudget(worker *Worker, reason string) error {
	if worker == nil || worker.QMICore == nil {
		return nil
	}
	worker.markQMICoreStarting()
	p.markQMILifecycleStarting(worker, reason)

	result := runQMIStartCoreAttempt(p.ctx, worker.QMICore.StartCoreContext, qmiCoreStartupInlineBudget)
	if result.err == nil {
		cleanupWorkerStartupSIMAuthLogicalChannels(worker)
		if _, resetErr := p.resetExistingQMIDataConnectionBeforePreference(worker, reason); resetErr != nil {
			logger.Warn(fmt.Sprintf("[%s] clearing existing data connections after QMI Core start failed, continuing", worker.ID), "err", resetErr)
		}
		worker.clearQMICoreStarting()
		p.markQMIControlRecovered(worker, reason)
		logger.Debug(fmt.Sprintf("[%s] QMI Core started, network preference will be applied asynchronously", worker.ID))
		return nil
	}
	if result.abort {
		worker.clearQMICoreStarting()
		return result.err
	}

	logger.Warn(fmt.Sprintf("[%s] QMI Core start not ready, retrying in background", worker.ID),
		"err", result.err,
		"startup_budget", qmiCoreStartupInlineBudget.String())
	p.startQMICoreRetryLoop(worker)
	return nil
}

func (p *Pool) markQMILifecycleStarting(worker *Worker, reason string) {
	if p == nil || worker == nil || p.lifecycle == nil {
		return
	}
	if reason = strings.TrimSpace(reason); reason == "" {
		reason = "qmi_start_core"
	}
	p.lifecycle.BeginRecovery(worker.ID, LifecyclePhaseQMIStarting, reason, qmiLifecycleRecoveryTTL)
}

func (p *Pool) startQMICoreRetryLoop(worker *Worker) {
	if worker == nil || worker.QMICore == nil {
		return
	}
	go func() {
		defer worker.clearQMICoreStarting()
		delay := 2 * time.Second
		wedgeStreak := 0
		for {
			select {
			case <-p.ctx.Done():
				return
			case <-worker.stop:
				return
			case <-time.After(delay):
			}

			select {
			case <-p.ctx.Done():
				return
			case <-worker.stop:
				return
			default:
			}

			p.markQMILifecycleStarting(worker, "qmi_start_core")
			if err := runQMIStartCoreRetryAttempt(p.ctx, worker.QMICore.StartCoreContext, qmiCoreRetryAttemptBudget); err == nil {
				logger.Info(fmt.Sprintf("[%s] QMI Core start recovered", worker.ID))
				cleanupWorkerStartupSIMAuthLogicalChannels(worker)
				if _, resetErr := p.resetExistingQMIDataConnectionBeforePreference(worker, "qmi_core_recovered"); resetErr != nil {
					logger.Warn(fmt.Sprintf("[%s] clearing existing data connections after QMI Core recovery failed, skipping automatic network preference", worker.ID), "err", resetErr)
				} else {
					p.applyAfterQMIControlReady(worker, "qmi_core_recovered")
				}
				worker.clearQMICoreStarting()
				p.markQMIControlRecovered(worker, "qmi_core_recovered")
				return
			} else {
				if errors.Is(err, context.Canceled) {
					return
				}
				if p.maybeUnstickWedgedQMI(worker, err, &wedgeStreak) {
					delay = 2 * time.Second
					logger.Warn(fmt.Sprintf("[%s] reset this modem's USB, restarting QMI Core", worker.ID),
						"next_retry_in", delay.String())
					continue
				}
				if delay < 60*time.Second {
					delay *= 2
					if delay > 60*time.Second {
						delay = 60 * time.Second
					}
				}
				logger.Warn(fmt.Sprintf("[%s] start QMI Core failed (retrying)", worker.ID), "err", err, "next_retry_in", delay.String())
			}
		}
	}()
}
