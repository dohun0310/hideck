package tgcall

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/yibaiba/hideck/internal/phone"
	"github.com/yibaiba/hideck/internal/simcall"
	"github.com/yibaiba/hideck/pkg/logger"
)

// Phone is the part of the phone service the forwarder uses.
type Phone interface {
	Subscribe(afterID uint64) ([]phone.Event, <-chan phone.Event, func())
	CallSnapshot(callID string) (phone.CallView, bool)
	AnswerHeadless(ctx context.Context, callID, owner string) (*phone.HeadlessAudio, error)
	DialHeadless(ctx context.Context, deviceID, callee, owner string) (*phone.HeadlessAudio, error)
	RejectUnanswered(callID string) error
	Hangup(ctx context.Context, owner, callID, lease string) error
	DTMF(owner, callID, lease, digit string) error
}

// Forward states, as the settings page shows them.
const (
	// ForwardRinging: Telegram rings. An incoming cellular call still rings
	// too; an outbound one is not dialed yet.
	ForwardRinging = "ringing"
	// ForwardDialing: outbound only. Telegram was picked up and the number is
	// being called.
	ForwardDialing   = "dialing"
	ForwardConnected = "connected" // both sides talk
)

// Directions of a call through Telegram.
const (
	DirectionInbound  = "inbound"  // a cellular call forwarded to Telegram
	DirectionOutbound = "outbound" // a number dialed from the Telegram chat
)

// ForwardStatus describes the call going through Telegram. CallID is empty
// while an outbound call waits to be confirmed: nothing is dialed yet.
type ForwardStatus struct {
	CallID    string    `json:"call_id"`
	DeviceID  string    `json:"device_id"`
	Direction string    `json:"direction"`
	Peer      string    `json:"peer"`
	State     string    `json:"state"`
	StartedAt time.Time `json:"started_at"`
}

// ForwardResult describes how the last call through Telegram ended.
type ForwardResult struct {
	CallID    string    `json:"call_id"`
	DeviceID  string    `json:"device_id"`
	Direction string    `json:"direction"`
	Peer      string    `json:"peer"`
	Outcome   string    `json:"outcome"`
	Detail    string    `json:"detail,omitempty"`
	EndedAt   time.Time `json:"ended_at"`
}

// Outcomes of a call through Telegram, for ForwardResult. On an outbound call
// "declined", "no_answer" and "telegram_failed" all mean it was not dialed.
const (
	ResultCompleted       = "completed"        // answered on Telegram and talked
	ResultDeclined        = "declined"         // declined on Telegram: cellular call rejected, or not dialed
	ResultNoAnswer        = "no_answer"        // Telegram was not answered
	ResultCallerGaveUp    = "caller_gave_up"   // the caller hung up while Telegram rang
	ResultAnsweredOnWeb   = "answered_on_web"  // the web page answered first
	ResultTelegramFailed  = "telegram_failed"  // the Telegram call could not be made
	ResultAnswerFailed    = "answer_failed"    // the cellular call could not be answered
	ResultDialFailed      = "dial_failed"      // outbound: the number could not be dialed
	ResultNotConnected    = "not_connected"    // outbound: dialed, but over before the far end answered
	ResultForwarderClosed = "forwarder_closed" // the forwarder was stopped
)

// BridgeOptions wires a Bridge.
type BridgeOptions struct {
	Phone    Phone
	Telegram Telegram
	// Config returns the current configuration; it is read for every call.
	Config func() Config
	// DeviceLabel names a device in the chat messages. Optional.
	DeviceLabel func(deviceID string) string
	// PrepareDial gets a device ready for an outbound call and says why it
	// cannot dial, before the contact is rung to confirm the call. Optional.
	PrepareDial func(ctx context.Context, deviceID string) error
}

