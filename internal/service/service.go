package service

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/digitalinspect/cyber-nudge-plus/internal/db"
	"github.com/digitalinspect/cyber-nudge-plus/internal/models"
	"golang.org/x/crypto/bcrypt"
)

var JWT_SECRET = []byte("your-highly-secure-secret-key-change-me")

type RiskService struct {
	cveCache  []models.CVEFeedItem
	cveExpiry time.Time
}

func NewRiskService() *RiskService {
	return &RiskService{}
}

// this is for fetch all cves from the api and with cache send via api
func (s *RiskService) FetchLatestCVEs() ([]models.CVEFeedItem, error) {
	if len(s.cveCache) > 0 && time.Now().Before(s.cveExpiry) {
		fmt.Println("CVE Cache Hit")
		return s.cveCache, nil
	}

	url := "https://cve.circl.lu/api/last"
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status: %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var circlCVEs []models.CirclCVEItem
	if err := json.Unmarshal(body, &circlCVEs); err != nil {
		return nil, err
	}

	var cves []models.CVEFeedItem
	for _, item := range circlCVEs {
		cve := models.CVEFeedItem{
			ID:        item.ID,
			Details:   item.Details,
			Published: item.Published,
			Modified:  item.Modified,
			Aliases:   item.Aliases,
			Severity:  item.DatabaseSpecific.Severity,
		}
		if cve.Severity == "" {
			cve.Severity = "UNKNOWN"
		}
		cves = append(cves, cve)
	}

	s.cveCache = cves
	s.cveExpiry = time.Now().Add(15 * time.Minute)

	return cves, nil
}

func (s *RiskService) GetVulnerabilities() []models.Vulnerability {
	var vulns []models.Vulnerability
	db.DB.Find(&vulns)
	return vulns
}

func (s *RiskService) GetAssets() []models.Asset {
	var assets []models.Asset
	db.DB.Find(&assets)
	return assets
}

func (s *RiskService) GetAssetByID(id uint) (models.Asset, error) {
	var asset models.Asset
	if err := db.DB.First(&asset, id).Error; err != nil {
		return asset, err
	}
	return asset, nil
}

func (s *RiskService) CreateAsset(asset models.Asset) error {
	return db.DB.Create(&asset).Error
}

func (s *RiskService) GetDashboardStats() models.DashboardStats {
	var vulns []models.Vulnerability
	db.DB.Find(&vulns)

	var assets []models.Asset
	db.DB.Find(&assets)

	// Calculate system health based on actual vulnerabilities
	// Start at 100 and deduct based on open vulnerabilities
	systemHealth := s.calculateSystemHealth(vulns, assets)

	stats := models.DashboardStats{
		RiskScore: models.RiskScore{
			Score:       s.calculateOverallRisk(vulns),
			Level:       s.getRiskLevel(s.calculateOverallRisk(vulns)),
			Trend:       "Stable",
			ChangeValue: 0,
		},
		InProgressCount: 0,
		ResolvedCount:   0,
		SystemHealth:    systemHealth,
		TotalAssets:     len(assets),
		ActiveDevices:   len(assets),
	}

	for _, v := range vulns {
		if v.Severity == "Critical" {
			stats.CriticalCount++
		} else if v.Severity == "High" {
			stats.HighCount++
		}
		if v.Status == "In Progress" {
			stats.InProgressCount++
		} else if v.Status == "Resolved" {
			stats.ResolvedCount++
		}
	}

	return stats
}

