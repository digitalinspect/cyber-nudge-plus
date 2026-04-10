package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/digitalinspect/cyber-nudge-plus/client/collector"
	"github.com/digitalinspect/cyber-nudge-plus/client/config"
	"github.com/digitalinspect/cyber-nudge-plus/client/gamification"
	"github.com/digitalinspect/cyber-nudge-plus/client/notifier"
	"github.com/digitalinspect/cyber-nudge-plus/client/sender"
)

func main() {
	var (
		cfgPath = flag.String("config", defaultConfigPath(), "Path to client config file")
		token   = flag.String("token", "", "Authentication token (overrides config)")
		server  = flag.String("server", "", "Server URL (overrides config)")
		once    = flag.Bool("once", false, "Run one cycle and exit")
		setup   = flag.Bool("setup", false, "Interactive setup mode")
		status  = flag.Bool("status", false, "Show current security status")
	)
	flag.Parse()

	if *setup {
		runSetup(*cfgPath)
		return
	}

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if *token != "" {
		cfg.AuthToken = *token
	}
	if *server != "" {
		cfg.ServerURL = *server
	}

	if cfg.AuthToken == "" {
		log.Fatal("No auth token provided. Run with -setup or provide -token")
	}

	// Save updated config
	_ = config.Save(*cfgPath, cfg)

	// Initialize gamification
	gm := gamification.New(gamification.DefaultDataPath())

	// Initialize notifier
	ntf := notifier.New()
	ntf.SetDashboardURL(cfg.DashboardURL)

	// Initialize visual feedback
	vf := gamification.NewVisualFeedback()

	// Check if first run
	if gm.GetStats().TotalPoints == 0 {
		fmt.Println(vf.RenderWelcomeMessage())
		ntf.Notify(notifier.Notification{
			ID:       "welcome",
			Title:    "🛡️ Welcome to Cyber Risk Protection!",
			Message:  "Your security journey starts now. Earn points, unlock achievements, and build your security streak!",
			Priority: notifier.PriorityLow,
			Category: "welcome",
		})
	}

	if *status {
		showStatus(cfg, gm, vf, ntf)
		return
	}

	snd := sender.New(cfg.ServerURL, cfg.AuthToken)
	logger := log.New(os.Stdout, "[CLIENT] ", log.LstdFlags)

	logger.Printf("Cyber Risk Client Agent starting")
	logger.Printf("Device ID: %s", cfg.DeviceID)
	logger.Printf("Server: %s", cfg.ServerURL)
	logger.Printf("Platform: %s/%s", runtime.GOOS, runtime.GOARCH)

	// Show daily status
	showDailyStatus(gm, vf, ntf)

	cycle := func() {
		runCycle(cfg, snd, gm, ntf, vf, logger)
	}

	if *once {
		cycle()
		return
	}

	ticker := time.NewTicker(time.Duration(cfg.PollInterval) * time.Second)
	defer ticker.Stop()

	cycle() // immediate first run
	for range ticker.C {
		cycle()
	}
}

