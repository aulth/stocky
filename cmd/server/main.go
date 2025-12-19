package main

import (
	"fmt"
	"log"
	"stocky/internal/config"
	"stocky/internal/db"
	"stocky/internal/handlers"
	"stocky/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Setup logger
	logger := logrus.New()
	level, err := logrus.ParseLevel(cfg.Logging.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	logger.SetLevel(level)
	logger.SetFormatter(&logrus.JSONFormatter{})

	logger.WithFields(logrus.Fields{
		"db_host": cfg.Database.Host,
		"db_port": cfg.Database.Port,
		"server_port": cfg.Server.Port,
	}).Info("Starting Stocky server")

	// Initialize database
	database, err := db.InitDB(
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
	)
	if err != nil {
		logger.WithError(err).Fatal("Failed to initialize database")
	}
	defer db.CloseDB()

	logger.Info("Database connection established")

	// Run migrations
	migrations := db.GetMigrations()
	err = db.RunMigrations(database, migrations)
	if err != nil {
		logger.WithError(err).Fatal("Failed to run migrations")
	}

	logger.Info("Migrations completed successfully")

	// Initialize services
	rewardService := services.NewRewardService(database, logger)
	portfolioService := services.NewPortfolioService(database, logger, rewardService)

	// Initialize handlers
	rewardHandler := handlers.NewRewardHandler(rewardService, portfolioService, logger)

	// Setup Gin router
	router := gin.Default()

	// Middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Routes
	// Health check
	router.GET("/health", rewardHandler.HealthCheck)

	// Reward endpoints
	router.POST("/reward", rewardHandler.PostReward)
	router.GET("/today-stocks/:userId", rewardHandler.GetTodayStocks)
	router.GET("/historical-inr/:userId", rewardHandler.GetHistoricalINR)
	router.GET("/stats/:userId", rewardHandler.GetStats)
	router.GET("/portfolio/:userId", rewardHandler.GetPortfolio)

	logger.WithField("port", cfg.Server.Port).Info("Starting HTTP server")

	// Start server
	err = router.Run(fmt.Sprintf(":%s", cfg.Server.Port))
	if err != nil {
		logger.WithError(err).Fatal("Failed to start server")
	}
}
