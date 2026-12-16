package phonelookup

import "strings"

type Result struct {
	Number        string `json:"number"`
	DisplayNumber string `json:"display_number"`
	ContactID     string `json:"contact_id,omitempty"`
	Name          string `json:"name,omitempty"`
	Title         string `json:"title"`
	Subtitle      string `json:"subtitle"`
	Carrier       string `json:"carrier,omitempty"`
	Region        string `json:"region,omitempty"`
	Country       string `json:"country,omitempty"`
	// CountryCode is the ISO 3166-1 alpha-2 code behind Country, so clients
	// can render the country name in their own language.
	CountryCode string `json:"country_code,omitempty"`
	// NonGeo identifies a non-geographic calling code (e.g. "toll_free")
	// when Country is a service label rather than a country.
	NonGeo string `json:"non_geo,omitempty"`
	Kind   string `json:"kind"`
}

const (
	countryChina       = "China"
	regionService      = "Customer service"
	carrierFixedLine   = "Landline"
	unknownNumberTitle = "Unknown number"
)

func Lookup(raw string) Result {
	return LookupWithRegion(raw, "")
}

func LookupWithRegion(raw, region string) Result {
	normalized := NormalizeWithRegion(raw, region)
	out := Result{
		Number:        normalized,
		DisplayNumber: displayNumber(raw, normalized),
		Kind:          "unknown",
	}
	if normalized == "" {
		out.Title = strings.TrimSpace(raw)
		if out.Title == "" {
			out.Title = unknownNumberTitle
		}
		return out
	}

	cc, national := nationalDigits(normalized)
	candidates := []string{digitsOnly(normalized), national, strings.TrimPrefix(normalized, "+")}
	if svc, ok := matchService(candidates...); ok {
		out.Kind = "service"
		out.Carrier = svc.carrier
		out.Region = regionService
		out.Country = countryChina
		out.CountryCode = "CN"
		out.Title = out.DisplayNumber
		out.Subtitle = joinMeta(out.Carrier, out.Region)
		return out
	}

	if cc == "86" {
		out.Country = countryChina
		out.CountryCode = "CN"
		carrier := ""
		if rec, ok := lookupCNHLR(national); ok {
			carrier = rec.CardType
		} else if name, ok := matchCNMobile(national); ok {
			carrier = name
		}
		if carrier != "" {
			out.Kind = "mobile"
			out.Carrier = carrier
			out.Region = intlRegionHint(normalized, countryChina)
			if out.Region == "" {
				out.Region = countryChina
			}
			out.Title = formatCNMobile(national)
			out.DisplayNumber = out.Title
			out.Subtitle = joinMeta(out.Carrier, out.Region)
			return out
		}
		if area, ok := matchCNArea(national); ok {
			out.Kind = "landline"
			out.Region = area
			out.Carrier = carrierFixedLine
			out.Title = out.DisplayNumber
			out.Subtitle = joinMeta(out.Region, out.Country)
			return out
		}
	}

	info := lookupIntl(normalized)
	if info.Country != "" {
		out.Country = info.Country
		out.CountryCode = info.ISO
		out.NonGeo = info.NonGeo
	} else if country, ok := matchCountry(normalized); ok {
		out.Country = country
	}
	if info.Region != "" {
		out.Region = info.Region
	}
	if info.Carrier != "" {
		out.Carrier = info.Carrier
	}
	out.Title = out.DisplayNumber
	out.Subtitle = joinMeta(out.Carrier, out.Region, out.Country)
	if out.Kind == "unknown" {
		if info.Kind != "" {
			out.Kind = info.Kind
		} else if out.Country != "" {
			out.Kind = "international"
		}
	}
	return out
}

func intlRegionHint(e164, country string) string {
	info := lookupIntl(e164)
	if info.Region == "" || info.Region == country {
		return ""
	}
	return info.Region
}

func (r Result) WithName(name string) Result {
	name = strings.TrimSpace(name)
	if name == "" {
		return r
	}
	r.Name = name
	r.Title = name
	return r
}

func (r Result) WithContact(id, name string) Result {
	r = r.WithName(name)
	r.ContactID = strings.TrimSpace(id)
	return r
}

func displayNumber(raw, normalized string) string {
	if d := digitsOnly(raw); len(d) > 0 && len(d) <= 6 {
		return d
	}
	if strings.HasPrefix(normalized, "+86") {
		nat := strings.TrimPrefix(normalized, "+86")
		if _, ok := cnServiceNumbers[nat]; ok {
			return nat
		}
		if len(nat) == 11 && nat[0] == '1' {
			return formatCNMobile(nat)
		}
	}
	if normalized != "" {
		return normalized
	}
	return strings.TrimSpace(raw)
}

func formatCNMobile(national string) string {
	if len(national) == 11 {
		return national[:3] + " " + national[3:7] + " " + national[7:]
	}
	return national
}

func joinMeta(parts ...string) string {
	var out []string
	seen := map[string]bool{}
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	return strings.Join(out, " · ")
}

func matchLongest(haystack string, table map[string]string) (string, bool) {
	best, label := "", ""
	for prefix, name := range table {
		if strings.HasPrefix(haystack, prefix) && len(prefix) >= len(best) {
			best, label = prefix, name
		}
	}
	if best == "" {
		return "", false
	}
	return label, true
}
