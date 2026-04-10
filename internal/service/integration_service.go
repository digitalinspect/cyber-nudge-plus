package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type IntegrationService struct {
	slackWebhook string
	teamsWebhook string
	client       http.Client
}

func NewIntegrationService() *IntegrationService {
	return &IntegrationService{
		slackWebhook: os.Getenv("SLACK_WEBHOOK_URL"),
		teamsWebhook: os.Getenv("TEAMS_WEBHOOK_URL"),
		client:       http.Client{Timeout: 10 * time.Second},
	}
}

func (s *IntegrationService) SendSlackMessage(text string) error {
	if s.slackWebhook == "" {
		fmt.Printf("[SLACK MOCK] %s\n", text)
		return nil
	}

	payload := map[string]string{"text": text}
	body, _ := json.Marshal(payload)
	resp, err := s.client.Post(s.slackWebhook, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("slack webhook returned %d", resp.StatusCode)
	}
	return nil
}

func (s *IntegrationService) SendTeamsMessage(title, text string) error {
	if s.teamsWebhook == "" {
		fmt.Printf("[TEAMS MOCK] %s: %s\n", title, text)
		return nil
	}

	payload := map[string]interface{}{
		"@type":      "MessageCard",
		"@context":   "https://schema.org/extensions",
		"themeColor": "0076D7",
		"summary":    title,
		"sections": []map[string]interface{}{
			{
				"activityTitle": title,
				"activitySubtitle": "Cyber Risk Platform",
				"text": text,
			},
		},
	}
	body, _ := json.Marshal(payload)
	resp, err := s.client.Post(s.teamsWebhook, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("teams webhook returned %d", resp.StatusCode)
	}
	return nil
}

func (s *IntegrationService) SendIncidentNotification(title, severity, description string) error {
	msg := fmt.Sprintf("*Security Incident Reported*\n• *Title:* %s\n• *Severity:* %s\n• *Description:* %s", title, severity, description)
	if err := s.SendSlackMessage(msg); err != nil {
		return err
	}
	return s.SendTeamsMessage(title, msg)
}

func (s *IntegrationService) GetStatus() map[string]interface{} {
	return map[string]interface{}{
		"slack": s.slackWebhook != "",
		"teams": s.teamsWebhook != "",
	}
}
