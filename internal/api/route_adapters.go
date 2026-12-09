package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/yibaiba/hideck/internal/db"
	"github.com/yibaiba/hideck/internal/device"
	"github.com/yibaiba/hideck/pkg/logger"
)

type enabledPatchRequest struct {
	Enabled      *bool   `json:"enabled"`
	Mode         *string `json:"mode"`          // "wifi" | "cellular" | "volte"
	DataStrategy *string `json:"data_strategy"` // "always" | "on_demand"
}

type networkPatchRequest struct {
	Enabled   *bool   `json:"enabled"`
	IPVersion *string `json:"ip_version"`
	APN       *string `json:"apn"`
}

func (s *Server) handleDeviceNetworkPatch(c *gin.Context) {
	s.useDeviceNetworkPatch(c)
}

func (s *Server) useDeviceNetworkPatch(c businessContext) {
	releaseOperation, allowed := s.acquireBusinessMutation(c)
	if !allowed {
		return
	}
	defer releaseOperation()

	var req networkPatchRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Enabled == nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "enabled is required"})
		return
	}

	deviceID := deviceIDParam(c)
	if deviceID == "" || s == nil || s.pool == nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Invalid device parameter"})
		return
	}
	releaseMutation := s.pool.AcquireManagedDeviceMutation(deviceID)
	defer releaseMutation()
	if s.pool.IsESIMSwitching(deviceID) {
		c.JSON(http.StatusConflict, gin.H{"status": "error", "message": "Device is switching SIM; cannot change the network right now"})
		return
	}

	if *req.Enabled {
		class, classifyErr := s.classifyLebaraUKForDevice(businessRequestContext(c), deviceID)
		if rejectLebaraUKRFUnlock(c, class, classifyErr) {
			return
		}
		ipVersion, err := normalizedOptionalIPVersion(req.IPVersion)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": err.Error()})
			return
		}
		apn := trimmedOptionalString(req.APN)
		effectiveIPVersion := ""
		effectiveAPN := ""
		workerPhoneMode := s.pool.WorkerPhoneMode(deviceID)
		_, _, err = s.patchCardPolicyFieldsForDevice(deviceID, func(p *db.CardPolicy) ([]string, error) {
			// WiFi calling, running or starting, holds the radio off; data
			// cannot take it over. Refused before saving, by the mode being
			// saved or the worker's (they can differ): nothing changes, as for
			// a plain data start.
			if (!device.PhoneModeCampsOnCell(p.PhoneMode) || !device.PhoneModeCampsOnCell(workerPhoneMode)) && s.pool.VoWiFiInUse(deviceID) {
				return nil, errDataBlockedByWiFiCalling
			}
			fields := applyNetworkEnableToCardPolicy(p)
			if ipVersion != "" {
				p.IPVersion = ipVersion
			}
			if req.APN != nil {
				p.APN = apn
			}
			effectiveIPVersion = p.IPVersion
			effectiveAPN = p.APN
			return fields, nil
		})
		if errors.Is(err, errDataBlockedByWiFiCalling) {
			c.JSON(http.StatusConflict, gin.H{"status": "error", "message": err.Error()})
			return
		}
		if err != nil {
			writeCardPolicyMutationError(c, err)
			return
		}
		s.pool.SetWorkerNetworkPolicy(deviceID, true, effectiveIPVersion, effectiveAPN)
		s.useDeviceMgmtStartNetworkLocked(c, deviceID)
		return
	}

	if _, _, err := s.patchCardPolicyFieldsForDevice(deviceID, func(p *db.CardPolicy) ([]string, error) {
		p.NetworkEnabled = false
		return []string{cardPolicyFieldNetwork}, nil
	}); err != nil {
		writeCardPolicyMutationError(c, err)
		return
	}
	s.pool.SetWorkerNetworkPolicy(deviceID, false, "", "")
	if err := s.pool.ApplyCurrentCardPolicy(deviceID, "network_disabled"); err != nil {
		logger.Debug("Failed to re-project card policy after turning off the network", "device", deviceID, "err", err)
	}
	s.useDeviceMgmtStopNetworkLocked(c, deviceID)
}

