-- Migration: 004_create_stock_prices_table
-- Created: 2025-12-19
-- Caches latest stock prices fetched from external service

CREATE TABLE IF NOT EXISTS stock_prices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    stock_symbol VARCHAR(10) UNIQUE NOT NULL,
    price NUMERIC(18, 4) NOT NULL, -- INR with 4 decimal places
    fetched_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_stock_prices_symbol ON stock_prices(stock_symbol);
CREATE INDEX idx_stock_prices_fetched_at ON stock_prices(fetched_at);
