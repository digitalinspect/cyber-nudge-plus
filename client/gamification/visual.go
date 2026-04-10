package gamification

import (
	"fmt"
	"strings"
)

// VisualFeedback provides visual representations of security status
type VisualFeedback struct{}

// NewVisualFeedback creates a new visual feedback helper
func NewVisualFeedback() *VisualFeedback {
	return &VisualFeedback{}
}

// RenderSecurityScore returns an ASCII art representation of security score
func (vf *VisualFeedback) RenderSecurityScore(score int) string {
	var sb strings.Builder
	
	// Score emoji
	emoji := vf.GetScoreEmoji(score)
	
	// Progress bar
	progressBar := vf.RenderProgressBar(score, 100, 30)
	
	sb.WriteString(fmt.Sprintf("\n%s Your Security Score: %d/100\n", emoji, score))
	sb.WriteString(fmt.Sprintf("%s\n", progressBar))
	sb.WriteString(fmt.Sprintf("Status: %s\n", vf.GetScoreLabel(score)))
	
	return sb.String()
}

// RenderProgressBar creates a visual progress bar
func (vf *VisualFeedback) RenderProgressBar(current, max, width int) string {
	if max <= 0 {
		max = 100
	}
	if width <= 0 {
		width = 20
	}
	
	filled := (current * width) / max
	if filled > width {
		filled = width
	}
	if filled < 0 {
		filled = 0
	}
	
	empty := width - filled
	
	// Choose color based on percentage
	var filledChar, emptyChar string
	percentage := float64(current) / float64(max)
	
	switch {
	case percentage >= 0.8:
		filledChar = "█"
		emptyChar = "░"
	case percentage >= 0.5:
		filledChar = "▓"
		emptyChar = "░"
	default:
		filledChar = "▒"
		emptyChar = "░"
	}
	
	bar := strings.Repeat(filledChar, filled) + strings.Repeat(emptyChar, empty)
	return fmt.Sprintf("[%s] %d%%", bar, int(percentage*100))
}

// GetScoreEmoji returns an emoji based on score
func (vf *VisualFeedback) GetScoreEmoji(score int) string {
	switch {
	case score >= 90:
		return "🏆"
	case score >= 80:
		return "🛡️"
	case score >= 70:
		return "🔒"
	case score >= 60:
		return "⚠️"
	case score >= 40:
		return "🔓"
	default:
		return "🚨"
	}
}

// GetScoreLabel returns a human-readable label for the score
func (vf *VisualFeedback) GetScoreLabel(score int) string {
	switch {
	case score >= 90:
		return "Excellent - You're a Security Champion!"
	case score >= 80:
		return "Good - Keep up the great work!"
	case score >= 70:
		return "Fair - Room for improvement"
	case score >= 60:
		return "Needs Attention - Some issues to fix"
	case score >= 40:
		return "Poor - Security improvements needed"
	default:
		return "Critical - Immediate action required!"
	}
}

// RenderStreak shows the current streak visually
func (vf *VisualFeedback) RenderStreak(days int) string {
	var sb strings.Builder
	
	// Fire emoji based on streak length
	fires := days / 7
	if fires > 5 {
		fires = 5
	}
	if fires < 1 {
		fires = 1
	}
	
	fireString := strings.Repeat("🔥", fires)
	
	sb.WriteString(fmt.Sprintf("\n%s Streak: %d days\n", fireString, days))
	
	// Motivational message
	message := vf.GetStreakMessage(days)
	sb.WriteString(fmt.Sprintf("💪 %s\n", message))
	
	return sb.String()
}

// GetStreakMessage returns an encouraging message based on streak
func (vf *VisualFeedback) GetStreakMessage(days int) string {
	switch {
	case days >= 90:
		return "Incredible! You're a security legend!"
	case days >= 60:
		return "Outstanding dedication! Keep the fire burning!"
	case days >= 30:
		return "One month! You're building rock-solid habits!"
	case days >= 14:
		return "Two weeks! You're on fire!"
	case days >= 7:
		return "One week down! Great start!"
	case days >= 3:
		return "Building momentum! Keep going!"
	case days >= 1:
		return "Every day counts! You're doing great!"
	default:
		return "Start your streak today!"
	}
}

