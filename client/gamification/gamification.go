package gamification

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Achievement represents a unlockable achievement
type Achievement struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Icon        string    `json:"icon"`
	Points      int       `json:"points"`
	UnlockedAt  *time.Time `json:"unlocked_at,omitempty"`
	Category    string    `json:"category"`
	Rarity      string    `json:"rarity"` // common, rare, epic, legendary
}

// UserStats tracks user's gamification progress
type UserStats struct {
	TotalPoints      int                 `json:"total_points"`
	CurrentStreak    int                 `json:"current_streak"`
	LongestStreak    int                 `json:"longest_streak"`
	LastActiveDate   string              `json:"last_active_date"`
	Achievements     []string            `json:"achievements"` // list of unlocked achievement IDs
	Badges           []Badge             `json:"badges"`
	Level            int                 `json:"level"`
	LevelProgress    int                 `json:"level_progress"` // 0-100
	SecurityScore    int                 `json:"security_score"` // 0-100
	ActionsTaken     map[string]int      `json:"actions_taken"`  // action type -> count
}

// Badge represents a visual badge earned by the user
type Badge struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Icon        string    `json:"icon"`
	Color       string    `json:"color"`
	EarnedAt    time.Time `json:"earned_at"`
}

// GamificationManager handles user progress and achievements
type GamificationManager struct {
	stats      *UserStats
	dataPath   string
	achievements map[string]Achievement
}

// New creates a new gamification manager
func New(dataPath string) *GamificationManager {
	gm := &GamificationManager{
		dataPath:     dataPath,
		achievements: defineAchievements(),
	}
	gm.loadStats()
	return gm
}

// DefaultDataPath returns the default path for gamification data
func DefaultDataPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "gamification.json"
	}
	return filepath.Join(home, ".cyber-risk-client", "gamification.json")
}

// GetStats returns current user stats
func (gm *GamificationManager) GetStats() *UserStats {
	return gm.stats
}

// AddPoints adds points to user's total and checks for level up
func (gm *GamificationManager) AddPoints(points int, action string) (bool, []Achievement) {
	gm.stats.TotalPoints += points
	gm.stats.ActionsTaken[action]++
	
	// Update streak
	gm.updateStreak()
	
	// Check for new achievements
	newAchievements := gm.checkAchievements()
	
	// Update level
	leveledUp := gm.updateLevel()
	
	// Update security score based on actions
	gm.updateSecurityScore(action, points)
	
	gm.saveStats()
	
	return leveledUp, newAchievements
}

// RecordSecurityAction records a security action and returns points earned
func (gm *GamificationManager) RecordSecurityAction(actionType string, description string) (int, []Achievement) {
	points := calculateActionPoints(actionType)
	leveledUp, achievements := gm.AddPoints(points, actionType)
	
	// Mark as active today
	gm.stats.LastActiveDate = time.Now().Format("2006-01-02")
	gm.saveStats()
	
	if leveledUp {
		achievements = append(achievements, gm.createLevelUpAchievement())
	}
	
	return points, achievements
}

// GetDailyStatus returns the current daily status for display
func (gm *GamificationManager) GetDailyStatus() DailyStatus {
	return DailyStatus{
		Points:        gm.stats.TotalPoints,
		Level:         gm.stats.Level,
		Streak:        gm.stats.CurrentStreak,
		SecurityScore: gm.stats.SecurityScore,
		LevelProgress: gm.stats.LevelProgress,
		NextLevelPoints: (gm.stats.Level * 100) - (gm.stats.TotalPoints % 100),
	}
}

// GetUnlockedAchievements returns all unlocked achievements
func (gm *GamificationManager) GetUnlockedAchievements() []Achievement {
	var unlocked []Achievement
	for _, id := range gm.stats.Achievements {
		if ach, ok := gm.achievements[id]; ok {
			unlocked = append(unlocked, ach)
		}
	}
	return unlocked
}

// GetLockedAchievements returns achievements not yet unlocked
func (gm *GamificationManager) GetLockedAchievements() []Achievement {
	var locked []Achievement
	for id, ach := range gm.achievements {
		if !contains(gm.stats.Achievements, id) {
			locked = append(locked, ach)
		}
	}
	return locked
}

// DailyStatus represents the status to show to the user daily
type DailyStatus struct {
	Points          int `json:"points"`
	Level           int `json:"level"`
	Streak          int `json:"streak"`
	SecurityScore   int `json:"security_score"`
	LevelProgress   int `json:"level_progress"`
	NextLevelPoints int `json:"next_level_points"`
}

