package notify

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/iniwex5/vowifi-go/runtimehost"
	"github.com/iniwex5/vowifi-go/runtimehost/messaging"
	"github.com/iniwex5/vowifi-go/runtimehost/voicehost"
	"github.com/yibaiba/hideck/internal/db"
	"github.com/yibaiba/hideck/internal/device"
	"github.com/yibaiba/hideck/pkg/logger"
	"github.com/yibaiba/hideck/pkg/smscodec"
)

// ---------- 通用命令 handler（TG 和飞书共用） ----------

func switchProfileIndexLabel(idx int) string {
	return fmt.Sprintf("%d.", idx)
}

func commandUsageBlock(title, usage, example string) string {
	return fmt.Sprintf("%s / Usage\nUsage    %s\nExample    %s", title, usage, example)
}

func commandFailureBlock(title, deviceID, reason string) string {
	return fmt.Sprintf("%s / Failed\nDevice    %s\nReason    %s", title, strings.TrimSpace(deviceID), strings.TrimSpace(reason))
}

func commandEmptyBlock(title, result string) string {
	return fmt.Sprintf("%s / Empty\nResult    %s", title, strings.TrimSpace(result))
}

func unknownCommandReply(command string) string {
	return fmt.Sprintf("Unknown command / %s\nHint    check the command name or use a registered command such as /list, /status, /send", strings.TrimSpace(command))
}

func commandValidationBlock(title string, fields ...string) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%s / Invalid arguments", strings.TrimSpace(title)))
	for i := 0; i+1 < len(fields); i += 2 {
		sb.WriteString(fmt.Sprintf("\n%s    %s", strings.TrimSpace(fields[i]), strings.TrimSpace(fields[i+1])))
	}
	return sb.String()
}

func switchAcceptedBlock(deviceID, profileName string) string {
	return fmt.Sprintf("Switch eSIM / Accepted\nDevice    %s\nTarget    %s", strings.TrimSpace(deviceID), strings.TrimSpace(profileName))
}

// handleCmdSendSMS 处理 /send 命令
// 命令格式: /send <device_id> <phone> <message>
func (m *Manager) handleCmdSendSMS(cmdCtx CommandContext, args []string) string {
	if len(args) < 3 {
		return commandUsageBlock("Send SMS", "/send [deviceID] [phone] [message]", "/send ec20_1 +861****5678 test message")
	}

	deviceID := args[0]
	phone := args[1]
	message := strings.Join(args[2:], " ")

	worker := m.pool.GetWorker(deviceID)
	if worker == nil {
		return commandFailureBlock("Send SMS", deviceID, "device not found")
	}

	displayName := m.deviceLabel(worker.ID)
	isVoWiFi := m.pool.ShouldRouteSMSViaVoWiFi(deviceID)

	// /send 是用户的显式操作，不能因 notifyPool 满载被丢弃。
	// 这里使用独立 goroutine，确保命令被执行并回执结果。
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		ctx = messaging.WithSuppressSendTGSuccess(ctx)
		routed, sendErr := m.pool.SendRoutedSMS(ctx, worker, phone, message, smscodec.SubmitOptions{})
		channel := smsRouteChannelLabel(routed.Via)
		state := routed.Outcome.DeliveryState
		unconfirmed := routed.Via == device.RoutedSMSViaCS &&
			(state == db.SMSDeliveryStateUnknown || state == db.SMSDeliveryStatePartialAck)
		if sendErr != nil && !unconfirmed {
			cmdCtx.Reply(fmt.Sprintf("Send SMS / Failed\nDevice    %s\nNumber    %s\nChannel    %s\nReason    %v", displayName, phone, channel, sendErr))
			return
		}
		if routed.Via == device.RoutedSMSViaCS {
			status := 2
			if unconfirmed {
				status = db.SMSStatusSubmitUnconfirmed
			}
			err := db.SaveSMSForIdentity(db.SMSRecord{
				Identity: db.SMSIdentity{ICCID: routed.Identity.ICCID, IMSI: routed.Identity.IMSI},
				Sender:   worker.ID, Recipient: phone, Content: message,
				Type: 2, Status: status, Timestamp: time.Now(),
			})
			if err != nil {
				logger.Warn("failed to save sent SMS record", "device", deviceID, "err", err)
			}
		}
		if unconfirmed {
			cmdCtx.Reply(fmt.Sprintf("Send SMS / Submission not fully confirmed\nDevice    %s\nNumber    %s\nChannel    %s\nResult    %v\nDo not resend the whole message", displayName, phone, channel, sendErr))
			return
		}
		cmdCtx.Reply(fmt.Sprintf("Send SMS / Done\nDevice    %s\nNumber    %s\nChannel    %s\nContent    %s", displayName, phone, channel, message))
	}()

	channel := "Cellular"
	if isVoWiFi {
		channel = "VoWiFi"
	}
	return fmt.Sprintf("Send SMS / Accepted\nDevice    %s\nNumber    %s\nChannel    %s", displayName, phone, channel)
}

