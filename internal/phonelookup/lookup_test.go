package phonelookup

import (
	"strings"
	"testing"
	"unicode"

	"github.com/nyaruka/phonenumbers/v2"
)

func TestCanonicalServiceNumber(t *testing.T) {
	if got := Canonical("+8610010"); got != "10010" {
		t.Fatalf("Canonical(+8610010)=%q", got)
	}
}

func TestLookupChineseServiceNumbers(t *testing.T) {
	cases := []struct {
		in, carrier string
	}{
		{"10086", "China Mobile"},
		{"10010", "China Unicom"},
		{"+8610010", "China Unicom"},
		{"tel:10000", "China Telecom"},
		{"10099", "China Broadnet"},
	}
	for _, tc := range cases {
		got := Lookup(tc.in)
		if got.Carrier != tc.carrier || got.Kind != "service" || got.Country != "China" || got.CountryCode != "CN" {
			t.Fatalf("Lookup(%q)=%+v want carrier %s service/China", tc.in, got, tc.carrier)
		}
		if got.Subtitle == "" {
			t.Fatalf("Lookup(%q) missing subtitle", tc.in)
		}
	}
}

func TestLookupCNMobileCarrier(t *testing.T) {
	got := LookupWithRegion("18600001111", "CN")
	if got.Carrier != "China Unicom" || got.Kind != "mobile" {
		t.Fatalf("%+v", got)
	}
	if got.Region != "Beijing" {
		t.Fatalf("region=%q %+v", got.Region, got)
	}
	cm := Lookup("+8613800138000")
	if cm.Carrier != "China Mobile" {
		t.Fatalf("%+v", cm)
	}
	if cm.Region != "Beijing" {
		t.Fatalf("region=%q %+v", cm.Region, cm)
	}
	ct := LookupWithRegion("13300001111", "CN")
	if ct.Carrier != "China Telecom" {
		t.Fatalf("%+v", ct)
	}
	if ct.Region != "Nanning, Guangxi" {
		t.Fatalf("region=%q %+v", ct.Region, ct)
	}
}

func TestLookupInternationalCountry(t *testing.T) {
	got := Lookup("+447840844894")
	if got.Country != "United Kingdom" || got.CountryCode != "GB" {
		t.Fatalf("%+v", got)
	}
	if !strings.Contains(got.Subtitle, "United Kingdom") {
		t.Fatalf("subtitle=%q", got.Subtitle)
	}
}

func TestLookupIntlAreaAndCarrier(t *testing.T) {
	us := Lookup("+17047181840")
	if us.Country != "United States" {
		t.Fatalf("%+v", us)
	}
	if us.Region == "" || us.Region == "United States" {
		t.Fatalf("expected US area, got %+v", us)
	}
	cn := Lookup("+8613702032331")
	if cn.Carrier != "China Mobile" || cn.Region != "Tianjin" {
		t.Fatalf("%+v", cn)
	}
}

func TestLookupCNLandlineRegion(t *testing.T) {
	got := LookupWithRegion("01012345678", "CN")
	if got.Region != "Beijing" || got.Kind != "landline" {
		t.Fatalf("%+v", got)
	}
}

func TestNormalizeNationalNumberUsesExplicitRegion(t *testing.T) {
	tests := []struct {
		name, number, region, want string
	}{
		{name: "UK mobile", number: "07911123456", region: "GB", want: "+447911123456"},
		{name: "North American", number: "14165550123", region: "CA", want: "+14165550123"},
		{name: "China mobile", number: "18600001111", region: "CN", want: "+8618600001111"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := NormalizeWithRegion(test.number, test.region); got != test.want {
				t.Fatalf("NormalizeWithRegion(%q, %q)=%q want %q", test.number, test.region, got, test.want)
			}
		})
	}
}

func TestNormalizeNationalNumberDoesNotAssumeChina(t *testing.T) {
	for _, number := range []string{"07911123456", "14165550123"} {
		if got := Normalize(number); got != number {
			t.Fatalf("Normalize(%q)=%q want unchanged", number, got)
		}
		if got := Lookup(number); got.Country != "" {
			t.Fatalf("Lookup(%q) inferred country %q without a region", number, got.Country)
		}
	}
}

func TestLookupWithContactName(t *testing.T) {
	got := Lookup("10086").WithName("Mobile support")
	if got.Title != "Mobile support" || got.Name != "Mobile support" || got.Carrier != "China Mobile" {
		t.Fatalf("%+v", got)
	}
}

func TestLookupWorldExampleNumbersHaveCountry(t *testing.T) {
	missing := 0
	for iso := range phonenumbers.GetSupportedRegions() {
		ex := phonenumbers.GetExampleNumber(iso)
		if ex == nil {
			continue
		}
		got := Lookup(phonenumbers.Format(ex, phonenumbers.E164))
		if strings.TrimSpace(got.Country) == "" {
			missing++
			if missing <= 15 {
				t.Errorf("region %s example %s country empty: %+v", iso, phonenumbers.Format(ex, phonenumbers.E164), got)
			}
		}
	}
	if missing > 15 {
		t.Errorf("%d regions missing country", missing)
	}
}

func TestLookupForeignCountries(t *testing.T) {
	cases := []struct {
		in, country string
	}{
		{"+37251234567", "Estonia"},
		{"+3548212345", "Iceland"},
		{"+421905123456", "Slovakia"},
		{"+77011234567", "Kazakhstan"},
		{"+12422591234", "Bahamas"},
		{"+18764501234", "Jamaica"},
		{"+14165550123", "Canada"},
		{"+12025550123", "United States"},
		{"+85251234567", "Hong Kong"},
		{"+886912345678", "Taiwan"},
		{"+80012345678", "International toll-free"},
		{"+447700900123", "United Kingdom"},
	}
	for _, tc := range cases {
		got := Lookup(tc.in)
		if got.Country != tc.country {
			t.Fatalf("Lookup(%q).Country=%q want %q (%+v)", tc.in, got.Country, tc.country, got)
		}
	}
}

func TestLookupNonGeographicCodeHasStableKey(t *testing.T) {
	got := Lookup("+80012345678")
	if got.NonGeo != "toll_free" || got.CountryCode != "" {
		t.Fatalf("%+v", got)
	}
}

func TestLookupOutputHasNoHanText(t *testing.T) {
	for _, in := range []string{"10086", "95588", "+8613800138000", "+8613300001111", "01012345678", "+862712345678",
		"+447911123456", "+82212345678", "+81312345678", "+80012345678", "+85291234567", "+886912345678", ""} {
		got := LookupWithRegion(in, "CN")
		for _, field := range []string{got.Title, got.Subtitle, got.Carrier, got.Region, got.Country} {
			for _, r := range field {
				if unicode.Is(unicode.Han, r) {
					t.Fatalf("LookupWithRegion(%q) has Han text %q: %+v", in, field, got)
				}
			}
		}
	}
}