// RenderLevel shows the current level visually
func (vf *VisualFeedback) RenderLevel(level int, progress int) string {
	var sb strings.Builder
	
	// Level stars
	stars := level / 5
	if stars > 10 {
		stars = 10
	}
	
	starString := strings.Repeat("⭐", stars)
	
	sb.WriteString(fmt.Sprintf("\n🎮 Level %d %s\n", level, starString))
	
	// Progress to next level
	progressBar := vf.RenderProgressBar(progress, 100, 25)
	sb.WriteString(fmt.Sprintf("   To next level: %s\n", progressBar))
	
	return sb.String()
}

// RenderAchievement displays an achievement unlock
func (vf *VisualFeedback) RenderAchievement(achievement Achievement) string {
	var sb strings.Builder
	
	// Box drawing
	sb.WriteString("\n╔════════════════════════════════════════════════════════╗\n")
	sb.WriteString(fmt.Sprintf("║  🎉 ACHIEVEMENT UNLOCKED! %-29s ║\n", ""))
	sb.WriteString("╠════════════════════════════════════════════════════════╣\n")
	sb.WriteString(fmt.Sprintf("║  %s %-50s ║\n", achievement.Icon, achievement.Name))
	sb.WriteString(fmt.Sprintf("║  %-54s ║\n", ""))
	sb.WriteString(fmt.Sprintf("║  %-54s ║\n", achievement.Description))
	sb.WriteString(fmt.Sprintf("║  %-54s ║\n", ""))
	sb.WriteString(fmt.Sprintf("║  Points: +%-42d ║\n", achievement.Points))
	sb.WriteString(fmt.Sprintf("║  Rarity: %-43s ║\n", strings.ToUpper(achievement.Rarity)))
	sb.WriteString("╚════════════════════════════════════════════════════════╝\n")
	
	return sb.String()
}

// RenderDailyStatus shows a comprehensive daily status
func (vf *VisualFeedback) RenderDailyStatus(status DailyStatus) string {
	var sb strings.Builder
	
	sb.WriteString("\n")
	sb.WriteString("╔════════════════════════════════════════════════════════╗\n")
	sb.WriteString("║           📊 YOUR SECURITY DASHBOARD                   ║\n")
	sb.WriteString("╠════════════════════════════════════════════════════════╣\n")
	
	// Security Score
	scoreEmoji := vf.GetScoreEmoji(status.SecurityScore)
	scoreBar := vf.RenderProgressBar(status.SecurityScore, 100, 25)
	sb.WriteString(fmt.Sprintf("║  %s Security Score: %-5d                              ║\n", scoreEmoji, status.SecurityScore))
	sb.WriteString(fmt.Sprintf("║     %s                 ║\n", scoreBar))
	sb.WriteString(fmt.Sprintf("║     %-52s ║\n", vf.GetScoreLabel(status.SecurityScore)))
	sb.WriteString("╠════════════════════════════════════════════════════════╣\n")
	
	// Level
	sb.WriteString(fmt.Sprintf("║  🎮 Level: %-3d                                         ║\n", status.Level))
	levelBar := vf.RenderProgressBar(status.LevelProgress, 100, 25)
	sb.WriteString(fmt.Sprintf("║     Progress: %s            ║\n", levelBar))
	sb.WriteString(fmt.Sprintf("║     Next level in: %-4d points                         ║\n", status.NextLevelPoints))
	sb.WriteString("╠════════════════════════════════════════════════════════╣\n")
	
	// Streak
	fires := status.Streak / 7
	if fires < 1 {
		fires = 1
	}
	if fires > 5 {
		fires = 5
	}
	fireString := strings.Repeat("🔥", fires)
	sb.WriteString(fmt.Sprintf("║  %s Streak: %-3d days                                  ║\n", fireString, status.Streak))
	sb.WriteString(fmt.Sprintf("║     %-52s ║\n", vf.GetStreakMessage(status.Streak)))
	sb.WriteString("╠════════════════════════════════════════════════════════╣\n")
	
	// Total Points
	sb.WriteString(fmt.Sprintf("║  💎 Total Points: %-6d                               ║\n", status.Points))
	sb.WriteString("╚════════════════════════════════════════════════════════╝\n")
	
	return sb.String()
}

