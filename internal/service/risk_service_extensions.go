package service

import (
	"fmt"
	"time"

	"github.com/digitalinspect/cyber-nudge-plus/internal/db"
	"github.com/digitalinspect/cyber-nudge-plus/internal/models"
)

// RiskAssessmentService handles risk assessment operations
type RiskAssessmentService struct{}

func NewRiskAssessmentService() *RiskAssessmentService {
	return &RiskAssessmentService{}
}

func (s *RiskAssessmentService) GetRiskAssessments() []models.RiskAssessment {
	var assessments []models.RiskAssessment
	db.DB.Preload("Asset").Preload("AssessedBy").Find(&assessments)
	return assessments
}

func (s *RiskAssessmentService) GetRiskAssessmentByID(id uint) (models.RiskAssessment, error) {
	var assessment models.RiskAssessment
	if err := db.DB.Preload("Asset").Preload("AssessedBy").First(&assessment, id).Error; err != nil {
		return assessment, err
	}
	return assessment, nil
}

func (s *RiskAssessmentService) CreateRiskAssessment(assessment models.RiskAssessment) error {
	assessment.RiskScore = assessment.Likelihood * assessment.Impact
	assessment.RiskLevel = s.calculateRiskLevel(assessment.RiskScore)
	assessment.AssessmentDate = time.Now()
	return db.DB.Create(&assessment).Error
}

func (s *RiskAssessmentService) UpdateRiskAssessment(assessment models.RiskAssessment) error {
	assessment.RiskScore = assessment.Likelihood * assessment.Impact
	assessment.RiskLevel = s.calculateRiskLevel(assessment.RiskScore)
	return db.DB.Save(&assessment).Error
}

func (s *RiskAssessmentService) calculateRiskLevel(score int) string {
	if score <= 4 {
		return "Low"
	}
	if score <= 9 {
		return "Medium"
	}
	if score <= 19 {
		return "High"
	}
	return "Critical"
}

func (s *RiskAssessmentService) GetRiskHeatMap() []map[string]interface{} {
	var assessments []models.RiskAssessment
	db.DB.Find(&assessments)

	var heatMap []map[string]interface{}
	for _, a := range assessments {
		heatMap = append(heatMap, map[string]interface{}{
			"id":         a.ID,
			"title":      a.Title,
			"likelihood": a.Likelihood,
			"impact":     a.Impact,
			"risk_score": a.RiskScore,
			"risk_level": a.RiskLevel,
			"status":     a.Status,
		})
	}
	return heatMap
}

// Extend RiskService dashboard stats
func (s *RiskService) GetExtendedDashboardStats() map[string]interface{} {
	baseStats := s.GetDashboardStats()

	var incidentCount int64
	db.DB.Model(&models.Incident{}).Count(&incidentCount)

	var openIncidents int64
	db.DB.Model(&models.Incident{}).Where("status IN ?", []string{"Open", "Investigating"}).Count(&openIncidents)

	var assessmentCount int64
	db.DB.Model(&models.RiskAssessment{}).Count(&assessmentCount)

	var policyCount int64
	db.DB.Model(&models.Policy{}).Where("status = ?", "Active").Count(&policyCount)

	var backupWarning int64
	db.DB.Model(&models.Backup{}).Where("status != ?", "Healthy").Count(&backupWarning)

	nistService := NewNISTService()
	compliance := nistService.GetComplianceScore()

	return map[string]interface{}{
		"risk_score":       baseStats.RiskScore,
		"critical_count":   baseStats.CriticalCount,
		"high_count":       baseStats.HighCount,
		"in_progress":      baseStats.InProgressCount,
		"resolved":         baseStats.ResolvedCount,
		"system_health":    baseStats.SystemHealth,
		"total_assets":     baseStats.TotalAssets,
		"active_devices":   baseStats.ActiveDevices,
		"total_incidents":  incidentCount,
		"open_incidents":   openIncidents,
		"assessments":      assessmentCount,
		"active_policies":  policyCount,
		"backup_alerts":    backupWarning,
		"compliance_score": compliance["overall_score"],
	}
}

func (s *RiskService) RecalculateRiskScores() {
	var assessments []models.RiskAssessment
	db.DB.Find(&assessments)
	for _, a := range assessments {
		a.RiskScore = a.Likelihood * a.Impact
		db.DB.Save(&a)
	}
	fmt.Println("Risk scores recalculated")
}