func (s *Server) handleDeviceVoWiFiPatch(c *gin.Context) {
	s.useDeviceVoWiFiPatch(c)
}

func (s *Server) useDeviceVoWiFiPatch(c businessContext) {
	// The start is registered under the locks; its wait runs after they are released.
	if start := s.patchDeviceVoWiFiLocked(c); start != nil {
		s.respondVoWiFiStart(c, start)
	}
}

func (s *Server) patchDeviceVoWiFiLocked(c businessContext) *voWiFiStart {
	releaseOperation, allowed := s.acquireBusinessMutation(c)
	if !allowed {
		return nil
	}
	defer releaseOperation()

	var req enabledPatchRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Enabled == nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "enabled is required"})
		return nil
	}

	deviceID := deviceIDParam(c)
	if deviceID == "" || s == nil || s.pool == nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Invalid device parameter"})
		return nil
	}
	releaseMutation := s.pool.AcquireManagedDeviceMutation(deviceID)
	defer releaseMutation()
	if s.pool.IsESIMSwitching(deviceID) {
		c.JSON(http.StatusConflict, gin.H{"status": "error", "message": "Device is switching SIM; cannot change the call mode right now"})
		return nil
	}

	if *req.Enabled {
		w := s.pool.GetWorker(deviceID)
		var mode, strategy string
		if _, _, err := s.patchCardPolicyFieldsForDevice(deviceID, func(p *db.CardPolicy) ([]string, error) {
			db.NormalizeCardPolicy(p)
			mode = p.PhoneMode
			if req.Mode != nil {
				mode = normalizePhoneMode(req.Mode)
			}
			softwareIMSBlocked := device.WorkerSoftwareIMSBlocked(w)
			if softwareIMSBlocked && !device.IsModemVoiceMode(mode) {
				mode = device.PhoneModeVoLTE
			}
			var rfPolicyErr error
			keepSavedMode := false
			if device.PhoneModeCampsOnCell(mode) {
				class, err := s.classifyLebaraUKForDevice(businessRequestContext(c), deviceID)
				switch {
				case err != nil:
					rfPolicyErr = fmt.Errorf("detect Lebara UK radio policy: %w", err)
				case class.IsLebara && req.Mode == nil && !softwareIMSBlocked:
					// Lebara projects the saved mode to WiFi while its RF lock is active.
					mode = device.PhoneModeWiFi
					keepSavedMode = true
				case class.IsLebara:
					rfPolicyErr = device.ErrLebaraUKRFLocked
				}
			}
			if err := s.checkModemVoiceModeChange(deviceID, mode); err != nil {
				return nil, err
			}
			if err := w.CheckPhoneModeSupported(mode); err != nil {
				return nil, err
			}
			if device.IsNativeVoLTEMode(mode) && !s.pool.HasQMIVoice(deviceID) {
				return nil, &device.PhoneModeUnsupportedError{Reason: "This device has no QMI voice interface; cannot enable VoLTE. Use modem direct calling instead"}
			}
			if rfPolicyErr != nil {
				return nil, rfPolicyErr
			}
			strategy = p.DataStrategy
			if req.DataStrategy != nil {
				strategy = normalizeDataStrategy(req.DataStrategy)
			}
			if !keepSavedMode {
				p.PhoneMode = mode
			}
			p.DataStrategy = strategy
			return applyVoWiFiEnableToCardPolicy(p, mode), nil
		}); err != nil {
			writeCardPolicyMutationError(c, err)
			return nil
		}
		previous := s.pool.WorkerPhoneTarget(deviceID)
		changed := mode != previous.Mode || strategy != previous.DataStrategy
		handoff := modemOwnsVoice(mode) || (mode != previous.Mode && modemOwnsVoice(previous.Mode))
		if !handoff && (changed || s.pool.PhoneTargetTransitionPending(deviceID)) {
			return &voWiFiStart{
				task:    s.pool.ChangePhoneTargetAsync(deviceID, device.PhoneTarget{Mode: mode, DataStrategy: strategy}),
				message: "Call mode switched", errPrefix: "Call mode switch failed: ", saved: true,
			}
		}
		if handoff {
			if err := s.pool.StopSoftwareIMSForHandoff(deviceID); err != nil {
				writeVoWiFiOldTaskExiting(c, deviceID, err)
				return nil
			}
		}
		s.pool.SetWorkerPhoneTarget(deviceID, mode, strategy)
		s.pool.SetWorkerVoWiFiPolicy(deviceID, true)
		if w := s.pool.GetWorker(deviceID); w != nil && device.IsModemVoiceMode(w.Config.PhoneMode) {
			if err := s.pool.ApplyCurrentCardPolicy(deviceID, "api_enable_modem_voice"); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": err.Error()})
				return nil
			}
			c.JSON(http.StatusOK, gin.H{"status": "ok", "message": "Preparing modem direct-call audio", "device": deviceID})
			return nil
		}
		if w := s.pool.GetWorker(deviceID); w != nil && device.IsNativeVoLTEMode(w.Config.PhoneMode) {
			if err := s.pool.ApplyCurrentCardPolicy(deviceID, "api_enable_native_volte"); err != nil {
				logger.Warn("VoLTE radio projection failed; still trying to enable native IMS", "device", deviceID, "err", err)
				s.pool.ScheduleNativeVoLTE(deviceID, "api_enable_native_volte_fallback")
			}
			c.JSON(http.StatusOK, gin.H{
				"status":  "ok",
				"message": "VoLTE set; the device registers and calls through the modem's native IMS. Internet data is only used after turning on \"Network\"",
				"device":  deviceID,
			})
			return nil
		}
		if w := s.pool.GetWorker(deviceID); w != nil && w.Config.PhoneMode == "cellular" && w.Config.DataStrategy != "always" {
			if s.pool.VoWiFiInUse(deviceID) {
				return s.startVoWiFiLocked(c, deviceID)
			}
			if err := s.pool.StopVoWiFiRuntimeForCellularIdle(deviceID); err != nil {
				// The policy is saved; the old task did not exit.
				writeVoWiFiOldTaskExiting(c, deviceID, err)
				return nil
			}
			message := "Cellular mode set; the device registers normally. Data is only used after turning on \"Network\""
			if w.Config.NetworkEnabled {
				message = "Cellular mode set to on-call only: data connects only when dialing"
			}
			c.JSON(http.StatusOK, gin.H{
				"status":  "ok",
				"message": message,
				"device":  deviceID,
			})
			return nil
		}
		return s.startVoWiFiLocked(c, deviceID)
	}

	// 落库：仅清 vowifi_enabled=false，保留 airplane_enabled（用户飞行意图）。
	if err := s.checkModemVoiceModeChange(deviceID, ""); err != nil {
		writeCardPolicyMutationError(c, err)
		return nil
	}
	// 关闭 VoWiFi 后 DisableVoWiFi 会按当前卡策略重投影：之前是飞行则回飞行，否则回在线。
	if _, _, err := s.patchCardPolicyFieldsForDevice(deviceID, func(p *db.CardPolicy) ([]string, error) {
		vowifiDisablePolicyMutation(p)
		return []string{cardPolicyFieldVoWiFi}, nil
	}); err != nil {
		writeCardPolicyMutationError(c, err)
		return nil
	}
	s.pool.SetWorkerVoWiFiPolicy(deviceID, false)
	s.useVoWiFiDisableLocked(c, deviceID, true)
	return nil
}