func smsRouteChannelLabel(via string) string {
	if via == device.RoutedSMSViaVoWiFi {
		return "VoWiFi"
	}
	return "Cellular"
}

func summarizeVoWiFiReady(st runtimehost.State) string {
	notReady := make([]string, 0, 5)
	if !st.SIMReady {
		notReady = append(notReady, "SIM")
	}
	if !st.AccessReady {
		notReady = append(notReady, "Access")
	}
	if !st.TunnelReady {
		notReady = append(notReady, "Tunnel")
	}
	if !st.IMSReady {
		notReady = append(notReady, "IMS")
	}
	if !st.SMSReady {
		notReady = append(notReady, "SMS")
	}
	if len(notReady) == 0 {
		return "SIM / Access / Tunnel / IMS / SMS all ready"
	}
	return strings.Join(notReady, " / ") + " not ready"
}

func formatVoWiFiDataplane(mode string) string {
	mode = strings.TrimSpace(mode)
	if mode == "" {
		return "--"
	}
	return mode
}

// handleCmdStatus 处理 /status 命令
func (m *Manager) handleCmdStatus(cmdCtx CommandContext, args []string) string {
	if len(args) == 0 {
		if len(m.pool.GetAllWorkers()) == 0 {
			return "Device status / Empty\nResult    no devices available"
		}
		return "Device status / Usage\nUsage    /status [deviceID]\nHint    use /list for an overview"
	}

	deviceID := args[0]
	worker := m.pool.GetWorker(deviceID)
	if worker == nil {
		return commandFailureBlock("Device status", deviceID, "device not found")
	}

	status := worker.GetDeviceStatus()
	privateIP := ""
	if worker.QMICore != nil {
		privateIP = worker.QMICore.GetPrivateIP()
	}
	activeESIMProfileName := ""
	if worker.EsimMgr != nil {
		if name, err := worker.EsimMgr.ActiveProfileName(); err == nil {
			activeESIMProfileName = name
		}
	}
	localPhone := "--"
	if phone, err := db.GetPhoneNumberForSMSIdentity(db.SMSIdentity{ICCID: status.ICCID, IMSI: status.IMSI}); err == nil && strings.TrimSpace(phone) != "" {
		localPhone = strings.TrimSpace(phone)
	}

	displayName := m.deviceLabel(worker.ID)

	publicIP := worker.GetCachedIP()
	if strings.TrimSpace(publicIP) == "" {
		publicIP = "N/A"
	}
	if strings.TrimSpace(privateIP) == "" {
		privateIP = "N/A"
	}
	isVoWiFiActive := m.pool.IsVoWiFiActive(worker.ID)
	operator := device.DisplayOperatorName(status, isVoWiFiActive)
	if operator == "" {
		operator = "Unknown network"
	}
	regStatus := strings.TrimSpace(status.RegStatusText)
	if regStatus == "" {
		regStatus = "--"
	}
	firmware := strings.TrimSpace(status.Firmware)
	if firmware == "" {
		firmware = "--"
	}
	apn := strings.TrimSpace(status.APN)
	if apn == "" {
		apn = "--"
	}
	lacCell := "--"
	if strings.TrimSpace(status.LAC) != "" || strings.TrimSpace(status.CellID) != "" {
		lac := strings.TrimSpace(status.LAC)
		if lac == "" {
			lac = "--"
		}
		cellID := strings.TrimSpace(status.CellID)
		if cellID == "" {
			cellID = "--"
		}
		lacCell = fmt.Sprintf("%s / %s", lac, cellID)
	}
	healthText := "Unhealthy"
	if worker.IsDeviceHealthy() {
		healthText = "Healthy"
	}
	voWiFiState, hasVoWiFiState := m.pool.GetVoWiFiRuntimeState(worker.ID)
	lastReason := "--"
	if strings.TrimSpace(voWiFiState.LastReason) != "" {
		lastReason = strings.TrimSpace(voWiFiState.LastReason)
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Device details / %s\n\n", displayName))
	sb.WriteString("Basics\n")
	sb.WriteString(fmt.Sprintf("Health    %s\n", healthText))
	sb.WriteString(fmt.Sprintf("IMEI    %s\n", status.IMEI))
	sb.WriteString(fmt.Sprintf("ICCID   %s\n", status.ICCID))
	sb.WriteString(fmt.Sprintf("Local number    %s\n", localPhone))
	sb.WriteString(fmt.Sprintf("Firmware    %s\n", firmware))
	if activeESIMProfileName != "" {
		sb.WriteString(fmt.Sprintf("eSIM   %s\n", activeESIMProfileName))
	}
	sb.WriteString("\nNetwork\n")
	if isVoWiFiActive {
		readySummary := summarizeVoWiFiReady(voWiFiState)
		dataplane := "--"
		if hasVoWiFiState {
			dataplane = formatVoWiFiDataplane(voWiFiState.DataplaneMode)
		}
		sb.WriteString("Mode    VoWiFi\n")
		sb.WriteString(fmt.Sprintf("Data plane    %s\n", dataplane))
		sb.WriteString(fmt.Sprintf("Readiness    %s\n", readySummary))
		sb.WriteString(fmt.Sprintf("Last reason    %s\n", lastReason))
		mwi := m.pool.GetVoWiFiMWI(worker.ID)
		if mwi.Known {
			waiting := "None"
			if mwi.MessagesWaiting {
				waiting = fmt.Sprintf("Yes (new %d / old %d)", mwi.VoiceNew, mwi.VoiceOld)
			}
			sb.WriteString(fmt.Sprintf("Voicemail    %s\n", waiting))
		} else {
			sb.WriteString("Voicemail    not subscribed\n")
		}
	} else {
		sb.WriteString(fmt.Sprintf("Carrier    %s\n", operator))
		sb.WriteString(fmt.Sprintf("Registration    %s\n", regStatus))
		sb.WriteString(fmt.Sprintf("Signal    %d dBm (RSRP: %d, RSRQ: %d)\n", status.SignalDBM, status.SignalRSRP, status.SignalRSRQ))
		sb.WriteString(fmt.Sprintf("LAC/CI  %s\n", lacCell))
		sb.WriteString(fmt.Sprintf("APN     %s\n", apn))
		sb.WriteString("\nConnection\n")
		sb.WriteString(fmt.Sprintf("Public IP    %s\n", publicIP))
		sb.WriteString(fmt.Sprintf("Private IP    %s\n", privateIP))
	}

	return sb.String()
}

// handleCmdRotate 处理 /rotate 命令
func (m *Manager) handleCmdRotate(cmdCtx CommandContext, args []string) string {
	var deviceID string
	workers := m.pool.GetAllWorkers()

	if len(args) == 0 {
		if len(workers) == 1 {
			deviceID = workers[0].ID
		} else {
			return commandUsageBlock("Rotate public IP", "/rotate [deviceID]", "/rotate ec20_1")
		}
	} else {
		deviceID = args[0]
	}

	worker := m.pool.GetWorker(deviceID)
	if worker == nil {
		return fmt.Sprintf("Rotate public IP / Failed\nDevice    %s\nReason    device not found", deviceID)
	}

	go func() {
		oldIP, newIP, err := worker.Rotate()
		if err != nil {
			cmdCtx.Reply(fmt.Sprintf("Rotate public IP / Failed\nDevice    %s\nOld IP    %s\nReason    %v", deviceID, oldIP, err))
			return
		}
		cmdCtx.Reply(fmt.Sprintf("Rotate public IP / Done\nDevice    %s\nOld IP    %s\nNew IP    %s", deviceID, oldIP, newIP))
	}()

	return fmt.Sprintf("Rotate public IP / Accepted\nDevice    %s", deviceID)
}

// handleCmdList 处理 /list 命令
func (m *Manager) handleCmdList(cmdCtx CommandContext, args []string) string {
	workers := m.pool.GetAllWorkers()
	if len(workers) == 0 {
		return commandEmptyBlock("Devices", "no devices available")
	}

	var sb strings.Builder
	sb.WriteString("Devices\n\n")
	for _, w := range workers {
		status := w.GetDeviceStatus()
		healthy := "Healthy"
		if !w.IsDeviceHealthy() {
			healthy = "Unhealthy"
		}
		displayName := m.deviceLabel(w.ID)

		privateIP := "N/A"
		if w.QMICore != nil {
			privateIP = strings.TrimSpace(w.QMICore.GetPrivateIP())
			if privateIP == "" {
				privateIP = "N/A"
			}
		}

		publicIP := strings.TrimSpace(w.GetCachedIP())
		if publicIP == "" {
			publicIP = "N/A"
		}

		phone := "N/A"
		vowifiActive := m.pool.IsVoWiFiActive(w.ID)
		opName := device.DisplayOperatorName(status, vowifiActive)
		if phoneByIMSI, err := db.GetPhoneNumberForSMSIdentity(db.SMSIdentity{ICCID: status.ICCID, IMSI: status.IMSI}); err == nil && strings.TrimSpace(phoneByIMSI) != "" {
			phone = strings.TrimSpace(phoneByIMSI)
		}
		if opName == "" && !vowifiActive && status.ICCID != "" {
			var sim db.SIMCard
			if err := db.DB.Where("iccid = ?", status.ICCID).First(&sim).Error; err == nil {
				if strings.TrimSpace(sim.Operator) != "" {
					opName = strings.TrimSpace(sim.Operator)
				}
			}
		}

		if opName == "" || opName == "Unknown" {
			opName = "Unknown network"
		}

		iccidShort := status.ICCID
		if len(iccidShort) > 4 {
			iccidShort = iccidShort[len(iccidShort)-4:]
		}

		netMode := status.NetworkMode
		if netMode == "" || netMode == "Unknown" {
			netMode = ""
		}

		if vowifiActive {
			if netMode == "" {
				netMode = "VoWiFi"
			} else {
				netMode = "VoWiFi (" + netMode + ")"
			}
		}

		netDisplay := opName
		if netMode != "" {
			if opName == "Unknown network" && strings.HasPrefix(netMode, "VoWiFi") {
				netDisplay = netMode
			} else {
				netDisplay = opName + " " + netMode
			}
		}

		sb.WriteString(fmt.Sprintf("%s / %s\n", displayName, healthy))
		sb.WriteString(fmt.Sprintf("Number    %s\n", phone))
		sb.WriteString(fmt.Sprintf("ICCID  *%s\n", iccidShort))
		if vowifiActive {
			sb.WriteString(fmt.Sprintf("Network    %s\n", netDisplay))
		} else {
			sb.WriteString(fmt.Sprintf("Network    %s\n", netDisplay))
			sb.WriteString(fmt.Sprintf("Signal    %d dBm\n", status.SignalDBM))
		}
		sb.WriteString(fmt.Sprintf("Public    %s\n", publicIP))
		sb.WriteString(fmt.Sprintf("Private    %s\n\n", privateIP))
	}
	return sb.String()
}

// handleCmdSMSInbox 处理 /sms 命令
func (m *Manager) handleCmdSMSInbox(cmdCtx CommandContext, args []string) string {
	limit := 5
	var deviceID string
	var phoneRegion string
	var smsList []db.SMS
	var err error

	if len(args) > 0 {
		deviceID = args[0]
		phoneRegion = m.phoneNumberRegion(deviceID)
		worker := m.pool.GetWorker(deviceID)
		if worker == nil {
			return commandFailureBlock("SMS list", deviceID, "device not found")
		}

		// By ICCID: a multi-IMSI card stores SMS under each IMSI it used.
		if iccid := worker.CurrentICCID(); iccid != "" {
			smsList, err = db.GetSMSByICCID(iccid, limit)
		} else {
			imsi := worker.GetIMSI()
			if imsi == "" {
				return fmt.Sprintf("❌ Could not get the IMSI of device %s", deviceID)
			}
			smsList, err = db.GetSMSByIMSI(imsi, limit)
		}
	} else {
		smsList, err = db.GetRecentSMS(limit)
	}

	if err != nil {
		return fmt.Sprintf("❌ Failed to fetch SMS: %v", err)
	}

	if len(smsList) == 0 {
		return "SMS list / Empty\nResult    no SMS yet"
	}

	var sb strings.Builder
	sb.WriteString("SMS list\n\n")
	for i, sms := range smsList {
		direction := "Received"
		peer := sms.Sender
		if sms.Type == 2 {
			direction = "Sent"
			peer = sms.Recipient
		}

		timeStr := m.formatNotificationTime(sms.Timestamp)
		id := lookupPhoneIdentityWithRegion(peer, phoneRegion)
		label := strings.TrimSpace(id.DisplayNumber)
		if label == "" {
			label = peer
		}
		if name := strings.TrimSpace(id.Name); name != "" {
			label = name + " / " + label
		}
		sb.WriteString(fmt.Sprintf("%d. %s / %s\n", i+1, direction, label))
		if attr := strings.TrimSpace(id.Subtitle); attr != "" {
			sb.WriteString(fmt.Sprintf("Region    %s\n", attr))
		}
		sb.WriteString(fmt.Sprintf("Content    %s\n", sms.Content))
		sb.WriteString(fmt.Sprintf("Time    %s\n\n", timeStr))
	}

	return sb.String()
}

// handleCmdEsim 处理 /esim 命令，列出设备上的 eSIM profiles
// 命令格式: /esim [设备ID]
func (m *Manager) handleCmdEsim(cmdCtx CommandContext, args []string) string {
	var deviceID string
	workers := m.pool.GetAllWorkers()

	if len(args) == 0 {
		if len(workers) == 1 {
			deviceID = workers[0].ID
		} else {
			return commandUsageBlock("Show eSIM", "/esim [deviceID]", "/esim ec20_1")
		}
	} else {
		deviceID = args[0]
	}

	worker := m.pool.GetWorker(deviceID)
	if worker == nil {
		return commandFailureBlock("Show eSIM", deviceID, "device not found")
	}
	if worker.EsimMgr == nil {
		return commandFailureBlock("Show eSIM", deviceID, "device does not support eSIM")
	}

	profileGroups, err := worker.EsimMgr.GetProfiles()
	if err != nil {
		return fmt.Sprintf("❌ Failed to fetch eSIM profiles: %v", err)
	}

	if len(profileGroups) == 0 {
		return fmt.Sprintf("eSIM list / Empty\nDevice    %s\nResult    no eUICC found", deviceID)
	}

	var sb strings.Builder
	displayName := m.deviceLabel(deviceID)
	sb.WriteString(fmt.Sprintf("eSIM list / %s\n\n", displayName))

	idx := 1
	for _, group := range profileGroups {
		if len(profileGroups) > 1 {
			eidShort := group.EID
			if len(eidShort) > 12 {
				eidShort = eidShort[:6] + "..." + eidShort[len(eidShort)-6:]
			}
			sb.WriteString(fmt.Sprintf("eUICC  %s\n", eidShort))
		}
		for _, p := range group.Profiles {
			stateText := "Disabled"
			if p.State == 1 {
				stateText = "Enabled"
			}
			iccidShort := p.ICCID
			if len(iccidShort) > 10 {
				iccidShort = p.ICCID[:6] + "..." + p.ICCID[len(p.ICCID)-4:]
			}
			name := p.Name
			if name == "" {
				name = "Unnamed"
			}
			sb.WriteString(fmt.Sprintf("%s %s / %s\n", switchProfileIndexLabel(idx), stateText, name))
			sb.WriteString(fmt.Sprintf("ICCID  %s\n", iccidShort))
			if strings.TrimSpace(p.ServiceProviderName) != "" {
				sb.WriteString(fmt.Sprintf("Carrier    %s\n", p.ServiceProviderName))
			}
			sb.WriteString("\n")
			idx++
		}
	}

	sb.WriteString(fmt.Sprintf("Switch    /switch %s [index or last 4 digits of ICCID]", deviceID))
	return sb.String()
}

// handleCmdSwitch 处理 /switch 命令，切换 eSIM profile
// 命令格式: /switch <设备ID> <序号或ICCID>
func (m *Manager) handleCmdSwitch(cmdCtx CommandContext, args []string) string {
	if len(args) < 2 {
		return commandUsageBlock("Switch eSIM", "/switch [deviceID] [index or ICCID]", "/switch ec20_1 2")
	}

	deviceID := args[0]
	target := args[1]

	worker := m.pool.GetWorker(deviceID)
	if worker == nil {
		return commandFailureBlock("Switch eSIM", deviceID, "device not found")
	}
	if worker.EsimMgr == nil {
		return commandFailureBlock("Switch eSIM", deviceID, "device does not support eSIM")
	}

	// 获取当前 profiles 列表（用于序号匹配和获取 aidHex）
	profileGroups, err := worker.EsimMgr.GetProfiles()
	if err != nil {
		return fmt.Sprintf("❌ Failed to fetch eSIM profiles: %v", err)
	}

	// 将所有 profiles 展平为有序列表，同时记录每个 profile 的 aidHex
	type flatProfile struct {
		iccid  string
		name   string
		aidHex string
	}
	var allProfiles []flatProfile
	for _, group := range profileGroups {
		for _, p := range group.Profiles {
			allProfiles = append(allProfiles, flatProfile{
				iccid:  p.ICCID,
				name:   p.Name,
				aidHex: group.AIDHex,
			})
		}
	}

	if len(allProfiles) == 0 {
		return commandFailureBlock("Switch eSIM", deviceID, "no eSIM profiles available")
	}

	// 解析目标：序号或 ICCID
	var targetProfile flatProfile
	var found bool

	// 先尝试解析为序号
	if num, err := fmt.Sscanf(target, "%d", new(int)); err == nil && num == 1 {
		var idx int
		fmt.Sscanf(target, "%d", &idx)
		if idx >= 1 && idx <= len(allProfiles) {
			targetProfile = allProfiles[idx-1]
			found = true
		} else {
			return commandValidationBlock("Switch eSIM", "Index", strconv.Itoa(idx), "Range", fmt.Sprintf("1-%d", len(allProfiles)))
		}
	}

	// 未通过序号找到，尝试按 ICCID 匹配
	if !found {
		for _, p := range allProfiles {
			if p.iccid == target || strings.HasSuffix(p.iccid, target) {
				targetProfile = p
				found = true
				break
			}
		}
	}

	if !found {
		return fmt.Sprintf("❌ No matching profile: %s\nUse /esim %s to see the available list", target, deviceID)
	}

	profileName := targetProfile.name
	if profileName == "" {
		profileName = "Unnamed"
	}

	// 异步执行切卡
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		target := device.ProfileTarget{ICCID: targetProfile.iccid, AID: targetProfile.aidHex}
		if err := m.pool.SwitchWorkerProfileAndWait(ctx, worker, target); err != nil {
			cmdCtx.Reply(fmt.Sprintf("❌ eSIM switch or recovery not confirmed [%s]\nProfile: %s\nICCID: %s\nError: %v",
				deviceID, profileName, targetProfile.iccid, err))
		} else {

			cmdCtx.Reply(fmt.Sprintf("✅ eSIM switched [%s] (VoWiFi registration is confirmed separately)\nNew profile: %s\nICCID: %s\n",
				deviceID, profileName, targetProfile.iccid))
		}
	}()

	return switchAcceptedBlock(deviceID, profileName)
}

