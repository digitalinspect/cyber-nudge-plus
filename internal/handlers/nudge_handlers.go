package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/digitalinspect/cyber-nudge-plus/internal/models"
)

// Campaigns
func (h *Handler) GetNudgeCampaigns(c *gin.Context) {
	campaigns := h.nudgeService.GetCampaigns()
	c.JSON(http.StatusOK, campaigns)
}

func (h *Handler) GetNudgeCampaign(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	campaign, err := h.nudgeService.GetCampaignByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Campaign not found"})
		return
	}
	c.JSON(http.StatusOK, campaign)
}

func (h *Handler) CreateNudgeCampaign(c *gin.Context) {
	var campaign models.NudgeCampaign
	if err := c.ShouldBindJSON(&campaign); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	if err := h.nudgeService.CreateCampaign(campaign); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create campaign"})
		return
	}
	c.JSON(http.StatusCreated, campaign)
}

func (h *Handler) UpdateNudgeCampaign(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	var campaign models.NudgeCampaign
	if err := c.ShouldBindJSON(&campaign); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	campaign.ID = uint(id)
	if err := h.nudgeService.UpdateCampaign(campaign); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update campaign"})
		return
	}
	c.JSON(http.StatusOK, campaign)
}

// Nudge Events / Delivery
func (h *Handler) GetMyNudges(c *gin.Context) {
	userID, err := getUserIDFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	events := h.nudgeService.GetNudgeEvents(userID)
	c.JSON(http.StatusOK, events)
}

func (h *Handler) AcknowledgeNudge(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	if err := h.nudgeService.AcknowledgeNudge(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to acknowledge nudge"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "acknowledged"})
}

func (h *Handler) TriggerNudges(c *gin.Context) {
	var input struct {
		Condition string `json:"condition"`
		UserID    uint   `json:"user_id"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	delivered := h.nudgeService.TriggerNudges(input.Condition, input.UserID)
	c.JSON(http.StatusOK, gin.H{"delivered": delivered})
}

// User Behavior
func (h *Handler) GetUserBehaviors(c *gin.Context) {
	behaviors := h.nudgeService.GetUserBehaviors()
	c.JSON(http.StatusOK, behaviors)
}

func (h *Handler) GetMyBehavior(c *gin.Context) {
	userID, err := getUserIDFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	behavior, err := h.nudgeService.GetUserBehaviorByUserID(userID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"user_id":        userID,
			"security_score": 50,
			"message":        "No behavior data yet",
		})
		return
	}
	c.JSON(http.StatusOK, behavior)
}

func (h *Handler) RecordBehaviorAction(c *gin.Context) {
	var action models.BehaviorAction
	if err := c.ShouldBindJSON(&action); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	if err := h.nudgeService.RecordBehaviorAction(action); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to record action"})
		return
	}
	c.JSON(http.StatusCreated, action)
}

// Commitments
func (h *Handler) GetCommitments(c *gin.Context) {
	commitments := h.nudgeService.GetCommitments()
	c.JSON(http.StatusOK, commitments)
}

func (h *Handler) GetMyCommitments(c *gin.Context) {
	userID, err := getUserIDFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	commitments := h.nudgeService.GetCommitmentsByUserID(userID)
	c.JSON(http.StatusOK, commitments)
}

func (h *Handler) CreateCommitment(c *gin.Context) {
	var commitment models.Commitment
	if err := c.ShouldBindJSON(&commitment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	if err := h.nudgeService.CreateCommitment(commitment); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create commitment"})
		return
	}
	c.JSON(http.StatusCreated, commitment)
}

func (h *Handler) CompleteCommitment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	if err := h.nudgeService.CompleteCommitment(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to complete commitment"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "completed"})
}
