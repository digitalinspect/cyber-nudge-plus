package sender

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ServerNudge represents a nudge/notification from the server
type ServerNudge struct {
	ID          string `json:"id"`
	Type        string `json:"type"`        // critical, high, policy, update, achievement, nudge
	Title       string `json:"title"`
	Message     string `json:"message"`
	Category    string `json:"category"`
	Action      string `json:"action"`
	Icon        string `json:"icon"`
	Version     string `json:"version"`
	IsSecurity  bool   `json:"is_security"`
	DaysOverdue int    `json:"days_overdue"`
	CreatedAt   string `json:"created_at"`
}

// ServerResponse represents a generic server response
type ServerResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// NudgeResponse represents the response from fetching nudges
type NudgeResponse struct {
	Success bool          `json:"success"`
	Nudges  []ServerNudge `json:"nudges"`
	Count   int           `json:"count"`
}

// Sender handles communication with the server
type Sender struct {
	serverURL string
	authToken string
	client    *http.Client
	deviceID  string
}

// New creates a new sender
func New(serverURL, authToken string) *Sender {
	return &Sender{
		serverURL: serverURL,
		authToken: authToken,
		client: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// SetDeviceID sets the device ID for requests
func (s *Sender) SetDeviceID(deviceID string) {
	s.deviceID = deviceID
}

// postJSON sends a POST request with JSON body
func (s *Sender) postJSON(endpoint string, payload interface{}) (*http.Response, error) {
	url := s.serverURL + endpoint
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.authToken)
	if s.deviceID != "" {
		req.Header.Set("X-Device-ID", s.deviceID)
	}

	return s.client.Do(req)
}

// getJSON sends a GET request
func (s *Sender) getJSON(endpoint string) (*http.Response, error) {
	url := s.serverURL + endpoint

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+s.authToken)
	if s.deviceID != "" {
		req.Header.Set("X-Device-ID", s.deviceID)
	}

	return s.client.Do(req)
}

// SendHeartbeat sends a heartbeat to the server
func (s *Sender) SendHeartbeat(payload interface{}) error {
	resp, err := s.postJSON("/client/heartbeat", payload)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return checkResponse(resp)
}

// SendLogs sends logs to the server
func (s *Sender) SendLogs(logs interface{}) error {
	resp, err := s.postJSON("/client/logs", logs)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return checkResponse(resp)
}

// SendNudgeEvents sends nudge events to the server
func (s *Sender) SendNudgeEvents(events interface{}) error {
	resp, err := s.postJSON("/client/nudge-events", events)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return checkResponse(resp)
}

// FetchNudges retrieves pending nudges/notifications from the server
func (s *Sender) FetchNudges() ([]ServerNudge, error) {
	resp, err := s.getJSON("/client/nudges/my")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("server returned %d: %s", resp.StatusCode, string(body))
	}

	var result NudgeResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Nudges, nil
}

// AcknowledgeNudge tells the server a nudge was acknowledged
func (s *Sender) AcknowledgeNudge(nudgeID string) error {
	payload := map[string]string{
		"nudge_id": nudgeID,
	}
	resp, err := s.postJSON("/nudges/acknowledge", payload)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return checkResponse(resp)
}

// FetchHighPriorityAlerts fetches only critical and high priority alerts
func (s *Sender) FetchHighPriorityAlerts() ([]ServerNudge, error) {
	allNudges, err := s.FetchNudges()
	if err != nil {
		return nil, err
	}

	var highPriority []ServerNudge
	for _, nudge := range allNudges {
		if nudge.Type == "critical" || nudge.Type == "high" {
			highPriority = append(highPriority, nudge)
		}
	}

	return highPriority, nil
}

// FetchUpdates checks for available client updates
func (s *Sender) FetchUpdates() (*ServerNudge, error) {
	resp, err := s.getJSON("/client/updates")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		return nil, nil // No updates available
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("server returned %d: %s", resp.StatusCode, string(body))
	}

	var update ServerNudge
	if err := json.NewDecoder(resp.Body).Decode(&update); err != nil {
		return nil, err
	}

	return &update, nil
}

// SubmitSecurityScore sends the current security score to the server
func (s *Sender) SubmitSecurityScore(score int, details map[string]interface{}) error {
	payload := map[string]interface{}{
		"security_score": score,
		"details":        details,
		"timestamp":      time.Now().UTC().Format(time.RFC3339),
	}
	
	resp, err := s.postJSON("/client/security-score", payload)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return checkResponse(resp)
}

// SubmitAchievement tells the server about a client-side achievement
func (s *Sender) SubmitAchievement(achievementID, name string, points int) error {
	payload := map[string]interface{}{
		"achievement_id": achievementID,
		"name":           name,
		"points":         points,
		"timestamp":      time.Now().UTC().Format(time.RFC3339),
	}
	
	resp, err := s.postJSON("/client/achievement", payload)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return checkResponse(resp)
}

// GetDeviceStatus fetches the device's status from the server
func (s *Sender) GetDeviceStatus() (map[string]interface{}, error) {
	resp, err := s.getJSON("/client/devices/" + s.deviceID)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("server returned %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result, nil
}

func checkResponse(resp *http.Response) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	body, _ := io.ReadAll(resp.Body)
	return fmt.Errorf("server returned %d: %s", resp.StatusCode, string(body))
}
