package handlers

import (
	"fmt"
	"net/http"
	"stocky/internal/models"
	"stocky/internal/services"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type RewardHandler struct {
	rewardService   *services.RewardService
	portfolioService *services.PortfolioService
	log             *logrus.Logger
}

// NewRewardHandler creates a new reward handler
func NewRewardHandler(rs *services.RewardService, ps *services.PortfolioService, log *logrus.Logger) *RewardHandler {
	return &RewardHandler{
		rewardService:    rs,
		portfolioService: ps,
		log:              log,
	}
}

// RewardRequest is the request payload for POST /reward
type RewardRequest struct {
	UserID        string    `json:"user_id" binding:"required"`
	StockSymbol   string    `json:"stock_symbol" binding:"required"`
	Quantity      float64   `json:"quantity" binding:"required,gt=0"`
	RewardedAt    time.Time `json:"rewarded_at" binding:"required"`
	IdempotencyKey string   `json:"idempotency_key"` // Optional, auto-generated if not provided
}

// RewardResponse is the response payload
type RewardResponse struct {
	ID              string    `json:"id"`
	UserID          string    `json:"user_id"`
	StockSymbol     string    `json:"stock_symbol"`
	Quantity        float64   `json:"quantity"`
	RewardedAt      time.Time `json:"rewarded_at"`
	IdempotencyKey  string    `json:"idempotency_key"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// PostReward handles POST /reward
func (rh *RewardHandler) PostReward(c *gin.Context) {
	var req RewardRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		rh.log.WithError(err).Error("Invalid reward request")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate user ID format (should be UUID)
	if _, err := uuid.Parse(req.UserID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id format, must be UUID"})
		return
	}

	// Generate idempotency key if not provided
	if req.IdempotencyKey == "" {
		req.IdempotencyKey = uuid.New().String()
	}

	// Validate rewarded_at is not in the future
	if req.RewardedAt.After(time.Now()) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "rewarded_at cannot be in the future"})
		return
	}

	reward, err := rh.rewardService.CreateReward(
		req.UserID,
		req.StockSymbol,
		req.Quantity,
		req.RewardedAt,
		req.IdempotencyKey,
	)
	if err != nil {
		rh.log.WithError(err).Error("Failed to create reward")
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("failed to create reward: %v", err)})
		return
	}

	response := RewardResponse{
		ID:             reward.ID,
		UserID:         reward.UserID,
		StockSymbol:    reward.StockSymbol,
		Quantity:       reward.Quantity,
		RewardedAt:     reward.RewardedAt,
		IdempotencyKey: reward.IdempotencyKey,
		CreatedAt:      reward.CreatedAt,
		UpdatedAt:      reward.UpdatedAt,
	}

	rh.log.WithFields(logrus.Fields{
		"reward_id":       reward.ID,
		"user_id":         req.UserID,
		"stock_symbol":    req.StockSymbol,
		"quantity":        req.Quantity,
	}).Info("Reward created successfully")

	c.JSON(http.StatusCreated, gin.H{
		"status": "success",
		"data":   response,
	})
}

// TodayStocksResponse is the response for GET /today-stocks/{userId}
type TodayStocksResponse struct {
	UserID  string        `json:"user_id"`
	Date    time.Time     `json:"date"`
	Rewards []RewardResponse `json:"rewards"`
}

// GetTodayStocks handles GET /today-stocks/{userId}
func (rh *RewardHandler) GetTodayStocks(c *gin.Context) {
	userID := c.Param("userId")

	// Validate UUID format
	if _, err := uuid.Parse(userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id format"})
		return
	}

	rewards, err := rh.rewardService.GetTodayRewards(userID)
	if err != nil {
		rh.log.WithError(err).Error("Failed to get today's rewards")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get today's rewards"})
		return
	}

	var rewardResponses []RewardResponse
	for _, reward := range rewards {
		rewardResponses = append(rewardResponses, RewardResponse{
			ID:             reward.ID,
			UserID:         reward.UserID,
			StockSymbol:    reward.StockSymbol,
			Quantity:       reward.Quantity,
			RewardedAt:     reward.RewardedAt,
			IdempotencyKey: reward.IdempotencyKey,
			CreatedAt:      reward.CreatedAt,
			UpdatedAt:      reward.UpdatedAt,
		})
	}

	response := TodayStocksResponse{
		UserID:  userID,
		Date:    time.Now(),
		Rewards: rewardResponses,
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   response,
	})
}

// HistoricalINRResponse is the response for GET /historical-inr/{userId}
type HistoricalINRResponse struct {
	UserID  string                              `json:"user_id"`
	History []HistoricalINREntry               `json:"history"`
}

type HistoricalINREntry struct {
	Date     time.Time           `json:"date"`
	TotalINR float64             `json:"total_inr"`
	Holdings []models.UserHolding `json:"holdings"`
}

// GetHistoricalINR handles GET /historical-inr/{userId}
func (rh *RewardHandler) GetHistoricalINR(c *gin.Context) {
	userID := c.Param("userId")

	if _, err := uuid.Parse(userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id format"})
		return
	}

	historicalValues, err := rh.portfolioService.GetHistoricalINR(userID)
	if err != nil {
		rh.log.WithError(err).Error("Failed to get historical INR")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get historical INR"})
		return
	}

	var historyEntries []HistoricalINREntry
	for _, hv := range historicalValues {
		historyEntries = append(historyEntries, HistoricalINREntry{
			Date:     hv.Date,
			TotalINR: hv.TotalINR,
			Holdings: hv.Holdings,
		})
	}

	response := HistoricalINRResponse{
		UserID:  userID,
		History: historyEntries,
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   response,
	})
}

// StatsResponse is the response for GET /stats/{userId}
type StatsResponse struct {
	UserID                   string             `json:"user_id"`
	TotalSharesRewardedToday map[string]float64 `json:"total_shares_rewarded_today"`
	CurrentPortfolioValue    float64            `json:"current_portfolio_value"`
	AsOfDate                 time.Time          `json:"as_of_date"`
}

// GetStats handles GET /stats/{userId}
func (rh *RewardHandler) GetStats(c *gin.Context) {
	userID := c.Param("userId")

	if _, err := uuid.Parse(userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id format"})
		return
	}

	stats, err := rh.portfolioService.GetStats(userID)
	if err != nil {
		rh.log.WithError(err).Error("Failed to get stats")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get stats"})
		return
	}

	response := StatsResponse{
		UserID:                   stats.UserID,
		TotalSharesRewardedToday: stats.TotalSharesRewardedToday,
		CurrentPortfolioValue:    stats.CurrentPortfolioValue,
		AsOfDate:                 stats.AsOfDate,
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   response,
	})
}

// PortfolioResponse is the response for GET /portfolio/{userId}
type PortfolioResponse struct {
	UserID   string               `json:"user_id"`
	Holdings []models.UserHolding `json:"holdings"`
	TotalINR float64              `json:"total_inr"`
	AsOfDate time.Time            `json:"as_of_date"`
}

// GetPortfolio handles GET /portfolio/{userId}
func (rh *RewardHandler) GetPortfolio(c *gin.Context) {
	userID := c.Param("userId")

	if _, err := uuid.Parse(userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id format"})
		return
	}

	portfolio, err := rh.portfolioService.GetPortfolio(userID)
	if err != nil {
		rh.log.WithError(err).Error("Failed to get portfolio")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get portfolio"})
		return
	}

	response := PortfolioResponse{
		UserID:   portfolio.UserID,
		Holdings: portfolio.Holdings,
		TotalINR: portfolio.TotalINR,
		AsOfDate: portfolio.AsOfDate,
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   response,
	})
}

// HealthCheck handles GET /health
func (rh *RewardHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "stocky",
		"timestamp": time.Now(),
	})
}