// broadcast 向所有通知渠道广播消息
func (m *Manager) broadcast(text string) {
	m.broadcastWithContext(NotificationContext{
		Event:     "raw",
		Text:      text,
		Timestamp: time.Now(),
	})
}

// handleCmdCall 处理 /vocall 命令，用于发起无头模拟呼叫
// 命令格式: /vocall <设备ID> <号码> [保持秒数]
func (m *Manager) handleCmdCall(cmdCtx CommandContext, args []string) string {
	if len(args) < 2 || len(args) > 3 {
		return commandUsageBlock("Place VoWiFi call", "/vocall [deviceID] [number] [hold seconds (optional)]", "/vocall ec20_1 888 15")
	}

	deviceID := args[0]
	callee := args[1]
	holdSeconds := voicehost.DefaultSimulateCallHoldSeconds
	if len(args) == 3 {
		parsedHold, err := strconv.Atoi(strings.TrimSpace(args[2]))
		if err != nil || parsedHold <= 0 {
			return fmt.Sprintf("Place VoWiFi call / Invalid arguments\nHold seconds    %s\nRequired    positive integer", args[2])
		}
		if parsedHold > voicehost.MaxSimulateCallHoldSeconds {
			parsedHold = voicehost.MaxSimulateCallHoldSeconds
		}
		holdSeconds = parsedHold
	}

	worker := m.pool.GetWorker(deviceID)
	if worker == nil {
		return fmt.Sprintf("Place VoWiFi call / Failed\nDevice    %s\nReason    device not found", deviceID)
	}

	voiceGW := m.pool.GetVoiceGateway()
	if voiceGW == nil || voiceGW.GetAgentCurrent(deviceID) == nil {
		return fmt.Sprintf("Place VoWiFi call / Failed\nDevice    %s\nReason    VoWiFi not ready", deviceID)
	}

	displayName := m.deviceLabel(worker.ID)
	caller := "Unknown"
	status := worker.GetCachedDeviceStatus()
	if phone, err := db.GetPhoneNumberForSMSIdentity(db.SMSIdentity{ICCID: status.ICCID, IMSI: status.IMSI}); err == nil && strings.TrimSpace(phone) != "" {
		caller = strings.TrimSpace(phone)
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		req := voicehost.SimulateCallRequest{
			Callee:      callee,
			HoldSeconds: holdSeconds,
			OnConnected: func() {
				reportProgress(cmdCtx, fmt.Sprintf("Place VoWiFi call / Connected\nDevice    %s\nCaller    %s\nCallee    %s\nHold    %d s", displayName, caller, callee, holdSeconds))
				if holdSeconds >= 12 {
					go exerciseVocallHold(deviceID)
				}
			},
		}

		res, err := m.pool.SimulateCallWithCellularData(ctx, deviceID, req)
		if err != nil {
			cmdCtx.Reply(fmt.Sprintf("Place VoWiFi call / Failed\nDevice    %s\nCaller    %s\nCallee    %s\nReason    %v", displayName, caller, callee, err))
			return
		}

		if res.Success {
			durationSeconds := res.DurationMs / 1000
			if res.DurationMs > 0 && durationSeconds == 0 {
				durationSeconds = 1
			}
			message := fmt.Sprintf("Place VoWiFi call / Done\nDevice    %s\nCaller    %s\nCallee    %s\nDuration    %d s", displayName, caller, callee, durationSeconds)
			replyVoiceCallCompletion(cmdCtx, message, res)
		} else {
			cmdCtx.Reply(fmt.Sprintf("Place VoWiFi call / Not connected\nDevice    %s\nCaller    %s\nCallee    %s\nReason    %s", displayName, caller, callee, res.Reason))
		}
	}()

	return fmt.Sprintf("Place VoWiFi call / Accepted\nDevice    %s\nCaller    %s\nCallee    %s\nHold    %d s", displayName, caller, callee, holdSeconds)
}

