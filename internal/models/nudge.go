package models

import (
	"time"
)

// NudgeType represents the category of behavioral nudge
type NudgeType string

const (
	NudgeCommitment   NudgeType = "commitment"
	NudgeFriction     NudgeType = "friction"
	NudgeSocialProof  NudgeType = "social_proof"
	NudgeFeedback     NudgeType = "feedback"
)

// NudgeCampaign represents a behavioral nudge definition
type NudgeCampaign struct {
	ID               uint         `json:"id" gorm:"primarykey"`
	CreatedAt        time.Time    `json:"created_at"`
	UpdatedAt        time.Time    `json:"updated_at"`
	Name             string       `json:"name"`
	Type             NudgeType    `json:"type"`
	Title            string       `json:"title"`
	Message          string       `json:"message" gorm:"type:text"`
	TriggerCondition string       `json:"trigger_condition"` // e.g., "failed_phishing_test", "password_expiring"
	DeliveryChannel  string       `json:"delivery_channel"`  // in-app, email, slack
	Active           bool         `json:"active"`
	Frequency        string       `json:"frequency"`         // once, daily, weekly
	StartDate        *time.Time   `json:"start_date,omitempty"`
	EndDate          *time.Time   `json:"end_date,omitempty"`
	TargetRole       string       `json:"target_role"`       // all, admin, user
	Events           []NudgeEvent `json:"events,omitempty" gorm:"foreignKey:CampaignID"`
}

// NudgeEvent tracks individual nudge deliveries
type NudgeEvent struct {
	ID             uint       `json:"id" gorm:"primarykey"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	CampaignID     uint       `json:"campaign_id"`
	UserID         uint       `json:"user_id"`
	User           User       `json:"user,omitempty" gorm:"foreignKey:UserID"`
	DeliveredAt    time.Time  `json:"delivered_at"`
	AcknowledgedAt *time.Time `json:"acknowledged_at,omitempty"`
	Channel        string     `json:"channel"`
	Status         string     `json:"status"` // delivered, acknowledged, dismissed, failed
	Context        string     `json:"context" gorm:"type:text"` // JSON context
}

// UserBehavior tracks user security behavior analytics
type UserBehavior struct {
	ID                   uint      `json:"id" gorm:"primarykey"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
	UserID               uint      `json:"user_id" gorm:"uniqueIndex"`
	User                 User      `json:"user,omitempty" gorm:"foreignKey:UserID"`
	SecurityScore        int       `json:"security_score"`        // 0-100
	PhishingTestsTaken   int       `json:"phishing_tests_taken"`
	PhishingTestsPassed  int       `json:"phishing_tests_passed"`
	TrainingCompleted    int       `json:"training_completed"`
	PolicyAckCount       int       `json:"policy_ack_count"`
	LastActivityAt       time.Time `json:"last_activity_at"`
	RiskyActionsCount    int       `json:"risky_actions_count"`
	PositiveActionsCount int       `json:"positive_actions_count"`
	Department           string    `json:"department"`
}

// Commitment represents a user security pledge or commitment
type Commitment struct {
	ID          uint       `json:"id" gorm:"primarykey"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	UserID      uint       `json:"user_id"`
	User        User       `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Type        string     `json:"type"`        // security_pledge, update_schedule, training_goal
	Title       string     `json:"title"`
	Description string     `json:"description"`
	CommittedAt time.Time  `json:"committed_at"`
	Deadline    *time.Time `json:"deadline,omitempty"`
	Status      string     `json:"status"`      // active, completed, expired
	RemindedAt  *time.Time `json:"reminded_at,omitempty"`
}

// BehaviorAction tracks individual security-related user actions
type BehaviorAction struct {
	ID          uint      `json:"id" gorm:"primarykey"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	UserID      uint      `json:"user_id"`
	ActionType  string    `json:"action_type"` // phishing_reported, mfa_enabled, password_changed, etc.
	RiskLevel   string    `json:"risk_level"`  // positive, neutral, negative
	Description string    `json:"description"`
	OccurredAt  time.Time `json:"occurred_at"`
}