var errDataBlockedByWiFiCalling = errors.New("VoWiFi is running; cannot start the data network. Nothing was changed")

// modemOwnsVoice reports a phone mode whose calls the modem carries instead of software IMS.
func modemOwnsVoice(mode string) bool {
	return device.IsNativeVoLTEMode(mode) || device.IsModemVoiceMode(mode)
}

// vowifiEnablePolicyMutation 开 VoWiFi 的落库副作用：只置 vowifi，飞行意图保持不变。
func vowifiEnablePolicyMutation(p *db.CardPolicy) { p.VoWiFiEnabled = true }

// vowifiDisablePolicyMutation 关 VoWiFi 的落库副作用：只清 vowifi，保留用户飞行意图以便回退。
func vowifiDisablePolicyMutation(p *db.CardPolicy) { p.VoWiFiEnabled = false }

// The apply* helpers below return the task-held fields they assigned, even to
// an unchanged value, for patchCardPolicyFieldsForDevice to report.

// applyAirplaneToCardPolicy 把飞行/驻网写成一组互斥结果：开飞行必关流量；
// WiFi calling 占用射频，开飞行就关掉它；蜂窝软件电话可以保持开启。
func applyAirplaneToCardPolicy(p *db.CardPolicy, enabled bool) []string {
	if p == nil {
		return nil
	}
	p.AirplaneEnabled = enabled
	if !enabled {
		// 长时间开启 = 驻网时保持流量；退出飞行后把网络开关写回，避免恢复路径偷开 PDP。
		if p.PhoneMode == "cellular" && p.DataStrategy == "always" {
			p.NetworkEnabled = true
			return []string{cardPolicyFieldAirplane, cardPolicyFieldNetwork}
		}
		return []string{cardPolicyFieldAirplane}
	}
	p.NetworkEnabled = false
	if !device.PhoneModeCampsOnCell(p.PhoneMode) {
		p.VoWiFiEnabled = false
		return []string{cardPolicyFieldAirplane, cardPolicyFieldNetwork, cardPolicyFieldVoWiFi}
	}
	return []string{cardPolicyFieldAirplane, cardPolicyFieldNetwork}
}

