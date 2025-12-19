package services

import (
	"database/sql"
	"fmt"
	"math/rand"
	"stocky/internal/models"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type RewardService struct {
	db  *sql.DB
	log *logrus.Logger
}

// NewRewardService creates a new reward service
func NewRewardService(db *sql.DB, log *logrus.Logger) *RewardService {
	return &RewardService{
		db:  db,
		log: log,
	}
}

// CreateReward records a stock reward and updates the ledger
func (rs *RewardService) CreateReward(userID, stockSymbol string, quantity float64, rewardedAt time.Time, idempotencyKey string) (*models.Reward, error) {
	// Check for duplicate using idempotency key
	var existingID string
	err := rs.db.QueryRow(
		"SELECT id FROM rewards WHERE idempotency_key = $1",
		idempotencyKey,
	).Scan(&existingID)

	if err == nil {
		// Reward already exists, return it
		rs.log.WithFields(logrus.Fields{
			"user_id":          userID,
			"idempotency_key":  idempotencyKey,
			"existing_reward_id": existingID,
		}).Warn("Duplicate reward detected, returning existing reward")

		return rs.GetRewardByID(existingID)
	} else if err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to check duplicate reward: %w", err)
	}

	// Ensure user exists, create if not
	_, err = rs.EnsureUserExists(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to ensure user exists: %w", err)
	}

	tx, err := rs.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	rewardID := uuid.New().String()

	// Insert reward
	_, err = tx.Exec(
		`INSERT INTO rewards (id, user_id, stock_symbol, quantity, rewarded_at, idempotency_key)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		rewardID, userID, stockSymbol, quantity, rewardedAt, idempotencyKey,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert reward: %w", err)
	}

	// Create ledger entries
	// 1. Stock holding entry
	_, err = tx.Exec(
		`INSERT INTO ledger_entries (id, reward_id, user_id, account_type, stock_symbol, amount, description, transaction_date)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		uuid.New().String(), rewardID, userID, "stock_holding", stockSymbol, quantity,
		fmt.Sprintf("Received %f shares of %s", quantity, stockSymbol), rewardedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert stock holding ledger entry: %w", err)
	}

	// 2. Calculate and record fees (hypothetical)
	// Assume: Brokerage = 0.1%, STT = 0.003%, GST = 18% on brokerage
	brokeragePercent := 0.001  // 0.1%
	sttPercent := 0.00003      // 0.003%
	gstPercent := 0.18         // 18% on brokerage

	// For fee calculation, we'll use a hypothetical price of ₹1500 per share
	hypotheticalPrice := 1500.0
	totalValue := quantity * hypotheticalPrice

	brokerageFee := totalValue * brokeragePercent
	sttFee := totalValue * sttPercent
	gstFee := brokerageFee * gstPercent

	// Brokerage fee entry
	_, err = tx.Exec(
		`INSERT INTO ledger_entries (id, reward_id, user_id, account_type, amount, description, transaction_date)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		uuid.New().String(), rewardID, userID, "brokerage_fee", brokerageFee,
		fmt.Sprintf("Brokerage fee for %s reward", stockSymbol), rewardedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert brokerage fee entry: %w", err)
	}

	// STT fee entry
	_, err = tx.Exec(
		`INSERT INTO ledger_entries (id, reward_id, user_id, account_type, amount, description, transaction_date)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		uuid.New().String(), rewardID, userID, "stt_fee", sttFee,
		fmt.Sprintf("Securities Transaction Tax for %s reward", stockSymbol), rewardedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert STT fee entry: %w", err)
	}

	// GST fee entry
	_, err = tx.Exec(
		`INSERT INTO ledger_entries (id, reward_id, user_id, account_type, amount, description, transaction_date)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		uuid.New().String(), rewardID, userID, "gst_fee", gstFee,
		fmt.Sprintf("GST on brokerage for %s reward", stockSymbol), rewardedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert GST fee entry: %w", err)
	}

	// Total cash outflow
	totalCashOutflow := totalValue + brokerageFee + sttFee + gstFee
	_, err = tx.Exec(
		`INSERT INTO ledger_entries (id, reward_id, user_id, account_type, amount, description, transaction_date)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		uuid.New().String(), rewardID, userID, "cash_outflow", totalCashOutflow,
		fmt.Sprintf("Total cash outflow for %s reward (shares + fees)", stockSymbol), rewardedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert cash outflow entry: %w", err)
	}

	err = tx.Commit()
	if err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	rs.log.WithFields(logrus.Fields{
		"reward_id":       rewardID,
		"user_id":         userID,
		"stock_symbol":    stockSymbol,
		"quantity":        quantity,
		"brokerage_fee":   brokerageFee,
		"stt_fee":         sttFee,
		"gst_fee":         gstFee,
		"cash_outflow":    totalCashOutflow,
	}).Info("Reward created successfully")

	return rs.GetRewardByID(rewardID)
}

