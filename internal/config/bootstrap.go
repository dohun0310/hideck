package config

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"math/big"
	"os"
	"path/filepath"
)

const generatedPasswordLength = 20

const generatedPasswordAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789"

// defaultConfigTemplate is written when no config file exists yet, so a single
// empty volume mounted at /app is enough to start the service.
const defaultConfigTemplate = `# HiDeck configuration, generated on first start.
# See config/config.example.yaml in the repository for every option.
server:
  port: 7575
  https_enabled: false

web:
  username: admin
  password: %q

devices: []

vowifi:
  enabled: false
`

// EnsureDefaultFile creates path with a minimal configuration and a random web
// password when it does not exist. It never overwrites an existing file.
func EnsureDefaultFile(path string) (created bool, password string, err error) {
	if _, err := os.Stat(path); err == nil {
		return false, "", nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return false, "", fmt.Errorf("check config file: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return false, "", fmt.Errorf("create config directory: %w", err)
	}
	password, err = randomPassword(generatedPasswordLength)
	if err != nil {
		return false, "", err
	}

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		// Another process created it between Stat and OpenFile; keep theirs.
		return false, "", nil
	}
	if err != nil {
		return false, "", fmt.Errorf("create config file: %w", err)
	}
	if _, err := fmt.Fprintf(file, defaultConfigTemplate, password); err != nil {
		file.Close()
		os.Remove(path)
		return false, "", fmt.Errorf("write config file: %w", err)
	}
	if err := file.Close(); err != nil {
		os.Remove(path)
		return false, "", fmt.Errorf("write config file: %w", err)
	}
	return true, password, nil
}

func randomPassword(length int) (string, error) {
	limit := big.NewInt(int64(len(generatedPasswordAlphabet)))
	out := make([]byte, length)
	for i := range out {
		n, err := rand.Int(rand.Reader, limit)
		if err != nil {
			return "", fmt.Errorf("generate password: %w", err)
		}
		out[i] = generatedPasswordAlphabet[n.Int64()]
	}
	return string(out), nil
}
