package carrierquery

const (
	verifiedFree       = "verified_free"
	costUnknown        = "unknown"
	official           = "official"
	projectObservation = "project_observation"
)

var builtInRules = []Rule{
	smsRule("2degrees_nz_53024", "530", "24", "2degrees NZ", "233", "BAL", "NZD", verifiedFree,
		"https://www.2degrees.nz/help/account-and-billing/manage-account/ussd-shutdown", []string{"233", "2degrees"}),
	unsupportedRule("ais_th_52001", "520", "01", "AIS Thailand", "Check with the AIS app / myAIS",
		"https://aiscallcenter.ais.co.th/ikm/acc/index.php?kmid=KM1113048", "No auditable free SMS balance code is published; AIS Wi-Fi Calling must be enabled on the account"),
	unsupportedRule("ais_th_52003", "520", "03", "AIS Thailand", "Check with the AIS app / myAIS",
		"https://aiscallcenter.ais.co.th/ikm/acc/index.php?kmid=KM1113048", "No auditable free SMS balance code is published; 520/03 and 520/01 both belong to AIS"),
	ussdSMSRule("att_310280", "310", "280", "AT&T", "*777#", "USD",
		"https://www.att.com/support/article-modal/wireless/KM1048283/", []string{"AT&T"}, "The carrier replies by SMS after the USSD request"),
	ussdSMSRule("att_310410", "310", "410", "AT&T", "*777#", "USD",
		"https://www.att.com/support/article-modal/wireless/KM1048283/", []string{"AT&T"}, "The carrier replies by SMS after the USSD request"),
	unsupportedRule("dito_51566", "515", "66", "DITO Philippines", "Check with the DITO app or dial *143#",
		"https://dito.ph/", "No auditable free SMS balance code is published; *143# opens a menu, not a one-shot balance reply"),
	unsupportedRule("docomo_44010", "440", "10", "NTT Docomo", "Check with d ACCOUNT / My docomo",
		"https://www.docomo.ne.jp/", "No auditable free SMS balance code is published; Docomo MVNOs such as IIJmio usually lack Wi-Fi calling"),
	unsupportedRule("cmhk_45412", "454", "12", "CMHK", "Check with the CMHK app or account page",
		"https://www.hk.chinamobile.com/", "No auditable free SMS balance code is published"),
	unsupportedRule("cmhk_45413", "454", "13", "CMHK", "Check with the CMHK app or account page",
		"https://www.hk.chinamobile.com/", "No auditable free SMS balance code is published; 454/13 and 454/12 both belong to CMHK"),
	unsupportedRule("csl_454000", "454", "000", "CSL Hong Kong", "Prepaid products use *109# or ##122#; confirm the SIM product first",
		"https://www.hkcsl.com/en/Recharge-method/", "The query code depends on the product and cannot be chosen automatically"),
	smsObservedRule("cteuk_23433", "234", "33", "CTExcel UK", "888", "BAL", "GBP", []string{"888", "CTExcel"},
		"Project history observed BAL sent to 888 with a reply from 888; not re-sent for this feature, so the charge is still unknown"),
	unsupportedRule("ee_uk_23430", "234", "30", "EE UK", "Check with the EE app or account page",
		"https://ee.co.uk/help", "No auditable free SMS/USSD balance code found"),
	unsupportedRule("ee_uk_23431", "234", "31", "EE UK", "Check with the EE app or account page",
		"https://ee.co.uk/help", "No auditable free SMS/USSD balance code found; 234/31 is a legacy EE MNC"),
	unsupportedRule("ee_uk_23432", "234", "32", "EE UK", "Check with the EE app or account page",
		"https://ee.co.uk/help", "No auditable free SMS/USSD balance code found; 234/32 is a legacy EE MNC"),
	unsupportedRule("elisa_ee_24802", "248", "02", "Elisa Estonia / TravelSIM", "TravelSIM cards can try *146*099#; Elisa subscribers use their Elisa account",
		"https://www.elisa.ee/en/ariklient/abi/lisateenused/volte-ja-vowifi", "248/02 is shared by Elisa and TravelSIM/esim.gg/Nekoko cards, so no short code can be chosen automatically"),
	smsRule("giffgaff_23410", "234", "10", "giffgaff", "85075", "INFO", "GBP", costUnknown,
		"https://help.giffgaff.com/en/articles/258872-guide-to-the-usage-statement", []string{"85075", "giffgaff"}),
	unsupportedRule("globe_ph_51502", "515", "02", "Globe / GlobeOne", "Check with the GlobeOne app",
		"https://www.globe.com.ph/vowifi", "No auditable free SMS balance code is published; GlobeOne and Globe share 515/02"),
	unsupportedRule("hotlink_my_50212", "502", "12", "Hotlink / Maxis", "Check with the Hotlink app",
		"https://www.hotlink.com.my/en/faq/network/vowifi/", "No auditable free SMS balance code is published; VoWiFi is officially unavailable while roaming"),
	unsupportedRule("kpn_nl_20408", "204", "08", "KPN / Simyo NL", "Check with the KPN / Simyo app",
		"https://www.simyo.nl/klantenservice/netwerk/volte-4g-bellen", "No auditable free SMS balance code is published; Simyo uses KPN 204/08, do not mix it with Vodafone NL 204/04"),
	unsupportedRule("kddi_44051", "440", "51", "KDDI au / povo / UQ", "Check with the au ID / povo / UQ account page",
		"https://www.au.com/", "No auditable free SMS balance code is published; 440/51 is the au VoLTE/WFC SIM, do not use 440/50 (non-VoLTE) or 440/52 (IoT)"),
	unsupportedRule("lebara_uk_23487", "234", "87", "Lebara UK", "Check with the Lebara app or account page",
		"https://www.lebara.co.uk/en/help.html", "No auditable free SMS/USSD balance code found; NextGen uses 234/87, do not mix it with the old Lebara 234/15"),
	unsupportedRule("lycamobile_uk_23426", "234", "26", "Lycamobile UK", "Check with the Lycamobile app or account page",
		"https://www.lycamobile.co.uk/en/help/", "No auditable free SMS/USSD balance code found; do not mix it with US Lyca/AT&T 310/410"),
	unsupportedRule("mtn_ng_62130", "621", "30", "MTN Nigeria", "Check with the myMTN app",
		"https://www.mtn.ng/sim/esim/", "No auditable free SMS balance code is published; VoWiFi depends on plan and handset"),
	unsupportedRule("o2_de_26203", "262", "03", "O2 Germany", "S/M/L plans use *105#, other plans use *101#",
		"https://www.o2online.de/service/guthaben-aufladen/", "The code depends on the plan, which cannot be determined reliably from the SIM identity"),
	unsupportedRule("o2_de_26207", "262", "07", "O2 Germany", "S/M/L plans use *105#, other plans use *101#",
		"https://www.o2online.de/service/guthaben-aufladen/", "The code depends on the plan, which cannot be determined reliably from the SIM identity"),
	smsRule("one_nz_53001", "530", "01", "One NZ", "777", "BAL", "NZD", verifiedFree,
		"https://one.nz/faq/manage-your-mobile-by-txt", []string{"777", "One NZ", "Vodafone"}),
	unsupportedRule("oneglobal_23425", "234", "25", "1GLOBAL", "Check with the 1GLOBAL / Truphone app or account page",
		"https://www.1global.com/", "No auditable free SMS/USSD balance code found; formerly Truphone on 234/25"),
	unsupportedRule("orange_fr_20801", "208", "01", "Orange France", "Check with the Orange app or account page",
		"https://www.orange.fr/", "No auditable free SMS balance code is published"),
	unsupportedRule("smart_ph_51503", "515", "03", "Smart Philippines", "Check with the Smart app / GigaLife",
		"https://www.pna.gov.ph/articles/1096002", "No auditable free SMS balance code is published; VoWiFi depends on the plan"),
	unsupportedRule("softbank_44020", "440", "20", "SoftBank / LINEMO", "Check with the SoftBank / LINEMO app or account page",
		"https://www.softbank.jp/", "No auditable free SMS balance code is published; LINEMO and SoftBank share 440/20"),
	unsupportedRule("spark_nz_53005", "530", "05", "Spark NZ", "Check with the Spark app or MySpark",
		"https://www.spark.co.nz/help/account/manage/top-up-prepay", "The official pages offer no auditable free on-device query code"),
	ussdRule("sunrise_22802", "228", "002", "Sunrise Switzerland", "*121#", "CHF", costUnknown,
		"https://www.sunrise.ch/de/support/mobile/nutzung-und-einstellungen/handy-codes-ussd"),
	unsupportedRule("telekom_de_26201", "262", "01", "Telekom Germany", "Check with the MeinMagenta app or account page",
		"https://www.telekom.de/", "No auditable free SMS balance code is published"),
	unsupportedRule("three_hk_454003", "454", "003", "Three Hong Kong", "Some prepaid SIMs support ##107#; check the SIM product notes",
		"https://www.three.com.hk/download/ppsim/HSDPA_guide_e.pdf", "The published code applies to specific prepaid products"),
	unsupportedRule("three_uk_234020", "234", "020", "Three UK", "Check with the Three app or My3",
		"https://www.three.co.uk/support/pay-as-you-go/managing-your-account-online", "The official pages only offer the app/My3"),
	ussdLimitedRule("tmobile_310240", "310", "240", "T-Mobile US", "#999#", "USD",
		"https://www.t-mobile.com/support/plans-features/self-service-short-codes/", "Some newer plans do not support this short code"),
	ussdLimitedRule("tmobile_310260", "310", "260", "T-Mobile US", "#999#", "USD",
		"https://www.t-mobile.com/support/plans-features/self-service-short-codes/", "Some newer plans do not support this short code"),
	unsupportedRule("vodafone_de_26202", "262", "02", "Vodafone Germany", "Check with the Vodafone app or account page",
		"https://www.vodafone.de/", "No auditable free SMS balance code is published"),
	smsRule("vodafone_nl_20404", "204", "04", "Vodafone Netherlands", "4000", "STATUS", "EUR", costUnknown,
		"https://www.vodafone.nl/abonnement/prepaid/en", []string{"4000", "Vodafone"}),
	unsupportedRule("vodafone_uk_23415", "234", "15", "Vodafone UK / VOXI", "Check with the Vodafone/VOXI app or account page",
		"https://www.voxi.co.uk/help/network/what-is-wifi-calling", "No auditable free SMS/USSD balance code found; VOXI and Vodafone UK share 234/15"),
	unsupportedRule("ymobile_44000", "440", "00", "Y!mobile", "Check with the Y!mobile app or account page",
		"https://www.ymobile.jp/", "No auditable free SMS balance code is published; old eAccess IMSIs may still be 440/00, newer SIMs are usually 440/20"),
}

