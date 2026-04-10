//go:build linux
// +build linux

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
	out, _ := exec.Command("uname", "-r").Output()
	v := strings.TrimSpace(string(out))
	if v == "" {
		return "linux-unknown"
	}
	return v
}

func checkMFA() bool {
	// Check for common MFA tools (yubikey, libpam-u2f, etc.)
	_, err1 := exec.LookPath("ykman")
	_, err2 := exec.LookPath("fido2-token")
	return err1 == nil || err2 == nil
}

func checkScreenLock() bool {
	// Check if screensaver/lock is configured via gsettings
	out, err := exec.Command("gsettings", "get", "org.gnome.desktop.screensaver", "lock-enabled").Output()
	if err == nil && strings.TrimSpace(string(out)) == "true" {
		return true
	}
	return false
}

func checkDiskEncryption() bool {
	out, err := exec.Command("lsblk", "-o", "TYPE,NAME,MOUNTPOINT,FSTYPE").Output()
	if err == nil && strings.Contains(string(out), "crypt") {
		return true
	}
	// Check for LUKS
	out, err = exec.Command("bash", "-c", "lsblk -f | grep -i luks").Output()
	return err == nil && len(out) > 0
}

func checkAntivirus() bool {
	// Check for common AV services
	_, err1 := exec.LookPath("clamscan")
	out, _ := exec.Command("systemctl", "is-active", "clamav-daemon").Output()
	return err1 == nil || strings.TrimSpace(string(out)) == "active"
}

func checkFirewall() bool {
	out, err := exec.Command("ufw", "status").Output()
	if err == nil && strings.Contains(string(out), "active") {
		return true
	}
	out, err = exec.Command("firewall-cmd", "--state").Output()
	return err == nil && strings.TrimSpace(string(out)) == "running"
}