func (s *RiskService) calculateSystemHealth(vulns []models.Vulnerability, assets []models.Asset) float64 {
	if len(assets) == 0 {
		return 100.0
	}

	// Calculate health based on open vulnerabilities
	var criticalOpen, highOpen, mediumOpen int
	for _, v := range vulns {
		if v.Status == "Resolved" {
			continue
		}
		switch v.Severity {
		case "Critical":
			criticalOpen++
		case "High":
			highOpen++
		case "Medium":
			mediumOpen++
		}
	}

	// Deduct health points: Critical=-5, High=-2, Medium=-0.5 per vulnerability
	deduction := float64(criticalOpen)*5.0 + float64(highOpen)*2.0 + float64(mediumOpen)*0.5
	
	health := 100.0 - deduction
	if health < 0 {
		health = 0
	}
	if health > 100 {
		health = 100
	}
	
	return health
}

func (s *RiskService) calculateOverallRisk(vulns []models.Vulnerability) int {
	if len(vulns) == 0 {
		return 100
	}
	score := 100
	for _, v := range vulns {
		switch v.Severity {
		case "Critical":
			score -= 15
		case "High":
			score -= 10
		case "Medium":
			score -= 5
		}
	}
	if score < 0 {
		return 0
	}
	return score
}

func (s *RiskService) getRiskLevel(score int) string {
	if score > 80 {
		return "Low"
	}
	if score > 60 {
		return "Medium"
	}
	if score > 40 {
		return "High"
	}
	return "Critical"
}

func (s *RiskService) TriggerNetworkScan() {
	// do nothing here just print something
	fmt.Println("Recalculating risk from DB...")
}

// news servece for getting news
type NewsService struct {
	newsCache  []models.NewsItem
	newsExpiry time.Time
}

func NewNewsService() *NewsService {
	return &NewsService{}
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

type RSSChannel struct {
	Items []RSSItem `xml:"item"`
}

type RSS struct {
	Channel RSSChannel `xml:"channel"`
}

func (s *NewsService) FetchLatestNews() ([]models.NewsItem, error) {
	// Cache hit?
	if len(s.newsCache) > 0 && time.Now().Before(s.newsExpiry) {
		fmt.Println("News Cache Hit")
		return s.newsCache, nil
	}

	url := "https://feeds.feedburner.com/TheHackersNews"
	client := http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		// Return empty array instead of mock data in production
		return []models.NewsItem{}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return []models.NewsItem{}, nil
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return []models.NewsItem{}, nil
	}

	var rss RSS
	if err := xml.Unmarshal(body, &rss); err != nil {
		return []models.NewsItem{}, nil
	}

	var news []models.NewsItem
	for _, item := range rss.Channel.Items {
		// Parse date - simplified for production
		publishedAt, _ := time.Parse(time.RFC1123Z, item.PubDate)
		if publishedAt.IsZero() {
			publishedAt, _ = time.Parse(time.RFC1123, item.PubDate)
		}

		news = append(news, models.NewsItem{
			Title:       item.Title,
			Link:        item.Link,
			Source:      "The Hacker News",
			PublishedAt: publishedAt,
			Description: item.Description,
		})
	}

	if len(news) == 0 {
		return []models.NewsItem{}, nil
	}

	// Update Cache (30 min)
	s.newsCache = news
	s.newsExpiry = time.Now().Add(30 * time.Minute)

	return news, nil
}



// user servece for auth and login
type UserService struct{}

func NewUserService() *UserService {
	return &UserService{}
}

func (s *UserService) Authenticate(username, password string) (string, *models.User, error) {
	var user models.User
	if err := db.DB.Where("username = ?", username).First(&user).Error; err != nil {
		return "", nil, fmt.Errorf("user not found")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", nil, fmt.Errorf("invalid password")
	}

	// Create JWT token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":  user.ID,
		"username": user.Username,
		"role":     user.Role,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString(JWT_SECRET)
	if err != nil {
		return "", nil, err
	}

	return tokenString, &user, nil
}

func (s *UserService) CreateUser(username, password, role string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user := models.User{
		Username: username,
		Password: string(hashedPassword),
		Role:     role,
	}
	return db.DB.Create(&user).Error
}

func (s *UserService) GetAllUsers() []models.User {
	var users []models.User
	db.DB.Find(&users)
	return users
}