func exerciseVocallHold(deviceID string) {
	logger.Info("VoWiFi hold not supported yet; skipped", "device", deviceID)
}

func replyVoiceCallCompletion(cmdCtx CommandContext, message string, result *voicehost.SimulateCallResult) {
	attachment, ok := voiceRecordingAttachment(result)
	if !ok {
		cmdCtx.Reply(message)
		return
	}
	message += "\nRecording    " + attachment.Recording
	replyWithAttachments(cmdCtx, message, []CommandAttachment{attachment})
}

func voiceRecordingAttachment(result *voicehost.SimulateCallResult) (CommandAttachment, bool) {
	if result == nil {
		return CommandAttachment{}, false
	}
	path := strings.TrimSpace(result.AudioPath)
	codec := strings.TrimSpace(result.AudioCodec)
	name := filepath.Base(path)
	sourcePath := strings.TrimSpace(result.SourceAudioPath)
	sourceCodec := strings.TrimSpace(result.SourceAudioCodec)
	if strings.EqualFold(codec, "MP3") && name != "." && strings.EqualFold(filepath.Ext(name), ".mp3") {
		var size int64
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			size = info.Size()
		}
		return CommandAttachment{
			Type: "audio", Recording: name, ContentType: "audio/mpeg",
			Path: path, Codec: codec, Size: size,
			SourcePath: sourcePath, SourceCodec: sourceCodec,
		}, true
	}
	if sourcePath == "" {
		sourcePath, sourceCodec = path, codec
	}
	if sourcePath == "" || !voiceRecordingIsAttachable(sourceCodec) {
		return CommandAttachment{}, false
	}
	info, err := os.Stat(sourcePath)
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 {
		return CommandAttachment{}, false
	}
	contentType := "audio/amr"
	if strings.EqualFold(sourceCodec, "EVS") {
		contentType = "audio/evs"
	}
	return CommandAttachment{
		Type: "audio", Recording: filepath.Base(sourcePath), ContentType: contentType,
		Path: sourcePath, Codec: sourceCodec, Size: info.Size(),
		SourcePath: sourcePath, SourceCodec: sourceCodec,
	}, true
}

