package models

import (
	"time"
)

type Vulnerability struct {
	ID             uint      `json:"id" gorm:"primarykey"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	Severity       string    `json:"severity"` // Critical, High, Medium, Low
	Name           string    `json:"name"`
	CVE            string    `json:"cve"`
	AffectedSystem string    `json:"affected_system"`
	Status         string    `json:"status"` // Open, In Progress, Resolved
	Description    string    `json:"description"`
	Remediation    string    `json:"remediation"`
	BusinessImpact string    `json:"business_impact"`
}

type Asset struct {
	ID        uint      `json:"id" gorm:"primarykey"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`   // Server, Workstation, VM, Mobile
	OS        string    `json:"os"`     // Ubuntu, Windows, iOS, etc.
	Status    string    `json:"status"` // Secure, Vulnerable, In Review
}

type RiskScore struct {
	Score       int     `json:"score"` // 0-100
	Level       string  `json:"level"` // Low, Medium, High, Critical
	Trend       string  `json:"trend"` // Up, Down, Stable
	ChangeValue float64 `json:"change_value"`
}

type DashboardStats struct {
	RiskScore       RiskScore `json:"risk_score"`
	CriticalCount   int       `json:"critical_count"`
	HighCount       int       `json:"high_count"`
	InProgressCount int       `json:"in_progress_count"`
	ResolvedCount   int       `json:"resolved_count"`
	SystemHealth    float64   `json:"system_health"`
	TotalAssets     int       `json:"total_assets"`
	ActiveDevices   int       `json:"active_devices"`
}

type User struct {
	ID             uint   `gorm:"primaryKey" json:"id"`
	Username       string `gorm:"uniqueIndex" json:"username"`
	Password       string `json:"-"`
	Role           string `json:"role"` // admin, user
	Email          string `json:"email"`
	Department     string `json:"department"`
	OrganizationID *uint  `json:"organization_id,omitempty"`
	Organization   *Organization `json:"organization,omitempty" gorm:"foreignKey:OrganizationID"`
}

type NewsItem struct {
	Title       string    `json:"title"`
	Link        string    `json:"link"`
	Source      string    `json:"source"`
	PublishedAt time.Time `json:"published_at"`
	Description string    `json:"description"`
}

type CVEFeedItem struct {
	ID        string   `json:"id"`
	Details   string   `json:"details"`
	Published string   `json:"published"`
	Modified  string   `json:"modified"`
	Aliases   []string `json:"aliases"`
	Severity  string   `json:"severity"`
}

type CirclCVEItem struct {
	ID               string   `json:"id"`
	Details          string   `json:"details"`
	Published        string   `json:"published"`
	Modified         string   `json:"modified"`
	Aliases          []string `json:"aliases"`
	DatabaseSpecific struct {
		Severity string `json:"severity"`
	} `json:"database_specific"`
}
