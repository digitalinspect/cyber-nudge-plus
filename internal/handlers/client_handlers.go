package handlers

import (
	"fmt"
	"net/http"

	"os"

	"github.com/digitalinspect/cyber-nudge-plus/internal/models"
	"github.com/gin-gonic/gin"
)

func (h *Handler) ClientHeartbeat(c *gin.Context) {
	var payload models.ClientHeartbeatPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	device, err := h.clientService.RegisterOrUpdateHeartbeat(userID, payload, c.ClientIP())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process heartbeat"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":      "ok",
		"device_id":   device.DeviceID,
		"server_time": device.LastSeenAt,
	})
}

func (h *Handler) GetClientDevices(c *gin.Context) {
	devices := h.clientService.GetDevices()
	c.JSON(http.StatusOK, devices)
}

func (h *Handler) GetClientDevice(c *gin.Context) {
	deviceID := c.Param("device_id")
	device, err := h.clientService.GetDeviceByID(deviceID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Device not found"})
		return
	}
	c.JSON(http.StatusOK, device)
}

func (h *Handler) ReceiveClientLogs(c *gin.Context) {
	var logs []models.ClientLog
	if err := c.ShouldBindJSON(&logs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	for _, log := range logs {
		log.UserID = userID
		if err := h.clientService.StoreClientLog(log); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store logs"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok", "received": len(logs)})
}

func (h *Handler) GetClientLogs(c *gin.Context) {
	deviceID := c.Query("device_id")
	logs := h.clientService.GetClientLogs(deviceID)
	c.JSON(http.StatusOK, logs)
}

func (h *Handler) ReceiveClientNudgeEvents(c *gin.Context) {
	var events []models.ClientNudgeEvent
	if err := c.ShouldBindJSON(&events); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	for _, event := range events {
		event.UserID = userID
		if err := h.clientService.StoreClientNudgeEvent(event); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store events"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok", "received": len(events)})
}

func (h *Handler) GetClientNudgeEvents(c *gin.Context) {
	deviceID := c.Query("device_id")
	events := h.clientService.GetClientNudgeEvents(deviceID)
	c.JSON(http.StatusOK, events)
}

// GetMyClientNudges returns pending nudges for the current user (for client app)
func (h *Handler) GetMyClientNudges(c *gin.Context) {
	userID, err := getUserIDFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// Get user's pending nudges from nudge service
	nudges := h.nudgeService.GetNudgeEvents(userID)

	// Convert to client-friendly format
	var clientNudges []map[string]interface{}
	for _, nudge := range nudges {
		// Only include unacknowledged nudges
		if nudge.AcknowledgedAt == nil {
			clientNudges = append(clientNudges, map[string]interface{}{
				"id":         fmt.Sprintf("nudge_%d", nudge.ID),
				"type":       "nudge",
				"title":      "Security Nudge",
				"message":    nudge.Context,
				"category":   nudge.Channel,
				"action":     "acknowledge",
				"created_at": nudge.DeliveredAt,
			})
		}
	}

	// Also check for high priority security alerts
	alerts := h.getHighPriorityAlerts(userID)
	clientNudges = append(clientNudges, alerts...)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"nudges":  clientNudges,
		"count":   len(clientNudges),
	})
}

// getHighPriorityAlerts checks for critical/high priority items for the user
func (h *Handler) getHighPriorityAlerts(userID uint) []map[string]interface{} {
	var alerts []map[string]interface{}

	// Check for policies pending acknowledgment
	policies := h.nistService.GetPolicies()
	for _, p := range policies {
		// Only notify about active policies that THIS user hasn't acknowledged
		isAcked := h.nistService.IsPolicyAcknowledgedByUser(p.ID, userID)

		if !isAcked && p.Status == "Active" {
			alerts = append(alerts, map[string]interface{}{
				"id":           fmt.Sprintf("policy_%d", p.ID),
				"type":         "policy",
				"title":        fmt.Sprintf("Policy Review: %s", p.Title),
				"message":      fmt.Sprintf("Please review and acknowledge the updated %s policy.", p.Category),
				"category":     "compliance",
				"action":       "open_policies",
				"days_overdue": 0,
			})
		}
	}

	return alerts
}

// GetClientUpdates checks for available client updates
func (h *Handler) GetClientUpdates(c *gin.Context) {
	// This would typically check a version endpoint or database
	// For now, return no updates
	c.Status(http.StatusNoContent)
}

// SubmitClientSecurityScore receives security score updates from client
func (h *Handler) SubmitClientSecurityScore(c *gin.Context) {
	userID, err := getUserIDFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var payload struct {
		SecurityScore int                    `json:"security_score"`
		Details       map[string]interface{} `json:"details"`
		Timestamp     string                 `json:"timestamp"`
	}

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	// Record the behavior action
	action := models.BehaviorAction{
		UserID:      userID,
		ActionType:  "security_score_reported",
		RiskLevel:   "positive",
		Description: fmt.Sprintf("Client reported security score: %d", payload.SecurityScore),
	}

	if err := h.nudgeService.RecordBehaviorAction(action); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to record action"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Security score recorded",
	})
}