func BuiltInRules() []Rule {
	out := make([]Rule, len(builtInRules))
	for i := range builtInRules {
		out[i] = cloneRule(builtInRules[i])
	}
	return out
}

func FindBuiltIn(mcc, mnc string) (Rule, bool) {
	wanted, err := PLMNKey(mcc, mnc)
	if err != nil {
		return Rule{}, false
	}
	for _, rule := range builtInRules {
		key, _ := PLMNKey(rule.MCC, rule.MNC)
		if key == wanted {
			return cloneRule(rule), true
		}
	}
	return Rule{}, false
}

func cloneRule(rule Rule) Rule {
	rule.ExpectedSenders = append([]string(nil), rule.ExpectedSenders...)
	rule.Limitations = append([]string(nil), rule.Limitations...)
	return rule
}

func smsRule(id, mcc, mnc, operator, destination, payload, currency, cost, source string, senders []string) Rule {
	return Rule{ID: id, MCC: mcc, MNC: mnc, Operator: operator, Transport: TransportSMS, Destination: destination,
		Payload: payload, ResponseMode: ResponseSMS, ExpectedSenders: senders, ParserPattern: balancePattern,
		Currency: currency, CostStatus: cost, EvidenceType: official, EvidenceURL: source, Enabled: true, BuiltIn: true}
}

