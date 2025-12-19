package db

import (
	"database/sql"
	"fmt"
)

// RunMigrations executes all SQL migration files
func RunMigrations(db *sql.DB, migrations []string) error {
	for i, migration := range migrations {
		_, err := db.Exec(migration)
		if err != nil {
			return fmt.Errorf("migration %d failed: %w", i+1, err)
		}
	}
	return nil
}

// GetMigrations returns all migrations as SQL strings
func GetMigrations() []string {
	return []string{
		// Migration 1: Create users table
		`
		CREATE TABLE IF NOT EXISTS users (
		    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		    email VARCHAR(255) UNIQUE NOT NULL,
		    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
		`,
		// Migration 2: Create rewards table
		`
		CREATE TABLE IF NOT EXISTS rewards (
		    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		    stock_symbol VARCHAR(10) NOT NULL,
		    quantity NUMERIC(18, 6) NOT NULL,
		    rewarded_at TIMESTAMP NOT NULL,
		    idempotency_key VARCHAR(255) UNIQUE NOT NULL,
		    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX IF NOT EXISTS idx_rewards_user_id ON rewards(user_id);
		CREATE INDEX IF NOT EXISTS idx_rewards_stock_symbol ON rewards(stock_symbol);
		CREATE INDEX IF NOT EXISTS idx_rewards_rewarded_at ON rewards(rewarded_at);
		CREATE INDEX IF NOT EXISTS idx_rewards_idempotency_key ON rewards(idempotency_key);
		`,
		// Migration 3: Create ledger table
		`
		CREATE TABLE IF NOT EXISTS ledger_entries (
		    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		    reward_id UUID REFERENCES rewards(id) ON DELETE SET NULL,
		    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		    account_type VARCHAR(50) NOT NULL,
		    stock_symbol VARCHAR(10),
		    amount NUMERIC(18, 6) NOT NULL,
		    description TEXT,
		    transaction_date TIMESTAMP NOT NULL,
		    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX IF NOT EXISTS idx_ledger_user_id ON ledger_entries(user_id);
		CREATE INDEX IF NOT EXISTS idx_ledger_reward_id ON ledger_entries(reward_id);
		CREATE INDEX IF NOT EXISTS idx_ledger_account_type ON ledger_entries(account_type);
		CREATE INDEX IF NOT EXISTS idx_ledger_stock_symbol ON ledger_entries(stock_symbol);
		CREATE INDEX IF NOT EXISTS idx_ledger_transaction_date ON ledger_entries(transaction_date);
		`,
		// Migration 4: Create stock prices table
		`
		CREATE TABLE IF NOT EXISTS stock_prices (
		    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		    stock_symbol VARCHAR(10) UNIQUE NOT NULL,
		    price NUMERIC(18, 4) NOT NULL,
		    fetched_at TIMESTAMP NOT NULL,
		    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX IF NOT EXISTS idx_stock_prices_symbol ON stock_prices(stock_symbol);
		CREATE INDEX IF NOT EXISTS idx_stock_prices_fetched_at ON stock_prices(fetched_at);
		`,
		// Migration 5: Create historical valuations table
		`
		CREATE TABLE IF NOT EXISTS historical_valuations (
		    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		    valuation_date DATE NOT NULL,
		    total_inr NUMERIC(18, 4) NOT NULL,
		    snapshot JSONB NOT NULL,
		    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX IF NOT EXISTS idx_historical_user_id_date ON historical_valuations(user_id, valuation_date);
		CREATE INDEX IF NOT EXISTS idx_historical_valuation_date ON historical_valuations(valuation_date);
		`,
	}
}
