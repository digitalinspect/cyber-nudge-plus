package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	ServerURL     string `json:"server_url"`
	DashboardURL  string `json:"dashboard_url"`
	AuthToken     string `json:"auth_token"`
	DeviceID      string `json:"device_id"`
	PollInterval  int    `json:"poll_interval_seconds"`
	LogPath       string `json:"log_path"`
	ClientVersion string `json:"client_version"`
}

func DefaultConfig() *Config {
	return &Config{
		ServerURL:     "http://localhost:8080/api",
		DashboardURL:  "http://localhost:5173",
		AuthToken:     "",
		DeviceID:      generateDeviceID(),
		PollInterval:  60,
		LogPath:       "",
		ClientVersion: "1.0.0",
	}
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			cfg := DefaultConfig()
			return cfg, Save(path, cfg)
		}
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func Save(path string, cfg *Config) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func generateDeviceID() string {
	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "unknown"
	}
	return fmt.Sprintf("%s-%d", hostname, os.Getpid())
}