// Bridge forwards ringing cellular calls to the Telegram contact and dials
// the numbers they ask for, one call at a time.
type Bridge struct {
	phone       Phone
	telegram    Telegram
	config      func() Config
	deviceLabel func(string) string
	prepareDial func(context.Context, string) error
	// ringTimeout overrides the configured Telegram ring time. Tests only.
	ringTimeout time.Duration

	ctx     context.Context
	cancel  context.CancelFunc
	stopped chan struct{}
	notices chan string

	mu      sync.Mutex
	current *forward
	last    *ForwardResult
}

// forward is one cellular call on its way through Telegram.
type forward struct {
	// callID is empty on an outbound call until it is dialed. It is guarded
	// by the bridge's mutex.
	callID    string
	deviceID  string
	peer      string
	outbound  bool
	startedAt time.Time

	cellEnded    chan struct{} // the cellular call is over
	cellAnswered chan struct{} // outbound: the far end picked up
	elsewhere    chan struct{} // someone else answered the cellular call
	hangup       chan struct{} // the contact asked to end it by chat
	keys         chan string
	finished     chan struct{}

	endOnce       sync.Once
	answeredOnce  sync.Once
	elsewhereOnce sync.Once
	hangupOnce    sync.Once

	mu        sync.Mutex
	state     string
	call      Call
	audio     *phone.HeadlessAudio
	answering bool
	hinted    bool
	talking   time.Time
	ended     phone.CallView // how the cellular call ended, once cellEnded is closed
}

// NewBridge starts a forwarder. Stop it with Close.
func NewBridge(options BridgeOptions) (*Bridge, error) {
	if options.Phone == nil || options.Telegram == nil || options.Config == nil {
		return nil, errors.New("tgcall: bridge needs a phone service, a Telegram account and a configuration")
	}
	ctx, cancel := context.WithCancel(context.Background())
	bridge := &Bridge{
		phone: options.Phone, telegram: options.Telegram, config: options.Config, deviceLabel: options.DeviceLabel,
		prepareDial: options.PrepareDial,
		ctx:         ctx, cancel: cancel, stopped: make(chan struct{}), notices: make(chan string, 32),
	}
	options.Telegram.SetTextHandler(bridge.handleText)
	// Subscribe before returning, so a call that rings right away is seen.
	backlog, events, unsubscribe := bridge.phone.Subscribe(0)
	go bridge.sendNotices()
	go bridge.watch(lastEventID(backlog), events, unsubscribe)
	return bridge, nil
}

// Close stops the bridge. A call in progress is ended on both sides.
func (b *Bridge) Close() {
	b.cancel()
	<-b.stopped
	b.mu.Lock()
	current := b.current
	b.mu.Unlock()
	if current != nil {
		<-current.finished
	}
	b.telegram.SetTextHandler(nil)
}

// Status reports the call being forwarded and how the last one ended.
func (b *Bridge) Status() (active *ForwardStatus, last *ForwardResult) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.current != nil {
		b.current.mu.Lock()
		active = &ForwardStatus{
			CallID: b.current.callID, DeviceID: b.current.deviceID, Direction: b.current.direction(),
			Peer: b.current.peer, State: b.current.state, StartedAt: b.current.startedAt,
		}
		b.current.mu.Unlock()
	}
	if b.last != nil {
		result := *b.last
		last = &result
	}
	return active, last
}

func lastEventID(events []phone.Event) uint64 {
	if len(events) == 0 {
		return 0
	}
	return events[len(events)-1].ID
}

// watch follows the phone service. The event stream drops a subscriber that
// falls behind, so it resubscribes from the last event it handled.
func (b *Bridge) watch(lastID uint64, events <-chan phone.Event, unsubscribe func()) {
	defer close(b.stopped)
	for {
		lastID = b.consume(lastID, events)
		unsubscribe()
		if b.ctx.Err() != nil {
			return
		}
		var backlog []phone.Event
		backlog, events, unsubscribe = b.phone.Subscribe(lastID)
		for _, event := range backlog {
			b.handleEvent(event)
			lastID = event.ID
		}
	}
}

func (b *Bridge) consume(lastID uint64, events <-chan phone.Event) uint64 {
	for {
		select {
		case <-b.ctx.Done():
			return lastID
		case event, open := <-events:
			if !open {
				return lastID
			}
			b.handleEvent(event)
			lastID = event.ID
		}
	}
}

