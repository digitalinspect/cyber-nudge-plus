package models

import (
	"time"
)

// NIST CSF 2.0 Functions
type NISTFunction string

const (
	FunctionGovern  NISTFunction = "GOVERN"
	FunctionIdentify NISTFunction = "IDENTIFY"
	FunctionProtect  NISTFunction = "PROTECT"
	FunctionDetect   NISTFunction = "DETECT"
	FunctionRespond  NISTFunction = "RESPOND"
	FunctionRecover  NISTFunction = "RECOVER"
)

// Organization represents an SME profile
type Organization struct {
	ID           uint      `json:"id" gorm:"primarykey"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Name         string    `json:"name"`
	Industry     string    `json:"industry"`
	Size         string    `json:"size"` // Small, Medium, Large
	Location     string    `json:"location"`
	ContactEmail string    `json:"contact_email"`
	Users        []User    `json:"users,omitempty" gorm:"foreignKey:OrganizationID"`
}

// NISTCategory represents a NIST CSF 2.0 category within a function
type NISTCategory struct {
	ID          uint         `json:"id" gorm:"primarykey"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	Function    NISTFunction `json:"function"`
	Code        string       `json:"code" gorm:"uniqueIndex"` // e.g., GV.OC, ID.AM
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Controls    []Control    `json:"controls,omitempty" gorm:"foreignKey:CategoryID"`
}

// Control represents an individual security control mapped to NIST CSF 2.0
type Control struct {
	ID                uint       `json:"id" gorm:"primarykey"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	CategoryID        uint       `json:"category_id"`
	Code              string     `json:"code" gorm:"uniqueIndex"` // e.g., GV.OC-01
	Name              string     `json:"name"`
	Description       string     `json:"description"`
	Implementation    string     `json:"implementation"` // Not Started, Partially Implemented, Implemented, Exceeded
	Evidence          string     `json:"evidence"`
	ResponsibleUserID *uint      `json:"responsible_user_id,omitempty"`
	ReviewDate        *time.Time `json:"review_date,omitempty"`
	MaturityScore     int        `json:"maturity_score"` // 0-5
}

// RiskAssessment represents a formal risk evaluation record
type RiskAssessment struct {
	ID              uint      `json:"id" gorm:"primarykey"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	AssetID         *uint     `json:"asset_id,omitempty"`
	Asset           *Asset    `json:"asset,omitempty"`
	Threat          string    `json:"threat"`
	Vulnerability   string    `json:"vulnerability"`
	Likelihood      int       `json:"likelihood"`   // 1-5
	Impact          int       `json:"impact"`       // 1-5
	RiskScore       int       `json:"risk_score"`   // Calculated: likelihood * impact
	RiskLevel       string    `json:"risk_level"`   // Low, Medium, High, Critical
	MitigationPlan  string    `json:"mitigation_plan"`
	Status          string    `json:"status"`       // Open, Mitigated, Accepted, Transferred
	AssessedByID    uint      `json:"assessed_by_id"`
	AssessedBy      User      `json:"assessed_by,omitempty" gorm:"foreignKey:AssessedByID"`
	AssessmentDate  time.Time `json:"assessment_date"`
	ReviewDate      *time.Time `json:"review_date,omitempty"`
}

// Incident represents a security incident tracking record
type Incident struct {
	ID             uint       `json:"id" gorm:"primarykey"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	Severity       string     `json:"severity"`     // Low, Medium, High, Critical
	Status         string     `json:"status"`       // Open, Investigating, Contained, Resolved, Closed
	Category       string     `json:"category"`     // Malware, Phishing, Data Breach, Insider Threat, etc.
	DetectedAt     time.Time  `json:"detected_at"`
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
	AssignedToID   *uint      `json:"assigned_to_id,omitempty"`
	AssignedTo     *User      `json:"assigned_to,omitempty" gorm:"foreignKey:AssignedToID"`
	RootCause      string     `json:"root_cause"`
	LessonsLearned string     `json:"lessons_learned"`
	Remediation    string     `json:"remediation"`
}

// Policy represents a security policy or procedure
type Policy struct {
	ID              uint                   `json:"id" gorm:"primarykey"`
	CreatedAt       time.Time              `json:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at"`
	Title           string                 `json:"title"`
	Version         string                 `json:"version"`
	Content         string                 `json:"content" gorm:"type:text"`
	Category        string                 `json:"category"` // Access Control, Incident Response, etc.
	Status          string                 `json:"status"`   // Draft, Active, Archived
	EffectiveDate   *time.Time             `json:"effective_date,omitempty"`
	ReviewDate      *time.Time             `json:"review_date,omitempty"`
	OwnerID         *uint                  `json:"owner_id,omitempty"`
	Owner           *User                  `json:"owner,omitempty" gorm:"foreignKey:OwnerID"`
	Acknowledgments []PolicyAcknowledgment `json:"acknowledgments,omitempty" gorm:"foreignKey:PolicyID"`
}

// PolicyAcknowledgment tracks user acknowledgments of policies
type PolicyAcknowledgment struct {
	ID             uint      `json:"id" gorm:"primarykey"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	PolicyID       uint      `json:"policy_id"`
	UserID         uint      `json:"user_id"`
	AcknowledgedAt time.Time `json:"acknowledged_at"`
}

// Backup represents backup configuration and status
type Backup struct {
	ID               uint       `json:"id" gorm:"primarykey"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	Name             string     `json:"name"`
	AssetID          *uint      `json:"asset_id,omitempty"`
	Asset            *Asset     `json:"asset,omitempty"`
	Type             string     `json:"type"`           // Full, Incremental, Differential
	Frequency        string     `json:"frequency"`      // Hourly, Daily, Weekly
	LastVerifiedAt   *time.Time `json:"last_verified_at,omitempty"`
	LastSuccessfulAt *time.Time `json:"last_successful_at,omitempty"`
	Status           string     `json:"status"`         // Healthy, Warning, Failed
	RetentionDays    int        `json:"retention_days"`
	Location         string     `json:"location"`       // On-site, Cloud, Hybrid
}

// FrameworkMapping maps controls to multiple compliance frameworks
type FrameworkMapping struct {
	ID               uint      `json:"id" gorm:"primarykey"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
	ControlID        uint      `json:"control_id"`
	Framework        string    `json:"framework"`    // NIST CSF, ISO 27001, CIS Controls
	FrameworkControl string    `json:"framework_control"`
}

// PolicyVersion tracks historical versions of policies
type PolicyVersion struct {
	ID          uint      `json:"id" gorm:"primarykey"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	PolicyID    uint      `json:"policy_id"`
	Version     string    `json:"version"`
	Content     string    `json:"content" gorm:"type:text"`
	ChangedByID *uint     `json:"changed_by_id,omitempty"`
	ChangeNote  string    `json:"change_note"`
}

// AuditLog tracks security-relevant actions
type AuditLog struct {
	ID        uint      `json:"id" gorm:"primarykey"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	UserID    uint      `json:"user_id"`
	Username  string    `json:"username"`
	Action    string    `json:"action"`
	Resource  string    `json:"resource"`
	Details   string    `json:"details" gorm:"type:text"`
	IPAddress string    `json:"ip_address"`
	Timestamp time.Time `json:"timestamp"`
}
