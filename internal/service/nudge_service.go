package service

import (
	"fmt"
	"time"

	"github.com/digitalinspect/cyber-nudge-plus/internal/db"
	"github.com/digitalinspect/cyber-nudge-plus/internal/models"
)

// NudgeService handles cyber nudge operations
type NudgeService struct{}

func NewNudgeService() *NudgeService {
	return &NudgeService{}
}

// Campaigns
func (s *NudgeService) GetCampaigns() []models.NudgeCampaign {
	var campaigns []models.NudgeCampaign
	db.DB.Find(&campaigns)
	return campaigns
}

func (s *NudgeService) GetCampaignByID(id uint) (models.NudgeCampaign, error) {
	var campaign models.NudgeCampaign
	if err := db.DB.Preload("Events").First(&campaign, id).Error; err != nil {
		return campaign, err
	}
	return campaign, nil
}

func (s *NudgeService) CreateCampaign(campaign models.NudgeCampaign) error {
	return db.DB.Create(&campaign).Error
}

func (s *NudgeService) UpdateCampaign(campaign models.NudgeCampaign) error {
	return db.DB.Save(&campaign).Error
}

// Events
func (s *NudgeService) DeliverNudge(campaignID uint, userID uint, channel string, context string) error {
	event := models.NudgeEvent{
		CampaignID:  campaignID,
		UserID:      userID,
		DeliveredAt: time.Now(),
		Channel:     channel,
		Status:      "delivered",
		Context:     context,
	}
	return db.DB.Create(&event).Error
}

func (s *NudgeService) AcknowledgeNudge(eventID uint) error {
	var event models.NudgeEvent
	if err := db.DB.First(&event, eventID).Error; err != nil {
		return err
	}
	now := time.Now()
	event.AcknowledgedAt = &now
	event.Status = "acknowledged"
	return db.DB.Save(&event).Error
}

func (s *NudgeService) GetNudgeEvents(userID uint) []models.NudgeEvent {
	var events []models.NudgeEvent
	db.DB.Where("user_id = ?", userID).Order("delivered_at DESC").Find(&events)
	return events
}

// User Behavior
func (s *NudgeService) GetUserBehaviors() []models.UserBehavior {
	var behaviors []models.UserBehavior
	db.DB.Preload("User").Find(&behaviors)
	return behaviors
}

func (s *NudgeService) GetUserBehaviorByUserID(userID uint) (models.UserBehavior, error) {
	var behavior models.UserBehavior
	if err := db.DB.Preload("User").Where("user_id = ?", userID).First(&behavior).Error; err != nil {
		return behavior, err
	}
	return behavior, nil
}

func (s *NudgeService) RecordBehaviorAction(action models.BehaviorAction) error {
	if err := db.DB.Create(&action).Error; err != nil {
		return err
	}
	return s.recalculateUserScore(action.UserID)
}

func (s *NudgeService) recalculateUserScore(userID uint) error {
	var behavior models.UserBehavior
	result := db.DB.Where("user_id = ?", userID).First(&behavior)

	var positiveCount, negativeCount int64
	db.DB.Model(&models.BehaviorAction{}).Where("user_id = ? AND risk_level = ?", userID, "positive").Count(&positiveCount)
	db.DB.Model(&models.BehaviorAction{}).Where("user_id = ? AND risk_level = ?", userID, "negative").Count(&negativeCount)

	score := 50
	score += int(positiveCount) * 5
	score -= int(negativeCount) * 10
	if score > 100 {
		score = 100
	}
	if score < 0 {
		score = 0
	}

	if result.Error != nil {
		// Create new behavior record
		behavior = models.UserBehavior{
			UserID:               userID,
			SecurityScore:        score,
			PositiveActionsCount: int(positiveCount),
			RiskyActionsCount:    int(negativeCount),
			LastActivityAt:       time.Now(),
		}
		return db.DB.Create(&behavior).Error
	}

	behavior.SecurityScore = score
	behavior.PositiveActionsCount = int(positiveCount)
	behavior.RiskyActionsCount = int(negativeCount)
	behavior.LastActivityAt = time.Now()
	return db.DB.Save(&behavior).Error
}

// Commitments
func (s *NudgeService) GetCommitments() []models.Commitment {
	var commitments []models.Commitment
	db.DB.Preload("User").Find(&commitments)
	return commitments
}

func (s *NudgeService) GetCommitmentsByUserID(userID uint) []models.Commitment {
	var commitments []models.Commitment
	db.DB.Where("user_id = ?", userID).Find(&commitments)
	return commitments
}

func (s *NudgeService) CreateCommitment(commitment models.Commitment) error {
	commitment.CommittedAt = time.Now()
	commitment.Status = "active"
	return db.DB.Create(&commitment).Error
}

func (s *NudgeService) CompleteCommitment(id uint) error {
	var commitment models.Commitment
	if err := db.DB.First(&commitment, id).Error; err != nil {
		return err
	}
	commitment.Status = "completed"
	return db.DB.Save(&commitment).Error
}

// Trigger nudges based on conditions
func (s *NudgeService) TriggerNudges(condition string, userID uint) []map[string]interface{} {
	var campaigns []models.NudgeCampaign
	db.DB.Where("trigger_condition = ? AND active = ?", condition, true).Find(&campaigns)

	var delivered []map[string]interface{}
	for _, c := range campaigns {
		if c.TargetRole != "all" {
			var user models.User
			if err := db.DB.First(&user, userID).Error; err != nil {
				continue
			}
			if user.Role != c.TargetRole {
				continue
			}
		}
		err := s.DeliverNudge(c.ID, userID, c.DeliveryChannel, fmt.Sprintf(`{"trigger":"%s"}`, condition))
		if err == nil {
			delivered = append(delivered, map[string]interface{}{
				"campaign_id": c.ID,
				"title":       c.Title,
				"message":     c.Message,
				"channel":     c.DeliveryChannel,
				"type":        c.Type,
			})
		}
	}
	return delivered
}
