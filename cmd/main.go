package main

import (
	"log"
	"time"

	"github.com/digitalinspect/cyber-nudge-plus/internal/db"
	"github.com/digitalinspect/cyber-nudge-plus/internal/handlers"
	"github.com/digitalinspect/cyber-nudge-plus/internal/middleware"
	"github.com/digitalinspect/cyber-nudge-plus/internal/service"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()

	r := gin.Default()

	// Security & Observability middleware
	r.Use(middleware.RateLimitMiddleware())
	r.Use(middleware.AuditLogMiddleware())
	r.Use(middleware.MetricsMiddleware())

	// CORS configuration
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Health & metrics endpoints
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "timestamp": time.Now().UTC()})
	})
	r.GET("/ready", func(c *gin.Context) {
		sqlDB, err := db.DB.DB()
		if err != nil {
			c.JSON(503, gin.H{"status": "not ready", "database": "unavailable"})
			return
		}
		if err := sqlDB.Ping(); err != nil {
			c.JSON(503, gin.H{"status": "not ready", "database": "unreachable"})
			return
		}
		c.JSON(200, gin.H{"status": "ready"})
	})
	r.GET("/metrics", middleware.PrometheusHandler())

	// Initialize Services
	riskService := service.NewRiskService()
	riskAssessmentService := service.NewRiskAssessmentService()
	newsService := service.NewNewsService()
	userService := service.NewUserService()
	nistService := service.NewNISTService()
	nudgeService := service.NewNudgeService()
	emailService := service.NewEmailService()
	integrationService := service.NewIntegrationService()
	reportService := service.NewReportService()
	cveCorrelationService := service.NewCVECorrelationService()
	clientService := service.NewClientService()

	// Start automation scheduler
	schedulerService, err := service.NewSchedulerService(emailService, integrationService)
	if err != nil {
		log.Fatalf("Failed to create scheduler: %v", err)
	}
	schedulerService.Start()
	defer schedulerService.Stop()

	// Initialize Handlers
	h := handlers.NewHandler(riskService, riskAssessmentService, newsService, userService, nistService, nudgeService, emailService, integrationService, reportService, cveCorrelationService, clientService)

	// Serve React Frontend (from Vite build output)
	r.Static("/assets", "./front/dist/assets")
	r.NoRoute(func(c *gin.Context) {
		c.File("./front/dist/index.html")
	})

	// these are the public routes
	api := r.Group("/api")
	{
		api.POST("/login", h.Login)
		api.GET("/client/download/:platform", h.DownloadClientAgent)
	}

	// protected routes for loged in users
	protected := r.Group("/api")
	protected.Use(middleware.JWTMiddleware())
	{
		// Dashboard & Core
		protected.GET("/dashboard/stats", h.GetExtendedDashboardStats)
		protected.GET("/dashboard/heatmap", h.GetRiskHeatMap)

		// Vulnerabilities & Assets
		protected.GET("/vulnerabilities", h.GetVulnerabilities)
		protected.GET("/assets", h.GetAssets)
		protected.POST("/assets", h.CreateAsset)
		protected.GET("/assets/:id", h.GetAssetDetails)
		protected.POST("/scan", h.TriggerScan)

		// News & CVEs
		protected.GET("/cves", h.GetLatestCVEs)
		protected.GET("/news", h.GetNews)

		// Users
		protected.GET("/users", h.GetUsers)

		// NIST CSF 2.0
		protected.GET("/nist/categories", h.GetNISTCategories)
		protected.GET("/nist/categories/:code", h.GetNISTCategory)
		protected.GET("/nist/controls", h.GetControls)
		protected.GET("/nist/controls/:id", h.GetControl)
		protected.PUT("/nist/controls/:id", h.UpdateControl)
		protected.GET("/nist/compliance", h.GetComplianceScore)
		protected.GET("/nist/functions/scores", h.GetFunctionScores)

		// Risk Assessments
		protected.GET("/risk-assessments", h.GetRiskAssessments)
		protected.GET("/risk-assessments/:id", h.GetRiskAssessment)
		protected.POST("/risk-assessments", h.CreateRiskAssessment)
		protected.PUT("/risk-assessments/:id", h.UpdateRiskAssessment)

		// Incidents
		protected.GET("/incidents", h.GetIncidents)
		protected.GET("/incidents/:id", h.GetIncident)
		protected.POST("/incidents", h.CreateIncident)
		protected.PUT("/incidents/:id", h.UpdateIncident)

		// Policies
		protected.GET("/policies", h.GetPolicies)
		protected.GET("/policies/:id", h.GetPolicy)
		protected.POST("/policies", h.CreatePolicy)
		protected.PUT("/policies/:id", h.UpdatePolicy)
		protected.POST("/policies/:id/acknowledge", h.AcknowledgePolicy)
		protected.GET("/policies/:id/acknowledgments", h.GetPolicyAcknowledgmentStats)
		protected.GET("/policies/:id/versions", h.GetPolicyVersions)
		protected.GET("/policies/review-reminders", h.GetPolicyReviewReminders)

		// Frameworks & Gaps
		protected.GET("/frameworks/scores", h.GetFrameworkScores)
		protected.GET("/frameworks/gap-analysis", h.GetGapAnalysis)

		// Backups
		protected.GET("/backups", h.GetBackups)
		protected.GET("/backups/:id", h.GetBackup)
		protected.POST("/backups", h.CreateBackup)
		protected.PUT("/backups/:id", h.UpdateBackup)

		// Nudges
		protected.GET("/nudges/campaigns", h.GetNudgeCampaigns)
		protected.GET("/nudges/campaigns/:id", h.GetNudgeCampaign)
		protected.POST("/nudges/campaigns", h.CreateNudgeCampaign)
		protected.PUT("/nudges/campaigns/:id", h.UpdateNudgeCampaign)
		protected.GET("/nudges/my", h.GetMyNudges)
		protected.POST("/nudges/:id/acknowledge", h.AcknowledgeNudge)
		protected.POST("/nudges/trigger", h.TriggerNudges)

		// User Behavior
		protected.GET("/behaviors", h.GetUserBehaviors)
		protected.GET("/behaviors/my", h.GetMyBehavior)
		protected.POST("/behaviors/actions", h.RecordBehaviorAction)

		// Commitments
		protected.GET("/commitments", h.GetCommitments)
		protected.GET("/commitments/my", h.GetMyCommitments)
		protected.POST("/commitments", h.CreateCommitment)
		protected.POST("/commitments/:id/complete", h.CompleteCommitment)

		// Integrations
		protected.GET("/integrations/status", h.GetIntegrationStatus)
		protected.POST("/integrations/slack", h.SendSlackMessage)
		protected.POST("/integrations/teams", h.SendTeamsMessage)
		protected.POST("/integrations/email", h.TestEmail)

		// Reports
		protected.GET("/reports/generate", h.GenerateReport)

		// CVE Correlation
		protected.GET("/cves/correlations", h.GetCVECorrelations)
		// Client Agent Endpoints
		protected.POST("/client/heartbeat", h.ClientHeartbeat)
		protected.GET("/client/devices", h.GetClientDevices)
		protected.GET("/client/devices/:device_id", h.GetClientDevice)
		protected.POST("/client/logs", h.ReceiveClientLogs)
		protected.GET("/client/logs", h.GetClientLogs)
		protected.POST("/client/nudge-events", h.ReceiveClientNudgeEvents)
		protected.GET("/client/nudge-events", h.GetClientNudgeEvents)
		protected.GET("/client/nudges/my", h.GetMyClientNudges)
		protected.GET("/client/updates", h.GetClientUpdates)
		protected.POST("/client/security-score", h.SubmitClientSecurityScore)
		protected.POST("/client/achievement", h.SubmitClientAchievement)
	}

	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
