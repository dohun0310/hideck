package notify

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrNotificationChannelNotFound = errors.New("notification channel is not running")
	ErrRegistrationHelpUnsupported = errors.New("notification channel does not support targeted registration help")
)

func (m *Manager) SendRegistrationHelp(channelName, target string) error {
	channelName = strings.TrimSpace(channelName)
	target = strings.TrimSpace(target)
	if channelName == "" || target == "" {
		return errors.New("registration help channel and target must not be empty")
	}
	delivery, ok := m.beginNamedChannelSend(channelName)
	if !ok {
		return fmt.Errorf("%w: %s", ErrNotificationChannelNotFound, channelName)
	}
	defer delivery.activity.sends.Done()
	sender, ok := delivery.channel.(RegistrationHelpSender)
	if !ok {
		return fmt.Errorf("%w: %s", ErrRegistrationHelpUnsupported, channelName)
	}
	return sender.SendRegistrationHelp(target, m.CommandService().HelpText())
}

func (m *Manager) beginNamedChannelSend(name string) (channelDelivery, bool) {
	if m == nil {
		return channelDelivery{}, false
	}
	m.channelsMu.Lock()
	defer m.channelsMu.Unlock()
	m.ensureChannelActivitiesLocked()
	for index, channel := range m.channels {
		if channel.Name() != name {
			continue
		}
		activity := m.channelActivity[index]
		activity.sends.Add(1)
		return channelDelivery{channel: channel, activity: activity}, true
	}
	return channelDelivery{}, false
}
