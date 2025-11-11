package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/toddllm/rabbit-world-service/internal/database"
	"github.com/toddllm/rabbit-world-service/internal/world"
)

type Handler struct {
	db      *database.DB
	manager *world.Manager
	logger  *zap.SugaredLogger
}

func New(db *database.DB, manager *world.Manager, logger *zap.SugaredLogger) *Handler {
	return &Handler{db: db, manager: manager, logger: logger}
}

// Zone handlers
func (h *Handler) ListZones(c *gin.Context) {
	zones, err := h.db.ListZones(c.Request.Context())
	if err != nil {
		h.logger.Errorf("Failed to list zones: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list zones"})
		return
	}

	c.JSON(http.StatusOK, zones)
}

func (h *Handler) GetZone(c *gin.Context) {
	zoneID := c.Param("zone_id")

	zone, err := h.db.GetZone(c.Request.Context(), zoneID)
	if err != nil {
		h.logger.Errorf("Failed to get zone: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get zone"})
		return
	}

	if zone == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Zone not found"})
		return
	}

	c.JSON(http.StatusOK, zone)
}

func (h *Handler) EnterZone(c *gin.Context) {
	zoneID := c.Param("zone_id")

	var req struct {
		PlayerID   string `json:"player_id" binding:"required"`
		InstanceID string `json:"instance_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Increment instance player count
	if req.InstanceID != "" {
		if err := h.db.IncrementPlayerCount(c.Request.Context(), req.InstanceID); err != nil {
			h.logger.Errorf("Failed to increment player count: %v", err)
		}
	}

	c.JSON(http.StatusOK, gin.H{"status": "entered", "zone_id": zoneID})
}

func (h *Handler) LeaveZone(c *gin.Context) {
	zoneID := c.Param("zone_id")

	var req struct {
		PlayerID   string `json:"player_id" binding:"required"`
		InstanceID string `json:"instance_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Decrement instance player count
	if req.InstanceID != "" {
		if err := h.db.DecrementPlayerCount(c.Request.Context(), req.InstanceID); err != nil {
			h.logger.Errorf("Failed to decrement player count: %v", err)
		}
	}

	c.JSON(http.StatusOK, gin.H{"status": "left", "zone_id": zoneID})
}

// Instance handlers
func (h *Handler) ListInstances(c *gin.Context) {
	zoneID := c.Query("zone_id")

	instances, err := h.db.ListInstances(c.Request.Context(), zoneID)
	if err != nil {
		h.logger.Errorf("Failed to list instances: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list instances"})
		return
	}

	c.JSON(http.StatusOK, instances)
}

func (h *Handler) CreateInstance(c *gin.Context) {
	var req struct {
		ZoneID     string `json:"zone_id" binding:"required"`
		MaxPlayers int    `json:"max_players"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.MaxPlayers == 0 {
		req.MaxPlayers = 50 // Default
	}

	instance, err := h.db.CreateInstance(c.Request.Context(), req.ZoneID, req.MaxPlayers)
	if err != nil {
		h.logger.Errorf("Failed to create instance: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create instance"})
		return
	}

	c.JSON(http.StatusCreated, instance)
}

func (h *Handler) GetInstance(c *gin.Context) {
	instanceID := c.Param("instance_id")

	instance, err := h.db.GetInstance(c.Request.Context(), instanceID)
	if err != nil {
		h.logger.Errorf("Failed to get instance: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get instance"})
		return
	}

	if instance == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Instance not found"})
		return
	}

	c.JSON(http.StatusOK, instance)
}

func (h *Handler) DeleteInstance(c *gin.Context) {
	instanceID := c.Param("instance_id")

	if err := h.db.DeleteInstance(c.Request.Context(), instanceID); err != nil {
		h.logger.Errorf("Failed to delete instance: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete instance"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

// Position handlers
func (h *Handler) UpdatePosition(c *gin.Context) {
	var req struct {
		PlayerID   string  `json:"player_id" binding:"required"`
		ZoneID     string  `json:"zone_id" binding:"required"`
		InstanceID string  `json:"instance_id" binding:"required"`
		X          float64 `json:"x"`
		Y          float64 `json:"y"`
		Z          float64 `json:"z"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.db.UpdatePosition(c.Request.Context(), req.PlayerID, req.ZoneID, req.InstanceID, req.X, req.Y, req.Z); err != nil {
		h.logger.Errorf("Failed to update position: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update position"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "updated"})
}

func (h *Handler) GetNearbyPlayers(c *gin.Context) {
	zoneID := c.Query("zone_id")
	instanceID := c.Query("instance_id")
	x := parseFloat(c.Query("x"))
	y := parseFloat(c.Query("y"))
	z := parseFloat(c.Query("z"))
	radius := parseFloat(c.Query("radius"))

	if radius == 0 {
		radius = 100 // Default radius
	}

	players, err := h.db.GetNearbyPlayers(c.Request.Context(), zoneID, instanceID, x, y, z, radius)
	if err != nil {
		h.logger.Errorf("Failed to get nearby players: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get nearby players"})
		return
	}

	c.JSON(http.StatusOK, players)
}

// Weather handlers
func (h *Handler) GetWeather(c *gin.Context) {
	zoneID := c.Param("zone_id")

	weather, err := h.db.GetWeather(c.Request.Context(), zoneID)
	if err != nil {
		h.logger.Errorf("Failed to get weather: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get weather"})
		return
	}

	c.JSON(http.StatusOK, weather)
}

func (h *Handler) UpdateWeather(c *gin.Context) {
	zoneID := c.Param("zone_id")

	var req struct {
		WeatherType string  `json:"weather_type" binding:"required"`
		Intensity   float64 `json:"intensity"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.db.UpdateWeather(c.Request.Context(), zoneID, req.WeatherType, req.Intensity); err != nil {
		h.logger.Errorf("Failed to update weather: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update weather"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "updated"})
}

func parseFloat(s string) float64 {
	var f float64
	fmt.Sscanf(s, "%f", &f)
	return f
}
