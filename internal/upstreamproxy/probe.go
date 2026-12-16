package upstreamproxy

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"
)

const (
	ProbeStageTCPConnect   = "tcp_connect"
	ProbeStageHandshake    = "socks5_handshake"
	ProbeStageUDPAssociate = "udp_associate"
	ProbeStageUDPRelay     = "udp_relay"
	ProbeStageOK           = "ok"
)

type ProbeConfig struct {
	ProxyAddr string
	Username  string
	Password  string
	Timeout   time.Duration
	// UDPProbeTargets overrides the fixed public DNS endpoints used for the data-plane check.
	UDPProbeTargets []string
}

type ProbeResult struct {
	CheckedAt      time.Time    `json:"checked_at"`
	Egress         *EgressProbe `json:"egress,omitempty"`
	ProxyAddr      string       `json:"proxy_addr"`
	Stage          string       `json:"stage"`
	Reachable      bool         `json:"reachable"`
	HandshakeOK    bool         `json:"handshake_ok"`
	UDPAssociateOK bool         `json:"udp_associate_ok"`
	UDPRelayOK     bool         `json:"udp_relay_ok"`
	UDPProbeTarget string       `json:"udp_probe_target,omitempty"`
	AuthMethod     string       `json:"auth_method,omitempty"`
	RelayAddr      string       `json:"relay_addr,omitempty"`
	DurationMS     int64        `json:"duration_ms"`
	Diagnosis      string       `json:"diagnosis,omitempty"`
	Hint           string       `json:"hint,omitempty"`
	Error          string       `json:"error,omitempty"`
}

func (r ProbeResult) OK() bool {
	return r.UDPAssociationOK() && r.UDPRelayOK
}

func (r ProbeResult) UDPAssociationOK() bool {
	return r.Reachable && r.HandshakeOK && r.UDPAssociateOK
}

func (r ProbeResult) FailureSummary() string {
	if r.OK() {
		return "upstream proxy probe passed"
	}

	parts := make([]string, 0, 3)
	if strings.TrimSpace(r.Diagnosis) != "" {
		parts = append(parts, r.Diagnosis)
	}
	if strings.TrimSpace(r.Hint) != "" {
		parts = append(parts, "hint: "+r.Hint)
	}
	if strings.TrimSpace(r.Error) != "" {
		parts = append(parts, "details: "+r.Error)
	}
	return strings.Join(parts, "; ")
}

