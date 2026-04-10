package models

import (
	"time"
)

// ClientDevice represents a registered client endpoint
type ClientDevice struct {
	ID                uint      `json:"id" gorm:"primarykey"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	DeviceID          string    `json:"device_id" gorm:"uniqueIndex"`
	Hostname          string    `json:"hostname"`
	UserID            uint      `json:"user_id"`
	User              User      `json:"user,omitempty" gorm:"foreignKey:UserID"`
	OS                string    `json:"os"`
	OSVersion         string    `json:"os_version"`
	ClientVersion     string    `json:"client_version"`
	LastSeenAt        time.Time `json:"last_seen_at"`
	Status            string    `json:"status"` // active, inactive, quarantined
	IPAddress         string    `json:"ip_address"`
	MFAEnabled        bool      `json:"mfa_enabled"`
	ScreenLockEnabled bool      `json:"screen_lock_enabled"`
	DiskEncrypted     bool      `json:"disk_encrypted"`
	AntivirusActive   bool      `json:"antivirus_active"`
	FirewallActive    bool      `json:"firewall_active"`
}

// ClientLog represents a log entry sent from a client device
type ClientLog struct {
	ID        uint         `json:"id" gorm:"primarykey"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
	DeviceID  string       `json:"device_id"`
	Device    ClientDevice `json:"device,omitempty" gorm:"foreignKey:DeviceID;references:DeviceID"`
	UserID    uint         `json:"user_id"`
	Level     string       `json:"level"` // info, warning, error, critical
	Category  string       `json:"category"` // system, security, network, application
	Message   string       `json:"message" gorm:"type:text"`
	Source    string       `json:"source"`
	EventID   string       `json:"event_id,omitempty"`
	Timestamp time.Time    `json:"timestamp"`
	RawData   string       `json:"raw_data,omitempty" gorm:"type:text"`
}

// ClientNudgeEvent represents a nudge interaction recorded on a client device
type ClientNudgeEvent struct {
	ID            uint      `json:"id" gorm:"primarykey"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	DeviceID      string    `json:"device_id"`
	UserID        uint      `json:"user_id"`
	CampaignID    uint      `json:"campaign_id,omitempty"`
	NudgeType     string    `json:"nudge_type"`
	Action        string    `json:"action"` // shown, acknowledged, dismissed, acted_upon
	Context       string    `json:"context,omitempty" gorm:"type:text"`
	ClientContext string    `json:"client_context,omitempty" gorm:"type:text"` // JSON of client-side context
	Timestamp     time.Time `json:"timestamp"`
}

// ClientHeartbeatPayload is the incoming data from client heartbeat
type ClientHeartbeatPayload struct {
	DeviceID          string `json:"device_id"`
	Hostname          string `json:"hostname"`
	OS                string `json:"os"`
	OSVersion         string `json:"os_version"`
	ClientVersion     string `json:"client_version"`
	MFAEnabled        bool   `json:"mfa_enabled"`
	ScreenLockEnabled bool   `json:"screen_lock_enabled"`
	DiskEncrypted     bool   `json:"disk_encrypted"`
	AntivirusActive   bool   `json:"antivirus_active"`
	FirewallActive    bool   `json:"firewall_active"`
}
