package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/digitalinspect/cyber-nudge-plus/internal/models"
)

// NIST Categories
func (h *Handler) GetNISTCategories(c *gin.Context) {
	categories := h.nistService.GetCategories()
	c.JSON(http.StatusOK, categories)
}

func (h *Handler) GetNISTCategory(c *gin.Context) {
	code := c.Param("code")
	category, err := h.nistService.GetCategoryByCode(code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Category not found"})
		return
	}
	c.JSON(http.StatusOK, category)
}

// Controls
func (h *Handler) GetControls(c *gin.Context) {
	function := c.Query("function")
	if function != "" {
		controls := h.nistService.GetControlsByFunction(models.NISTFunction(function))
		c.JSON(http.StatusOK, controls)
		return
	}
	controls := h.nistService.GetControls()
	c.JSON(http.StatusOK, controls)
}

func (h *Handler) GetControl(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	control, err := h.nistService.GetControlByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Control not found"})
		return
	}
	c.JSON(http.StatusOK, control)
}

func (h *Handler) UpdateControl(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	var control models.Control
	if err := c.ShouldBindJSON(&control); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	control.ID = uint(id)
	if err := h.nistService.UpdateControl(control); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update control"})
		return
	}
	c.JSON(http.StatusOK, control)
}

// Compliance & Frameworks
func (h *Handler) GetComplianceScore(c *gin.Context) {
	score := h.nistService.GetComplianceScore()
	c.JSON(http.StatusOK, score)
}

func (h *Handler) GetFunctionScores(c *gin.Context) {
	scores := h.nistService.GetFunctionScores()
	c.JSON(http.StatusOK, scores)
}

func (h *Handler) GetFrameworkScores(c *gin.Context) {
	scores := h.nistService.GetFrameworkScores()
	c.JSON(http.StatusOK, scores)
}

func (h *Handler) GetGapAnalysis(c *gin.Context) {
	gaps := h.nistService.GetGapAnalysis()
	c.JSON(http.StatusOK, gaps)
}

// Policies
func (h *Handler) GetPolicies(c *gin.Context) {
	policies := h.nistService.GetPolicies()
	c.JSON(http.StatusOK, policies)
}

func (h *Handler) GetPolicy(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	policy, err := h.nistService.GetPolicyByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Policy not found"})
		return
	}
	c.JSON(http.StatusOK, policy)
}

func (h *Handler) CreatePolicy(c *gin.Context) {
	var policy models.Policy
	if err := c.ShouldBindJSON(&policy); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	if err := h.nistService.CreatePolicy(policy); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create policy"})
		return
	}
	c.JSON(http.StatusCreated, policy)
}

func (h *Handler) UpdatePolicy(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	var policy models.Policy
	if err := c.ShouldBindJSON(&policy); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	policy.ID = uint(id)

	uid, err := getUserIDFromContext(c)
	if err != nil {
		uid = 0
	}

	if err := h.nistService.UpdatePolicy(policy, uid); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update policy"})
		return
	}
	c.JSON(http.StatusOK, policy)
}

func (h *Handler) AcknowledgePolicy(c *gin.Context) {
	policyID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid policy ID"})
		return
	}
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	uid, ok := userID.(uint)
	if !ok {
		// try float64 from JWT map claims
		if f, ok := userID.(float64); ok {
			uid = uint(f)
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user ID"})
			return
		}
	}
	if err := h.nistService.AcknowledgePolicy(uint(policyID), uid); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to acknowledge policy"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "acknowledged"})
}

func (h *Handler) GetPolicyAcknowledgmentStats(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	stats := h.nistService.GetPolicyAcknowledgmentStats(uint(id))
	c.JSON(http.StatusOK, stats)
}

func (h *Handler) GetPolicyVersions(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	versions := h.nistService.GetPolicyVersions(uint(id))
	c.JSON(http.StatusOK, versions)
}

