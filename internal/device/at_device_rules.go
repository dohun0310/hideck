package device

import "github.com/yibaiba/hideck/internal/modem"

type atDeviceRules struct {
	verifyLiveIMEI               bool
	strictSIMIdentity            bool
	simStatusSource              string
	model                        string
	storedSMSInbox               bool
	nativeVoiceUnavailableReason string
	cellularIMSUnavailableReason string
}

func atDeviceRulesFor(profile modem.ATProfile) atDeviceRules {
	switch profile {
	case modem.ATProfileML307C:
		return atDeviceRules{
			verifyLiveIMEI:               true,
			strictSIMIdentity:            true,
			simStatusSource:              "ml307c_sim_status",
			model:                        "ML307C",
			storedSMSInbox:               true,
			nativeVoiceUnavailableReason: "ML307C does not support native VoLTE or modem voice in HiDeck",
			cellularIMSUnavailableReason: "ML307C does not support software IMS over the modem's cellular data in HiDeck",
		}
	default:
		return atDeviceRules{model: "EC20"}
	}
}

func (w *Worker) atDeviceRules() atDeviceRules {
	if w == nil || w.Modem == nil {
		return atDeviceRulesFor(modem.ATProfileDefault)
	}
	return atDeviceRulesFor(w.Modem.ATProfile())
}
