package service

import (
	"fmt"
	"time"

	"github.com/digitalinspect/cyber-nudge-plus/internal/db"
	"github.com/digitalinspect/cyber-nudge-plus/internal/models"
)

// NISTService handles NIST CSF 2.0 operations
type NISTService struct{}

func NewNISTService() *NISTService {
	return &NISTService{}
}

// Categories
func (s *NISTService) GetCategories() []models.NISTCategory {
	var categories []models.NISTCategory
	db.DB.Preload("Controls").Find(&categories)
	return categories
}

func (s *NISTService) GetCategoryByCode(code string) (models.NISTCategory, error) {
	var category models.NISTCategory
	if err := db.DB.Preload("Controls").Where("code = ?", code).First(&category).Error; err != nil {
		return category, err
	}
	return category, nil
}

// Controls
func (s *NISTService) GetControls() []models.Control {
	var controls []models.Control
	db.DB.Find(&controls)
	return controls
}

func (s *NISTService) GetControlByID(id uint) (models.Control, error) {
	var control models.Control
	if err := db.DB.First(&control, id).Error; err != nil {
		return control, err
	}
	return control, nil
}

func (s *NISTService) UpdateControl(control models.Control) error {
	return db.DB.Save(&control).Error
}

func (s *NISTService) GetControlsByFunction(fn models.NISTFunction) []models.Control {
	var controls []models.Control
	db.DB.Joins("JOIN nist_categories ON nist_categories.id = controls.category_id").
		Where("nist_categories.function = ?", fn).
		Find(&controls)
	return controls
}

func (s *NISTService) GetComplianceScore() map[string]interface{} {
	var controls []models.Control
	db.DB.Find(&controls)

	total := len(controls)
	if total == 0 {
		return map[string]interface{}{
			"overall_score":  0,
			"total_controls": 0,
			"implemented":    0,
			"partial":        0,
			"not_started":    0,
		}
	}

	implemented := 0
	partial := 0
	notStarted := 0
	maturitySum := 0

	for _, c := range controls {
		maturitySum += c.MaturityScore
		switch c.Implementation {
		case "Implemented":
			implemented++
		case "Partially Implemented":
			partial++
		case "Not Started":
			notStarted++
		}
	}

	overallScore := float64(maturitySum) / float64(total*5) * 100

	return map[string]interface{}{
		"overall_score":  fmt.Sprintf("%.1f", overallScore),
		"total_controls": total,
		"implemented":    implemented,
		"partial":        partial,
		"not_started":    notStarted,
	}
}

func (s *NISTService) GetFunctionScores() []map[string]interface{} {
	var categories []models.NISTCategory
	db.DB.Preload("Controls").Find(&categories)

	functionMap := make(map[models.NISTFunction][]models.Control)
	for _, cat := range categories {
		functionMap[cat.Function] = append(functionMap[cat.Function], cat.Controls...)
	}

	var results []map[string]interface{}
	for _, fn := range []models.NISTFunction{
		models.FunctionGovern, models.FunctionIdentify, models.FunctionProtect,
		models.FunctionDetect, models.FunctionRespond, models.FunctionRecover,
	} {
		controls := functionMap[fn]
		total := len(controls)
		if total == 0 {
			results = append(results, map[string]interface{}{
				"function": fn,
				"score":    0,
				"total":    0,
			})
			continue
		}
		maturitySum := 0
		for _, c := range controls {
			maturitySum += c.MaturityScore
		}
		score := float64(maturitySum) / float64(total*5) * 100
		results = append(results, map[string]interface{}{
			"function": fn,
			"score":    fmt.Sprintf("%.1f", score),
			"total":    total,
		})
	}
	return results
}

// Framework Mapping & Gap Analysis
func (s *NISTService) GetFrameworkMappings(framework string) []models.FrameworkMapping {
	var mappings []models.FrameworkMapping
	if framework != "" {
		db.DB.Where("framework = ?", framework).Find(&mappings)
	} else {
		db.DB.Find(&mappings)
	}
	return mappings
}

func (s *NISTService) GetFrameworkScores() []map[string]interface{} {
	frameworks := []string{"ISO 27001", "CIS Controls"}
	var results []map[string]interface{}

	for _, fw := range frameworks {
		var mappings []models.FrameworkMapping
		db.DB.Where("framework = ?", fw).Find(&mappings)

		if len(mappings) == 0 {
			results = append(results, map[string]interface{}{
				"framework": fw,
				"score":     "0.0",
				"mapped":    0,
				"gaps":      0,
			})
			continue
		}

		maturitySum := 0
		gapCount := 0
		for _, m := range mappings {
			var control models.Control
			if err := db.DB.First(&control, m.ControlID).Error; err == nil {
				maturitySum += control.MaturityScore
				if control.Implementation == "Not Started" || control.MaturityScore < 2 {
					gapCount++
				}
			}
		}

		score := float64(maturitySum) / float64(len(mappings)*5) * 100
		results = append(results, map[string]interface{}{
			"framework": fw,
			"score":     fmt.Sprintf("%.1f", score),
			"mapped":    len(mappings),
			"gaps":      gapCount,
		})
	}
	return results
}

