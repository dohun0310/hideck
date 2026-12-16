package carrierquery

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

type Transport string

const (
	TransportSMS         Transport = "sms"
	TransportUSSD        Transport = "ussd"
	TransportUnsupported Transport = "unsupported"
)

type ResponseMode string

const (
	ResponseDirect ResponseMode = "direct"
	ResponseSMS    ResponseMode = "sms"
	ResponseNone   ResponseMode = "none"
)

type Rule struct {
	ID              string       `json:"id"`
	MCC             string       `json:"mcc"`
	MNC             string       `json:"mnc"`
	SPN             string       `json:"spn,omitempty"`
	Variant         string       `json:"variant,omitempty"`
	Operator        string       `json:"operator"`
	Transport       Transport    `json:"transport"`
	Destination     string       `json:"destination,omitempty"`
	Payload         string       `json:"payload,omitempty"`
	ResponseMode    ResponseMode `json:"response_mode"`
	ExpectedSenders []string     `json:"expected_senders,omitempty"`
	ParserPattern   string       `json:"parser_pattern,omitempty"`
	Currency        string       `json:"currency,omitempty"`
	CostStatus      string       `json:"cost_status"`
	EvidenceType    string       `json:"evidence_type"`
	EvidenceURL     string       `json:"evidence_url,omitempty"`
	Limitations     []string     `json:"limitations,omitempty"`
	Alternative     string       `json:"alternative,omitempty"`
	Enabled         bool         `json:"enabled"`
	BuiltIn         bool         `json:"built_in"`
}

var ruleIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*$`)

func (r Rule) Validate() error {
	if !ruleIDPattern.MatchString(strings.TrimSpace(r.ID)) {
		return errors.New("rule ID may only contain letters, digits, dots, underscores, and hyphens")
	}
	if _, err := PLMNKey(r.MCC, r.MNC); err != nil {
		return err
	}
	if strings.TrimSpace(r.Operator) == "" {
		return errors.New("operator name is required")
	}
	if err := validateTransport(r); err != nil {
		return err
	}
	if r.ResponseMode == ResponseSMS && !hasExpectedSender(r.ExpectedSenders) {
		return errors.New("SMS reply rules need at least one expected sender")
	}
	if strings.TrimSpace(r.ParserPattern) != "" {
		if _, err := regexp.Compile(r.ParserPattern); err != nil {
			return fmt.Errorf("invalid balance parser pattern: %w", err)
		}
	}
	return validateEvidenceURL(r.EvidenceURL)
}

func hasExpectedSender(senders []string) bool {
	for _, sender := range senders {
		if strings.TrimSpace(sender) != "" {
			return true
		}
	}
	return false
}

func validateTransport(r Rule) error {
	switch r.Transport {
	case TransportSMS:
		if strings.TrimSpace(r.Destination) == "" || strings.TrimSpace(r.Payload) == "" {
			return errors.New("SMS rules need a destination number and message text")
		}
		if r.ResponseMode != ResponseSMS {
			return errors.New("SMS balance rules must wait for an SMS reply")
		}
	case TransportUSSD:
		if strings.TrimSpace(r.Payload) == "" {
			return errors.New("USSD rules need a query code")
		}
		if r.ResponseMode != ResponseDirect && r.ResponseMode != ResponseSMS {
			return errors.New("USSD response mode must be direct or sms")
		}
	case TransportUnsupported:
		if strings.TrimSpace(r.Alternative) == "" {
			return errors.New("unsupported rules must describe the official alternative")
		}
		if r.ResponseMode != ResponseNone {
			return errors.New("unsupported rules must use response mode none")
		}
	default:
		return fmt.Errorf("unsupported query transport %q", r.Transport)
	}
	return nil
}

func validateEvidenceURL(raw string) error {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parsed, err := url.ParseRequestURI(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return errors.New("evidence link must be a valid HTTP(S) URL")
	}
	return nil
}

func PLMNKey(mcc, mnc string) (string, error) {
	mcc = strings.TrimSpace(mcc)
	mnc = strings.TrimSpace(mnc)
	if !digitsWithLength(mcc, 3, 3) || !digitsWithLength(mnc, 2, 3) {
		return "", errors.New("MCC must be 3 digits and MNC must be 2 or 3 digits")
	}
	numericMNC, err := strconv.Atoi(mnc)
	if err != nil {
		return "", errors.New("invalid MNC format")
	}
	return fmt.Sprintf("%s:%d", mcc, numericMNC), nil
}

func digitsWithLength(value string, minLen, maxLen int) bool {
	if len(value) < minLen || len(value) > maxLen {
		return false
	}
	for _, char := range value {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}