func runCycle(cfg *config.Config, snd *sender.Sender, gm *gamification.GamificationManager,
	ntf *notifier.Notifier, vf *gamification.VisualFeedback, logger *log.Logger) {

	// Collect system info
	sys := collector.CollectSystemInfo()
	sec := collector.CollectSecurityStatus()

	// Check for security issues
	securityIssues := checkSecurityIssues(sec)

	// Record security actions and earn points
	pointsEarned := 0
	newAchievements := []gamification.Achievement{}

	// Check each security feature and award points
	if sec.MFAEnabled {
		p, ach := gm.RecordSecurityAction("mfa_enabled", "Multi-factor authentication is active")
		pointsEarned += p
		newAchievements = append(newAchievements, ach...)
	} else {
		securityIssues = append(securityIssues, "Multi-factor authentication is disabled")
	}

	if sec.DiskEncrypted {
		p, ach := gm.RecordSecurityAction("disk_encrypted", "Disk encryption is active")
		pointsEarned += p
		newAchievements = append(newAchievements, ach...)
	} else {
		securityIssues = append(securityIssues, "Disk encryption is not enabled")
	}

	if sec.FirewallActive {
		p, ach := gm.RecordSecurityAction("firewall_active", "Firewall is active")
		pointsEarned += p
		newAchievements = append(newAchievements, ach...)
	} else {
		securityIssues = append(securityIssues, "Firewall is disabled")
	}

	if sec.ScreenLockEnabled {
		p, ach := gm.RecordSecurityAction("screen_lock_enabled", "Screen lock is enabled")
		pointsEarned += p
		newAchievements = append(newAchievements, ach...)
	} else {
		securityIssues = append(securityIssues, "Screen lock is not configured")
	}

	if sec.AntivirusActive {
		p, ach := gm.RecordSecurityAction("antivirus_active", "Antivirus is running")
		pointsEarned += p
		newAchievements = append(newAchievements, ach...)
	} else {
		securityIssues = append(securityIssues, "Antivirus is not detected")
	}

	// Record heartbeat action
	p, ach := gm.RecordSecurityAction("heartbeat", "Device check-in completed")
	pointsEarned += p
	newAchievements = append(newAchievements, ach...)

	// Send heartbeat to server
	heartbeat := map[string]interface{}{
		"device_id":           cfg.DeviceID,
		"hostname":            sys.Hostname,
		"os":                  sys.OS,
		"os_version":          sys.OSVersion,
		"client_version":      sys.ClientVersion,
		"mfa_enabled":         sec.MFAEnabled,
		"screen_lock_enabled": sec.ScreenLockEnabled,
		"disk_encrypted":      sec.DiskEncrypted,
		"antivirus_active":    sec.AntivirusActive,
		"firewall_active":     sec.FirewallActive,
		"security_score":      gm.GetStats().SecurityScore,
		"points_earned":       pointsEarned,
	}

	if err := snd.SendHeartbeat(heartbeat); err != nil {
		logger.Printf("Heartbeat failed: %v", err)
	} else {
		logger.Printf("Heartbeat sent successfully (+%d points)", pointsEarned)
	}

	// Send logs
	logs := collector.CollectSecurityLogs(cfg.DeviceID, 50)
	if len(logs) > 0 {
		if err := snd.SendLogs(logs); err != nil {
			logger.Printf("Log send failed: %v", err)
		} else {
			logger.Printf("Sent %d log entries", len(logs))
		}
	} else {
		logger.Printf("No logs to send")
	}

	// Send nudge events
	nudgeEvents := []collector.NudgeEvent{
		{
			DeviceID:      cfg.DeviceID,
			NudgeType:     "feedback",
			Action:        "shown",
			Context:       fmt.Sprintf("Client active - Score: %d, Points: +%d", gm.GetStats().SecurityScore, pointsEarned),
			ClientContext: fmt.Sprintf(`{"os":"%s","version":"%s","score":%d}`, sys.OS, sys.OSVersion, gm.GetStats().SecurityScore),
			Timestamp:     time.Now().UTC().Format(time.RFC3339),
		},
	}
	if err := snd.SendNudgeEvents(nudgeEvents); err != nil {
		logger.Printf("Nudge event send failed: %v", err)
	}

	// Fetch and handle server notifications/nudges
	if serverNudges, err := snd.FetchNudges(); err == nil {
		for _, nudge := range serverNudges {
			handleServerNudge(nudge, ntf, gm)
		}
	}

	// Notify about new achievements
	for _, ach := range newAchievements {
		if ach.ID != "" {
			ntf.NotifyAchievement(ach.Name, ach.Description, ach.Icon, ach.Points)
			fmt.Println(vf.RenderAchievement(ach))
		}
	}

	// Check for streak milestones
	stats := gm.GetStats()
	if stats.CurrentStreak > 0 && stats.CurrentStreak%7 == 0 {
		ntf.NotifyStreak(stats.CurrentStreak)
	}

	// Notify about security issues if any
	if len(securityIssues) > 0 {
		issueList := make([]string, 0, len(securityIssues))
		for _, issue := range securityIssues {
			issueList = append(issueList, issue)
		}

		// Show security issues visually
		fmt.Println(vf.RenderSecurityIssues(issueList))

		// Send notification based on severity
		if stats.SecurityScore < 50 {
			ntf.NotifyCriticalSecurity(
				"Security Issues Detected",
				fmt.Sprintf("Your security score is %d/100. Please address %d issue(s).", stats.SecurityScore, len(securityIssues)),
				"open_security_settings",
			)
		} else if len(securityIssues) > 0 {
			ntf.NotifySecurityCheck(stats.SecurityScore, issueList)
		}
	}

	// Compact status output
	fmt.Println(vf.CompactStatus(stats.SecurityScore, stats.Level, stats.CurrentStreak))
}

func handleServerNudge(nudge sender.ServerNudge, ntf *notifier.Notifier, gm *gamification.GamificationManager) {
	switch nudge.Type {
	case "critical":
		ntf.NotifyCriticalSecurity(nudge.Title, nudge.Message, nudge.Action)
		// Award points for acknowledging critical notifications
		gm.RecordSecurityAction("critical_alert_acknowledged", "Acknowledged critical security alert")

	case "high":
		ntf.NotifyHighPriority(nudge.Title, nudge.Message, nudge.Category)

	case "policy":
		ntf.NotifyPolicyReminder(nudge.Title, nudge.DaysOverdue)

	case "update":
		ntf.NotifyUpdateAvailable(nudge.Version, nudge.IsSecurity)

	case "achievement":
		// Server-side achievement notification
		ntf.Notify(notifier.Notification{
			ID:       nudge.ID,
			Title:    fmt.Sprintf("🏆 %s", nudge.Title),
			Message:  nudge.Message,
			Priority: notifier.PriorityLow,
			Category: "achievement",
			Icon:     nudge.Icon,
		})

	default:
		ntf.NotifyNudge(nudge.Type, nudge.Title, nudge.Message)
	}
}