func (s *NISTService) GetGapAnalysis() map[string]interface{} {
	var controls []models.Control
	db.DB.Find(&controls)

	var gaps []map[string]interface{}
	for _, c := range controls {
		if c.Implementation == "Not Started" || c.MaturityScore < 2 {
			var mappings []models.FrameworkMapping
			db.DB.Where("control_id = ?", c.ID).Find(&mappings)
			frameworks := []string{}
			for _, m := range mappings {
				frameworks = append(frameworks, fmt.Sprintf("%s (%s)", m.Framework, m.FrameworkControl))
			}
			gaps = append(gaps, map[string]interface{}{
				"control_id":   c.ID,
				"control_code": c.Code,
				"control_name": c.Name,
				"maturity":     c.MaturityScore,
				"status":       c.Implementation,
				"frameworks":   frameworks,
			})
		}
	}

	return map[string]interface{}{
		"total_gaps": len(gaps),
		"gaps":       gaps,
	}
}

// Policies
func (s *NISTService) GetPolicies() []models.Policy {
	var policies []models.Policy
	db.DB.Find(&policies)
	return policies
}

func (s *NISTService) GetPolicyByID(id uint) (models.Policy, error) {
	var policy models.Policy
	if err := db.DB.Preload("Acknowledgments").First(&policy, id).Error; err != nil {
		return policy, err
	}
	return policy, nil
}

func (s *NISTService) CreatePolicy(policy models.Policy) error {
	return db.DB.Create(&policy).Error
}

func (s *NISTService) UpdatePolicy(policy models.Policy, changedBy uint) error {
	var existing models.Policy
	if err := db.DB.First(&existing, policy.ID).Error; err != nil {
		return err
	}

	// Save version history if content changed
	if existing.Content != policy.Content || existing.Version != policy.Version {
		version := models.PolicyVersion{
			PolicyID:    policy.ID,
			Version:     existing.Version,
			Content:     existing.Content,
			ChangedByID: &changedBy,
			ChangeNote:  "Policy updated",
		}
		db.DB.Create(&version)
	}

	return db.DB.Save(&policy).Error
}

func (s *NISTService) IsPolicyAcknowledgedByUser(policyID uint, userID uint) bool {
	var count int64
	db.DB.Model(&models.PolicyAcknowledgment{}).Where("policy_id = ? AND user_id = ?", policyID, userID).Count(&count)
	return count > 0
}

func (s *NISTService) AcknowledgePolicy(policyID uint, userID uint) error {
	ack := models.PolicyAcknowledgment{
		PolicyID:       policyID,
		UserID:         userID,
		AcknowledgedAt: db.DB.NowFunc(),
	}
	return db.DB.Create(&ack).Error
}

func (s *NISTService) GetPolicyAcknowledgmentStats(policyID uint) map[string]interface{} {
	var totalUsers int64
	db.DB.Model(&models.User{}).Count(&totalUsers)

	var ackCount int64
	db.DB.Model(&models.PolicyAcknowledgment{}).Where("policy_id = ?", policyID).Count(&ackCount)

	percentage := float64(0)
	if totalUsers > 0 {
		percentage = float64(ackCount) / float64(totalUsers) * 100
	}

	return map[string]interface{}{
		"total_users":  totalUsers,
		"acknowledged": ackCount,
		"percentage":   fmt.Sprintf("%.1f", percentage),
	}
}

func (s *NISTService) GetPolicyVersions(policyID uint) []models.PolicyVersion {
	var versions []models.PolicyVersion
	db.DB.Where("policy_id = ?", policyID).Order("created_at DESC").Find(&versions)
	return versions
}

func (s *NISTService) GetPolicyReviewReminders() []models.Policy {
	var policies []models.Policy
	// Policies with review date within next 30 days or past due
	thirtyDaysFromNow := time.Now().AddDate(0, 0, 30)
	db.DB.Where("review_date <= ? AND status = ?", thirtyDaysFromNow, "Active").Find(&policies)
	return policies
}

// Incidents
func (s *NISTService) GetIncidents() []models.Incident {
	var incidents []models.Incident
	db.DB.Find(&incidents)
	return incidents
}

func (s *NISTService) GetIncidentByID(id uint) (models.Incident, error) {
	var incident models.Incident
	if err := db.DB.First(&incident, id).Error; err != nil {
		return incident, err
	}
	return incident, nil
}

func (s *NISTService) CreateIncident(incident models.Incident) error {
	return db.DB.Create(&incident).Error
}

func (s *NISTService) UpdateIncident(incident models.Incident) error {
	return db.DB.Save(&incident).Error
}

// Backups
func (s *NISTService) GetBackups() []models.Backup {
	var backups []models.Backup
	db.DB.Find(&backups)
	return backups
}

func (s *NISTService) GetBackupByID(id uint) (models.Backup, error) {
	var backup models.Backup
	if err := db.DB.First(&backup, id).Error; err != nil {
		return backup, err
	}
	return backup, nil
}

func (s *NISTService) CreateBackup(backup models.Backup) error {
	return db.DB.Create(&backup).Error
}

func (s *NISTService) UpdateBackup(backup models.Backup) error {
	return db.DB.Save(&backup).Error
}
