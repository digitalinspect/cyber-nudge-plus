package service

import (
	"strings"

	"github.com/digitalinspect/cyber-nudge-plus/internal/db"
	"github.com/digitalinspect/cyber-nudge-plus/internal/models"
)

type CVECorrelationService struct{}

func NewCVECorrelationService() *CVECorrelationService {
	return &CVECorrelationService{}
}

func (s *CVECorrelationService) CorrelateCVEsToAssets() []map[string]interface{} {
	assets := s.GetAssets()
	cves, _ := NewRiskService().FetchLatestCVEs()

	var correlations []map[string]interface{}
	for _, cve := range cves {
		for _, asset := range assets {
			matchScore := s.calculateMatch(cve, asset)
			if matchScore > 0 {
				correlations = append(correlations, map[string]interface{}{
					"cve_id":      cve.ID,
					"severity":    cve.Severity,
					"asset_id":    asset.ID,
					"asset_name":  asset.Name,
					"asset_os":    asset.OS,
					"match_score": matchScore,
					"reason":      s.matchReason(cve, asset),
				})
			}
		}
	}
	return correlations
}

func (s *CVECorrelationService) GetAssets() []models.Asset {
	var assets []models.Asset
	db.DB.Find(&assets)
	return assets
}

func (s *CVECorrelationService) calculateMatch(cve models.CVEFeedItem, asset models.Asset) int {
	score := 0
	detailsLower := strings.ToLower(cve.Details)
	osLower := strings.ToLower(asset.OS)
	nameLower := strings.ToLower(asset.Name)

	// OS keyword matching
	osKeywords := map[string][]string{
		"windows": {"windows", "microsoft", "active directory", "exchange", "iis"},
		"ubuntu":  {"ubuntu", "debian", "linux", "apache", "nginx"},
		"rhel":    {"red hat", "rhel", "centos", "fedora", "linux"},
		"centos":  {"centos", "red hat", "rhel", "linux"},
		"ios":     {"ios", "apple", "iphone", "ipad"},
		"android": {"android", "linux"},
	}

	for osPrefix, keywords := range osKeywords {
		if strings.Contains(osLower, osPrefix) {
			for _, kw := range keywords {
				if strings.Contains(detailsLower, kw) {
					score += 20
				}
			}
		}
	}

	// Software matching based on asset type
	typeKeywords := map[string][]string{
		"server":     {"server", "service", "daemon", "remote code", "rce"},
		"workstation":{"workstation", "desktop", "browser", "office"},
		"mobile":     {"mobile", "ios", "android", "app"},
		"vm":         {"virtual", "vm", "hypervisor", "container"},
	}

	for typePrefix, keywords := range typeKeywords {
		if strings.Contains(strings.ToLower(asset.Type), typePrefix) {
			for _, kw := range keywords {
				if strings.Contains(detailsLower, kw) {
					score += 10
				}
			}
		}
	}

	// Name-based heuristic (e.g., AUTH-SVC might match auth-related CVEs)
	if strings.Contains(nameLower, "auth") && strings.Contains(detailsLower, "authentication") {
		score += 15
	}
	if strings.Contains(nameLower, "web") && (strings.Contains(detailsLower, "web") || strings.Contains(detailsLower, "http")) {
		score += 15
	}

	return score
}

func (s *CVECorrelationService) matchReason(cve models.CVEFeedItem, asset models.Asset) string {
	reasons := []string{}
	detailsLower := strings.ToLower(cve.Details)
	osLower := strings.ToLower(asset.OS)

	if strings.Contains(detailsLower, strings.Split(osLower, " ")[0]) {
		reasons = append(reasons, "OS match")
	}
	if strings.Contains(detailsLower, strings.ToLower(asset.Type)) {
		reasons = append(reasons, "Asset type match")
	}
	if strings.Contains(detailsLower, "remote") || strings.Contains(detailsLower, "rce") {
		reasons = append(reasons, "Remote execution risk")
	}

	if len(reasons) == 0 {
		return "Keyword similarity detected"
	}
	return strings.Join(reasons, ", ")
}
