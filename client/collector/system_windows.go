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
	out, err := exec.Command("cmd", "/c", "ver").Output()
	if err == nil {
		return "Windows " + strings.TrimSpace(string(out))
	}
	return "Windows-unknown"
}

func checkMFA() bool {
	// Check for Windows Hello or Smart Card
	out, err := exec.Command("powershell", "-Command", "Get-ItemProperty -Path 'HKLM:\\SOFTWARE\\Microsoft\\Windows\\CurrentVersion\\Authentication\\LogonUI' -Name 'LastLoggedOnUser'").Output()
	_ = out
	if err != nil {
		return false
	}
	// Simplified: check if smart card service exists
	out, err = exec.Command("sc", "query", "SCardSvr").Output()
	return err == nil && strings.Contains(string(out), "RUNNING")
}

func checkScreenLock() bool {
	out, err := exec.Command("powershell", "-Command", "(Get-ItemProperty -Path 'HKCU:\\Control Panel\\Desktop').ScreenSaveActive").Output()
	if err == nil && strings.TrimSpace(string(out)) == "1" {
		return true
	}
	return false
}

func checkDiskEncryption() bool {
	out, err := exec.Command("manage-bde", "-status", "C:").Output()
	if err == nil && strings.Contains(string(out), "Protection On") {
		return true
	}
	return false
}

func checkAntivirus() bool {
	out, err := exec.Command("powershell", "-Command", "Get-MpComputerStatus | Select RealTimeProtectionEnabled").Output()
	if err == nil && strings.Contains(string(out), "True") {
		return true
	}
	return false
}

func checkFirewall() bool {
	out, err := exec.Command("netsh", "advfirewall", "show", "currentprofile").Output()
	if err == nil && strings.Contains(string(out), "ON") {
		return true
	}
	return false
}
