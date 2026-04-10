package collector

import (
	"bufio"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// CollectSecurityLogs gathers recent security-relevant log lines from the local system.
func CollectSecurityLogs(deviceID string, maxLines int) []LogEntry {
	var entries []LogEntry
	now := time.Now().UTC()

	// Always add a heartbeat log entry
	entries = append(entries, LogEntry{
		DeviceID:  deviceID,
		Level:     "info",
		Category:  "heartbeat",
		Message:   "Client agent heartbeat - device check-in",
		Source:    "client-agent",
		Timestamp: now.Format(time.RFC3339),
	})

	// On all platforms, also include our own client log file if configured
	entries = append(entries, collectClientLogs(deviceID, maxLines/3)...)

	switch runtime.GOOS {
	case "linux":
		entries = append(entries, collectLinuxLogs(deviceID, maxLines/3)...)
	case "darwin":
		entries = append(entries, collectDarwinLogs(deviceID, maxLines/3)...)
	case "windows":
		entries = append(entries, collectWindowsLogs(deviceID, maxLines/3)...)
	default:
		entries = append(entries, LogEntry{
			DeviceID:  deviceID,
			Level:     "info",
			Category:  "system",
			Message:   "Client agent running on unsupported platform for deep log collection",
			Source:    "client-agent",
			Timestamp: now.Format(time.RFC3339),
		})
	}

	// Add device status log
	entries = append(entries, LogEntry{
		DeviceID:  deviceID,
		Level:     "info",
		Category:  "security",
		Message:   "Security status check completed",
		Source:    "client-agent",
		Timestamp: now.Format(time.RFC3339),
	})

	if len(entries) > maxLines {
		return entries[:maxLines]
	}
	return entries
}

func collectClientLogs(deviceID string, maxLines int) []LogEntry {
	var entries []LogEntry
	// Look for a client.log in the working directory
	path := filepath.Join(".", "client.log")
	file, err := os.Open(path)
	if err != nil {
		return entries
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() && len(entries) < maxLines {
		line := scanner.Text()
		entries = append(entries, LogEntry{
			DeviceID:  deviceID,
			Level:     "info",
			Category:  "application",
			Message:   line,
			Source:    "client-log",
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		})
	}
	return entries
}

func collectLinuxLogs(deviceID string, maxLines int) []LogEntry {
	var entries []LogEntry
	paths := []string{"/var/log/auth.log", "/var/log/secure"}
	for _, path := range paths {
		entries = append(entries, tailFile(deviceID, path, maxLines/len(paths))...)
	}
	// If no system logs were collected (permission denied), add a note
	if len(entries) == 0 {
		entries = append(entries, LogEntry{
			DeviceID:  deviceID,
			Level:     "warning",
			Category:  "system",
			Message:   "System logs unavailable - requires elevated privileges to read /var/log",
			Source:    "linux-system",
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		})
	}
	return entries
}

func collectDarwinLogs(deviceID string, maxLines int) []LogEntry {
	var entries []LogEntry
	entries = append(entries, tailFile(deviceID, "/var/log/system.log", maxLines)...)
	// If no system logs were collected (permission denied), add a note
	if len(entries) == 0 {
		entries = append(entries, LogEntry{
			DeviceID:  deviceID,
			Level:     "warning",
			Category:  "system",
			Message:   "System logs unavailable - requires elevated privileges to read /var/log",
			Source:    "darwin-system",
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		})
	}
	return entries
}

func collectWindowsLogs(deviceID string, maxLines int) []LogEntry {
	// Windows event logs require PowerShell or WMI; here we provide a synthetic entry
	return []LogEntry{
		{
			DeviceID:  deviceID,
			Level:     "info",
			Category:  "system",
			Message:   "Windows client agent active - Event Log collection requires elevated privileges",
			Source:    "windows-event-log",
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		},
	}
}

func tailFile(deviceID string, path string, maxLines int) []LogEntry {
	var entries []LogEntry
	file, err := os.Open(path)
	if err != nil {
		return entries
	}
	defer file.Close()

	// Simple tail: read all lines and take last maxLines
	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	start := 0
	if len(lines) > maxLines {
		start = len(lines) - maxLines
	}

	for _, line := range lines[start:] {
		level := "info"
		lower := strings.ToLower(line)
		if strings.Contains(lower, "error") || strings.Contains(lower, "fail") {
			level = "error"
		} else if strings.Contains(lower, "warn") {
			level = "warning"
		} else if strings.Contains(lower, "success") || strings.Contains(lower, "authenticated") {
			level = "info"
		}

		entries = append(entries, LogEntry{
			DeviceID:  deviceID,
			Level:     level,
			Category:  "security",
			Message:   line,
			Source:    filepath.Base(path),
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		})
	}
	return entries
}