func (b *Bridge) handleEvent(event phone.Event) {
	switch event.Type {
	case "incoming_call":
		b.startForward(event.Call)
	case "call_answered":
		current := b.forwardOf(event.Call.CallID)
		switch {
		case current == nil:
		case current.outbound:
			current.answeredOnce.Do(func() { close(current.cellAnswered) })
		case !current.answeredByUs():
			current.elsewhereOnce.Do(func() { close(current.elsewhere) })
		}
	case "call_ended":
		if current := b.forwardOf(event.Call.CallID); current != nil {
			current.endOnce.Do(func() {
				current.mu.Lock()
				current.ended = event.Call
				current.mu.Unlock()
				close(current.cellEnded)
			})
		}
	}
}

func (b *Bridge) forwardOf(callID string) *forward {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.current == nil || callID == "" || b.current.callID != callID {
		return nil
	}
	return b.current
}

func (f *forward) direction() string {
	if f.outbound {
		return DirectionOutbound
	}
	return DirectionInbound
}

func newForward(deviceID, peer string) *forward {
	return &forward{
		deviceID: deviceID, peer: peer, startedAt: time.Now(),
		cellEnded: make(chan struct{}), cellAnswered: make(chan struct{}), elsewhere: make(chan struct{}),
		hangup: make(chan struct{}), keys: make(chan string, 8), finished: make(chan struct{}),
		state: ForwardRinging,
	}
}

// answeredByUs reports whether the forwarder itself is answering the call:
// the phone service announces the answer while ours is still in progress.
func (f *forward) answeredByUs() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.answering || f.audio != nil
}

func (b *Bridge) startForward(view phone.CallView) {
	config := b.config()
	if !config.Forwards(view.DeviceID, strings.HasPrefix(view.CallID, simcall.CallIDPrefix)) {
		return
	}
	// The event may be old by the time it is read: only a call that still
	// rings is forwarded.
	if current, ok := b.phone.CallSnapshot(view.CallID); !ok || current.Status != phone.StatusRinging {
		return
	}
	started := newForward(view.DeviceID, view.Peer)
	started.callID = view.CallID
	b.mu.Lock()
	if b.current != nil {
		busyWith, doing := b.current.peer, "forwarding"
		if b.current.outbound {
			doing = "calling"
		}
		b.mu.Unlock()
		b.say(fmt.Sprintf("📞 Another call from %s (%s). Currently %s %s, so this one was not forwarded; it can still be answered on the web page.",
			displayNumber(view.Peer), b.label(view.DeviceID), doing, displayNumber(busyWith)))
		return
	}
	b.current = started
	b.mu.Unlock()
	go b.run(started, config)
}

// startDial begins an outbound call the contact asked for in the chat.
func (b *Bridge) startDial(number string) {
	config := b.config()
	if !config.DialEnabled {
		b.say("Calling from Telegram is off. Turn on \"Call from Telegram\" in the HiDeck settings first.")
		return
	}
	started := newForward(config.DialDevice, number)
	started.outbound = true
	b.mu.Lock()
	if b.ctx.Err() != nil {
		b.mu.Unlock()
		return
	}
	if b.current != nil {
		b.mu.Unlock()
		b.say("A call is in progress; dial again after it ends.")
		return
	}
	b.current = started
	b.mu.Unlock()
	go b.run(started, config)
}

func (b *Bridge) label(deviceID string) string {
	if b.deviceLabel != nil {
		if label := strings.TrimSpace(b.deviceLabel(deviceID)); label != "" {
			return label
		}
	}
	if deviceID == simcall.DefaultDeviceID {
		return "Simulated device"
	}
	return deviceID
}

func displayNumber(number string) string {
	if number = strings.TrimSpace(number); number != "" {
		return number
	}
	return "unknown number"
}