func checkSecurityIssues(sec collector.SecurityStatus) []string {
	var issues []string

	if !sec.MFAEnabled {
		issues = append(issues, "Multi-factor authentication disabled")
	}
	if !sec.DiskEncrypted {
		issues = append(issues, "Disk not encrypted")
	}
	if !sec.FirewallActive {
		issues = append(issues, "Firewall disabled")
	}
	if !sec.ScreenLockEnabled {
		issues = append(issues, "Screen lock not configured")
	}
	if !sec.AntivirusActive {
		issues = append(issues, "Antivirus not detected")
	}

	return issues
}

func showDailyStatus(gm *gamification.GamificationManager, vf *gamification.VisualFeedback, ntf *notifier.Notifier) {
	stats := gm.GetStats()

	// Show visual dashboard
	fmt.Println(vf.RenderDailyStatus(gamification.DailyStatus{
		Points:          stats.TotalPoints,
		Level:           stats.Level,
		Streak:          stats.CurrentStreak,
		SecurityScore:   stats.SecurityScore,
		LevelProgress:   stats.LevelProgress,
		NextLevelPoints: (stats.Level * 100) - (stats.TotalPoints % 100),
	}))

	// Show unlocked achievements
	unlocked := gm.GetUnlockedAchievements()
	if len(unlocked) > 0 {
		fmt.Printf("🏆 Achievements Unlocked: %d\n", len(unlocked))
		for _, ach := range unlocked {
			fmt.Printf("   %s %s\n", ach.Icon, ach.Name)
		}
		fmt.Println()
	}

	// Send daily summary notification
	ntf.NotifyDailySummary(stats.SecurityScore, 0, stats.CurrentStreak, 0)
}

func showStatus(cfg *config.Config, gm *gamification.GamificationManager, vf *gamification.VisualFeedback, ntf *notifier.Notifier) {
	sec := collector.CollectSecurityStatus()
	stats := gm.GetStats()

	fmt.Println("\n╔════════════════════════════════════════════════════════╗")
	fmt.Println("║              DEVICE SECURITY STATUS                    ║")
	fmt.Println("╚════════════════════════════════════════════════════════╝")

	fmt.Println("\n🔒 Security Features:")
	fmt.Printf("   Multi-Factor Authentication: %s\n", formatBool(sec.MFAEnabled, "Enabled", "Disabled"))
	fmt.Printf("   Disk Encryption:             %s\n", formatBool(sec.DiskEncrypted, "Active", "Not Active"))
	fmt.Printf("   Firewall:                    %s\n", formatBool(sec.FirewallActive, "Active", "Disabled"))
	fmt.Printf("   Screen Lock:                 %s\n", formatBool(sec.ScreenLockEnabled, "Configured", "Not Configured"))
	fmt.Printf("   Antivirus:                   %s\n", formatBool(sec.AntivirusActive, "Running", "Not Detected"))

	fmt.Println(vf.RenderSecurityScore(stats.SecurityScore))
	fmt.Println(vf.RenderLevel(stats.Level, stats.LevelProgress))
	fmt.Println(vf.RenderStreak(stats.CurrentStreak))

	// Check and show issues
	issues := checkSecurityIssues(sec)
	if len(issues) > 0 {
		fmt.Println(vf.RenderSecurityIssues(issues))
	}

	// Show achievements
	unlocked := gm.GetUnlockedAchievements()
	if len(unlocked) > 0 {
		fmt.Printf("\n🏆 Unlocked Achievements (%d):\n", len(unlocked))
		for _, ach := range unlocked {
			fmt.Printf("   %s %s (+ %d pts)\n", ach.Icon, ach.Name, ach.Points)
		}
	}

	locked := gm.GetLockedAchievements()
	if len(locked) > 0 {
		fmt.Printf("\n🔒 Locked Achievements (%d):\n", len(locked))
		for _, ach := range locked[:min(5, len(locked))] {
			fmt.Printf("   ☐ %s %s\n", ach.Icon, ach.Name)
		}
		if len(locked) > 5 {
			fmt.Printf("   ... and %d more\n", len(locked)-5)
		}
	}

	fmt.Println()
}

func formatBool(val bool, trueStr, falseStr string) string {
	if val {
		return fmt.Sprintf("✅ %s", trueStr)
	}
	return fmt.Sprintf("❌ %s", falseStr)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func defaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "client-config.json"
	}
	return filepath.Join(home, "config.json")
}

func runSetup(path string) {
	fmt.Println("Cyber Risk Client Agent - Setup")
	fmt.Println()

	cfg := config.DefaultConfig()

	fmt.Print("Server URL [http://localhost:8080/api]: ")
	fmt.Scanln(&cfg.ServerURL)

	fmt.Print("Auth Token: ")
	fmt.Scanln(&cfg.AuthToken)

	fmt.Print("Poll Interval (seconds) [60]: ")
	var interval int
	fmt.Scanln(&interval)
	if interval > 0 {
		cfg.PollInterval = interval
	}

	if err := config.Save(path, cfg); err != nil {
		log.Fatalf("Failed to save config: %v", err)
	}
	fmt.Printf("Config saved to %s\n", path)
}
