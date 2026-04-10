package service

import (
	"time"

	"github.com/digitalinspect/cyber-nudge-plus/internal/db"
	"github.com/digitalinspect/cyber-nudge-plus/internal/models"
)

type ClientService struct{}

func NewClientService() *ClientService {
	return &ClientService{}
}

func (s *ClientService) RegisterOrUpdateHeartbeat(userID uint, payload models.ClientHeartbeatPayload, ipAddress string) (models.ClientDevice, error) {
	var device models.ClientDevice
	result := db.DB.Where("device_id = ?", payload.DeviceID).First(&device)

	if result.Error != nil {
		// Create new device
		device = models.ClientDevice{
			DeviceID:          payload.DeviceID,
			Hostname:          payload.Hostname,
			UserID:            userID,
			OS:                payload.OS,
			OSVersion:         payload.OSVersion,
			ClientVersion:     payload.ClientVersion,
			LastSeenAt:        time.Now(),
			Status:            "active",
			IPAddress:         ipAddress,
			MFAEnabled:        payload.MFAEnabled,
			ScreenLockEnabled: payload.ScreenLockEnabled,
			DiskEncrypted:     payload.DiskEncrypted,
			AntivirusActive:   payload.AntivirusActive,
			FirewallActive:    payload.FirewallActive,
		}
		return device, db.DB.Create(&device).Error
	}

	// Update existing
	device.Hostname = payload.Hostname
	device.OS = payload.OS
	device.OSVersion = payload.OSVersion
	device.ClientVersion = payload.ClientVersion
	device.LastSeenAt = time.Now()
	device.IPAddress = ipAddress
	device.MFAEnabled = payload.MFAEnabled
	device.ScreenLockEnabled = payload.ScreenLockEnabled
	device.DiskEncrypted = payload.DiskEncrypted
	device.AntivirusActive = payload.AntivirusActive
	device.FirewallActive = payload.FirewallActive
	return device, db.DB.Save(&device).Error
}

func (s *ClientService) GetDevices() []models.ClientDevice {
	var devices []models.ClientDevice
	db.DB.Preload("User").Find(&devices)
	return devices
}

func (s *ClientService) GetDeviceByID(deviceID string) (models.ClientDevice, error) {
	var device models.ClientDevice
	if err := db.DB.Preload("User").Where("device_id = ?", deviceID).First(&device).Error; err != nil {
		return device, err
	}
	return device, nil
}

func (s *ClientService) StoreClientLog(log models.ClientLog) error {
	return db.DB.Create(&log).Error
}

func (s *ClientService) GetClientLogs(deviceID string) []models.ClientLog {
	var logs []models.ClientLog
	if deviceID != "" {
		db.DB.Where("device_id = ?", deviceID).Order("timestamp DESC").Limit(500).Find(&logs)
	} else {
		db.DB.Order("timestamp DESC").Limit(500).Find(&logs)
	}
	return logs
}

func (s *ClientService) StoreClientNudgeEvent(event models.ClientNudgeEvent) error {
	return db.DB.Create(&event).Error
}

func (s *ClientService) GetClientNudgeEvents(deviceID string) []models.ClientNudgeEvent {
	var events []models.ClientNudgeEvent
	if deviceID != "" {
		db.DB.Where("device_id = ?", deviceID).Order("timestamp DESC").Limit(500).Find(&events)
	} else {
		db.DB.Order("timestamp DESC").Limit(500).Find(&events)
	}
	return events
}
