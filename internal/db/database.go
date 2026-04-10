package db

import (
	"log"

	"github.com/digitalinspect/cyber-nudge-plus/internal/models"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("cyber_risk.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	err = DB.AutoMigrate(
		&models.Organization{},
		&models.User{},
		&models.Asset{},
		&models.Vulnerability{},
		&models.NISTCategory{},
		&models.Control{},
		&models.RiskAssessment{},
		&models.Incident{},
		&models.Policy{},
		&models.PolicyAcknowledgment{},
		&models.Backup{},
		&models.FrameworkMapping{},
		&models.NudgeCampaign{},
		&models.NudgeEvent{},
		&models.UserBehavior{},
		&models.Commitment{},
		&models.BehaviorAction{},
		&models.PolicyVersion{},
		&models.AuditLog{},
		&models.ClientDevice{},
		&models.ClientLog{},
		&models.ClientNudgeEvent{},
	)
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	SeedDB()
	SeedAssets()
	SeedUsers()
	SeedNISTCategories()
	SeedNISTControls()
	SeedPolicies()
	SeedBackups()
	SeedNudgeCampaigns()
	SeedFrameworkMappings()
}

func SeedUsers() {
	// bcrypt hashed password for "password123"
	hash := "$2a$10$74vER63fLhgO16xlxsLNReZUEdaoary4NAkF3ZFpnKsxyA7XoDk0O"

	defaultUsers := []models.User{
		{Username: "admin", Password: hash, Role: "admin"},
		{Username: "analyst", Password: hash, Role: "user"},
	}

	for _, u := range defaultUsers {
		var existing models.User
		if err := DB.Where("username = ?", u.Username).First(&existing).Error; err != nil {
			// User doesn't exist, create it
			DB.Create(&u)
		} else {
			// User exists, ensure password is correct (for recovery/consistency)
			DB.Model(&existing).Update("password", hash)
		}
	}
}

func SeedAssets() {
	var count int64
	DB.Model(&models.Asset{}).Count(&count)
	if count > 0 {
		return
	}

	assets := []models.Asset{
		{Name: "PROD-WEB-01", Type: "Server", OS: "Ubuntu 22.04", Status: "Secure"},
		{Name: "AUTH-SVC-EU", Type: "Server", OS: "RHEL 8", Status: "Vulnerable"},
		{Name: "ANALYST-LT-01", Type: "Workstation", OS: "Windows 11", Status: "Secure"},
		{Name: "LEGACY-PORTAL", Type: "VM", OS: "CentOS 7", Status: "In Review"},
		{Name: "CEO-MOBILE", Type: "Mobile", OS: "iOS 17", Status: "Secure"},
	}

	for _, a := range assets {
		DB.Create(&a)
	}
}

func SeedDB() {
	var count int64
	DB.Model(&models.Vulnerability{}).Count(&count)
	if count > 0 {
		return
	}

	vulns := []models.Vulnerability{
		{
			Severity:       "Critical",
			Name:           "Log4Shell RCE",
			CVE:            "CVE-2021-44228",
			AffectedSystem: "PROD-WEB-01",
			Status:         "Open",
			Description:    "Remote code execution vulnerability in Log4j.",
			Remediation:    "Update to Log4j 2.17.1 or higher.",
			BusinessImpact: "Full system compromise possible.",
		},
		{
			Severity:       "High",
			Name:           "Broken Access Control",
			CVE:            "N/A",
			AffectedSystem: "AUTH-SVC-EU",
			Status:         "In Progress",
			Description:    "Admin endpoint accessible by non-admin users.",
			Remediation:    "Implement proper role-based access control checks.",
			BusinessImpact: "Unauthorized data modification.",
		},
		{
			Severity:       "Medium",
			Name:           "Outdated TLS Configuration",
			CVE:            "N/A",
			AffectedSystem: "LEGACY-PORTAL",
			Status:         "Open",
			Description:    "Server supports TLS 1.0/1.1.",
			Remediation:    "Disable weak protocols and cipher suites.",
			BusinessImpact: "Data interception risk.",
		},
		{
			Severity:       "Low",
			Name:           "Server Banner Exposure",
			CVE:            "N/A",
			AffectedSystem: "MARKETING-CMS",
			Status:         "Resolved",
			Description:    "Server reveals version information in headers.",
			Remediation:    "Configure server to suppress version headers.",
			BusinessImpact: "Information disclosure aiding reconnaissance.",
		},
	}

	for _, v := range vulns {
		DB.Create(&v)
	}
}