func (gm *GamificationManager) loadStats() {
	data, err := os.ReadFile(gm.dataPath)
	if err != nil {
		gm.stats = &UserStats{
			TotalPoints:   0,
			CurrentStreak: 0,
			LongestStreak: 0,
			Achievements:  []string{},
			Badges:        []Badge{},
			Level:         1,
			SecurityScore: 50,
			ActionsTaken:  make(map[string]int),
		}
		return
	}
	
	var stats UserStats
	if err := json.Unmarshal(data, &stats); err != nil {
		gm.stats = &UserStats{
			ActionsTaken: make(map[string]int),
			Level:        1,
		}
		return
	}
	gm.stats = &stats
	if gm.stats.ActionsTaken == nil {
		gm.stats.ActionsTaken = make(map[string]int)
	}
}

func (gm *GamificationManager) saveStats() {
	dir := filepath.Dir(gm.dataPath)
	os.MkdirAll(dir, 0755)
	
	data, _ := json.MarshalIndent(gm.stats, "", "  ")
	os.WriteFile(gm.dataPath, data, 0600)
}

func (gm *GamificationManager) updateStreak() {
	today := time.Now().Format("2006-01-02")
	lastActive := gm.stats.LastActiveDate
	
	if lastActive == "" {
		gm.stats.CurrentStreak = 1
	} else if lastActive == today {
		// Already active today, no change
		return
	} else {
		lastDate, _ := time.Parse("2006-01-02", lastActive)
		todayDate, _ := time.Parse("2006-01-02", today)
		
		daysDiff := int(todayDate.Sub(lastDate).Hours() / 24)
		
		if daysDiff == 1 {
			// Consecutive day
			gm.stats.CurrentStreak++
			if gm.stats.CurrentStreak > gm.stats.LongestStreak {
				gm.stats.LongestStreak = gm.stats.CurrentStreak
			}
		} else if daysDiff > 1 {
			// Streak broken
			gm.stats.CurrentStreak = 1
		}
	}
	
	gm.stats.LastActiveDate = today
}

func (gm *GamificationManager) updateLevel() bool {
	// Simple level formula: level = 1 + points / 100
	newLevel := 1 + gm.stats.TotalPoints/100
	oldLevel := gm.stats.Level
	
	if newLevel > oldLevel {
		gm.stats.Level = newLevel
		gm.stats.LevelProgress = 0
		return true
	}
	
	// Calculate progress to next level
	pointsInCurrentLevel := gm.stats.TotalPoints % 100
	gm.stats.LevelProgress = pointsInCurrentLevel
	
	return false
}

func (gm *GamificationManager) updateSecurityScore(action string, points int) {
	// Base security score on level and achievements
	baseScore := 50 + (gm.stats.Level * 5)
	
	// Bonus for streak
	streakBonus := gm.stats.CurrentStreak
	if streakBonus > 10 {
		streakBonus = 10
	}
	
	// Bonus for achievements
	achievementBonus := len(gm.stats.Achievements) * 2
	if achievementBonus > 20 {
		achievementBonus = 20
	}
	
	newScore := baseScore + streakBonus + achievementBonus
	if newScore > 100 {
		newScore = 100
	}
	if newScore < 0 {
		newScore = 0
	}
	
	gm.stats.SecurityScore = newScore
}

func (gm *GamificationManager) checkAchievements() []Achievement {
	var newAchievements []Achievement
	
	for id, ach := range gm.achievements {
		if contains(gm.stats.Achievements, id) {
			continue
		}
		
		if gm.meetsRequirements(ach) {
			now := time.Now()
			ach.UnlockedAt = &now
			gm.stats.Achievements = append(gm.stats.Achievements, id)
			newAchievements = append(newAchievements, ach)
		}
	}
	
	return newAchievements
}

func (gm *GamificationManager) meetsRequirements(ach Achievement) bool {
	switch ach.ID {
	case "first_heartbeat":
		return gm.stats.ActionsTaken["heartbeat"] >= 1
	case "heartbeat_streak_7":
		return gm.stats.CurrentStreak >= 7
	case "heartbeat_streak_30":
		return gm.stats.CurrentStreak >= 30
	case "security_sentinel":
		return gm.stats.ActionsTaken["security_check"] >= 10
	case "mfa_protector":
		return gm.stats.ActionsTaken["mfa_enabled"] >= 1
	case "encryption_guardian":
		return gm.stats.ActionsTaken["disk_encrypted"] >= 1
	case "firewall_defender":
		return gm.stats.ActionsTaken["firewall_active"] >= 1
	case "phishing_hunter":
		return gm.stats.ActionsTaken["phishing_reported"] >= 3
	case "policy_acknowledger":
		return gm.stats.ActionsTaken["policy_acknowledged"] >= 5
	case "security_champion":
		return gm.stats.SecurityScore >= 90
	case "level_5_reached":
		return gm.stats.Level >= 5
	case "level_10_reached":
		return gm.stats.Level >= 10
	case "point_collector":
		return gm.stats.TotalPoints >= 500
	case "point_master":
		return gm.stats.TotalPoints >= 1000
	default:
		return false
	}
}

