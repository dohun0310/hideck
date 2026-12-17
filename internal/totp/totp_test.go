package totp

import (
	"strings"
	"testing"
	"time"
)

// RFC 6238 Appendix B, SHA1 key "12345678901234567890", truncated to 6 digits.
const rfcSecret = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"

func TestCodeMatchesRFC6238Vectors(t *testing.T) {
	for unix, want := range map[int64]string{
		59:          "287082",
		1111111109:  "081804",
		1111111111:  "050471",
		1234567890:  "005924",
		2000000000:  "279037",
		20000000000: "353130",
	} {
		got, err := Code(rfcSecret, Step(time.Unix(unix, 0)))
		if err != nil || got != want {
			t.Fatalf("Code at %d = %q, %v; want %q", unix, got, err, want)
		}
	}
}

func TestMatchAcceptsAdjacentStepsAndRejectsReplay(t *testing.T) {
	now := time.Unix(1234567890, 0)
	current := Step(now)
	previous, _ := Code(rfcSecret, current-1)
	if step, ok := Match(rfcSecret, previous, now, -1); !ok || step != current-1 {
		t.Fatalf("previous step code rejected: %d %v", step, ok)
	}
	if _, ok := Match(rfcSecret, previous, now, current-1); ok {
		t.Fatal("replayed code accepted")
	}
	old, _ := Code(rfcSecret, current-2)
	if _, ok := Match(rfcSecret, old, now, -1); ok {
		t.Fatal("code outside the skew window accepted")
	}
	if _, ok := Match(rfcSecret, "12345", now, -1); ok {
		t.Fatal("short code accepted")
	}
}

func TestNewSecretRoundTrips(t *testing.T) {
	secret, err := NewSecret()
	if err != nil || len(secret) != 32 {
		t.Fatalf("NewSecret = %q, %v", secret, err)
	}
	if _, err := Code(secret, 1); err != nil {
		t.Fatal(err)
	}
	uri := ProvisioningURI(secret, "HiDeck", "admin")
	if !strings.HasPrefix(uri, "otpauth://totp/HiDeck:admin?") || !strings.Contains(uri, "secret="+secret) {
		t.Fatalf("unexpected URI %q", uri)
	}
}