// GetRewardByID retrieves a reward by ID
func (rs *RewardService) GetRewardByID(rewardID string) (*models.Reward, error) {
	reward := &models.Reward{}
	err := rs.db.QueryRow(
		`SELECT id, user_id, stock_symbol, quantity, rewarded_at, idempotency_key, created_at, updated_at
		 FROM rewards WHERE id = $1`,
		rewardID,
	).Scan(&reward.ID, &reward.UserID, &reward.StockSymbol, &reward.Quantity, &reward.RewardedAt,
		&reward.IdempotencyKey, &reward.CreatedAt, &reward.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return reward, nil
}

// GetTodayRewards returns all rewards for a user today
func (rs *RewardService) GetTodayRewards(userID string) ([]models.Reward, error) {
	today := time.Now().Truncate(24 * time.Hour)
	tomorrow := today.Add(24 * time.Hour)

	rows, err := rs.db.Query(
		`SELECT id, user_id, stock_symbol, quantity, rewarded_at, idempotency_key, created_at, updated_at
		 FROM rewards
		 WHERE user_id = $1 AND rewarded_at >= $2 AND rewarded_at < $3
		 ORDER BY rewarded_at DESC`,
		userID, today, tomorrow,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rewards []models.Reward
	for rows.Next() {
		reward := models.Reward{}
		err := rows.Scan(&reward.ID, &reward.UserID, &reward.StockSymbol, &reward.Quantity,
			&reward.RewardedAt, &reward.IdempotencyKey, &reward.CreatedAt, &reward.UpdatedAt)
		if err != nil {
			return nil, err
		}
		rewards = append(rewards, reward)
	}

	return rewards, rows.Err()
}

// EnsureUserExists creates a user if they don't exist
func (rs *RewardService) EnsureUserExists(userID string) (*models.User, error) {
	// First try to get the user
	user := &models.User{}
	err := rs.db.QueryRow(
		"SELECT id, email, created_at, updated_at FROM users WHERE id = $1",
		userID,
	).Scan(&user.ID, &user.Email, &user.CreatedAt, &user.UpdatedAt)

	if err == nil {
		return user, nil
	}

	if err != sql.ErrNoRows {
		return nil, err
	}

	// User doesn't exist, create one
	user.ID = userID
	user.Email = fmt.Sprintf("user_%s@stocky.com", userID[:8])
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	_, err = rs.db.Exec(
		"INSERT INTO users (id, email) VALUES ($1, $2)",
		user.ID, user.Email,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

// GetUserHoldings returns aggregated holdings for a user
func (rs *RewardService) GetUserHoldings(userID string) ([]models.UserHolding, error) {
	rows, err := rs.db.Query(
		`SELECT stock_symbol, SUM(amount) as total_quantity
		 FROM ledger_entries
		 WHERE user_id = $1 AND account_type = 'stock_holding'
		 GROUP BY stock_symbol
		 ORDER BY stock_symbol`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var holdings []models.UserHolding
	for rows.Next() {
		holding := models.UserHolding{}
		var stockSymbol string
		var quantity float64

		err := rows.Scan(&stockSymbol, &quantity)
		if err != nil {
			return nil, err
		}

		holding.StockSymbol = stockSymbol
		holding.Quantity = quantity

		// Get current price
		price, err := rs.GetCurrentPrice(stockSymbol)
		if err != nil {
			// If price fetch fails, use hypothetical price
			price = 1500.0 + float64(rand.Intn(500))
			rs.log.WithError(err).WithField("stock_symbol", stockSymbol).Warn("Failed to fetch price, using hypothetical")
		}

		holding.CurrentPrice = price
		holding.CurrentValue = quantity * price

		holdings = append(holdings, holding)
	}

	return holdings, rows.Err()
}

// GetCurrentPrice returns the current price of a stock
func (rs *RewardService) GetCurrentPrice(stockSymbol string) (float64, error) {
	var price float64
	err := rs.db.QueryRow(
		"SELECT price FROM stock_prices WHERE stock_symbol = $1 ORDER BY fetched_at DESC LIMIT 1",
		stockSymbol,
	).Scan(&price)

	if err == sql.ErrNoRows {
		// Price not found, fetch from service
		price = rs.FetchStockPrice(stockSymbol)
		// Store in cache
		_, _ = rs.db.Exec(
			`INSERT INTO stock_prices (id, stock_symbol, price, fetched_at)
			 VALUES ($1, $2, $3, $4)
			 ON CONFLICT (stock_symbol) DO UPDATE SET price = $3, fetched_at = $4, updated_at = CURRENT_TIMESTAMP`,
			uuid.New().String(), stockSymbol, price, time.Now(),
		)
		return price, nil
	}

	return price, err
}

// FetchStockPrice fetches price from hypothetical service
func (rs *RewardService) FetchStockPrice(stockSymbol string) float64 {
	// Hypothetical service: return random price based on stock
	// In real world, this would call NSE/BSE API
	basePrice := map[string]float64{
		"RELIANCE":     2500.0,
		"TCS":          3500.0,
		"INFOSYS":      1500.0,
		"WIPRO":        400.0,
		"HDFC":         2800.0,
		"ICICIBANK":    950.0,
		"SBIN":         550.0,
		"INFY":         1600.0,
	}

	base, ok := basePrice[stockSymbol]
	if !ok {
		base = 2000.0 // Default price
	}

	// Add random fluctuation (-5% to +5%)
	fluctuation := (rand.Float64() - 0.5) * 0.1 * base
	return base + fluctuation
}