// run takes one call from ringing to its end.
func (b *Bridge) run(current *forward, config Config) {
	var outcome, detail string
	if current.outbound {
		outcome, detail = b.dial(current, config)
	} else {
		outcome, detail = b.forward(current, config)
	}
	b.mu.Lock()
	result := ForwardResult{
		CallID: current.callID, DeviceID: current.deviceID, Direction: current.direction(), Peer: current.peer,
		Outcome: outcome, Detail: detail, EndedAt: time.Now(),
	}
	b.last = &result
	b.current = nil
	b.mu.Unlock()
	logger.Info("call bridged to Telegram ended", "direction", result.Direction, "call_id", result.CallID,
		"device_id", result.DeviceID, "outcome", outcome, "detail", detail)
	close(current.finished)
}

func (b *Bridge) forward(current *forward, config Config) (outcome, detail string) {
	who := fmt.Sprintf("%s (%s)", displayNumber(current.peer), b.label(current.deviceID))
	logger.Info("starting to forward the incoming call to Telegram", "call_id", current.callID, "device_id", current.deviceID)
	b.say("📞 Incoming call from " + who + ". Calling you on Telegram: answering picks it up, declining rejects it.")

	call, err := b.telegram.Dial(b.ctx)
	if err != nil {
		logger.Warn("failed to start a Telegram call", "call_id", current.callID, "err", err)
		b.say("⚠️ Could not start a Telegram call: " + err.Error() + ". The call is still ringing and can be answered on the web page.")
		return ResultTelegramFailed, err.Error()
	}
	current.mu.Lock()
	current.call = call
	current.mu.Unlock()

	ringTimeout := config.ringTimeout()
	if b.ringTimeout > 0 {
		ringTimeout = b.ringTimeout
	}
	ring := time.NewTimer(ringTimeout)
	defer ring.Stop()
	select {
	case <-call.Answered():
	case <-call.Done():
		return b.endedWhileRinging(current, call, who)
	case <-current.hangup:
		call.Hangup()
		return b.rejectCellular(current, who)
	case <-ring.C:
		call.Hangup()
		b.say("No answer on Telegram, stopped ringing. The call from " + who + " was not hung up and can still be answered on the web page.")
		return ResultNoAnswer, ""
	case <-current.cellEnded:
		call.Hangup()
		b.say("📵 Missed call from " + who + ": the caller hung up.")
		return ResultCallerGaveUp, ""
	case <-current.elsewhere:
		call.Hangup()
		b.say("The call from " + who + " was answered on the web page.")
		return ResultAnsweredOnWeb, ""
	case <-b.ctx.Done():
		call.Hangup()
		return ResultForwarderClosed, ""
	}

	current.mu.Lock()
	current.answering = true
	current.mu.Unlock()
	audio, err := b.phone.AnswerHeadless(b.ctx, current.callID, BridgeOwner)
	if err != nil {
		call.Hangup()
		logger.Warn("Telegram answered, but connecting the incoming call failed", "call_id", current.callID, "err", err)
		b.say("⚠️ The call from " + who + " could not be connected: " + err.Error())
		return ResultAnswerFailed, err.Error()
	}
	current.mu.Lock()
	current.audio, current.state, current.talking = audio, ForwardConnected, time.Now()
	current.mu.Unlock()
	b.say("✅ Connected to " + who + ". Send digits, * or # to press keys, or /hangup to end the call.")
	return b.talk(current, call, audio, who)
}

