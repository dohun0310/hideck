package device

import (
	"fmt"
	"strings"

	"github.com/iniwex5/vowifi-go/runtimehost"
)

type cellularIMSTransport struct {
	BindInterface string
	Proxy         *runtimehost.ProxyConfig
	ViaProxy      bool
}

func classifyCellularIMSError(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if strings.Contains(msg, "no internet access") || strings.Contains(msg, "无法访问外网") {
		return err
	}
	if strings.Contains(msg, "ePDG") || strings.Contains(msg, "SWu tunnel") {
		return fmt.Errorf("cellular data cannot reach carrier ePDG: %w", err)
	}
	return err
}

func cellularIMSUsesBoundInterface(hasInternet bool, iface string) bool {
	return hasInternet && strings.TrimSpace(iface) != ""
}

func selectCellularIMSTransport(hasInternet bool, iface string, proxy *runtimehost.ProxyConfig) (cellularIMSTransport, error) {
	iface = strings.TrimSpace(iface)
	proxyReady := proxy != nil && proxy.Enabled && strings.TrimSpace(proxy.Addr) != ""
	if cellularIMSUsesBoundInterface(hasInternet, iface) {
		return cellularIMSTransport{BindInterface: iface}, nil
	}
	if proxyReady {
		return cellularIMSTransport{Proxy: proxy, ViaProxy: true}, nil
	}
	if !hasInternet {
		return cellularIMSTransport{}, fmt.Errorf("cellular data connected but has no internet access, cannot reach ePDG")
	}
	return cellularIMSTransport{}, nil
}