func ProbeSOCKS5(ctx context.Context, cfg ProbeConfig) (ProbeResult, error) {
	startedAt := time.Now()
	result := ProbeResult{
		ProxyAddr: strings.TrimSpace(cfg.ProxyAddr),
		Stage:     ProbeStageTCPConnect,
	}
	if result.ProxyAddr == "" {
		result.Error = "empty proxy addr"
		return finalizeProbeResult(result, startedAt), errors.New(result.Error)
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	deadline := probeDeadline(ctx, timeout)
	probeCtx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()

	dialer := &net.Dialer{Deadline: deadline}
	conn, err := dialer.DialContext(probeCtx, "tcp", result.ProxyAddr)
	if err != nil {
		result.Error = fmt.Sprintf("proxy TCP connection failed: %v", err)
		return finalizeProbeResult(result, startedAt), err
	}
	defer conn.Close()

	result.Reachable = true
	if err := conn.SetDeadline(deadline); err != nil {
		result.Error = fmt.Sprintf("failed to set probe timeout: %v", err)
		return finalizeProbeResult(result, startedAt), err
	}

	selectedMethod, err := probeHandshake(conn, cfg.Username, cfg.Password)
	if err != nil {
		result.Stage = ProbeStageHandshake
		result.Error = err.Error()
		return finalizeProbeResult(result, startedAt), err
	}
	result.Stage = ProbeStageUDPAssociate
	result.HandshakeOK = true
	result.AuthMethod = socks5AuthMethodName(selectedMethod)

	udpConn, err := openProbeUDPClient(conn)
	if err != nil {
		result.Error = err.Error()
		return finalizeProbeResult(result, startedAt), err
	}
	defer udpConn.Close()

	relayAddr, err := probeUDPAssociate(probeCtx, conn, udpConn.LocalAddr().(*net.UDPAddr))
	if err != nil {
		result.Error = err.Error()
		return finalizeProbeResult(result, startedAt), err
	}
	result.UDPAssociateOK = true
	result.RelayAddr = relayAddr.String()
	result.Stage = ProbeStageUDPRelay

	target, err := probeUDPRelay(probeCtx, udpConn, relayAddr, cfg.UDPProbeTargets, deadline)
	if err != nil {
		result.Error = err.Error()
		return finalizeProbeResult(result, startedAt), err
	}

	result.Stage = ProbeStageOK
	result.UDPRelayOK = true
	result.UDPProbeTarget = target
	return finalizeProbeResult(result, startedAt), nil
}

func finalizeProbeResult(result ProbeResult, startedAt time.Time) ProbeResult {
	result.CheckedAt = time.Now()
	result.DurationMS = time.Since(startedAt).Milliseconds()
	annotateProbeResult(&result)
	return result
}

func annotateProbeResult(result *ProbeResult) {
	if result == nil {
		return
	}
	if result.OK() {
		result.Diagnosis = "public DNS UDP round trip through the proxy works"
		return
	}

	errText := strings.ToLower(strings.TrimSpace(result.Error))
	switch result.Stage {
	case ProbeStageTCPConnect:
		result.Diagnosis = "cannot establish a TCP connection to the proxy"
		switch {
		case strings.Contains(errText, "connection refused"):
			result.Hint = "the proxy host is reachable, but no SOCKS5 service is listening on the target port"
		case strings.Contains(errText, "i/o timeout"):
			result.Hint = "check the proxy address, port, firewall or ACL, and make sure this host can reach the port"
		default:
			result.Hint = "check the proxy address, port and network connectivity"
		}
	case ProbeStageHandshake:
		switch {
		case strings.Contains(errText, "0xff"):
			result.Diagnosis = "the proxy rejected the offered authentication methods"
			result.Hint = "check whether the proxy requires a username and password, or whether the credentials match the server config"
		case strings.Contains(errText, "requires username/password authentication but no credentials were provided"):
			result.Diagnosis = "the proxy requires username/password authentication"
			result.Hint = "enter the correct username and password for this upstream proxy"
		case strings.Contains(errText, "authentication failed:"):
			result.Diagnosis = "wrong proxy username or password"
			result.Hint = "check that the saved username and password are correct"
		case strings.Contains(errText, "version mismatch"):
			result.Diagnosis = "the target port is not a standard SOCKS5 service"
			result.Hint = "make sure this is the SOCKS5 port, not an HTTP, mixed or other protocol port"
		case strings.Contains(errText, "response read failed: eof"):
			result.Diagnosis = "the proxy closed the connection during the SOCKS5 handshake"
			result.Hint = "this usually means the port is not standard SOCKS5, or the server policy rejects connections from this source"
		default:
			result.Diagnosis = "SOCKS5 handshake failed"
			result.Hint = "check the proxy protocol, authentication method and server access policy"
		}
	case ProbeStageUDPAssociate:
		switch {
		case strings.Contains(errText, "rejected: status"):
			result.Diagnosis = "the proxy explicitly rejected UDP Associate"
			result.Hint = "this usually means UDP forwarding is not enabled on the proxy, or its policy forbids UDP relay"
		case strings.Contains(errText, "response parse failed: read header failed: eof"):
			result.Diagnosis = "the proxy closed the connection during UDP Associate"
			result.Hint = "this usually means the SOCKS5 proxy only supports TCP, not UDP Associate, or UDP relay is not enabled"
		case strings.Contains(errText, "version mismatch"):
			result.Diagnosis = "the proxy returned a non-standard UDP Associate response"
			result.Hint = "make sure the target port is a standard SOCKS5 UDP Associate port, not a mixed protocol port"
		default:
			result.Diagnosis = "UDP Associate failed"
			result.Hint = "check whether the proxy supports SOCKS5 UDP Associate and allows UDP relay from this source"
		}
	case ProbeStageUDPRelay:
		result.Diagnosis = "the proxy accepted UDP Associate, but the public DNS UDP round trip failed"
		result.Hint = "check the proxy server's UDP listener, firewall, security groups and UDP forwarding path"
	default:
		result.Diagnosis = "upstream proxy probe failed"
		result.Hint = "check the proxy protocol, authentication and UDP forwarding support"
	}
}

func probeDeadline(ctx context.Context, timeout time.Duration) time.Time {
	deadline := time.Now().Add(timeout)
	if ctxDeadline, ok := ctx.Deadline(); ok && ctxDeadline.Before(deadline) {
		return ctxDeadline
	}
	return deadline
}
