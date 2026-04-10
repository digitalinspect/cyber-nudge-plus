//go:build !windows && !darwin && !linux
// +build !windows,!darwin,!linux

package collector

import (
	"os"
)

func osHostname() (string, error) {
	return os.Hostname()
}

func collectOSVersion() string {
	return "unknown"
}

func checkMFA() bool {
	return false
}

func checkScreenLock() bool {
	return false
}

func checkDiskEncryption() bool {
	return false
}

func checkAntivirus() bool {
	return false
}

func checkFirewall() bool {
	return false
}