func voiceRecordingIsAMR(codec string) bool {
	codec = strings.ToUpper(strings.TrimSpace(codec))
	return codec == "AMR" || codec == "AMR-NB" || codec == "AMR-WB"
}

func voiceRecordingIsAttachable(codec string) bool {
	codec = strings.ToUpper(strings.TrimSpace(codec))
	return voiceRecordingIsAMR(codec) || codec == "EVS"
}

// handleCmdCellCall 处理 /cellcall 命令，用于发起蜂窝数据模拟呼叫
// 命令格式: /cellcall <设备ID> <号码> [保持秒数]
func (m *Manager) handleCmdCellCall(cmdCtx CommandContext, args []string) string {
	if len(args) < 2 || len(args) > 3 {
		return commandUsageBlock("Place cellular call", "/cellcall [deviceID] [number] [hold seconds (optional)]", "/cellcall ec20_1 888 15")
	}

	deviceID := args[0]
	callee := args[1]
	holdSeconds := voicehost.DefaultSimulateCallHoldSeconds
	if len(args) == 3 {
		parsedHold, err := strconv.Atoi(strings.TrimSpace(args[2]))
		if err != nil || parsedHold <= 0 {
			return fmt.Sprintf("Place cellular call / Invalid arguments\nHold seconds    %s\nRequired    positive integer", args[2])
		}
		if parsedHold > voicehost.MaxSimulateCallHoldSeconds {
			parsedHold = voicehost.MaxSimulateCallHoldSeconds
		}
		holdSeconds = parsedHold
	}

	worker := m.pool.GetWorker(deviceID)
	if worker == nil {
		return commandFailureBlock("Place cellular call", deviceID, "device not found")
	}

	if worker.Config.PhoneMode != "cellular" {
		return commandFailureBlock("Place cellular call", deviceID, "device is not in cellular mode; switch to cellular mode first")
	}

	voiceGW := m.pool.GetVoiceGateway()
	if voiceGW == nil || voiceGW.GetAgentCurrent(deviceID) == nil {
		return commandFailureBlock("Place cellular call", deviceID, "cellular mode is not ready; enable cellular mode first")
	}

	displayName := m.deviceLabel(worker.ID)
	caller := "Unknown"
	status := worker.GetCachedDeviceStatus()
	if phone, err := db.GetPhoneNumberForSMSIdentity(db.SMSIdentity{ICCID: status.ICCID, IMSI: status.IMSI}); err == nil && strings.TrimSpace(phone) != "" {
		caller = strings.TrimSpace(phone)
	}

	// Two-step confirmation: send prompt, wait for /y or /n.
	userKey := ""
	if keyed, ok := cmdCtx.(UserKeyedContext); ok {
		userKey = keyed.UserKey()
	}

	if userKey != "" && m.confirmRegistry != nil {
		// Supported channel: block and wait for /y or /n.
		prompt := fmt.Sprintf(
			"About to dial over cellular data\nDevice    %s\nCaller    %s\nCallee    %s\nHold    %d s\nThis uses a small amount of mobile data. Reply /y to confirm or /n to cancel",
			displayName, caller, callee, holdSeconds,
		)
		if !m.confirmRegistry.register(userKey, prompt, cmdCtx.Reply, 30*time.Second) {
			return "Cellular call / Cancelled"
		}
	} else {
		// Unsupported channel: ask the context to confirm.
		prompt := fmt.Sprintf(
			"About to dial over cellular data\nDevice    %s\nCaller    %s\nCallee    %s\nHold    %d s\nThis uses a small amount of mobile data",
			displayName, caller, callee, holdSeconds,
		)
		if !cmdCtx.Confirm(prompt) {
			return "Cellular call / Cancelled (this channel does not support interactive confirmation)"
		}
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		req := voicehost.SimulateCallRequest{
			Callee:      callee,
			HoldSeconds: holdSeconds,
			OnConnected: func() {
				reportProgress(cmdCtx, fmt.Sprintf("Place cellular call / Connected\nDevice    %s\nCaller    %s\nCallee    %s\nHold    %d s", displayName, caller, callee, holdSeconds))
			},
		}

		res, err := m.pool.SimulateCallWithCellularData(ctx, deviceID, req)
		if err != nil {
			cmdCtx.Reply(fmt.Sprintf("Place cellular call / Failed\nDevice    %s\nCaller    %s\nCallee    %s\nReason    %v", displayName, caller, callee, err))
			return
		}

		if res.Success {
			durationSeconds := res.DurationMs / 1000
			if res.DurationMs > 0 && durationSeconds == 0 {
				durationSeconds = 1
			}
			message := fmt.Sprintf("Place cellular call / Done\nDevice    %s\nCaller    %s\nCallee    %s\nDuration    %d s", displayName, caller, callee, durationSeconds)
			replyVoiceCallCompletion(cmdCtx, message, res)
		} else {
			cmdCtx.Reply(fmt.Sprintf("Place cellular call / Not connected\nDevice    %s\nCaller    %s\nCallee    %s\nReason    %s", displayName, caller, callee, res.Reason))
		}
	}()

	return fmt.Sprintf("Place cellular call / Accepted\nDevice    %s\nCaller    %s\nCallee    %s\nHold    %d s", displayName, caller, callee, holdSeconds)
}

// handleCmdConfirmYes handles /y to resolve a pending confirmation as confirmed.
func (m *Manager) handleCmdConfirmYes(cmdCtx CommandContext, _ []string) string {
	userKey := ""
	if keyed, ok := cmdCtx.(UserKeyedContext); ok {
		userKey = keyed.UserKey()
	}
	if userKey == "" || m.confirmRegistry == nil {
		return ""
	}
	m.confirmRegistry.resolve(userKey, true)
	return ""
}

// handleCmdConfirmNo handles /n to resolve a pending confirmation as cancelled.
func (m *Manager) handleCmdConfirmNo(cmdCtx CommandContext, _ []string) string {
	userKey := ""
	if keyed, ok := cmdCtx.(UserKeyedContext); ok {
		userKey = keyed.UserKey()
	}
	if userKey == "" || m.confirmRegistry == nil {
		return ""
	}
	m.confirmRegistry.resolve(userKey, false)
	return ""
}
