package services

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"stocky/internal/models"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type PortfolioService struct {
	db  *sql.DB
	log *logrus.Logger
	rs  *RewardService
}

// NewPortfolioService creates a new portfolio service
func NewPortfolioService(db *sql.DB, log *logrus.Logger, rs *RewardService) *PortfolioService {
	return &PortfolioService{
		db:  db,
		log: log,
		rs:  rs,
	}
}

// GetPortfolio returns the current portfolio for a user
func (ps *PortfolioService) GetPortfolio(userID string) (*models.Portfolio, error) {
	holdings, err := ps.rs.GetUserHoldings(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user holdings: %w", err)
	}

	portfolio := &models.Portfolio{
		UserID:   userID,
		Holdings: holdings,
		AsOfDate: time.Now(),
	}

	// Calculate total INR value
	totalValue := 0.0
	for _, holding := range holdings {
		totalValue += holding.CurrentValue
	}
	portfolio.TotalINR = totalValue

	// Store in historical valuations
	snapshot, _ := json.Marshal(holdings)
	_, _ = ps.db.Exec(
		`INSERT INTO historical_valuations (id, user_id, valuation_date, total_inr, snapshot)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (user_id, valuation_date) DO UPDATE SET total_inr = $4, snapshot = $5, updated_at = CURRENT_TIMESTAMP`,
		uuid.New().String(), userID, time.Now().Truncate(24*time.Hour), totalValue, snapshot,
	)

	return portfolio, nil
}

// GetHistoricalINR returns historical INR valuations
func (ps *PortfolioService) GetHistoricalINR(userID string) ([]models.HistoricalINRValue, error) {
	rows, err := ps.db.Query(
		`SELECT valuation_date, total_inr, snapshot
		 FROM historical_valuations
		 WHERE user_id = $1 AND valuation_date < CURRENT_DATE
		 ORDER BY valuation_date DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var historicalValues []models.HistoricalINRValue
	for rows.Next() {
		hv := models.HistoricalINRValue{}
		var snapshotJSON []byte

		err := rows.Scan(&hv.Date, &hv.TotalINR, &snapshotJSON)
		if err != nil {
			return nil, err
		}

		// Parse snapshot JSON
		var holdings []models.UserHolding
		_ = json.Unmarshal(snapshotJSON, &holdings)
		hv.Holdings = holdings

		historicalValues = append(historicalValues, hv)
	}

	return historicalValues, rows.Err()
}

// GetStats returns statistics for a user
func (ps *PortfolioService) GetStats(userID string) (*models.Stats, error) {
	stats := &models.Stats{
		UserID:                userID,
		TotalSharesRewardedToday: make(map[string]float64),
		AsOfDate:              time.Now(),
	}

	// Get today's rewards
	todayRewards, err := ps.rs.GetTodayRewards(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get today's rewards: %w", err)
	}

	// Aggregate by stock symbol
	for _, reward := range todayRewards {
		stats.TotalSharesRewardedToday[reward.StockSymbol] += reward.Quantity
	}

	// Get current portfolio value
	portfolio, err := ps.GetPortfolio(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get portfolio: %w", err)
	}

	stats.CurrentPortfolioValue = portfolio.TotalINR

	return stats, nil
}

// RecalculateHistoricalValuation recalculates valuations based on new prices
func (ps *PortfolioService) RecalculateHistoricalValuation(userID string, fromDate, toDate time.Time) error {
	// Get all holdings for the user up to toDate
	holdings, err := ps.rs.GetUserHoldings(userID)
	if err != nil {
		return err
	}

	// For each day in range, calculate valuation
	currentDate := fromDate.Truncate(24 * time.Hour)
	for currentDate.Before(toDate) {
		// Would in production fetch prices as of that date
		// For now, use current prices
		totalValue := 0.0
		for _, holding := range holdings {
			totalValue += holding.CurrentValue
		}

		snapshot, _ := json.Marshal(holdings)
		_, _ = ps.db.Exec(
			`INSERT INTO historical_valuations (id, user_id, valuation_date, total_inr, snapshot)
			 VALUES ($1, $2, $3, $4, $5)
			 ON CONFLICT (user_id, valuation_date) DO UPDATE SET total_inr = $4, snapshot = $5`,
			uuid.New().String(), userID, currentDate, totalValue, snapshot,
		)

		currentDate = currentDate.Add(24 * time.Hour)
	}

	return nil
}

// GetDailyValuation returns valuation for a specific date
func (ps *PortfolioService) GetDailyValuation(userID string, date time.Time) (*models.HistoricalINRValue, error) {
	hv := &models.HistoricalINRValue{Date: date.Truncate(24 * time.Hour)}
	var snapshotJSON []byte

	err := ps.db.QueryRow(
		`SELECT total_inr, snapshot
		 FROM historical_valuations
		 WHERE user_id = $1 AND valuation_date = $2`,
		userID, date.Truncate(24*time.Hour),
	).Scan(&hv.TotalINR, &snapshotJSON)

	if err != nil {
		if err == sql.ErrNoRows {
			// No historical data, calculate current
			portfolio, err := ps.GetPortfolio(userID)
			if err != nil {
				return nil, err
			}
			hv.TotalINR = portfolio.TotalINR
			hv.Holdings = portfolio.Holdings
			return hv, nil
		}
		return nil, err
	}

	// Parse snapshot JSON
	var holdings []models.UserHolding
	_ = json.Unmarshal(snapshotJSON, &holdings)
	hv.Holdings = holdings

	return hv, nil
}
