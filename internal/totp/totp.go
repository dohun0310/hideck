// Package totp implements RFC 6238 time-based one-time passwords
// (HMAC-SHA1, 6 digits, 30 second steps) as used by authenticator apps.
package totp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	digits     = 6
	stepPeriod = 30
	secretSize = 20
	// skew accepts codes from the neighboring steps to absorb clock drift.
	skew = 1
)

var encoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// NewSecret returns a random base32 secret.
func NewSecret() (string, error) {
	raw := make([]byte, secretSize)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generate TOTP secret: %w", err)
	}
	return encoding.EncodeToString(raw), nil
}

// ProvisioningURI returns the otpauth URI that authenticator apps scan.
func ProvisioningURI(secret, issuer, account string) string {
	label := url.PathEscape(issuer + ":" + account)
	query := url.Values{}
	query.Set("secret", secret)
	query.Set("issuer", issuer)
	query.Set("algorithm", "SHA1")
	query.Set("digits", fmt.Sprint(digits))
	query.Set("period", fmt.Sprint(stepPeriod))
	return "otpauth://totp/" + label + "?" + query.Encode()
}

// Step returns the time step that contains now.
func Step(now time.Time) int64 {
	return now.Unix() / stepPeriod
}

// Code returns the code for a step.
func Code(secret string, step int64) (string, error) {
	key, err := decodeSecret(secret)
	if err != nil {
		return "", err
	}
	var counter [8]byte
	binary.BigEndian.PutUint64(counter[:], uint64(step))
	mac := hmac.New(sha1.New, key)
	mac.Write(counter[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff
	return fmt.Sprintf("%06d", value%1_000_000), nil
}

// Match reports the step that code belongs to within the allowed skew
// around now. Steps at or before notAfter are rejected so a code cannot be
// replayed; pass a negative notAfter to accept any step.
func Match(secret, code string, now time.Time, notAfter int64) (int64, bool) {
	code = strings.TrimSpace(code)
	if len(code) != digits {
		return 0, false
	}
	current := Step(now)
	for step := current - skew; step <= current+skew; step++ {
		if step <= notAfter {
			continue
		}
		expected, err := Code(secret, step)
		if err != nil {
			return 0, false
		}
		if subtle.ConstantTimeCompare([]byte(expected), []byte(code)) == 1 {
			return step, true
		}
	}
	return 0, false
}

func decodeSecret(secret string) ([]byte, error) {
	normalized := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(secret), " ", ""))
	key, err := encoding.DecodeString(strings.TrimRight(normalized, "="))
	if err != nil || len(key) == 0 {
		return nil, fmt.Errorf("invalid TOTP secret")
	}
	return key, nil
}
