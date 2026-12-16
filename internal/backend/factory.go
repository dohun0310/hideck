package backend

import (
	"fmt"
	"strings"

	"github.com/yibaiba/hideck/internal/modem"
	"github.com/yibaiba/hideck/pkg/logger"
)

// 后端模式常量
const (
	BackendAT   = "at"
	BackendQMI  = "qmi"
	BackendMBIM = "mbim"
	BackendPCSC = "pcsc"
)

// NormalizeBackendMode 标准化后端模式字符串
func NormalizeBackendMode(in string) string {
	switch strings.ToLower(strings.TrimSpace(in)) {
	case "", BackendAT:
		return BackendAT // 默认 AT 模式
	case BackendQMI:
		return BackendQMI
	case BackendMBIM:
		return BackendMBIM
	case BackendPCSC:
		return BackendPCSC
	default:
		return BackendAT
	}
}

// ValidateBackendMode 验证后端模式是否有效
func ValidateBackendMode(in string) error {
	switch strings.ToLower(strings.TrimSpace(in)) {
	case "", BackendAT, BackendQMI, BackendMBIM, BackendPCSC:
		return nil
	default:
		return fmt.Errorf("invalid device_backend value: %q (options: at, qmi, mbim, pcsc)", in)
	}
}

// NewBackend 根据配置模式创建对应后端实例的工厂方法
// mode: "at" | "qmi" | "mbim". PC/SC is built by the device pool because it
// needs a reader selector and a shared card-session service.
// controlPath: QMI 控制设备路径（qmi 模式必须）
// m: modem.Manager（at 模式必须）
// source: QMI Core 资源源（qmi 模式必须）
func NewBackend(mode, controlPath string, m *modem.Manager, source QMISource, mbimSource MBIMSource) (DeviceBackend, error) {
	mode = NormalizeBackendMode(mode)

	switch mode {
	case BackendAT:
		if m == nil {
			return nil, fmt.Errorf("AT mode requires modem.Manager")
		}
		logger.Info("[backend] using AT backend mode")
		return NewATBackend(m), nil

	case BackendQMI:
		b, err := NewQMIBackend(controlPath, source)
		if err != nil {
			return nil, fmt.Errorf("QMI backend initialization failed: %w", err)
		}
		logger.Info("[backend] using QMI backend mode", "control_path", controlPath)
		return b, nil

	case BackendMBIM:
		if mbimSource == nil {
			return nil, fmt.Errorf("MBIM mode requires MBIMSource")
		}
		if m == nil {
			return nil, fmt.Errorf("MBIM mode requires an AT SMS scheduler")
		}
		if !m.IsSMSAuxiliary() {
			return nil, fmt.Errorf("MBIM mode requires an AT scheduler for the SMS helper role")
		}
		logger.Info("[backend] using MBIM backend mode", "control_path", controlPath)
		return NewMBIMBackendWithSMS(controlPath, mbimSource, NewATBackend(m)), nil

	default:
		return nil, fmt.Errorf("unsupported backend mode: %s", mode)
	}
}
