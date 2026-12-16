package notify

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
)

var (
	ErrInvalidCommand = errors.New("command must start with /")
	ErrUnknownCommand = errors.New("unknown command")
)

type CommandDefinition struct {
	Name           string `json:"name"`
	Usage          string `json:"usage"`
	Summary        string `json:"summary"`
	Dangerous      bool   `json:"dangerous"`
	Async          bool   `json:"async"`
	DeviceArgument bool   `json:"device_argument"`
}

type HelpDevice struct {
	ID   string
	Name string
}

type HelpDevicesProvider func() []HelpDevice

type CommandService struct {
	mu                  sync.RWMutex
	definitions         map[string]CommandDefinition
	handlers            map[string]CommandHandler
	helpDevicesProvider HelpDevicesProvider
}

func NewCommandService(handlers map[string]CommandHandler) *CommandService {
	service := &CommandService{
		definitions: commandDefinitions(),
		handlers:    make(map[string]CommandHandler, len(handlers)+2),
	}
	for name, handler := range handlers {
		service.handlers[name] = handler
	}
	service.handlers["help"] = service.handleHelp
	service.handlers["balance"] = unavailableBalanceHandler
	return service
}

func (s *CommandService) Definitions() []CommandDefinition {
	s.mu.RLock()
	defer s.mu.RUnlock()
	definitions := make([]CommandDefinition, 0, len(s.definitions))
	for _, definition := range s.definitions {
		definitions = append(definitions, definition)
	}
	sort.Slice(definitions, func(i, j int) bool { return definitions[i].Name < definitions[j].Name })
	return definitions
}

func (s *CommandService) Execute(ctx CommandContext, input string) (string, error) {
	if ctx == nil {
		return "", errors.New("command reply context must not be nil")
	}
	name, args, err := parseCommand(input)
	if err != nil {
		return "", err
	}
	handler := s.handler(name)
	if handler == nil {
		return "", fmt.Errorf("%w: /%s", ErrUnknownCommand, name)
	}
	return handler(ctx, args), nil
}

func (s *CommandService) DefinitionForInput(input string) (CommandDefinition, []string, error) {
	name, args, err := parseCommand(input)
	if err != nil {
		return CommandDefinition{}, nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	definition, ok := s.definitions[name]
	if !ok {
		return CommandDefinition{}, nil, fmt.Errorf("%w: /%s", ErrUnknownCommand, name)
	}
	return definition, args, nil
}

func (s *CommandService) Handlers() map[string]CommandHandler {
	definitions := s.Definitions()
	handlers := make(map[string]CommandHandler, len(definitions))
	for _, definition := range definitions {
		name := definition.Name
		handlers[name] = func(ctx CommandContext, args []string) string {
			handler := s.handler(name)
			if handler == nil {
				return unknownCommandReply("/" + name)
			}
			return handler(ctx, args)
		}
	}
	return handlers
}

func (s *CommandService) SetHandler(name string, handler CommandHandler) error {
	name = strings.ToLower(strings.TrimSpace(name))
	if handler == nil {
		return errors.New("command handler must not be nil")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.definitions[name]; !ok {
		return fmt.Errorf("%w: /%s", ErrUnknownCommand, name)
	}
	s.handlers[name] = handler
	return nil
}

func (s *CommandService) SetHelpDevicesProvider(provider HelpDevicesProvider) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.helpDevicesProvider = provider
}

func (s *CommandService) HelpText() string {
	return s.handleHelp(nil, nil)
}

func (s *CommandService) handler(name string) CommandHandler {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.handlers[name]
}

func (s *CommandService) handleHelp(_ CommandContext, _ []string) string {
	var builder strings.Builder
	writeHelpDevices(&builder, s.helpDevices())
	builder.WriteString("\n\nCommand help")
	for _, definition := range s.Definitions() {
		builder.WriteString("\n")
		builder.WriteString(definition.Usage)
		builder.WriteString("  ")
		builder.WriteString(definition.Summary)
	}
	return builder.String()
}

func (s *CommandService) helpDevices() []HelpDevice {
	s.mu.RLock()
	provider := s.helpDevicesProvider
	s.mu.RUnlock()
	if provider == nil {
		return nil
	}
	devices := append([]HelpDevice(nil), provider()...)
	sort.Slice(devices, func(i, j int) bool { return devices[i].ID < devices[j].ID })
	return devices
}

func writeHelpDevices(builder *strings.Builder, devices []HelpDevice) {
	builder.WriteString(fmt.Sprintf("Available devices (%d)", len(devices)))
	if len(devices) == 0 {
		builder.WriteString("\nNo devices configured")
		return
	}
	for _, device := range devices {
		builder.WriteString("\n- ")
		builder.WriteString(strings.TrimSpace(device.ID))
		if name := strings.TrimSpace(device.Name); name != "" {
			builder.WriteString("  ")
			builder.WriteString(name)
		}
	}
}

func parseCommand(input string) (string, []string, error) {
	fields := strings.Fields(strings.TrimSpace(input))
	if len(fields) == 0 || !strings.HasPrefix(fields[0], "/") {
		return "", nil, ErrInvalidCommand
	}
	name := strings.ToLower(strings.TrimPrefix(fields[0], "/"))
	if name == "" || strings.Contains(name, "/") {
		return "", nil, ErrInvalidCommand
	}
	return name, append([]string(nil), fields[1:]...), nil
}

func isHelpCommand(input string) bool {
	name, _, err := parseCommand(input)
	return err == nil && name == "help"
}

func unavailableBalanceHandler(_ CommandContext, _ []string) string {
	return "Balance query / Failed\nReason    balance query service is not configured"
}

func commandDefinitions() map[string]CommandDefinition {
	definitions := []CommandDefinition{
		{Name: "help", Usage: "/help", Summary: "Show command help"},
		{Name: "list", Usage: "/list", Summary: "List devices"},
		{Name: "status", Usage: "/status [deviceID]", Summary: "Show device status", DeviceArgument: true},
		{Name: "send", Usage: "/send [deviceID] [phone] [message]", Summary: "Send SMS", Async: true, DeviceArgument: true},
		{Name: "sms", Usage: "/sms [deviceID]", Summary: "Show recent SMS", DeviceArgument: true},
		{Name: "esim", Usage: "/esim [deviceID]", Summary: "Show eSIM", DeviceArgument: true},
		{Name: "switch", Usage: "/switch [deviceID] [index or ICCID]", Summary: "Switch eSIM", Dangerous: true, Async: true, DeviceArgument: true},
		{Name: "vocall", Usage: "/vocall [deviceID] [number] [seconds]", Summary: "Place VoWiFi call", Dangerous: true, Async: true, DeviceArgument: true},
		{Name: "cellcall", Usage: "/cellcall [deviceID] [number] [seconds]", Summary: "Place cellular call", Dangerous: true, Async: true, DeviceArgument: true},
		{Name: "rotate", Usage: "/rotate [deviceID]", Summary: "Rotate public IP", Dangerous: true, Async: true, DeviceArgument: true},
		{Name: "balance", Usage: "/balance [deviceID]", Summary: "Query carrier balance", DeviceArgument: true},
	}
	result := make(map[string]CommandDefinition, len(definitions))
	for _, definition := range definitions {
		result[definition.Name] = definition
	}
	return result
}
