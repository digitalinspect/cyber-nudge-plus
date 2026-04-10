//go:build darwin
// +build darwin

package collector

import (
	"os"
	"os/exec"
	"strings"
)

func osHostname() (string, error) {
	return os.Hostname()
}

func collectOSVersion() string {
	out, err := exec.Command("sw_vers", "-productVersion").Output()
	if err == nil {
		return "macOS " + strings.TrimSpace(string(out))
	}
	return "macOS-unknown"
}

func checkMFA() bool {
	// Check if FileVault is on (not MFA exactly, but proxy for security posture)
	out, err := exec.Command("fdesetup", "status").Output()
	if err == nil && strings.Contains(string(out), "On") {
		return true
	}
	return false
}

func checkScreenLock() bool {
	out, err := exec.Command("defaults", "read", "com.apple.screensaver", "askForPassword").Output()
	if err == nil && strings.TrimSpace(string(out)) == "1" {
		return true
	}
	return false
}

func checkDiskEncryption() bool {
	out, err := exec.Command("fdesetup", "status").Output()
	if err == nil && strings.Contains(string(out), "On") {
		return true
	}
	return false
}

func checkAntivirus() bool {
	// macOS has XProtect built-in; check if it exists
	_, err := os.Stat("/System/Library/CoreServices/XProtect.bundle")
	return err == nil
}

func checkFirewall() bool {
	out, err := exec.Command("defaults", "read", "/Library/Preferences/com.apple.alf", "globalstate").Output()
	if err == nil {
		v := strings.TrimSpace(string(out))
		return v == "1" || v == "2"
	}
	return false
}
