package world

import (
	"context"
	"encoding/json"
	"time"

	"github.com/nats-io/nats.go"
	"go.uber.org/zap"

	"github.com/toddllm/rabbit-world-service/internal/database"
)

// Manager orchestrates world state and events
type Manager struct {
	db     *database.DB
	nats   *nats.Conn
	logger *zap.SugaredLogger
	stop   chan struct{}
}

func NewManager(db *database.DB, nc *nats.Conn, logger *zap.SugaredLogger) *Manager {
	return &Manager{
		db:     db,
		nats:   nc,
		logger: logger,
		stop:   make(chan struct{}),
	}
}

func (m *Manager) Start() {
	m.logger.Info("World Manager started")

	// Subscribe to player events
	m.subscribeToEvents()

	// Start periodic tasks
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			m.cleanupExpiredInstances()
			m.updateWeatherSystems()

		case <-m.stop:
			m.logger.Info("World Manager stopped")
			return
		}
	}
}

func (m *Manager) Stop() {
	close(m.stop)
}

func (m *Manager) subscribeToEvents() {
	// Subscribe to player join events
	m.nats.Subscribe("player.joined", func(msg *nats.Msg) {
		var event map[string]interface{}
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			m.logger.Errorf("Failed to unmarshal player.joined event: %v", err)
			return
		}

		m.logger.Debugf("Player joined: %v", event)
	})

	// Subscribe to player disconnect events
	m.nats.Subscribe("player.disconnected", func(msg *nats.Msg) {
		var event map[string]interface{}
		if err := json.Unmarshal(msg.Data, &event); err != nil {
			m.logger.Errorf("Failed to unmarshal player.disconnected event: %v", err)
			return
		}

		m.logger.Debugf("Player disconnected: %v", event)
		// Could cleanup player positions here
	})
}

func (m *Manager) cleanupExpiredInstances() {
	ctx := context.Background()

	// This would query and delete expired instances
	m.logger.Debug("Cleaning up expired instances...")
}

func (m *Manager) updateWeatherSystems() {
	ctx := context.Background()

	// Get all zones
	zones, err := m.db.ListZones(ctx)
	if err != nil {
		m.logger.Errorf("Failed to list zones for weather update: %v", err)
		return
	}

	// Update weather for each zone randomly
	weatherTypes := []string{"clear", "rain", "storm", "snow", "fog"}
	for _, zone := range zones {
		// Simple random weather (in production, use proper weather system)
		weatherType := weatherTypes[time.Now().Unix()%int64(len(weatherTypes))]
		intensity := float64(time.Now().Unix()%100) / 100.0

		if err := m.db.UpdateWeather(ctx, zone.ZoneID, weatherType, intensity); err != nil {
			m.logger.Errorf("Failed to update weather for zone %s: %v", zone.ZoneID, err)
			continue
		}

		// Publish weather change event
		m.publishWeatherChange(zone.ZoneID, weatherType, intensity)
	}

	m.logger.Debug("Weather systems updated")
}

func (m *Manager) publishWeatherChange(zoneID, weatherType string, intensity float64) {
	event := map[string]interface{}{
		"event_id":       generateUUID(),
		"event_type":     "world.weather-change",
		"timestamp":      time.Now().UnixMilli(),
		"source_service": "world-service",
		"data": map[string]interface{}{
			"zone_id":      zoneID,
			"weather_type": weatherType,
			"intensity":    intensity,
		},
	}

	data, _ := json.Marshal(event)
	m.nats.Publish("world.weather-change", data)
}

func generateUUID() string {
	return time.Now().Format("20060102150405") + "-" + string(time.Now().UnixNano())
}