func smsObservedRule(id, mcc, mnc, operator, destination, payload, currency string, senders []string, note string) Rule {
	rule := smsRule(id, mcc, mnc, operator, destination, payload, currency, costUnknown, "", senders)
	rule.EvidenceType = projectObservation
	rule.Limitations = []string{note}
	return rule
}

func ussdRule(id, mcc, mnc, operator, code, currency, cost, source string) Rule {
	return Rule{ID: id, MCC: mcc, MNC: mnc, Operator: operator, Transport: TransportUSSD, Payload: code,
		ResponseMode: ResponseDirect, ParserPattern: balancePattern, Currency: currency, CostStatus: cost,
		EvidenceType: official, EvidenceURL: source, Enabled: true, BuiltIn: true}
}

func ussdSMSRule(id, mcc, mnc, operator, code, currency, source string, senders []string, limitation string) Rule {
	rule := ussdRule(id, mcc, mnc, operator, code, currency, costUnknown, source)
	rule.ResponseMode = ResponseSMS
	rule.ExpectedSenders = senders
	rule.Limitations = []string{limitation}
	return rule
}

func ussdLimitedRule(id, mcc, mnc, operator, code, currency, source, limitation string) Rule {
	rule := ussdRule(id, mcc, mnc, operator, code, currency, costUnknown, source)
	rule.Limitations = []string{limitation}
	return rule
}

func unsupportedRule(id, mcc, mnc, operator, alternative, source, limitation string) Rule {
	return Rule{ID: id, MCC: mcc, MNC: mnc, Operator: operator, Transport: TransportUnsupported,
		ResponseMode: ResponseNone, CostStatus: costUnknown, EvidenceType: official, EvidenceURL: source,
		Limitations: []string{limitation}, Alternative: alternative, Enabled: true, BuiltIn: true}
}

const balancePattern = `(?i)(?:credit|balance|saldo|guthaben|tegoed|余额)[^0-9]{0,32}(?P<amount>[0-9]+(?:[.,][0-9]{1,2})?)`