// RenderSecurityIssues displays security issues in a user-friendly way
func (vf *VisualFeedback) RenderSecurityIssues(issues []string) string {
	if len(issues) == 0 {
		return "\n✅ All security checks passed! Great job!\n"
	}
	
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("\n⚠️  Found %d security issue(s) to address:\n\n", len(issues)))
	
	for i, issue := range issues {
		priority := vf.getIssuePriority(issue)
		icon := vf.getPriorityIcon(priority)
		sb.WriteString(fmt.Sprintf("  %d. %s %s\n", i+1, icon, issue))
	}
	
	sb.WriteString("\n💡 Tip: Fixing these issues will improve your security score!\n")
	
	return sb.String()
}

// getIssuePriority determines the priority of an issue based on keywords
func (vf *VisualFeedback) getIssuePriority(issue string) string {
	lower := strings.ToLower(issue)
	
	criticalKeywords := []string{"critical", "urgent", "immediate", "breach", "compromised"}
	for _, kw := range criticalKeywords {
		if strings.Contains(lower, kw) {
			return "critical"
		}
	}
	
	highKeywords := []string{"high", "disabled", "off", "missing", "vulnerable"}
	for _, kw := range highKeywords {
		if strings.Contains(lower, kw) {
			return "high"
		}
	}
	
	return "medium"
}

// getPriorityIcon returns an icon based on priority
func (vf *VisualFeedback) getPriorityIcon(priority string) string {
	switch priority {
	case "critical":
		return "🔴"
	case "high":
		return "🟠"
	case "medium":
		return "🟡"
	default:
		return "⚪"
	}
}

// RenderWelcomeMessage shows a welcome message for new users
func (vf *VisualFeedback) RenderWelcomeMessage() string {
	return `
╔════════════════════════════════════════════════════════╗
║                                                        ║
║   🛡️  Welcome to Cyber Risk Protection!  🛡️           ║
║                                                        ║
║   Your security journey starts now.                    ║
║                                                        ║
║   You'll earn points, unlock achievements, and         ║
║   build a security streak by keeping your device       ║
║   protected.                                           ║
║                                                        ║
║   Let's make security a habit! 💪                      ║
║                                                        ║
╚════════════════════════════════════════════════════════╝
`
}

// RenderLevelUp shows a level up celebration
func (vf *VisualFeedback) RenderLevelUp(level int) string {
	return fmt.Sprintf(`
╔════════════════════════════════════════════════════════╗
║                                                        ║
║   🎉🎉🎉  LEVEL UP!  🎉🎉🎉                           ║
║                                                        ║
║   Congratulations! You've reached Level %d!           ║
║                                                        ║
║   %s                                                   ║
║                                                        ║
╚════════════════════════════════════════════════════════╝
`, level, vf.GetLevelUpMessage(level))
}

// GetLevelUpMessage returns a message based on level
func (vf *VisualFeedback) GetLevelUpMessage(level int) string {
	switch {
	case level >= 20:
		return "LEGENDARY! You're a true security master! 🏆"
	case level >= 15:
		return "Incredible progress! You're unstoppable! 💪"
	case level >= 10:
		return "Amazing! You're becoming a security expert! ⭐"
	case level >= 5:
		return "Great work! Your security habits are forming! 🔥"
	default:
		return "Keep going! Every level makes you safer! 🚀"
	}
}

// CompactStatus returns a single-line status summary
func (vf *VisualFeedback) CompactStatus(score, level, streak int) string {
	return fmt.Sprintf("🛡️ %d/100 | 🎮 L%d | 🔥 %d days", score, level, streak)
}
