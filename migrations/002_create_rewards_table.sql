-- Migration: 002_create_rewards_table
-- Created: 2025-12-19
-- Tracks all stock rewards given to users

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

CREATE INDEX idx_rewards_user_id ON rewards(user_id);
CREATE INDEX idx_rewards_stock_symbol ON rewards(stock_symbol);
CREATE INDEX idx_rewards_rewarded_at ON rewards(rewarded_at);
CREATE INDEX idx_rewards_idempotency_key ON rewards(idempotency_key);
