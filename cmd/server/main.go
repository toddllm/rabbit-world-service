package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"go.uber.org/zap"

	"github.com/toddllm/rabbit-world-service/internal/config"
	"github.com/toddllm/rabbit-world-service/internal/database"
	"github.com/toddllm/rabbit-world-service/internal/handlers"
	"github.com/toddllm/rabbit-world-service/internal/world"
)

func main() {
	// Initialize logger
	logger, err := zap.NewProduction()
	if err != nil {
		panic(fmt.Sprintf("Failed to create logger: %v", err))
	}
	defer logger.Sync()

	sugar := logger.Sugar()
	sugar.Info("Starting RABBIT World Service...")

	// Load configuration
	cfg := config.Load()

	// Connect to PostgreSQL
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		sugar.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		sugar.Fatalf("Failed to ping PostgreSQL: %v", err)
	}
	sugar.Info("Connected to PostgreSQL")

	// Initialize database
	db := database.New(pool)

	// Connect to NATS
	nc, err := nats.Connect(cfg.NATSUrl,
		nats.MaxReconnects(-1),
		nats.ReconnectWait(2*time.Second),
	)
	if err != nil {
		sugar.Fatalf("Failed to connect to NATS: %v", err)
	}
	defer nc.Close()
	sugar.Info("Connected to NATS")

	// Initialize world manager
	worldManager := world.NewManager(db, nc, sugar)
	go worldManager.Start()

	// Setup Gin router
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.Default()

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "world-service",
			"version": "0.1.0",
		})
	})

	// API routes
	h := handlers.New(db, worldManager, sugar)

	api := router.Group("/api/v1")
	{
		// Zones
		api.GET("/zones", h.ListZones)
		api.GET("/zones/:zone_id", h.GetZone)
		api.POST("/zones/:zone_id/enter", h.EnterZone)
		api.POST("/zones/:zone_id/leave", h.LeaveZone)

		// Instances
		api.GET("/instances", h.ListInstances)
		api.POST("/instances/create", h.CreateInstance)
		api.GET("/instances/:instance_id", h.GetInstance)
		api.DELETE("/instances/:instance_id", h.DeleteInstance)

		// Player positions
		api.POST("/positions/update", h.UpdatePosition)
		api.GET("/positions/nearby", h.GetNearbyPlayers)

		// Weather
		api.GET("/weather/:zone_id", h.GetWeather)
		api.POST("/weather/:zone_id/update", h.UpdateWeather)
	}

	// Start server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	go func() {
		sugar.Infof("World Service listening on :%d", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			sugar.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	sugar.Info("Shutting down World Service...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		sugar.Errorf("Server forced to shutdown: %v", err)
	}

	worldManager.Stop()

	sugar.Info("World Service shutdown complete")
}
