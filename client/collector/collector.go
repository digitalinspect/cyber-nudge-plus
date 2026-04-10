package collector

import (
	"runtime"
)

// SystemInfo holds basic system identification
type SystemInfo struct {
	Hostname      string `json:"hostname"`
	OS            string `json:"os"`
	OSVersion     string `json:"os_version"`
	Architecture  string `json:"architecture"`
	ClientVersion string `json:"client_version"`
}

// SecurityStatus holds nudge-relevant security posture
type SecurityStatus struct {
	MFAEnabled        bool `json:"mfa_enabled"`
	ScreenLockEnabled bool `json:"screen_lock_enabled"`
	DiskEncrypted     bool `json:"disk_encrypted"`
	AntivirusActive   bool `json:"antivirus_active"`
	FirewallActive    bool `json:"firewall_active"`
}

// LogEntry represents a single client-side log
type LogEntry struct {
	DeviceID  string `json:"device_id"`
	Level     string `json:"level"`
	Category  string `json:"category"`
	Message   string `json:"message"`
	Source    string `json:"source"`
	EventID   string `json:"event_id,omitempty"`
	Timestamp string `json:"timestamp"`
	RawData   string `json:"raw_data,omitempty"`
}

// NudgeEvent represents a client-side nudge interaction
type NudgeEvent struct {
	DeviceID      string `json:"device_id"`
	CampaignID    uint   `json:"campaign_id,omitempty"`
	NudgeType     string `json:"nudge_type"`
	Action        string `json:"action"`
	Context       string `json:"context,omitempty"`
	ClientContext string `json:"client_context,omitempty"`
	Timestamp     string `json:"timestamp"`
}

func CollectSystemInfo() SystemInfo {
	hostname, _ := osHostname()
	return SystemInfo{
		Hostname:      hostname,
		OS:            runtime.GOOS,
		OSVersion:     collectOSVersion(),
		Architecture:  runtime.GOARCH,
		ClientVersion: "1.0.0",
	}
}

func CollectSecurityStatus() SecurityStatus {
	return SecurityStatus{
		MFAEnabled:        checkMFA(),
		ScreenLockEnabled: checkScreenLock(),
		DiskEncrypted:     checkDiskEncryption(),
		AntivirusActive:   checkAntivirus(),
		FirewallActive:    checkFirewall(),
	}
}