// talk carries a connected call, in either direction, until one side ends it.
func (b *Bridge) talk(current *forward, call Call, audio *phone.HeadlessAudio, who string) (outcome, detail string) {
	audio.OnFarFrame(call.Send)
	call.OnAudio(func(pcm []int16) { audio.Push(pcm) })
	stopKeys, keysDone := make(chan struct{}), make(chan struct{})
	go b.sendKeys(current, audio, stopKeys, keysDone)
	defer func() {
		close(stopKeys)
		<-keysDone
		audio.OnFarFrame(nil)
		call.OnAudio(nil)
	}()

	select {
	case <-call.Done():
		// The contact hung up, or the Telegram call broke: end the cellular
		// call too, there is nobody left to talk to.
		b.hangupCellular(audio)
		if result, callErr := call.Result(); result == OutcomeFailed && callErr != nil {
			ended := "The incoming call was hung up"
			if current.outbound {
				ended = "The call was hung up"
			}
			b.say("⚠️ Telegram call interrupted: " + callErr.Error() + ". " + ended + ". ")
			return ResultCompleted, callErr.Error()
		}
	case <-current.hangup:
		call.Hangup()
		b.hangupCellular(audio)
	case <-audio.Done():
		// The far end hung up, or a browser took the call over.
		call.Hangup()
		if view, ok := b.phone.CallSnapshot(audio.CallID); ok && view.Status == phone.StatusConnected {
			b.say("The call with " + who + " was taken over on the web page; the Telegram call has ended.")
			return ResultCompleted, "taken over on the web page"
		}
	case <-b.ctx.Done():
		call.Hangup()
		b.hangupCellular(audio)
		return ResultForwarderClosed, ""
	}
	b.say(fmt.Sprintf("📴 The call with %s has ended after %s.", who, formatDuration(time.Since(current.talking))))
	return ResultCompleted, ""
}

// hangupCellular ends the cellular side of a call the bridge controls.
func (b *Bridge) hangupCellular(audio *phone.HeadlessAudio) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := b.phone.Hangup(ctx, audio.Owner, audio.CallID, audio.Lease); err != nil {
		logger.Warn("failed to hang up the call bridged to Telegram", "call_id", audio.CallID, "err", err)
	}
}

// dial places the call the contact asked for. Telegram rings them first:
// picking up confirms the call, anything else cancels it.
func (b *Bridge) dial(current *forward, config Config) (outcome, detail string) {
	who := fmt.Sprintf("%s (%s)", current.peer, b.label(current.deviceID))
	logger.Info("starting an outbound call from Telegram", "device_id", current.deviceID)
	if b.prepareDial != nil {
		if err := b.prepareDial(b.ctx, current.deviceID); err != nil {
			logger.Warn("outbound device is not ready", "device_id", current.deviceID, "err", err)
			b.say("⚠️ Cannot call " + who + ": " + err.Error())
			return ResultDialFailed, err.Error()
		}
	}
	b.say("📞 About to call " + who + ". Calling you on Telegram: answering dials, declining or not answering cancels.")

	call, err := b.telegram.Dial(b.ctx)
	if err != nil {
		logger.Warn("failed to start a Telegram call", "device_id", current.deviceID, "err", err)
		b.say("⚠️ Could not start a Telegram call: " + err.Error() + ". Did not call " + who + ". ")
		return ResultTelegramFailed, err.Error()
	}
	current.mu.Lock()
	current.call = call
	current.mu.Unlock()

	ringTimeout := config.ringTimeout()
	if b.ringTimeout > 0 {
		ringTimeout = b.ringTimeout
	}
	ring := time.NewTimer(ringTimeout)
	defer ring.Stop()
	select {
	case <-call.Answered():
	case <-call.Done():
		return b.dialNotConfirmed(current, call, who)
	case <-current.hangup:
		call.Hangup()
		b.say("🚫 Canceled the call to " + who + ". ")
		return ResultDeclined, ""
	case <-ring.C:
		call.Hangup()
		b.say("No answer on Telegram, canceled the call to " + who + ". ")
		return ResultNoAnswer, ""
	case <-b.ctx.Done():
		call.Hangup()
		return ResultForwarderClosed, ""
	}
	audio, err := b.dialCellular(current, call)
	if errors.Is(err, context.Canceled) {
		call.Hangup()
		if b.ctx.Err() != nil {
			return ResultForwarderClosed, ""
		}
		b.say("Canceled the call to " + who + ". ")
		return ResultNotConnected, err.Error()
	}
	if err != nil {
		call.Hangup()
		logger.Warn("outbound call from Telegram failed", "device_id", current.deviceID, "err", err)
		b.say("⚠️ Calling " + who + " failed: " + err.Error())
		return ResultDialFailed, err.Error()
	}
	b.mu.Lock()
	current.callID = audio.CallID
	b.mu.Unlock()
	current.mu.Lock()
	current.audio, current.state = audio, ForwardDialing
	current.mu.Unlock()
	// The audio is bridged from here on, so the ringback tone is heard.
	audio.OnFarFrame(call.Send)
	call.OnAudio(func(pcm []int16) { audio.Push(pcm) })
	defer func() {
		audio.OnFarFrame(nil)
		call.OnAudio(nil)
	}()
	b.say("📲 Calling " + who + "; waiting for an answer.")
	// The answer may have been announced before the call ID was known here.
	if view, ok := b.phone.CallSnapshot(audio.CallID); ok && view.Status == phone.StatusConnected {
		current.answeredOnce.Do(func() { close(current.cellAnswered) })
	}

	select {
	case <-current.cellAnswered:
	case <-audio.Done():
		// The number was not reached, or a browser took the call over.
		call.Hangup()
		return b.endedBeforeAnswer(current, audio, who)
	case <-call.Done():
		b.hangupCellular(audio)
		if result, callErr := call.Result(); result == OutcomeFailed && callErr != nil {
			b.say("⚠️ Telegram call interrupted: " + callErr.Error() + ". Canceled the call to " + who + ". ")
			return ResultNotConnected, callErr.Error()
		}
		b.say("🚫 Canceled the call to " + who + ". ")
		return ResultNotConnected, "hung up before the other side answered"
	case <-current.hangup:
		call.Hangup()
		b.hangupCellular(audio)
		b.say("🚫 Canceled the call to " + who + ". ")
		return ResultNotConnected, "hung up before the other side answered"
	case <-b.ctx.Done():
		call.Hangup()
		b.hangupCellular(audio)
		return ResultForwarderClosed, ""
	}

	current.mu.Lock()
	current.state, current.talking = ForwardConnected, time.Now()
	current.mu.Unlock()
	b.say("✅ " + who + " answered. Send digits, * or # to press keys, or /hangup to end the call.")
	return b.talk(current, call, audio, who)
}