func (h *Handler) GetPolicyReviewReminders(c *gin.Context) {
	policies := h.nistService.GetPolicyReviewReminders()
	c.JSON(http.StatusOK, policies)
}

// Incidents
func (h *Handler) GetIncidents(c *gin.Context) {
	incidents := h.nistService.GetIncidents()
	c.JSON(http.StatusOK, incidents)
}

func (h *Handler) GetIncident(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	incident, err := h.nistService.GetIncidentByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Incident not found"})
		return
	}
	c.JSON(http.StatusOK, incident)
}

func (h *Handler) CreateIncident(c *gin.Context) {
	var incident models.Incident
	if err := c.ShouldBindJSON(&incident); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	if err := h.nistService.CreateIncident(incident); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create incident"})
		return
	}
	c.JSON(http.StatusCreated, incident)
}

func (h *Handler) UpdateIncident(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	var incident models.Incident
	if err := c.ShouldBindJSON(&incident); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	incident.ID = uint(id)
	if err := h.nistService.UpdateIncident(incident); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update incident"})
		return
	}
	c.JSON(http.StatusOK, incident)
}

// Backups
func (h *Handler) GetBackups(c *gin.Context) {
	backups := h.nistService.GetBackups()
	c.JSON(http.StatusOK, backups)
}

func (h *Handler) GetBackup(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	backup, err := h.nistService.GetBackupByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Backup not found"})
		return
	}
	c.JSON(http.StatusOK, backup)
}

func (h *Handler) CreateBackup(c *gin.Context) {
	var backup models.Backup
	if err := c.ShouldBindJSON(&backup); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	if err := h.nistService.CreateBackup(backup); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create backup"})
		return
	}
	c.JSON(http.StatusCreated, backup)
}

func (h *Handler) UpdateBackup(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	var backup models.Backup
	if err := c.ShouldBindJSON(&backup); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	backup.ID = uint(id)
	if err := h.nistService.UpdateBackup(backup); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update backup"})
		return
	}
	c.JSON(http.StatusOK, backup)
}

// Risk Assessments
func (h *Handler) GetRiskAssessments(c *gin.Context) {
	assessments := h.riskAssessmentService.GetRiskAssessments()
	c.JSON(http.StatusOK, assessments)
}

func (h *Handler) GetRiskAssessment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	assessment, err := h.riskAssessmentService.GetRiskAssessmentByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Assessment not found"})
		return
	}
	c.JSON(http.StatusOK, assessment)
}

func (h *Handler) CreateRiskAssessment(c *gin.Context) {
	var assessment models.RiskAssessment
	if err := c.ShouldBindJSON(&assessment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	if err := h.riskAssessmentService.CreateRiskAssessment(assessment); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create assessment"})
		return
	}
	c.JSON(http.StatusCreated, assessment)
}

func (h *Handler) UpdateRiskAssessment(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	var assessment models.RiskAssessment
	if err := c.ShouldBindJSON(&assessment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	assessment.ID = uint(id)
	if err := h.riskAssessmentService.UpdateRiskAssessment(assessment); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update assessment"})
		return
	}
	c.JSON(http.StatusOK, assessment)
}

func (h *Handler) GetRiskHeatMap(c *gin.Context) {
	heatMap := h.riskAssessmentService.GetRiskHeatMap()
	c.JSON(http.StatusOK, heatMap)
}

func (h *Handler) GetExtendedDashboardStats(c *gin.Context) {
	stats := h.riskService.GetExtendedDashboardStats()
	c.JSON(http.StatusOK, stats)
}

// Helper for extracting user ID from context
func getUserIDFromContext(c *gin.Context) (uint, error) {
	userID, exists := c.Get("user_id")
	if !exists {
		return 0, fmt.Errorf("unauthorized")
	}
	if uid, ok := userID.(uint); ok {
		return uid, nil
	}
	if f, ok := userID.(float64); ok {
		return uint(f), nil
	}
	return 0, fmt.Errorf("invalid user ID")
}