// applyNetworkEnableToCardPolicy 开流量必须先驻网；WiFi calling 与数据互斥。
func applyNetworkEnableToCardPolicy(p *db.CardPolicy) []string {
	if p == nil {
		return nil
	}
	p.NetworkEnabled = true
	p.AirplaneEnabled = false
	if !device.PhoneModeCampsOnCell(p.PhoneMode) {
		p.VoWiFiEnabled = false
		return []string{cardPolicyFieldNetwork, cardPolicyFieldAirplane, cardPolicyFieldVoWiFi}
	}
	return []string{cardPolicyFieldNetwork, cardPolicyFieldAirplane}
}

// applyVoWiFiEnableToCardPolicy 按通话方式联动射频和流量。
func applyVoWiFiEnableToCardPolicy(p *db.CardPolicy, mode string) []string {
	if p == nil {
		return nil
	}
	p.VoWiFiEnabled = true
	if mode == device.PhoneModeCellular {
		p.AirplaneEnabled = false
		if p.DataStrategy == "always" {
			p.NetworkEnabled = true
			return []string{cardPolicyFieldVoWiFi, cardPolicyFieldAirplane, cardPolicyFieldNetwork}
		}
		return []string{cardPolicyFieldVoWiFi, cardPolicyFieldAirplane}
	}
	if device.UsesModemPhoneControl(mode) {
		p.AirplaneEnabled = false
		return []string{cardPolicyFieldVoWiFi, cardPolicyFieldAirplane}
	}
	p.AirplaneEnabled = true
	p.NetworkEnabled = false
	return []string{cardPolicyFieldVoWiFi, cardPolicyFieldAirplane, cardPolicyFieldNetwork}
}

func normalizePhoneMode(v *string) string {
	if v == nil {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(*v)) {
	case "cellular":
		return "cellular"
	case "volte":
		return "volte"
	case "modem_voice":
		return "modem_voice"
	default:
		return "wifi"
	}
}

func normalizeDataStrategy(v *string) string {
	if v == nil {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(*v)) {
	case "always":
		return "always"
	default:
		return "on_demand"
	}
}

func normalizedOptionalIPVersion(value *string) (string, error) {
	if value == nil {
		return "", nil
	}
	return normalizeCardPolicyIPVersion(*value)
}

func trimmedOptionalString(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}