// Scope cancellation to this dial. The modem may still return a live call
// after cancellation, so keep ownership until the dial result is known.
func (b *Bridge) dialCellular(current *forward, call Call) (*phone.HeadlessAudio, error) {
	ctx, cancel := context.WithCancel(b.ctx)
	defer cancel()
	select {
	case <-call.Done():
		return nil, context.Canceled
	case <-current.hangup:
		return nil, context.Canceled
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	go func() {
		select {
		case <-call.Done():
			cancel()
		case <-current.hangup:
			cancel()
		case <-ctx.Done():
		}
	}()
	audio, err := b.phone.DialHeadless(ctx, current.deviceID, current.peer, BridgeOwner)
	if err != nil {
		return nil, err
	}
	select {
	case <-call.Done():
	case <-current.hangup:
	case <-ctx.Done():
	default:
		return audio, nil
	}
	b.hangupCellular(audio)
	return nil, context.Canceled
}

// dialNotConfirmed handles a Telegram call that ended without being picked
// up: the number is not dialed.
func (b *Bridge) dialNotConfirmed(current *forward, call Call, who string) (string, string) {
	result, err := call.Result()
	switch result {
	case OutcomeDeclined:
		b.say("🚫 Canceled the call to " + who + ". ")
		return ResultDeclined, ""
	case OutcomeMissed:
		b.say("Not answered on Telegram, canceled the call to " + who + ". ")
		return ResultNoAnswer, ""
	default:
		detail := "the Telegram call could not be established"
		if err != nil {
			detail = err.Error()
		}
		logger.Warn("the Telegram call could not be established; outbound call canceled", "device_id", current.deviceID, "outcome", result.String(), "err", err)
		b.say("⚠️ " + detail + ". Did not call " + who + ". ")
		return ResultTelegramFailed, detail
	}
}

// endedBeforeAnswer handles a dialed call whose audio went away before the far
// end picked up.
func (b *Bridge) endedBeforeAnswer(current *forward, audio *phone.HeadlessAudio, who string) (string, string) {
	view, ok := b.phone.CallSnapshot(audio.CallID)
	if ok && view.EndedAt == nil {
		b.say("The call to " + who + " was taken over on the web page; the Telegram call has ended.")
		return ResultCompleted, "taken over on the web page"
	}
	if !ok {
		// The phone service has let go of the call already; the event that
		// ended it says why, and is on its way.
		select {
		case <-current.cellEnded:
			current.mu.Lock()
			view = current.ended
			current.mu.Unlock()
		case <-time.After(2 * time.Second):
		case <-b.ctx.Done():
		}
	}
	detail := describeDialEnd(view.EndReason)
	b.say("📵 " + who + " was not reached: " + detail + ". ")
	return ResultNotConnected, detail
}

// describeDialEnd puts the reason an outbound call was not answered into
// words. Backends name their reasons differently; one that is not known is
// shown as it is.
func describeDialEnd(reason string) string {
	reason = strings.TrimSpace(reason)
	lowered := strings.ToLower(reason)
	switch {
	case reason == "":
		return "not answered"
	case strings.Contains(lowered, "busy"), strings.Contains(lowered, "reject"), strings.Contains(lowered, "decline"):
		return "busy or declined"
	case strings.Contains(lowered, "no_answer"), strings.Contains(lowered, "no answer"),
		strings.Contains(lowered, "timeout"), strings.Contains(lowered, "timed out"):
		return "no answer"
	case lowered == "local_hangup":
		return "the call was hung up"
	default:
		return reason
	}
}

// endedWhileRinging handles a Telegram call that ended before it was answered.
func (b *Bridge) endedWhileRinging(current *forward, call Call, who string) (string, string) {
	result, err := call.Result()
	switch result {
	case OutcomeDeclined:
		return b.rejectCellular(current, who)
	case OutcomeMissed:
		b.say("Not answered on Telegram. The call from " + who + " was not hung up and can still be answered on the web page.")
		return ResultNoAnswer, ""
	default:
		detail := "the Telegram call could not be established"
		if err != nil {
			detail = err.Error()
		}
		logger.Warn("the Telegram call could not be established", "call_id", current.callID, "outcome", result.String(), "err", err)
		b.say("⚠️ " + detail + ". The call from " + who + " is still ringing and can be answered on the web page.")
		return ResultTelegramFailed, detail
	}
}

// rejectCellular declines the cellular call because the contact declined.
func (b *Bridge) rejectCellular(current *forward, who string) (string, string) {
	if err := b.phone.RejectUnanswered(current.callID); err != nil {
		logger.Warn("failed to hang up the incoming call declined on Telegram", "call_id", current.callID, "err", err)
		b.say("⚠️ You declined, but hanging up the call from " + who + " failed: " + err.Error())
		return ResultDeclined, err.Error()
	}
	b.say("🚫 Declined the call from " + who + ". ")
	return ResultDeclined, ""
}

// sendKeys plays the digits of each chat message to the caller, one at a
// time: a modem needs a moment per tone.
func (b *Bridge) sendKeys(current *forward, audio *phone.HeadlessAudio, stop <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	for {
		var keys string
		select {
		case <-stop:
			return
		case keys = <-current.keys:
		}
		sent, err := b.playKeys(audio, keys)
		switch {
		case err != nil && sent == "":
			b.say("⚠️ Failed to send keys: " + err.Error())
		case err != nil:
			b.say("⚠️ Sent keys " + sent + ", the rest failed: " + err.Error())
		default:
			b.say("⌨️ Sent keys " + sent)
		}
	}
}

func (b *Bridge) playKeys(audio *phone.HeadlessAudio, keys string) (string, error) {
	var sent strings.Builder
	for index := 0; index < len(keys); index++ {
		wait := digitGap
		if keys[index] == ',' {
			wait = pauseDuration
		} else {
			if err := b.phone.DTMF(audio.Owner, audio.CallID, audio.Lease, string(keys[index])); err != nil {
				return sent.String(), err
			}
			sent.WriteByte(keys[index])
		}
		if index == len(keys)-1 {
			break
		}
		select {
		case <-time.After(wait):
		case <-audio.Done():
			return sent.String(), errors.New("the call has ended")
		}
	}
	return sent.String(), nil
}

// handleText acts on a chat message from the contact.
func (b *Bridge) handleText(text string) {
	parsed := parseCommand(text)
	b.mu.Lock()
	current := b.current
	b.mu.Unlock()
	if parsed.kind == commandCall {
		if parsed.number == "" {
			b.say(callUsage)
			return
		}
		b.startDial(parsed.number)
		return
	}
	if current == nil {
		switch parsed.kind {
		case commandHelp:
			b.say(helpText)
		case commandDigits, commandHangup:
			b.say("There is no call in progress. " + b.dialHint(text))
		case commandNone:
			// A number written with a + is nobody's key press.
			if hint := b.dialHint(text); hint != "" {
				b.say(hint)
			}
		}
		return
	}
	current.mu.Lock()
	connected := current.state == ForwardConnected
	hinted := current.hinted
	if parsed.kind == commandNone {
		current.hinted = true
	}
	current.mu.Unlock()

	switch parsed.kind {
	case commandHangup:
		current.hangupOnce.Do(func() { close(current.hangup) })
	case commandHelp:
		b.say(helpText)
	case commandDigits:
		if !connected {
			if current.outbound {
				b.say("The other side has not answered yet; send keys after the call connects.")
			} else {
				b.say("The incoming call is not connected yet; send keys after it connects.")
			}
			return
		}
		// A full queue means the line is still busy with earlier digits;
		// dropping these silently would leave the contact guessing.
		select {
		case current.keys <- parsed.keys:
		default:
			b.say("⚠️ The previous keys are still being sent; try again shortly.")
		}
	case commandNone:
		if connected && !hinted {
			b.say("Only digits, * and # (a comma pauses for one second) and /hangup work during a call.")
		}
	}
}

const helpText = "HiDeck phone:\n" +
	"• When a call comes in, this account calls you on Telegram; answering picks it up and declining rejects it.\n" +
	"• Send /call number to place a call: this account calls you on Telegram first; answering dials, declining or not answering cancels.\n" +
	"• During a call, send digits, * or # to press keys, for example 1 or 123#; a comma pauses for one second.\n" +
	"• Send /hangup to end the call and /help to see this message."

const callUsage = "Usage: /call number, for example /call 13800138000 or /call +81 90-1234-5678."

// dialHint suggests the call command when a message outside a call is a phone
// number: digits alone are keys, so a call is never placed on a guess.
func (b *Bridge) dialHint(text string) string {
	number, ok := dialNumber(text)
	if !ok || len(strings.TrimPrefix(number, "+")) < minSuggestedDialDigits || !b.config().DialEnabled {
		return ""
	}
	return "To call " + number + ", send /call " + number
}

// say queues a chat message for the contact. Messages are sent in order by
// one goroutine so they never hold a call up.
func (b *Bridge) say(text string) {
	select {
	case b.notices <- text:
	default:
		logger.Warn("Telegram notice queue is full; dropped a message")
	}
}

func (b *Bridge) sendNotices() {
	for {
		select {
		case <-b.ctx.Done():
			// Deliver what is already queued: the last messages of a call
			// are the ones that explain how it ended.
			for {
				select {
				case text := <-b.notices:
					b.sendNotice(text)
				default:
					return
				}
			}
		case text := <-b.notices:
			b.sendNotice(text)
		}
	}
}

func (b *Bridge) sendNotice(text string) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := b.telegram.SendText(ctx, text); err != nil && !errors.Is(err, ErrNotReady) {
		logger.Warn("failed to send a Telegram notice", "err", err)
	}
}

func formatDuration(duration time.Duration) string {
	seconds := int(duration.Round(time.Second) / time.Second)
	if seconds < 0 {
		seconds = 0
	}
	return fmt.Sprintf("%02d:%02d", seconds/60, seconds%60)
}
