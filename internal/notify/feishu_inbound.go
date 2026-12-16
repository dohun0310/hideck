//go:build !(linux && arm)

package notify

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
	"github.com/yibaiba/hideck/pkg/logger"
)

var feishuMentionPattern = regexp.MustCompile(`(?is)<at\b[^>]*>.*?</at>|@_user_\d+`)

func (f *FeishuChannel) handleMessageEvent(event *larkim.P2MessageReceiveV1) {
	if f == nil || event == nil || event.Event == nil || event.Event.Message == nil {
		return
	}
	msg := event.Event.Message
	chatID := feishuMessageChatID(msg)
	senderID := feishuSenderID(event)
	text, msgType, err := feishuInboundText(msg)
	if err != nil {
		logger.Debug("ignoring Feishu message", "chat_id", chatID, "type", msgType, "err", err)
		return
	}
	allowed, bound, authErr := f.authorizeMessage(event)
	if authErr != nil {
		logger.Warn("Feishu message authorization failed", "chat_id", chatID, "err", authErr)
		return
	}
	if !allowed {
		logger.Warn("ignoring unauthorized Feishu message", "chat_id", chatID, "type", msgType)
		return
	}
	logger.Info("received Feishu message", "chat_id", chatID, "type", msgType, "chars", len([]rune(text)))
	ctx := &feishuCommandContext{channel: f, msg: msg, senderID: senderID}
	if bound && !isHelpCommand(text) && f.handlers != nil {
		if help := f.handlers["help"]; help != nil {
			if response := help(ctx, nil); response != "" {
				ctx.Reply(response)
			}
		}
	}
	name, args, err := parseCommand(text)
	if errors.Is(err, ErrInvalidCommand) {
		if !bound {
			ctx.Reply("Send /help to see available commands")
		}
		return
	}
	if err != nil {
		return
	}
	if f.handlers == nil {
		return
	}
	handler, ok := f.handlers[name]
	if !ok {
		ctx.Reply(unknownCommandReply(name))
		return
	}
	logger.Info("received Feishu command", "command", name, "args", args)
	if response := handler(ctx, args); response != "" {
		ctx.Reply(response)
	}
}

func feishuInboundText(msg *larkim.EventMessage) (string, string, error) {
	if msg == nil {
		return "", "", errors.New("message is empty")
	}
	msgType := strings.TrimSpace(ptrText(msg.MessageType))
	if msgType != "" && !strings.EqualFold(msgType, "text") {
		return "", msgType, errors.New("only text messages are handled")
	}
	if msg.Content == nil {
		return "", msgType, errors.New("message content is empty")
	}
	var textContent struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal([]byte(*msg.Content), &textContent); err != nil {
		return "", msgType, err
	}
	text := stripFeishuMentions(textContent.Text)
	if text == "" {
		return "", msgType, errors.New("no text left after removing @ mentions")
	}
	return text, valueOrDefault(msgType, "text"), nil
}

func stripFeishuMentions(text string) string {
	text = feishuMentionPattern.ReplaceAllString(text, " ")
	return strings.Join(strings.Fields(text), " ")
}

func (f *FeishuChannel) authorizeMessage(event *larkim.P2MessageReceiveV1) (bool, bool, error) {
	if f == nil || event == nil || event.Event == nil || event.Event.Message == nil {
		return false, false, nil
	}
	chatID := feishuMessageChatID(event.Event.Message)
	senderID := feishuSenderID(event)
	kind := feishuMessageKind(event.Event.Message)
	if chatID == "" || senderID == "" || kind == "" {
		return false, false, nil
	}
	f.stateMu.Lock()
	defer f.stateMu.Unlock()
	senderAllowed := containsString(f.allowedUsers, senderID)
	if kind == "group" {
		return senderAllowed && containsString(f.chatIDs, chatID), false, nil
	}
	if len(f.allowedUsers) > 0 && !senderAllowed {
		return false, false, nil
	}
	if senderAllowed && containsString(f.chatIDs, chatID) {
		return true, false, nil
	}
	bound, err := f.persistDirectBindingLocked(chatID, senderID)
	return err == nil, bound, err
}

func (f *FeishuChannel) persistDirectBindingLocked(chatID, senderID string) (bool, error) {
	if f.stateStore == nil {
		current := FeishuRuntimeState{
			ChatIDs: f.chatIDs, AllowedUsers: f.allowedUsers, BindingVerified: true,
		}
		next := ApplyFeishuDirectBinding(f.cfg, current, chatID, senderID)
		f.applyTrustedBindingLocked(next)
		return !sameFeishuBinding(current, next), nil
	}
	bound := false
	var stored FeishuRuntimeState
	if err := f.stateStore.Update(func(state *RuntimeState) error {
		previous := state.Feishu
		next := ApplyFeishuDirectBinding(f.cfg, state.Feishu, chatID, senderID)
		bound = !sameFeishuBinding(previous, next)
		state.Feishu = next
		stored = cloneRuntimeState(*state).Feishu
		return nil
	}); err != nil {
		return false, err
	}
	f.applyTrustedBindingLocked(stored)
	return bound, nil
}

func (f *FeishuChannel) applyTrustedBindingLocked(state FeishuRuntimeState) {
	binding := TrustedFeishuBindingFrom(f.cfg, state)
	f.chatIDs = binding.ChatIDs
	f.allowedUsers = binding.AllowedUsers
}

func feishuSenderID(event *larkim.P2MessageReceiveV1) string {
	if event == nil || event.Event == nil || event.Event.Sender == nil || event.Event.Sender.SenderId == nil {
		return ""
	}
	sender := event.Event.Sender.SenderId
	return firstNonEmpty(ptrText(sender.OpenId), ptrText(sender.UserId), ptrText(sender.UnionId))
}

func feishuMessageKind(msg *larkim.EventMessage) string {
	if msg == nil {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(ptrText(msg.ChatType))) {
	case "p2p":
		return "direct"
	case "group", "topic_group":
		return "group"
	default:
		return ""
	}
}

func (f *FeishuChannel) notificationChatIDs() []string {
	if f == nil {
		return nil
	}
	f.stateMu.RLock()
	defer f.stateMu.RUnlock()
	return append([]string(nil), f.chatIDs...)
}
