package service

import (
	"time"

	"github.com/digitalinspect/cyber-nudge-plus/internal/db"
	"github.com/digitalinspect/cyber-nudge-plus/internal/models"
)

type ReportService struct{}

func NewReportService() *ReportService {
	return &ReportService{}
}

func (s *ReportService) GenerateComplianceReport() map[string]interface{} {
	nistService := NewNISTService()
	compliance := nistService.GetComplianceScore()
	functionScores := nistService.GetFunctionScores()
	gapAnalysis := nistService.GetGapAnalysis()
	frameworkScores := nistService.GetFrameworkScores()

	var policies []models.Policy
	db.DB.Find(&policies)
	var activePolicies int64
	db.DB.Model(&models.Policy{}).Where("status = ?", "Active").Count(&activePolicies)

	var incidentCount int64
	db.DB.Model(&models.Incident{}).Count(&incidentCount)
	var openIncidents int64
	db.DB.Model(&models.Incident{}).Where("status IN ?", []string{"Open", "Investigating"}).Count(&openIncidents)

	return map[string]interface{}{
		"generated_at":      time.Now(),
		"report_type":       "Compliance & Governance",
		"nist_compliance":   compliance,
		"function_scores":   functionScores,
		"framework_scores":  frameworkScores,
		"gap_analysis":      gapAnalysis,
		"active_policies":   activePolicies,
		"total_policies":    len(policies),
		"total_incidents":   incidentCount,
		"open_incidents":    openIncidents,
	}
}

func (s *ReportService) GenerateRiskReport() map[string]interface{} {
	var assessments []models.RiskAssessment
	db.DB.Preload("Asset").Find(&assessments)

	criticalCount := 0
	highCount := 0
	mediumCount := 0
	lowCount := 0

	for _, a := range assessments {
		switch a.RiskLevel {
		case "Critical":
			criticalCount++
		case "High":
			highCount++
		case "Medium":
			mediumCount++
		case "Low":
			lowCount++
		}
	}

	var assets []models.Asset
	db.DB.Find(&assets)

	return map[string]interface{}{
		"generated_at":      time.Now(),
		"report_type":       "Risk Assessment",
		"total_assessments": len(assessments),
		"total_assets":      len(assets),
		"risk_distribution": map[string]int{
			"critical": criticalCount,
			"high":     highCount,
			"medium":   mediumCount,
			"low":      lowCount,
		},
		"assessments": assessments,
	}
}

func (s *ReportService) GenerateBehaviorReport() map[string]interface{} {
	var behaviors []models.UserBehavior
	db.DB.Preload("User").Find(&behaviors)

	totalScore := 0
	bestPerformer := ""
	bestScore := -1
	atRiskUsers := []map[string]interface{}{}

	for _, b := range behaviors {
		totalScore += b.SecurityScore
		if b.SecurityScore > bestScore {
			bestScore = b.SecurityScore
			bestPerformer = b.User.Username
		}
		if b.SecurityScore < 40 {
			atRiskUsers = append(atRiskUsers, map[string]interface{}{
				"user":     b.User.Username,
				"score":    b.SecurityScore,
				"department": b.Department,
			})
		}
	}

	avgScore := 0
	if len(behaviors) > 0 {
		avgScore = totalScore / len(behaviors)
	}

	return map[string]interface{}{
		"generated_at":     time.Now(),
		"report_type":      "User Behavior Analytics",
		"total_users":      len(behaviors),
		"average_score":    avgScore,
		"best_performer":   bestPerformer,
		"best_score":       bestScore,
		"at_risk_users":    atRiskUsers,
		"behaviors":        behaviors,
	}
}

func (s *ReportService) GenerateExecutiveSummary() map[string]interface{} {
	compliance := s.GenerateComplianceReport()
	risk := s.GenerateRiskReport()
	behavior := s.GenerateBehaviorReport()

	overallRisk := "Low"
	if risk["risk_distribution"].(map[string]int)["critical"] > 0 {
		overallRisk = "Critical"
	} else if risk["risk_distribution"].(map[string]int)["high"] > 0 {
		overallRisk = "High"
	} else if risk["risk_distribution"].(map[string]int)["medium"] > 0 {
		overallRisk = "Medium"
	}

	return map[string]interface{}{
		"generated_at":      time.Now(),
		"report_type":       "Executive Summary",
		"overall_risk":      overallRisk,
		"compliance_score":  compliance["nist_compliance"].(map[string]interface{})["overall_score"],
		"open_incidents":    compliance["open_incidents"],
		"active_policies":   compliance["active_policies"],
		"total_gaps":        compliance["gap_analysis"].(map[string]interface{})["total_gaps"],
		"avg_behavior_score": behavior["average_score"],
		"sections": []map[string]interface{}{
			{"title": "Compliance", "data": compliance},
			{"title": "Risk", "data": risk},
			{"title": "Behavior", "data": behavior},
		},
	}
}
