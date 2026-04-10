package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) GetIntegrationStatus(c *gin.Context) {
	status := h.integrationService.GetStatus()
	c.JSON(http.StatusOK, status)
}

func (h *Handler) SendSlackMessage(c *gin.Context) {
	var input struct {
		Message string `json:"message"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	if err := h.integrationService.SendSlackMessage(input.Message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "sent"})
}

func (h *Handler) SendTeamsMessage(c *gin.Context) {
	var input struct {
		Title string `json:"title"`
		Text  string `json:"text"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	if err := h.integrationService.SendTeamsMessage(input.Title, input.Text); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "sent"})
}

func (h *Handler) TestEmail(c *gin.Context) {
	var input struct {
		To      []string `json:"to"`
		Subject string   `json:"subject"`
		Body    string   `json:"body"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	if err := h.emailService.SendEmail(input.To, input.Subject, input.Body); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "sent", "enabled": h.emailService.IsEnabled()})
}

func (h *Handler) GetCVECorrelations(c *gin.Context) {
	correlations := h.cveCorrelationService.CorrelateCVEsToAssets()
	c.JSON(http.StatusOK, correlations)
}

func (h *Handler) GenerateReport(c *gin.Context) {
	reportType := c.Query("type")
	var report map[string]interface{}

	switch reportType {
	case "risk":
		report = h.reportService.GenerateRiskReport()
	case "behavior":
		report = h.reportService.GenerateBehaviorReport()
	case "executive":
		report = h.reportService.GenerateExecutiveSummary()
	default:
		report = h.reportService.GenerateComplianceReport()
	}

	c.JSON(http.StatusOK, report)
}
