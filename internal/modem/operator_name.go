package modem

import "strings"

var servingOperatorNameByPLMN = map[string]string{
	// 中国大陆
	"46000": "China Mobile",
	"46002": "China Mobile",
	"46004": "China Mobile",
	"46007": "China Mobile",
	"46008": "China Mobile",
	"46013": "China Mobile",
	"46001": "China Unicom",
	"46006": "China Unicom",
	"46009": "China Unicom",
	"46003": "China Telecom",
	"46005": "China Telecom",
	"46011": "China Telecom",
	"46015": "China Broadnet",

	// 中国香港
	"45400": "CSL",
	"45402": "CSL",
	"45410": "CSL",
	"45418": "CSL",
	"45403": "PCCW",
	"45416": "PCCW",
	"45419": "PCCW",
	"45404": "3 HK",
	"45406": "SmarTone",
	"45415": "SmarTone",
	"45407": "China Mobile Hong Kong",
	"45412": "China Unicom Hong Kong",

	// 中国台湾
	"46601": "Far EasTone",
	"46602": "Far EasTone",
	"46605": "Asia Pacific Telecom",
	"46689": "T Star",
	"46692": "Chunghwa Telecom",
	"46693": "Taiwan Mobile",
	"46697": "Taiwan Mobile",
	"46699": "Taiwan Mobile",
}

func normalizeOperatorCode(code string) string {
	code = strings.TrimSpace(code)
	return strings.Trim(code, "\"")
}

// ServingRegistrationCurrent is a live camp (home or roaming), not leftover NAS/COPS
// PLMN from airplane / RF-off / searching.
func ServingRegistrationCurrent(regStatus int) bool {
	return regStatus == 1 || regStatus == 5
}

// LookupServingOperatorNameFromPLMN returns the mapped serving-network display name when the PLMN is known.
func LookupServingOperatorNameFromPLMN(plmn string) (string, bool) {
	plmn = normalizeOperatorCode(plmn)
	if plmn == "" {
		return "", false
	}
	name, ok := servingOperatorNameByPLMN[plmn]
	return name, ok
}

// ResolveServingOperatorNameFromPLMN returns a serving-network display name when known, otherwise the normalized raw PLMN.
func ResolveServingOperatorNameFromPLMN(plmn string) string {
	plmn = normalizeOperatorCode(plmn)
	if plmn == "" {
		return ""
	}
	if name, ok := LookupServingOperatorNameFromPLMN(plmn); ok {
		return name
	}
	return plmn
}
