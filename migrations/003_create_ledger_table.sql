-- Migration: 003_create_ledger_table
-- Created: 2025-12-19
-- Double-entry ledger for tracking:
-- 1. Stock units (account_type = 'stock_holding')
-- 2. INR cash outflow (account_type = 'cash_outflow')
-- 3. Company fees (account_type = 'brokerage_fee', 'stt_fee', 'gst_fee')

CREATE TABLE IF NOT EXISTS ledger_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    reward_id UUID REFERENCES rewards(id) ON DELETE SET NULL,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    account_type VARCHAR(50) NOT NULL, -- 'stock_holding', 'cash_outflow', 'brokerage_fee', 'stt_fee', 'gst_fee'
    stock_symbol VARCHAR(10),
    amount NUMERIC(18, 6) NOT NULL, -- For stocks: quantity, for INR: amount with 4 decimals
    description TEXT,
    transaction_date TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_ledger_user_id ON ledger_entries(user_id);
CREATE INDEX idx_ledger_reward_id ON ledger_entries(reward_id);
CREATE INDEX idx_ledger_account_type ON ledger_entries(account_type);
CREATE INDEX idx_ledger_stock_symbol ON ledger_entries(stock_symbol);
CREATE INDEX idx_ledger_transaction_date ON ledger_entries(transaction_date);
