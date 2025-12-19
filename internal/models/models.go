package models

import (
	"database/sql"
	"time"
)

// User represents a user in the system
type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Reward represents a stock reward given to a user
type Reward struct {
	ID            string        `json:"id"`
	UserID        string        `json:"user_id"`
	StockSymbol   string        `json:"stock_symbol"`
	Quantity      float64       `json:"quantity"` // Supports fractional shares
	RewardedAt    time.Time     `json:"rewarded_at"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
	IdempotencyKey string       `json:"idempotency_key"` // For detecting duplicate rewards
}

// Ledger represents a double-entry ledger entry
// Tracks stock units, INR outflows, and company fees
type LedgerEntry struct {
	ID               string          `json:"id"`
	RewardID         sql.NullString  `json:"reward_id"`
	UserID           string          `json:"user_id"`
	AccountType      string          `json:"account_type"` // "stock_holding", "cash_outflow", "brokerage_fee", "stt_fee", "gst_fee"
	StockSymbol      sql.NullString  `json:"stock_symbol"`
	Amount           float64         `json:"amount"` // For stock: quantity, For cash/fees: INR amount
	Description      string          `json:"description"`
	TransactionDate  time.Time       `json:"transaction_date"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

// StockPrice represents a cached stock price
type StockPrice struct {
	ID          string    `json:"id"`
	StockSymbol string    `json:"stock_symbol"`
	Price       float64   `json:"price"` // Price in INR with 4 decimal places
	FetchedAt   time.Time `json:"fetched_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// UserHolding represents aggregated holdings for a user by stock symbol
type UserHolding struct {
	StockSymbol  string    `json:"stock_symbol"`
	Quantity     float64   `json:"quantity"`
	CurrentPrice float64   `json:"current_price"`
	CurrentValue float64   `json:"current_value"` // Quantity * CurrentPrice
}

// Portfolio represents a user's complete portfolio
type Portfolio struct {
	UserID   string         `json:"user_id"`
	Holdings []UserHolding  `json:"holdings"`
	TotalINR float64        `json:"total_inr"`
	AsOfDate time.Time      `json:"as_of_date"`
}

// DailyStockReward represents rewards received in a single day
type DailyStockReward struct {
	StockSymbol string    `json:"stock_symbol"`
	Quantity    float64   `json:"quantity"`
	RewardDate  time.Time `json:"reward_date"`
}

// HistoricalINRValue represents historical INR valuation for a user
type HistoricalINRValue struct {
	Date      time.Time `json:"date"`
	TotalINR  float64   `json:"total_inr"`
	Holdings  []UserHolding `json:"holdings"`
}

// Stats represents statistics for a user
type Stats struct {
	UserID                string              `json:"user_id"`
	TotalSharesRewardedToday map[string]float64 `json:"total_shares_rewarded_today"`
	CurrentPortfolioValue float64             `json:"current_portfolio_value"`
	AsOfDate              time.Time           `json:"as_of_date"`
}
