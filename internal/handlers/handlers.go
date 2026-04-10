package handlers

import (
	"fmt"
	"net/http"

	"github.com/digitalinspect/cyber-nudge-plus/internal/models"
	"github.com/digitalinspect/cyber-nudge-plus/internal/service"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	riskService           *service.RiskService
	riskAssessmentService *service.RiskAssessmentService
	newsService           *service.NewsService
	userService           *service.UserService
	nistService           *service.NISTService
	nudgeService          *service.NudgeService
	emailService          *service.EmailService
	integrationService    *service.IntegrationService
	reportService         *service.ReportService
	cveCorrelationService *service.CVECorrelationService
	clientService         *service.ClientService
}

func NewHandler(
	rs *service.RiskService,
	ras *service.RiskAssessmentService,
	ns *service.NewsService,
	us *service.UserService,
	nists *service.NISTService,
	nudges *service.NudgeService,
	email *service.EmailService,
	integration *service.IntegrationService,
	report *service.ReportService,
	cve *service.CVECorrelationService,
	client *service.ClientService,
) *Handler {
	return &Handler{
		riskService:           rs,
		riskAssessmentService: ras,
		newsService:           ns,
		userService:           us,
		nistService:           nists,
		nudgeService:          nudges,
		emailService:          email,
		integrationService:    integration,
		reportService:         report,
		cveCorrelationService: cve,
		clientService:         client,
	}
}

func (h *Handler) GetVulnerabilities(c *gin.Context) {
	vulns := h.riskService.GetVulnerabilities()
	c.JSON(http.StatusOK, vulns)
}

func (h *Handler) GetAssets(c *gin.Context) {
	// gets all the assets from the servece
	assets := h.riskService.GetAssets()
	c.JSON(http.StatusOK, assets)
}

func (h *Handler) GetAssetDetails(c *gin.Context) {
	idStr := c.Param("id")
	var id uint
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid asset ID"})
		return
	}

	asset, err := h.riskService.GetAssetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Asset not found"})
		return
	}

	// show asset detail information
	c.JSON(http.StatusOK, asset)
}

func (h *Handler) CreateAsset(c *gin.Context) {
	var asset models.Asset
	if err := c.ShouldBindJSON(&asset); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	if err := h.riskService.CreateAsset(asset); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create asset"})
		return
	}

	c.JSON(http.StatusCreated, asset)
}

func (h *Handler) GetDashboardStats(c *gin.Context) {
	stats := h.riskService.GetDashboardStats()
	c.JSON(http.StatusOK, stats)
}

func (h *Handler) GetLatestCVEs(c *gin.Context) {
	cves, err := h.riskService.FetchLatestCVEs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch CVEs"})
		return
	}
	c.JSON(http.StatusOK, cves)
}

func (h *Handler) GetNews(c *gin.Context) {
	news, err := h.newsService.FetchLatestNews()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch news"})
		return
	}
	c.JSON(http.StatusOK, news)
}

func (h *Handler) TriggerScan(c *gin.Context) {
	h.riskService.TriggerNetworkScan()
	c.JSON(http.StatusOK, gin.H{"status": "Scan triggered successfully"})
}

func (h *Handler) Login(c *gin.Context) {
	// this is for user login
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	token, user, err := h.userService.Authenticate(input.Username, input.Password)
	if err != nil {
		fmt.Printf("Login failed for user %s: %v\n", input.Username, err)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user":  user,
	})
}

func (h *Handler) GetUsers(c *gin.Context) {
	users := h.userService.GetAllUsers()
	c.JSON(http.StatusOK, users)
}
