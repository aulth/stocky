-- Migration: 005_create_historical_valuations_table
-- Created: 2025-12-19
-- Stores daily snapshots of user portfolio valuations

CREATE TABLE IF NOT EXISTS historical_valuations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    valuation_date DATE NOT NULL,
    total_inr NUMERIC(18, 4) NOT NULL,
    snapshot JSONB NOT NULL, -- JSON array of holdings with prices
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_historical_user_id_date ON historical_valuations(user_id, valuation_date);
CREATE INDEX idx_historical_valuation_date ON historical_valuations(valuation_date);