func (gm *GamificationManager) createLevelUpAchievement() Achievement {
	return Achievement{
		ID:          fmt.Sprintf("level_%d_reached", gm.stats.Level),
		Name:        fmt.Sprintf("Reached Level %d!", gm.stats.Level),
		Description: fmt.Sprintf("Congratulations! You've reached level %d.", gm.stats.Level),
		Icon:        "🎉",
		Points:      0,
		Category:    "progress",
		Rarity:      "common",
	}
}

func defineAchievements() map[string]Achievement {
	return map[string]Achievement{
		"first_heartbeat": {
			ID:          "first_heartbeat",
			Name:        "First Steps",
			Description: "Your device is now protected and reporting to the security platform.",
			Icon:        "🛡️",
			Points:      10,
			Category:    "getting_started",
			Rarity:      "common",
		},
		"heartbeat_streak_7": {
			ID:          "heartbeat_streak_7",
			Name:        "Week Warrior",
			Description: "7 days of continuous security monitoring! Keep it up!",
			Icon:        "🔥",
			Points:      25,
			Category:    "streak",
			Rarity:      "rare",
		},
		"heartbeat_streak_30": {
			ID:          "heartbeat_streak_30",
			Name:        "Security Guardian",
			Description: "A whole month of being security-conscious! Amazing dedication!",
			Icon:        "🏆",
			Points:      100,
			Category:    "streak",
			Rarity:      "epic",
		},
		"security_sentinel": {
			ID:          "security_sentinel",
			Name:        "Security Sentinel",
			Description: "Completed 10 security checks. You're keeping your device safe!",
			Icon:        "👁️",
			Points:      30,
			Category:    "security",
			Rarity:      "rare",
		},
		"mfa_protector": {
			ID:          "mfa_protector",
			Name:        "Double Lock Expert",
			Description: "Multi-factor authentication is enabled. Your accounts are much safer!",
			Icon:        "🔐",
			Points:      50,
			Category:    "security",
			Rarity:      "epic",
		},
		"encryption_guardian": {
			ID:          "encryption_guardian",
			Name:        "Data Guardian",
			Description: "Your disk is encrypted. Even if your device is lost, your data is safe!",
			Icon:        "💾",
			Points:      40,
			Category:    "security",
			Rarity:      "epic",
		},
		"firewall_defender": {
			ID:          "firewall_defender",
			Name:        "Network Defender",
			Description: "Firewall is active, blocking unauthorized access attempts.",
			Icon:        "🔥",
			Points:      30,
			Category:    "security",
			Rarity:      "rare",
		},
		"phishing_hunter": {
			ID:          "phishing_hunter",
			Name:        "Phishing Hunter",
			Description: "Reported 3 suspicious emails. You're helping protect the whole team!",
			Icon:        "🎣",
			Points:      60,
			Category:    "security",
			Rarity:      "epic",
		},
		"policy_acknowledger": {
			ID:          "policy_acknowledger",
			Name:        "Policy Pro",
			Description: "Acknowledged 5 security policies. Knowledge is power!",
			Icon:        "📋",
			Points:      25,
			Category:    "compliance",
			Rarity:      "rare",
		},
		"security_champion": {
			ID:          "security_champion",
			Name:        "Security Champion",
			Description: "Achieved a security score of 90+. You're a role model for security!",
			Icon:        "👑",
			Points:      100,
			Category:    "mastery",
			Rarity:      "legendary",
		},
		"point_collector": {
			ID:          "point_collector",
			Name:        "Point Collector",
			Description: "Earned 500 points. You're on your way to becoming a security master!",
			Icon:        "💎",
			Points:      0,
			Category:    "progress",
			Rarity:      "rare",
		},
		"point_master": {
			ID:          "point_master",
			Name:        "Point Master",
			Description: "Earned 1000 points! Incredible dedication to security!",
			Icon:        "⭐",
			Points:      0,
			Category:    "progress",
			Rarity:      "legendary",
		},
	}
}

func calculateActionPoints(actionType string) int {
	points := map[string]int{
		"heartbeat":           5,
		"security_check":      10,
		"mfa_enabled":         50,
		"disk_encrypted":      40,
		"firewall_active":     30,
		"antivirus_active":    20,
		"screen_lock_enabled": 15,
		"phishing_reported":   25,
		"policy_acknowledged": 10,
		"training_completed":  30,
		"password_changed":    20,
		"update_installed":    15,
		"vulnerability_fixed": 40,
	}
	
	if p, ok := points[actionType]; ok {
		return p
	}
	return 5
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
