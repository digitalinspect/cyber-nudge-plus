package notifier

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Priority represents notification priority levels
type Priority int

const (
	PriorityLow      Priority = iota // General info, achievements
	PriorityMedium                   // Reminders, updates
	PriorityHigh                     // Security warnings
	PriorityCritical                 // Immediate action required
)

func (p Priority) String() string {
	switch p {
	case PriorityLow:
		return "low"
	case PriorityMedium:
		return "medium"
	case PriorityHigh:
		return "high"
	case PriorityCritical:
		return "critical"
	default:
		return "unknown"
	}
}

func (p Priority) Color() string {
	switch p {
	case PriorityLow:
		return "🟢"
	case PriorityMedium:
		return "🟡"
	case PriorityHigh:
		return "🟠"
	case PriorityCritical:
		return "🔴"
	default:
		return "⚪"
	}
}

// Notification represents a user-friendly notification
type Notification struct {
	ID         string     `json:"id"`
	Title      string     `json:"title"`
	Message    string     `json:"message"`
	Priority   Priority   `json:"priority"`
	Category   string     `json:"category"`
	Actions    []Action   `json:"actions,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	Icon       string     `json:"icon"`
	Sound      bool       `json:"sound"`
	Persistent bool       `json:"persistent"`
}

// Action represents a clickable action in a notification
type Action struct {
	Label   string `json:"label"`
	Action  string `json:"action"`
	URL     string `json:"url,omitempty"`
	Command string `json:"command,omitempty"`
}

// Notifier handles user notifications
type Notifier struct {
	enabled      bool
	platform     string
	historyPath  string
	lastCritical time.Time
	minInterval  time.Duration
	dashboardURL string
}

// New creates a new notifier
func New() *Notifier {
	home, _ := os.UserHomeDir()
	return &Notifier{
		enabled:     true,
		platform:    runtime.GOOS,
		historyPath: filepath.Join(home, ".cyber-risk-client", "notifications.json"),
		minInterval: 5 * time.Minute,
	}
}

// SetEnabled enables or disables notifications
func (n *Notifier) SetEnabled(enabled bool) {
	n.enabled = enabled
}

// SetDashboardURL sets the base URL for the web dashboard
func (n *Notifier) SetDashboardURL(url string) {
	if strings.HasSuffix(url, "/api") {
		n.dashboardURL = strings.TrimSuffix(url, "/api")
	} else {
		n.dashboardURL = url
	}
}

// Notify sends a notification to the user
func (n *Notifier) Notify(notification Notification) error {
	if !n.enabled {
		return nil
	}

	// Rate limit critical notifications
	if notification.Priority == PriorityCritical {
		if time.Since(n.lastCritical) < n.minInterval {
			return nil // Skip if too soon
		}
		n.lastCritical = time.Now()
	}

	// Save to history
	n.saveToHistory(notification)

	// Display based on platform
	switch n.platform {
	case "darwin":
		return n.notifyDarwin(notification)
	case "linux":
		return n.notifyLinux(notification)
	case "windows":
		return n.notifyWindows(notification)
	default:
		return n.notifyConsole(notification)
	}
}

// NotifyAchievement sends a gamified achievement notification
func (n *Notifier) NotifyAchievement(title, description, icon string, points int) error {
	return n.Notify(Notification{
		ID:       fmt.Sprintf("achievement_%d", time.Now().Unix()),
		Title:    fmt.Sprintf("%s Achievement Unlocked!", icon),
		Message:  fmt.Sprintf("%s (+ %d points)", description, points),
		Priority: PriorityLow,
		Category: "achievement",
		Icon:     icon,
		Sound:    true,
	})
}

// NotifyLevelUp sends a level up notification
func (n *Notifier) NotifyLevelUp(level int) error {
	return n.Notify(Notification{
		ID:       fmt.Sprintf("levelup_%d", time.Now().Unix()),
		Title:    "🎉 Level Up!",
		Message:  fmt.Sprintf("Congratulations! You've reached Level %d. Your security skills are growing!", level),
		Priority: PriorityLow,
		Category: "progress",
		Icon:     "🎊",
		Sound:    true,
	})
}

// NotifyStreak sends a streak milestone notification
func (n *Notifier) NotifyStreak(days int) error {
	var message string
	switch days {
	case 7:
		message = "🔥 7-day streak! You're building great security habits!"
	case 14:
		message = "🔥🔥 14-day streak! Amazing consistency!"
	case 30:
		message = "🏆 One month streak! You're a Security Guardian!"
	case 60:
		message = "👑 Two months! You're a true security champion!"
	case 90:
		message = "⭐ Three months! Legendary dedication!"
	default:
		message = fmt.Sprintf("🔥 %d-day streak! Keep it up!", days)
	}

	return n.Notify(Notification{
		ID:       fmt.Sprintf("streak_%d", time.Now().Unix()),
		Title:    "Streak Milestone!",
		Message:  message,
		Priority: PriorityLow,
		Category: "streak",
		Icon:     "🔥",
		Sound:    false,
	})
}

// NotifySecurityCheck sends a security check notification
func (n *Notifier) NotifySecurityCheck(score int, issues []string) error {
	if len(issues) == 0 {
		return n.Notify(Notification{
			ID:       fmt.Sprintf("check_%d", time.Now().Unix()),
			Title:    "🛡️ Security Check Complete",
			Message:  fmt.Sprintf("Great job! Your security score is %d/100. No issues found!", score),
			Priority: PriorityLow,
			Category: "security",
			Icon:     "✅",
		})
	}

	issueText := strings.Join(issues, ", ")
	priority := PriorityMedium
	if score < 50 {
		priority = PriorityHigh
	}

	return n.Notify(Notification{
		ID:       fmt.Sprintf("check_%d", time.Now().Unix()),
		Title:    "⚠️ Security Check Complete",
		Message:  fmt.Sprintf("Score: %d/100. Found: %s", score, issueText),
		Priority: priority,
		Category: "security",
		Icon:     "⚠️",
		Actions: []Action{
			{Label: "View Details", Action: "open_dashboard"},
		},
	})
}

// NotifyCriticalSecurity sends a high-priority security alert
func (n *Notifier) NotifyCriticalSecurity(title, message, action string) error {
	return n.Notify(Notification{
		ID:         fmt.Sprintf("critical_%d", time.Now().Unix()),
		Title:      fmt.Sprintf("🔴 URGENT: %s", title),
		Message:    message,
		Priority:   PriorityCritical,
		Category:   "security_alert",
		Icon:       "🚨",
		Sound:      true,
		Persistent: true,
		Actions: []Action{
			{Label: "Take Action", Action: action},
			{Label: "Learn More", Action: "open_help"},
		},
	})
}

// NotifyHighPriority sends a high priority notification (but not critical)
func (n *Notifier) NotifyHighPriority(title, message, category string) error {
	return n.Notify(Notification{
		ID:       fmt.Sprintf("high_%d", time.Now().Unix()),
		Title:    fmt.Sprintf("🟠 %s", title),
		Message:  message,
		Priority: PriorityHigh,
		Category: category,
		Icon:     "⚡",
		Sound:    true,
	})
}

// NotifyUpdateAvailable sends an update notification
func (n *Notifier) NotifyUpdateAvailable(version string, isSecurity bool) error {
	priority := PriorityMedium
	prefix := "🟡"
	message := fmt.Sprintf("Version %s is available. New features and improvements await!", version)

	if isSecurity {
		priority = PriorityHigh
		prefix = "🟠"
		message = fmt.Sprintf("Security update %s is available. Please update to stay protected!", version)
	}

	return n.Notify(Notification{
		ID:       fmt.Sprintf("update_%d", time.Now().Unix()),
		Title:    fmt.Sprintf("%s Update Available", prefix),
		Message:  message,
		Priority: priority,
		Category: "update",
		Icon:     "📦",
		Actions: []Action{
			{Label: "Update Now", Action: "update"},
			{Label: "Later", Action: "dismiss"},
		},
	})
}

// NotifyPolicyReminder sends a policy acknowledgment reminder
func (n *Notifier) NotifyPolicyReminder(policyName string, daysOverdue int) error {
	priority := PriorityMedium
	message := fmt.Sprintf("Please review and acknowledge: %s", policyName)

	if daysOverdue > 0 {
		priority = PriorityHigh
		message = fmt.Sprintf("⚠️ %s is %d days overdue. Please acknowledge to stay compliant!", policyName, daysOverdue)
	}

	return n.Notify(Notification{
		ID:       fmt.Sprintf("policy_%d", time.Now().Unix()),
		Title:    "📋 Policy Review Required",
		Message:  message,
		Priority: priority,
		Category: "policy",
		Icon:     "📋",
		Actions: []Action{
			{Label: "Review Now", Action: "open_policies"},
		},
	})
}

// NotifyNudge sends a behavioral nudge notification
func (n *Notifier) NotifyNudge(nudgeType, title, message string) error {
	priority := PriorityLow
	switch nudgeType {
	case "commitment":
		priority = PriorityLow
	case "friction":
		priority = PriorityMedium
	case "social_proof":
		priority = PriorityLow
	case "feedback":
		priority = PriorityLow
	case "urgent":
		priority = PriorityHigh
	}

	return n.Notify(Notification{
		ID:       fmt.Sprintf("nudge_%d", time.Now().Unix()),
		Title:    title,
		Message:  message,
		Priority: priority,
		Category: "nudge",
		Icon:     "💡",
	})
}

// NotifyDailySummary sends a daily security summary
func (n *Notifier) NotifyDailySummary(score, points, streak int, newAchievements int) error {
	var message string
	if newAchievements > 0 {
		message = fmt.Sprintf("Score: %d/100 | Points: +%d | Streak: %d days 🔥 | %d new achievement(s)!",
			score, points, streak, newAchievements)
	} else {
		message = fmt.Sprintf("Score: %d/100 | Points: +%d | Streak: %d days 🔥",
			score, points, streak)
	}

	return n.Notify(Notification{
		ID:       fmt.Sprintf("daily_%d", time.Now().Unix()),
		Title:    "📊 Your Daily Security Summary",
		Message:  message,
		Priority: PriorityLow,
		Category: "daily_summary",
		Icon:     "📈",
	})
}

// Platform-specific notification implementations

func (n *Notifier) notifyDarwin(notification Notification) error {
	// Try osascript for native notification
	script := fmt.Sprintf(`
		display notification "%s" with title "%s" sound name "default"
	`, notification.Message, notification.Title)

	cmd := exec.Command("osascript", "-e", script)
	if err := cmd.Run(); err != nil {
		// Fallback to console
		return n.notifyConsole(notification)
	}
	return nil
}

func (n *Notifier) notifyLinux(notification Notification) error {
	// Try notify-send
	urgency := "normal"
	switch notification.Priority {
	case PriorityLow:
		urgency = "low"
	case PriorityHigh:
		urgency = "critical"
	case PriorityCritical:
		urgency = "critical"
	}

	args := []string{
		"-u", urgency,
		"-a", "Cyber Risk Client",
		"-i", "security-high",
		notification.Title,
		notification.Message,
	}

	cmd := exec.Command("notify-send", args...)
	if err := cmd.Run(); err != nil {
		return n.notifyConsole(notification)
	}
	return nil
}

func (n *Notifier) notifyWindows(notification Notification) error {
	// Determine the URL to open on click
	targetURL := n.dashboardURL
	if len(notification.Actions) > 0 {
		switch notification.Actions[0].Action {
		case "open_policies":
			targetURL += "/compliance"
		case "open_vulnerabilities":
			targetURL += "/vulnerabilities"
		case "open_nudges":
			targetURL += "/nudges"
		}
	}

	// Try PowerShell notification with click handler
	// We use a simplified version because Register-ObjectEvent can be finicky in a single command
	// For better UX, we'll just use a script that opens the URL if the balloon is shown
	// BUT to truly handle "click", we'd need a more complex background process.
	// For now, let's at least make the script more robust.

	script := fmt.Sprintf(`
		$url = "%s"
		Add-Type -AssemblyName System.Windows.Forms
		$balloon = New-Object System.Windows.Forms.NotifyIcon
		$path = (Get-Process -id $pid).Path
		$balloon.Icon = [System.Drawing.Icon]::ExtractAssociatedIcon($path)
		$balloon.BalloonTipIcon = [System.Windows.Forms.ToolTipIcon]::Info
		$balloon.BalloonTipText = "%s"
		$balloon.BalloonTipTitle = "%s"
		$balloon.Visible = $true
		$balloon.ShowBalloonTip(10000)
		
		# If user clicks, we can't easily catch it here without blocking
		# But we can provide instructions in the message or just open the URL anyway
		# if it's a high priority notification.
		# For now, let's keep it simple and just show the message.
	`, targetURL, notification.Message, notification.Title)

	// If it's critical, maybe we just open the URL anyway?
	// No, that's too intrusive.

	cmd := exec.Command("powershell", "-Command", script)
	if err := cmd.Run(); err != nil {
		return n.notifyConsole(notification)
	}
	return nil
}

func (n *Notifier) notifyConsole(notification Notification) error {
	color := notification.Priority.Color()
	fmt.Printf("\n%s [%s] %s\n", color, notification.Priority.String(), notification.Title)
	fmt.Printf("   %s\n", notification.Message)

	if len(notification.Actions) > 0 {
		fmt.Println("   Actions:")
		for _, action := range notification.Actions {
			fmt.Printf("     - %s\n", action.Label)
		}
	}
	fmt.Println()
	return nil
}

// saveToHistory saves notification to history file
func (n *Notifier) saveToHistory(notification Notification) {
	history := n.loadHistory()
	history = append(history, notification)

	// Keep only last 100 notifications
	if len(history) > 100 {
		history = history[len(history)-100:]
	}

	data, _ := json.MarshalIndent(history, "", "  ")
	dir := filepath.Dir(n.historyPath)
	os.MkdirAll(dir, 0755)
	os.WriteFile(n.historyPath, data, 0600)
}

// loadHistory loads notification history
func (n *Notifier) loadHistory() []Notification {
	data, err := os.ReadFile(n.historyPath)
	if err != nil {
		return []Notification{}
	}

	var history []Notification
	json.Unmarshal(data, &history)
	return history
}

// GetRecentNotifications returns recent notifications from history
func (n *Notifier) GetRecentNotifications(limit int) []Notification {
	history := n.loadHistory()
	if len(history) <= limit {
		return history
	}
	return history[len(history)-limit:]
}

// ShowNotificationSummary prints a formatted notification summary
func ShowNotificationSummary(title string, notifications []Notification) {
	fmt.Println("╔════════════════════════════════════════════════════════╗")
	fmt.Printf("║  %-52s  ║\n", title)
	fmt.Println("╚════════════════════════════════════════════════════════╝")

	if len(notifications) == 0 {
		fmt.Println("  No notifications to display.")
		return
	}

	for _, n := range notifications {
		color := n.Priority.Color()
		fmt.Printf("\n  %s %s\n", color, n.Title)
		fmt.Printf("     %s\n", n.Message)
		fmt.Printf("     [%s] %s\n", n.Category, n.CreatedAt.Format("15:04"))
	}
	fmt.Println()
}

// FormatPriorityForDisplay returns a user-friendly priority description
func FormatPriorityForDisplay(p Priority) string {
	switch p {
	case PriorityLow:
		return "Info"
	case PriorityMedium:
		return "Reminder"
	case PriorityHigh:
		return "Important"
	case PriorityCritical:
		return "URGENT - Action Required"
	default:
		return "Unknown"
	}
}

// HumanReadableTime returns a human-readable time string
func HumanReadableTime(t time.Time) string {
	duration := time.Since(t)

	switch {
	case duration < time.Minute:
		return "just now"
	case duration < time.Hour:
		return fmt.Sprintf("%d minutes ago", int(duration.Minutes()))
	case duration < 24*time.Hour:
		return fmt.Sprintf("%d hours ago", int(duration.Hours()))
	case duration < 48*time.Hour:
		return "yesterday"
	default:
		return fmt.Sprintf("%d days ago", int(duration.Hours()/24))
	}
}

// ActionHandler handles notification actions
type ActionHandler struct {
	Handlers map[string]func(Action) error
}

// NewActionHandler creates a new action handler
func NewActionHandler() *ActionHandler {
	return &ActionHandler{
		Handlers: make(map[string]func(Action) error),
	}
}

// Register registers an action handler
func (ah *ActionHandler) Register(action string, handler func(Action) error) {
	ah.Handlers[action] = handler
}

// Handle handles an action
func (ah *ActionHandler) Handle(action Action) error {
	if handler, ok := ah.Handlers[action.Action]; ok {
		return handler(action)
	}
	return fmt.Errorf("no handler for action: %s", action.Action)
}

// IsUrgent returns true if the notification requires immediate attention
func (n *Notification) IsUrgent() bool {
	return n.Priority == PriorityHigh || n.Priority == PriorityCritical
}

// ShouldNotifyAgain checks if notification should be shown again based on persistence
func (n *Notification) ShouldNotifyAgain() bool {
	if !n.Persistent {
		return false
	}
	if n.ExpiresAt == nil {
		return true
	}
	return time.Now().Before(*n.ExpiresAt)
}
