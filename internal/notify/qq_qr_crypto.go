package notify

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

const qqQRGCMNonceSize = 12

func decryptQQQRSecret(encryptedBase64 string, key []byte) (string, error) {
	if len(key) != 32 {
		return "", errors.New("invalid QQ QR AES-256 key length")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encryptedBase64))
	if err != nil {
		return "", errors.New("QQ QR encrypted secret is not valid Base64")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create QQ QR AES decrypter: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create QQ QR GCM decrypter: %w", err)
	}
	if len(raw) < qqQRGCMNonceSize+gcm.Overhead() {
		return "", errors.New("invalid QQ QR encrypted secret length")
	}
	plaintext, err := gcm.Open(nil, raw[:qqQRGCMNonceSize], raw[qqQRGCMNonceSize:], nil)
	if err != nil {
		return "", errors.New("QQ QR secret decryption authentication failed")
	}
	if len(plaintext) == 0 || !utf8.Valid(plaintext) {
		return "", errors.New("QQ QR secret plaintext is invalid")
	}
	return string(plaintext), nil
}