// SubmitClientAchievement receives achievement notifications from client
func (h *Handler) SubmitClientAchievement(c *gin.Context) {
	userID, err := getUserIDFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var payload struct {
		AchievementID string `json:"achievement_id"`
		Name          string `json:"name"`
		Points        int    `json:"points"`
		Timestamp     string `json:"timestamp"`
	}

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	// Record as positive behavior
	action := models.BehaviorAction{
		UserID:      userID,
		ActionType:  "achievement_unlocked",
		RiskLevel:   "positive",
		Description: fmt.Sprintf("Unlocked: %s (+ %d points)", payload.Name, payload.Points),
	}

	if err := h.nudgeService.RecordBehaviorAction(action); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to record achievement"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Achievement recorded",
	})
}

// DownloadClientAgent handles agent binary downloads
func (h *Handler) DownloadClientAgent(c *gin.Context) {
	platform := c.Param("platform")

	// Check for actual compiled binaries first
	if platform == "windows" {
		filePath := "./client/main.exe"
		if _, err := os.Stat(filePath); err == nil {
			c.Header("Content-Description", "File Transfer")
			c.Header("Content-Transfer-Encoding", "binary")
			c.Header("Content-Disposition", "attachment; filename=cyber-agent.exe")
			c.Header("Content-Type", "application/octet-stream")
			c.File(filePath)
			return
		}
	}

	// Fallback to scripts if binary not found or for other platforms
	var (
		filename    string
		contentType string
		content     string
	)

	switch platform {
	case "windows":
		filename = "install-cyber-agent.ps1"
		contentType = "text/plain"
		content = h.generateWindowsInstallScript()
	case "macos":
		filename = "install-cyber-agent.sh"
		contentType = "text/plain"
		content = h.generateMacOSInstallScript()
	case "linux":
		filename = "install-cyber-agent.sh"
		contentType = "text/plain"
		content = h.generateLinuxInstallScript()
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Unsupported platform"})
		return
	}

	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.String(http.StatusOK, content)
}

// generateWindowsInstallScript creates a PowerShell install script
func (h *Handler) generateWindowsInstallScript() string {
	return "# Cyber Agent Installer for Windows\n" +
		"# Run this script in PowerShell as Administrator\n\n" +
		"Write-Host 'Cyber Agent Installer' -ForegroundColor Green\n" +
		"Write-Host '====================' -ForegroundColor Green\n\n" +
		"Write-Host 'Installation Instructions:' -ForegroundColor Cyan\n" +
		"Write-Host '1. Download client-agent.exe from the dashboard' -ForegroundColor White\n" +
		"Write-Host '2. Open Command Prompt as Administrator' -ForegroundColor White\n" +
		"Write-Host '3. Run: .\\client-agent.exe -token [YOUR_TOKEN] -server [SERVER_URL]' -ForegroundColor White\n\n" +
		"pause\n"
}

// generateMacOSInstallScript creates a shell install script for macOS
func (h *Handler) generateMacOSInstallScript() string {
	return "#!/bin/bash\n" +
		"# Cyber Agent Installer for macOS\n\n" +
		"echo 'Cyber Agent Installer'\n" +
		"echo '===================='\n\n" +
		"TOKEN=\"${1:-}\"\n" +
		"SERVER=\"${2:-}\"\n\n" +
		"if [ -z \"$TOKEN\" ]; then\n" +
		"    read -p 'Enter your enrollment token: ' TOKEN\n" +
		"fi\n\n" +
		"if [ -z \"$SERVER\" ]; then\n" +
		"    SERVER=\"http://localhost:8080/api\"\n" +
		"fi\n\n" +
		"INSTALL_DIR=\"$HOME/.cyber-agent\"\n" +
		"mkdir -p \"$INSTALL_DIR\"\n\n" +
		"echo 'Installing to: '$INSTALL_DIR\n\n" +
		"echo 'Installation complete!'\n" +
		"echo ''\n" +
		"echo 'To start the agent:'\n" +
		"echo '  1. Download client-agent binary'\n" +
		"echo '  2. Run: ./client-agent -token \"'$TOKEN'\" -server \"'$SERVER'\"'\n"
}

// generateLinuxInstallScript creates a shell install script for Linux
func (h *Handler) generateLinuxInstallScript() string {
	return "#!/bin/bash\n" +
		"# Cyber Agent Installer for Linux\n\n" +
		"echo 'Cyber Agent Installer'\n" +
		"echo '===================='\n\n" +
		"TOKEN=\"${1:-}\"\n" +
		"SERVER=\"${2:-}\"\n\n" +
		"if [ -z \"$TOKEN\" ]; then\n" +
		"    read -p 'Enter your enrollment token: ' TOKEN\n" +
		"fi\n\n" +
		"if [ -z \"$SERVER\" ]; then\n" +
		"    SERVER=\"http://localhost:8080/api\"\n" +
		"fi\n\n" +
		"INSTALL_DIR=\"$HOME/.cyber-agent\"\n" +
		"mkdir -p \"$INSTALL_DIR\"\n\n" +
		"echo 'Installing to: '$INSTALL_DIR\n\n" +
		"echo 'Installation complete!'\n" +
		"echo ''\n" +
		"echo 'To start the agent:'\n" +
		"echo '  1. Download client-agent binary'\n" +
		"echo '  2. Run: ./client-agent -token \"'$TOKEN'\" -server \"'$SERVER'\"'\n"
}
