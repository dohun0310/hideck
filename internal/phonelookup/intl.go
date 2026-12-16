package phonelookup

import (
	"strconv"
	"strings"

	"github.com/nyaruka/phonenumbers/v2"
	"github.com/nyaruka/phonenumbers/v2/carrier"
	"github.com/nyaruka/phonenumbers/v2/geocoding"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
)

// 来电条上过长的官方中文名改成常用短名。
var isoShortNames = map[string]string{
	"AE": "UAE",
	"AG": "Antigua and Barbuda",
	"BA": "Bosnia and Herzegovina",
	"BQ": "Caribbean Netherlands",
	"CC": "Cocos Islands",
	"CD": "DR Congo",
	"CG": "Congo",
	"CZ": "Czechia",
	"DO": "Dominican Republic",
	"FM": "Micronesia",
	"GB": "United Kingdom",
	"HK": "Hong Kong",
	"IO": "British Indian Ocean Territory",
	"KG": "Kyrgyzstan",
	"KN": "St. Kitts and Nevis",
	"KP": "North Korea",
	"KR": "South Korea",
	"MO": "Macao",
	"MP": "Northern Mariana Islands",
	"NC": "New Caledonia",
	"PF": "French Polynesia",
	"PG": "Papua New Guinea",
	"PM": "St. Pierre and Miquelon",
	"PS": "Palestine",
	"RU": "Russia",
	"SJ": "Svalbard and Jan Mayen",
	"ST": "São Tomé and Príncipe",
	"TA": "Tristan da Cunha",
	"TC": "Turks and Caicos Islands",
	"TT": "Trinidad and Tobago",
	"TW": "Taiwan",
	"US": "United States",
	"VC": "St. Vincent and Grenadines",
	"VG": "British Virgin Islands",
	"VI": "U.S. Virgin Islands",
	"WF": "Wallis and Futuna",
}

// nonGeoCallingCode describes an ITU calling code that has no country.
// Key is a stable identifier the web UI localizes; Label is the English text.
type nonGeoCallingCode struct {
	Key   string
	Label string
}

var nonGeoCallingCodes = map[int]nonGeoCallingCode{
	800: {Key: "toll_free", Label: "International toll-free"},
	808: {Key: "shared_cost", Label: "International shared cost"},
	870: {Key: "inmarsat", Label: "Inmarsat satellite"},
	878: {Key: "personal", Label: "Universal personal number"},
	881: {Key: "satellite", Label: "Global satellite phone"},
	882: {Key: "network", Label: "International network"},
	883: {Key: "network", Label: "International network"},
	888: {Key: "international", Label: "International number"},
	979: {Key: "premium_rate", Label: "International premium rate"},
}

type intlInfo struct {
	ISO     string
	NonGeo  string
	Country string
	Region  string
	Carrier string
	Kind    string
}

func lookupIntl(e164 string) intlInfo {
	if !strings.HasPrefix(e164, "+") {
		return intlInfo{}
	}
	num, err := phonenumbers.Parse(e164, "ZZ")
	cc := 0
	if err == nil && num != nil && num.GetCountryCode() != 0 {
		cc = int(num.GetCountryCode())
	} else {
		cc, _ = callingCodePrefix(e164)
		num = nil
	}
	if cc == 0 {
		return intlInfo{}
	}

	out := intlInfo{}
	if code, ok := nonGeoCallingCodes[cc]; ok {
		out.Country = code.Label
		out.NonGeo = code.Key
		out.Kind = "international"
		if num != nil {
			if k := kindFromNumberType(phonenumbers.GetNumberType(num)); k != "" {
				out.Kind = k
			}
			out.Carrier = carrierName(num)
		}
		return out
	}

	iso := ""
	if num != nil {
		iso = phonenumbers.GetRegionCodeForNumber(num)
	}
	if iso == "" || iso == "ZZ" || iso == "001" {
		iso = phonenumbers.GetRegionCodeForCountryCode(cc)
	}
	out.ISO = iso
	out.Country = countryNameForISO(iso)
	if out.Country == "" {
		for _, region := range phonenumbers.GetRegionCodesForCountryCode(cc) {
			if name := countryNameForISO(region); name != "" {
				out.ISO = region
				out.Country = name
				break
			}
		}
	}
	if num != nil {
		out.Kind = kindFromNumberType(phonenumbers.GetNumberType(num))
		out.Region = geoArea(num, out.Country, out.ISO)
		out.Carrier = carrierName(num)
	}
	if out.Kind == "" && out.Country != "" {
		out.Kind = "international"
	}
	return out
}

func callingCodePrefix(e164 string) (cc int, rest string) {
	digits := strings.TrimPrefix(e164, "+")
	if digits == "" || digits == e164 && !strings.HasPrefix(e164, "+") {
		return 0, ""
	}
	codes := phonenumbers.GetSupportedCallingCodes()
	for n := 3; n >= 1; n-- {
		if len(digits) < n {
			continue
		}
		v, err := strconv.Atoi(digits[:n])
		if err != nil || !codes[v] {
			continue
		}
		return v, digits[n:]
	}
	return 0, ""
}

func carrierName(num *phonenumbers.PhoneNumber) string {
	if name, err := carrier.GetNameForNumber(num, "en"); err == nil {
		return strings.TrimSpace(name)
	}
	return ""
}

func countryNameForISO(iso string) string {
	iso = strings.ToUpper(strings.TrimSpace(iso))
	if iso == "" || iso == "ZZ" || iso == "001" {
		return ""
	}
	if name, ok := isoShortNames[iso]; ok {
		return name
	}
	reg, err := language.ParseRegion(iso)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(display.Regions(language.English).Name(reg))
}

func geoArea(num *phonenumbers.PhoneNumber, country, iso string) string {
	desc, err := geocoding.GetDescriptionForNumber(num, "en")
	if err != nil {
		return ""
	}
	desc = strings.TrimSpace(desc)
	if desc == "" || isCountryLevelDescription(desc, country, iso) {
		return ""
	}
	return desc
}

func isCountryLevelDescription(desc, country, iso string) bool {
	if desc == country || desc == iso {
		return true
	}
	if country != "" && (strings.Contains(desc, country) || strings.Contains(country, desc)) {
		return true
	}
	iso = strings.ToUpper(strings.TrimSpace(iso))
	if iso == "" || iso == "ZZ" {
		return false
	}
	reg, err := language.ParseRegion(iso)
	if err != nil {
		return false
	}
	return desc == display.Regions(language.English).Name(reg)
}

func kindFromNumberType(t phonenumbers.PhoneNumberType) string {
	switch t {
	case phonenumbers.MOBILE, phonenumbers.FIXED_LINE_OR_MOBILE, phonenumbers.PAGER:
		return "mobile"
	case phonenumbers.FIXED_LINE:
		return "landline"
	case phonenumbers.TOLL_FREE, phonenumbers.SHARED_COST, phonenumbers.UAN:
		return "service"
	case phonenumbers.UNKNOWN:
		return ""
	default:
		return "international"
	}
}
