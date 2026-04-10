package service

import (
	"fmt"
	"time"

	"github.com/go-co-op/gocron/v2"
	"github.com/digitalinspect/cyber-nudge-plus/internal/db"
	"github.com/digitalinspect/cyber-nudge-plus/internal/models"
)

type SchedulerService struct {
	scheduler gocron.Scheduler
	email     *EmailService
	integration *IntegrationService
}

func NewSchedulerService(email *EmailService, integration *IntegrationService) (*SchedulerService, error) {
	s, err := gocron.NewScheduler()
	if err != nil {
		return nil, err
	}

	return &SchedulerService{
		scheduler:   s,
		email:       email,
		integration: integration,
	}, nil
}

func (s *SchedulerService) Start() {
	// Daily backup verification reminder (9 AM)
	s.scheduler.NewJob(
		gocron.DailyJob(1, gocron.NewAtTimes(gocron.NewAtTime(9, 0, 0))),
		gocron.NewTask(s.checkBackups),
	)

	// Daily policy review reminder (9:30 AM)
	s.scheduler.NewJob(
		gocron.DailyJob(1, gocron.NewAtTimes(gocron.NewAtTime(9, 30, 0))),
		gocron.NewTask(s.checkPolicyReviews),
	)

	// Weekly risk recalculation (Mondays 8 AM)
	s.scheduler.NewJob(
		gocron.WeeklyJob(1, gocron.NewWeekdays(time.Monday), gocron.NewAtTimes(gocron.NewAtTime(8, 0, 0))),
		gocron.NewTask(s.weeklyRiskRecalc),
	)

	// Weekly compliance report generation and notification (Fridays 5 PM)
	s.scheduler.NewJob(
		gocron.WeeklyJob(1, gocron.NewWeekdays(time.Friday), gocron.NewAtTimes(gocron.NewAtTime(17, 0, 0))),
		gocron.NewTask(s.weeklyComplianceReport),
	)

	s.scheduler.Start()
	fmt.Println("Automation scheduler started")
}

func (s *SchedulerService) Stop() {
	s.scheduler.Shutdown()
}

func (s *SchedulerService) checkBackups() {
	var backups []models.Backup
	db.DB.Where("status != ? OR last_verified_at < ?", "Healthy", time.Now().AddDate(0, 0, -7)).Find(&backups)
	if len(backups) == 0 {
		return
	}

	msg := fmt.Sprintf("*Backup Alert*\n%d backup(s) require attention:\n", len(backups))
	for _, b := range backups {
		msg += fmt.Sprintf("• %s (%s)\n", b.Name, b.Status)
	}
	s.integration.SendSlackMessage(msg)
}

func (s *SchedulerService) checkPolicyReviews() {
	nistService := NewNISTService()
	policies := nistService.GetPolicyReviewReminders()
	if len(policies) == 0 {
		return
	}

	for _, p := range policies {
		s.integration.SendSlackMessage(fmt.Sprintf("*Policy Review Reminder*\nPolicy '%s' is due for review.", p.Title))
	}
}

func (s *SchedulerService) weeklyRiskRecalc() {
	NewRiskService().RecalculateRiskScores()
	s.integration.SendSlackMessage("*Weekly Automation*\nRisk scores have been recalculated based on latest assessments.")
}

func (s *SchedulerService) weeklyComplianceReport() {
	rs := NewReportService()
	report := rs.GenerateComplianceReport()
	gapCount := report["gap_analysis"].(map[string]interface{})["total_gaps"]
	score := report["nist_compliance"].(map[string]interface{})["overall_score"]

	msg := fmt.Sprintf("*Weekly Compliance Report*\n• NIST Score: %s%%\n• Gaps: %v\n• Open Incidents: %v",
		score, gapCount, report["open_incidents"])
	s.integration.SendSlackMessage(msg)
	s.integration.SendTeamsMessage("Weekly Compliance Report", msg)
}

func (s *SchedulerService) TriggerNudgeCampaigns() {
	// Find all active daily/weekly nudge campaigns and evaluate delivery
	var campaigns []models.NudgeCampaign
	db.DB.Where("active = ?", true).Find(&campaigns)

	for _, c := range campaigns {
		fmt.Printf("Evaluating nudge campaign: %s\n", c.Name)
		// In a full implementation, this would query user behavior and trigger deliveries
	}
}
