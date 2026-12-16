package notify

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/yibaiba/hideck/pkg/logger"
)

type weComCommandContext struct {
	channel   *WeComBotChannel
	target    string
	requestID string
	stateMu   sync.Mutex
	sendMu    sync.Mutex
	released  bool
	pending   []weComCommandReply
}

type weComCommandReply struct {
	text        string
	attachments []CommandAttachment
}

func (w *WeComBotChannel) SendNotificationWithAttachments(ctx NotificationContext, attachments []CommandAttachment) error {
	state := w.snapshotState()
	target := strings.TrimSpace(state.WeComBot.DefaultTarget)
	if target == "" {
		return errors.New("WeCom long connection has no default notification target yet")
	}
	command := &weComCommandContext{channel: w, target: target, released: true}
	return command.respond(context.Background(), weComCommandReply{
		text: ctx.Text, attachments: append([]CommandAttachment(nil), attachments...),
	})
}

func (c *weComCommandContext) Reply(text string) {
	if c == nil || c.channel == nil {
		return
	}
	c.stateMu.Lock()
	if !c.released {
		c.pending = append(c.pending, weComCommandReply{text: text})
		c.stateMu.Unlock()
		return
	}
	c.stateMu.Unlock()
	go func() {
		if err := c.respond(context.Background(), weComCommandReply{text: text}); err != nil {
			logger.Warn("failed to reply to WeCom long-connection command", "err", err)
		}
	}()
}

func (c *weComCommandContext) Confirm(prompt string) bool {
	return defaultConfirm(c, prompt)
}

func (c *weComCommandContext) UserKey() string {
	if c == nil {
		return ""
	}
	return fmt.Sprintf("wecom:%s", c.target)
}

func (c *weComCommandContext) ReplyWithAttachments(text string, attachments []CommandAttachment) {
	if c == nil || c.channel == nil {
		return
	}
	reply := weComCommandReply{text: text, attachments: append([]CommandAttachment(nil), attachments...)}
	c.stateMu.Lock()
	if !c.released {
		c.pending = append(c.pending, reply)
		c.stateMu.Unlock()
		return
	}
	c.stateMu.Unlock()
	go c.respondAndReport(reply)
}

func (c *weComCommandContext) release() {
	c.stateMu.Lock()
	if c.released {
		c.stateMu.Unlock()
		return
	}
	c.released = true
	pending := append([]weComCommandReply(nil), c.pending...)
	c.pending = nil
	c.stateMu.Unlock()
	for _, reply := range pending {
		if len(reply.attachments) > 0 {
			c.respondAndReport(reply)
			continue
		}
		if err := c.respond(context.Background(), reply); err != nil {
			logger.Warn("failed to reply to WeCom long-connection command", "err", err)
		}
	}
}

func (c *weComCommandContext) respond(ctx context.Context, reply weComCommandReply) error {
	c.sendMu.Lock()
	defer c.sendMu.Unlock()
	plans := make([]weComMediaPlan, 0, len(reply.attachments))
	uploaded := make([]weComUploadedMedia, 0, len(reply.attachments))
	for _, attachment := range reply.attachments {
		plan, err := prepareWeComMedia(attachment)
		if err != nil {
			return fmt.Errorf("failed to prepare recording attachment: %w", err)
		}
		media, err := c.channel.uploadMediaPlan(ctx, plan)
		if err != nil {
			return fmt.Errorf("failed to upload recording attachment: %w", err)
		}
		plans, uploaded = append(plans, plan), append(uploaded, media)
	}
	text := strings.TrimSpace(reply.text)
	for _, plan := range plans {
		if plan.note != "" {
			text += "\nNote    " + plan.note
		}
	}
	for _, media := range uploaded {
		if err := c.channel.sendUploadedMedia(ctx, c.target, c.requestID, media); err != nil {
			return fmt.Errorf("failed to send recording attachment: %w", err)
		}
	}
	if err := c.channel.sendText(ctx, c.target, c.requestID, text); err != nil {
		return err
	}
	// /vocall is async: the first reply consumes aibot_respond_msg.
	// Later recordings must use aibot_send_msg with a new request id.
	c.requestID = ""
	return nil
}

func (c *weComCommandContext) respondAndReport(reply weComCommandReply) {
	if err := c.respond(context.Background(), reply); err != nil {
		logger.Warn("failed to reply with WeCom long-connection recording", "err", err)
		failure := "Recording delivery failed\nReason    " + err.Error()
		if sendErr := c.channel.sendText(context.Background(), c.target, c.requestID, failure); sendErr != nil {
			logger.Warn("failed to send WeCom long-connection recording failure notice", "err", sendErr)
		}
	}
}
