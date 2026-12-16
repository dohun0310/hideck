package qdc507

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
)

const PackagedADBPath = "/usr/libexec/hideck/adb"

// FindADB prefers our optional OpenWrt package without replacing system adb.
// A broken private installation is an error, not permission to select another ADB.
func FindADB() (string, error) { return findADB(exec.LookPath, os.Lstat) }

func findADB(lookup func(string) (string, error), lstat func(string) (fs.FileInfo, error)) (string, error) {
	_, statErr := lstat(PackagedADBPath)
	if statErr == nil {
		path, err := lookup(PackagedADBPath)
		if err != nil {
			return "", fmt.Errorf("HiDeck bundled ADB unavailable: %w", err)
		}
		return path, nil
	}
	if !errors.Is(statErr, fs.ErrNotExist) {
		return "", fmt.Errorf("failed to check HiDeck bundled ADB: %w", statErr)
	}
	path, err := lookup("adb")
	if err != nil {
		return "", fmt.Errorf("ADB not found; install Android platform-tools (on OpenWrt, install hideck-adb): %w", err)
	}
	return path, nil
}
