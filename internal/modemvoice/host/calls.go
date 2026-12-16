package host

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/iniwex5/vowifi-go/runtimehost/voicehost"
	"github.com/yibaiba/hideck/internal/modemvoice"
)

const (
	// CLCC needs a moment to drop a call the modem already released.
	hangupConfirmAttempts = 5
	hangupConfirmInterval = 250 * time.Millisecond
)

func (c *Controller) lockReady(ctx context.Context, id string) (*device, error) {
	d := c.get(id)
	if d == nil {
		return nil, errors.New("modem direct calling has not started")
	}
	d.op.Lock()
	d.mu.Lock()
	ready := d.phase == "ready" && d.ctx.Err() == nil
	d.mu.Unlock()
	if !ready {
		d.op.Unlock()
		return nil, errors.New("modem direct calling is not ready; check the device status")
	}
	if err := d.resources.Check(ctx); err != nil {
		d.op.Unlock()
		return nil, err
	}
	if d.resources.CanCall != nil {
		if err := d.resources.CanCall(ctx); err != nil {
			d.op.Unlock()
			return nil, err
		}
	}
	return d, nil
}

func (c *Controller) BeginCall(ctx context.Context, req voicehost.BeginCallRequest) (voicehost.CallSnapshot, error) {
	if _, err := relay(req.SDP); err != nil {
		return voicehost.CallSnapshot{}, err
	}
	d, err := c.lockReady(ctx, req.DeviceID)
	if err != nil {
		return voicehost.CallSnapshot{}, err
	}
	defer d.op.Unlock()
	if c.ActiveCall(d.id) != nil {
		return voicehost.CallSnapshot{}, errors.New("the modem already has a call")
	}
	conn, err := c.options.Listen()
	if err != nil {
		return voicehost.CallSnapshot{}, err
	}
	current := &call{conn: conn, snapshot: voicehost.CallSnapshot{CallID: "modemvoice-" + uuid.NewString(),
		DeviceID: d.id, Direction: "outbound", Peer: req.Callee, State: "calling", StartTime: time.Now(), ClientSDP: offer(conn)}}
	// Open real audio first. Failure must not leave an unowned dialed call.
	if err := c.openMedia(d.ctx, d, current, req.SDP); err != nil {
		return voicehost.CallSnapshot{}, errors.Join(err, conn.Close())
	}
	d.mu.Lock()
	d.call = current
	d.mu.Unlock()
	update, dialErr := d.session.Dial(ctx, req.Callee)
	if !update.Attempted {
		cleanupErr := c.endMedia(d, "dial_rejected")
		c.apply(d, update)
		return voicehost.CallSnapshot{}, errors.Join(dialErr, cleanupErr)
	}
	c.apply(d, update)
	if dialErr != nil {
		return c.recoverFailedDial(d, current, dialErr)
	}
	return current.snapshot, nil
}

func (c *Controller) AnswerIncomingCall(ctx context.Context, req voicehost.AnswerRequest) (voicehost.AnswerResult, error) {
	d, err := c.lockReady(ctx, req.DeviceID)
	if err != nil {
		return voicehost.AnswerResult{}, err
	}
	defer d.op.Unlock()
	current, err := matchingCall(d, req.CallID)
	if err != nil {
		return voicehost.AnswerResult{}, err
	}
	if d.call != current {
		return c.answerWaiting(ctx, d, waitingAnswerRequest{current: current, sdp: req.SDP})
	}
	if current.snapshot.State == "connected" {
		return voicehost.AnswerResult{}, errors.New("the call is already answered or being answered")
	}
	if err := c.prepareAnswerMedia(d, current, req.SDP); err != nil {
		return voicehost.AnswerResult{}, err
	}
	update, err := d.session.Answer(ctx, current.trackedID)
	c.apply(d, update)
	if err != nil {
		// ATA may have reached the modem despite losing its final response.
		// Keep ownership unless a successful CLCC proves this call has ended.
		refresh, refreshErr := d.session.Refresh(d.ctx)
		c.apply(d, refresh)
		return voicehost.AnswerResult{}, errors.Join(err, refreshErr)
	}
	return voicehost.AnswerResult{CallID: req.CallID, OfferSDP: current.snapshot.ClientSDP, State: "answering"}, nil
}

func matchingCall(d *device, id string) (*call, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.call != nil && d.call.snapshot.CallID == id {
		return d.call, nil
	}
	if other := d.otherCalls[id]; other != nil {
		return other, nil
	}
	return nil, errors.New("the modem call has ended or was replaced")
}

func (c *Controller) HangupCall(ctx context.Context, id, callID string) error {
	d := c.get(id)
	if d == nil {
		return errors.New("modem direct call session not found")
	}
	d.op.Lock()
	defer d.op.Unlock()
	current, err := matchingCall(d, callID)
	if err != nil {
		return err
	}
	return c.hangup(ctx, d, current)
}

// Called with op held, including during Disable before canceling the session.
func (c *Controller) hangup(ctx context.Context, d *device, current *call) error {
	update, err := d.session.Refresh(ctx)
	err = errors.Join(err, c.apply(d, update))
	if err != nil {
		return err
	}
	if !ownsCall(d, current) {
		return nil
	}
	if current.trackedID == "" {
		return errors.New("the modem call index is not confirmed yet; try hanging up again shortly")
	}
	update, err = d.session.Hangup(ctx, current.trackedID)
	err = errors.Join(err, c.apply(d, update))
	if err != nil {
		return err
	}
	// A command OK is not proof the modem has removed the physical call, but
	// CLCC lags the command by a few hundred milliseconds: one immediate read
	// reports the call as still up and turns a successful hangup into a failure
	// the operator is told to retry. Poll briefly before believing it.
	current.endReason = "local_hangup"
	for attempt := 0; attempt < hangupConfirmAttempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(hangupConfirmInterval):
			}
		}
		update, err = d.session.Refresh(ctx)
		err = errors.Join(err, c.apply(d, update))
		if err != nil {
			return err
		}
		if !ownsCall(d, current) {
			return nil
		}
	}
	return errors.New("hang-up command sent, but the modem still reports the call; try again")
}

func (c *Controller) RejectIncomingCall(req voicehost.RejectRequest) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	return c.HangupCall(ctx, req.DeviceID, req.CallID)
}

func (c *Controller) HoldCall(context.Context, string, string) error {
	return voicehost.ErrHoldNotAligned
}
func (c *Controller) ResumeCall(context.Context, string, string) error {
	return voicehost.ErrHoldNotAligned
}
func (c *Controller) SwitchCall(string, string) error {
	return errors.New("modem direct calling does not support switching calls yet")
}
func (c *Controller) StartCallCapture(string, string, string) error {
	return fmt.Errorf("modem direct calling only records after the call is answered in the web UI: %w", errors.ErrUnsupported)
}

func (c *Controller) apply(d *device, update modemvoice.Update) error {
	var err error
	for _, change := range update.Changes {
		if change.Call.Call.Mode != 0 {
			continue
		}
		err = errors.Join(err, c.applyCall(d, change))
	}
	return err
}
