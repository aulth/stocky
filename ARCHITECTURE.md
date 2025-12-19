# Stocky Architecture & Design Document

## Table of Contents
1. [System Overview](#system-overview)
2. [Architecture Diagram](#architecture-diagram)
3. [Double-Entry Ledger System](#double-entry-ledger-system)
4. [Database Design](#database-design)
5. [Service Layer Design](#service-layer-design)
6. [Data Flow](#data-flow)
7. [Edge Cases & Solutions](#edge-cases--solutions)
8. [Scalability Strategy](#scalability-strategy)

---

## System Overview

Stocky is a backend system for managing stock rewards to users. The system is designed with the following principles:

- **Immutability**: All ledger entries are immutable (write-once, read-many)
- **Auditability**: Complete audit trail of all transactions
- **Precision**: Exact decimal calculations for financial data
- **Idempotency**: Duplicate detection using idempotency keys
- **Scalability**: Stateless API servers with database as single source of truth

### Key Entities

1. **Users**: Unique individuals receiving rewards
2. **Rewards**: Stock reward events with timestamps
3. **Ledger Entries**: Double-entry accounting records
4. **Stock Prices**: Cached market prices
5. **Historical Valuations**: Daily portfolio snapshots

---

## Architecture Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                     CLIENT LAYER (Postman, Web, Mobile)        │
└──────────────────────────┬──────────────────────────────────────┘
                           │ HTTP/REST
┌──────────────────────────▼──────────────────────────────────────┐
│                      GIN HTTP ROUTER                            │
├──────────────────────────────────────────────────────────────────┤
│  POST /reward   GET /today-stocks   GET /historical-inr         │
│  GET /stats     GET /portfolio      GET /health                 │
└──────────────────────────┬──────────────────────────────────────┘
                           │
┌──────────────────────────▼──────────────────────────────────────┐
│                   HANDLER LAYER (RewardHandler)                 │
├──────────────────────────────────────────────────────────────────┤
│  • Request validation  • Response formatting  • Error handling   │
└──────────────────────────┬──────────────────────────────────────┘
                           │
┌──────────────────────────▼──────────────────────────────────────┐
│                SERVICE LAYER                                    │
├──────────────────────────────────────────────────────────────────┤
│  ┌──────────────────────┐    ┌──────────────────────────────┐  │
│  │ RewardService        │    │ PortfolioService             │  │
│  ├──────────────────────┤    ├──────────────────────────────┤  │
│  │ CreateReward()       │    │ GetPortfolio()               │  │
│  │ GetTodayRewards()    │    │ GetHistoricalINR()           │  │
│  │ GetUserHoldings()    │    │ GetStats()                   │  │
│  │ GetCurrentPrice()    │    │ RecalculateValuation()       │  │
│  │ FetchStockPrice()    │    │                              │  │
│  └──────────────────────┘    └──────────────────────────────┘  │
└──────────────────────────┬──────────────────────────────────────┘
                           │
┌──────────────────────────▼──────────────────────────────────────┐
│                  DATABASE LAYER (PostgreSQL)                    │
├──────────────────────────────────────────────────────────────────┤
│  ┌──────────────┐  ┌──────────────┐  ┌─────────────────────┐   │
│  │ users        │  │ rewards      │  │ ledger_entries      │   │
│  ├──────────────┤  ├──────────────┤  ├─────────────────────┤   │
│  │ id           │  │ id           │  │ id                  │   │
│  │ email        │  │ user_id (FK) │  │ reward_id (FK)      │   │
│  │ created_at   │  │ stock_symbol │  │ user_id (FK)        │   │
│  │ updated_at   │  │ quantity     │  │ account_type        │   │
│  │              │  │ rewarded_at  │  │ stock_symbol        │   │
│  │              │  │ idempotency_ │  │ amount              │   │
│  │              │  │ key          │  │ description         │   │
│  │              │  │ created_at   │  │ transaction_date    │   │
│  │              │  │ updated_at   │  │ created_at          │   │
│  │              │  │              │  │ updated_at          │   │
│  └──────────────┘  └──────────────┘  └─────────────────────┘   │
│                                                                  │
│  ┌──────────────────────────┐  ┌──────────────────────────┐   │
│  │ stock_prices             │  │ historical_valuations    │   │
│  ├──────────────────────────┤  ├──────────────────────────┤   │
│  │ id                       │  │ id                       │   │
│  │ stock_symbol (UNIQUE)    │  │ user_id (FK)             │   │
│  │ price                    │  │ valuation_date (DATE)    │   │
│  │ fetched_at               │  │ total_inr                │   │
│  │ created_at               │  │ snapshot (JSONB)         │   │
│  │ updated_at               │  │ created_at               │   │
│  │                          │  │ updated_at               │   │
│  └──────────────────────────┘  └──────────────────────────┘   │
└──────────────────────────────────────────────────────────────────┘
```

---

## Double-Entry Ledger System

The ledger system tracks every financial transaction with double-entry accounting principles.

### Ledger Entry Types

For each reward, multiple ledger entries are created:

#### 1. Stock Holding Entry
```
Account Type: stock_holding
Amount: Quantity of shares
Description: "Received X shares of RELIANCE"
Direction: Debit (increases user's holdings)
```

#### 2. Brokerage Fee Entry
```
Account Type: brokerage_fee
Amount: Value * 0.1% (INR)
Description: "Brokerage fee for RELIANCE reward"
Direction: Credit (company cost)
```

#### 3. STT (Securities Transaction Tax) Entry
```
Account Type: stt_fee
Amount: Value * 0.003% (INR)
Description: "Securities Transaction Tax for RELIANCE reward"
Direction: Credit (company cost)
```

#### 4. GST Entry
```
Account Type: gst_fee
Amount: Brokerage * 18% (INR)
Description: "GST on brokerage for RELIANCE reward"
Direction: Credit (company cost)
```

#### 5. Cash Outflow Entry
```
Account Type: cash_outflow
Amount: Share Value + All Fees (INR)
Description: "Total cash outflow for RELIANCE reward"
Direction: Credit (company payment)
```

### Example: Reward 10.5 RELIANCE shares

Given:
- Base Price: ₹2500 per share
- Total Share Value: 10.5 × ₹2500 = ₹26,250

Ledger entries:

```sql
-- Stock Holding
INSERT INTO ledger_entries (...) VALUES (..., 'stock_holding', 'RELIANCE', 10.5, ...);

-- Brokerage: 26,250 × 0.1% = ₹26.25
INSERT INTO ledger_entries (...) VALUES (..., 'brokerage_fee', NULL, 26.25, ...);

-- STT: 26,250 × 0.003% = ₹0.79
INSERT INTO ledger_entries (...) VALUES (..., 'stt_fee', NULL, 0.79, ...);

-- GST: 26.25 × 18% = ₹4.73
INSERT INTO ledger_entries (...) VALUES (..., 'gst_fee', NULL, 4.73, ...);

-- Cash Outflow: 26,250 + 26.25 + 0.79 + 4.73 = ₹26,281.77
INSERT INTO ledger_entries (...) VALUES (..., 'cash_outflow', NULL, 26281.77, ...);
```

### Query Examples

Get all stock holdings for a user:
```sql
SELECT stock_symbol, SUM(amount) as total_quantity
FROM ledger_entries
WHERE user_id = ? AND account_type = 'stock_holding'
GROUP BY stock_symbol;
```

Get total fees paid by company:
```sql
SELECT account_type, SUM(amount) as total_cost
FROM ledger_entries
WHERE user_id = ? AND account_type IN ('brokerage_fee', 'stt_fee', 'gst_fee')
GROUP BY account_type;
```

Get total cash outflow for a user:
```sql
SELECT SUM(amount) as total_cash_outflow
FROM ledger_entries
WHERE user_id = ? AND account_type = 'cash_outflow';
```

---

## Database Design

### Data Types

#### Quantity (Stock Shares)
```sql
NUMERIC(18, 6)  -- Supports up to 999,999,999,999.999999
```
Allows for fractional shares: 10.5, 100.123456

#### INR Amount
```sql
NUMERIC(18, 4)  -- Supports up to 999,999,999,999.9999
```
Ensures 4 decimal place precision

### Indexing Strategy

```sql
-- rewards table indices
CREATE INDEX idx_rewards_user_id ON rewards(user_id);
CREATE INDEX idx_rewards_stock_symbol ON rewards(stock_symbol);
CREATE INDEX idx_rewards_rewarded_at ON rewards(rewarded_at);
CREATE INDEX idx_rewards_idempotency_key ON rewards(idempotency_key);

-- ledger_entries table indices
CREATE INDEX idx_ledger_user_id ON ledger_entries(user_id);
CREATE INDEX idx_ledger_account_type ON ledger_entries(account_type);
CREATE INDEX idx_ledger_stock_symbol ON ledger_entries(stock_symbol);

-- historical_valuations indices
CREATE INDEX idx_historical_user_id_date ON historical_valuations(user_id, valuation_date);
```

### Relationships

```
users (1) ──────────────────────── (Many) rewards
  │                                   │
  │                                   └────── (1) ledger_entries
  │
  └────────────────────────────────────── (Many) historical_valuations
```

---

## Service Layer Design

### RewardService

Handles reward creation and stock holdings logic.

```go
type RewardService struct {
    db  *sql.DB
    log *logrus.Logger
}

// CreateReward: Creates a reward with ledger entries
// - Checks for duplicate via idempotency_key
// - Creates user if doesn't exist
// - Starts transaction for atomicity
// - Creates 5 ledger entries (stock + 4 fee types)

// GetTodayRewards: Fetches all rewards for a user today

// GetUserHoldings: Aggregates stock holdings and calculates values

// GetCurrentPrice: Fetches from cache, falls back to hypothetical service

// FetchStockPrice: Calls external API (mocked for now)
```

### PortfolioService

Handles portfolio calculations and historical data.

```go
type PortfolioService struct {
    db  *sql.DB
    log *logrus.Logger
    rs  *RewardService  // Dependency injection
}

// GetPortfolio: Returns current portfolio with valuations
// GetHistoricalINR: Returns past portfolio snapshots
// GetStats: Aggregates today's rewards and portfolio value
// RecalculateHistoricalValuation: Batch updates historical records
// GetDailyValuation: Returns valuation for specific date
```

---

## Data Flow

### Flow 1: Create Reward

```
Client Request
    │
    ├─ POST /reward
    │  ├─ user_id, stock_symbol, quantity, rewarded_at, idempotency_key
    │
RewardHandler.PostReward()
    │
    ├─ Validate input (UUID, quantity > 0, timestamp not future)
    │
RewardService.CreateReward()
    │
    ├─ Check for duplicate reward using idempotency_key
    │  └─ If exists, return existing reward (idempotent)
    │
    ├─ Ensure user exists, create if needed
    │
    ├─ Start transaction
    │  │
    │  ├─ Insert into rewards table
    │  │
    │  ├─ Insert ledger entry: stock_holding
    │
    │  ├─ Calculate fees (brokerage, STT, GST)
    │  │
    │  ├─ Insert ledger entries: brokerage_fee, stt_fee, gst_fee
    │  │
    │  └─ Insert ledger entry: cash_outflow
    │
    ├─ Commit transaction
    │
Response: 201 Created with reward details
```

### Flow 2: Get Portfolio

```
Client Request
    │
    ├─ GET /portfolio/{userId}
    │
RewardHandler.GetPortfolio()
    │
    ├─ Validate userId (UUID)
    │
PortfolioService.GetPortfolio()
    │
    ├─ RewardService.GetUserHoldings()
    │  │
    │  ├─ Query ledger: SUM(amount) GROUP BY stock_symbol WHERE account_type='stock_holding'
    │  │
    │  └─ For each holding:
    │     ├─ Get current price via RewardService.GetCurrentPrice()
    │     │  │
    │     │  ├─ Query stock_prices table
    │     │  │  ├─ If cached: return cached price
    │     │  │  └─ If not cached: Fetch from service, cache it
    │     │  │
    │     │  └─ Calculate current_value = quantity × current_price
    │
    ├─ Calculate total INR value
    │
    ├─ Store in historical_valuations table (today's snapshot)
    │
Response: 200 OK with portfolio details
```

---

## Edge Cases & Solutions

### 1. Duplicate Rewards (Replay Attack)

**Problem**: Same reward sent multiple times

**Solution**: Idempotency keys

```sql
CREATE UNIQUE INDEX idx_rewards_idempotency_key ON rewards(idempotency_key);
```

**Implementation**:
```go
// Check for duplicate
var existingID string
err := db.QueryRow("SELECT id FROM rewards WHERE idempotency_key = $1", key).Scan(&existingID)
if err == nil {
    // Duplicate found, return existing
    return getRewardByID(existingID)
}
```

### 2. Stock Splits/Mergers

**Problem**: A company does a 2:1 stock split, each share becomes 2

**Solution**: Ledger adjustment entries

```sql
-- Create adjustment ledger entry
INSERT INTO ledger_entries (user_id, account_type, stock_symbol, amount, description, transaction_date)
VALUES ('user_id', 'adjustment', 'RELIANCE', quantity_increase, 'Stock split 1:2', now());
```

Original holding is preserved, adjustment applied on top.

### 3. Rounding Errors

**Problem**: ₹26250 ÷ 3 = ₹8750.0000 vs ₹8750.000000...

**Solution**: Fixed decimal precision

```sql
-- Always use NUMERIC types with fixed precision
price NUMERIC(18, 4)      -- INR: 4 decimals
quantity NUMERIC(18, 6)   -- Quantity: 6 decimals
```

All calculations maintain precision throughout:
```
26250 × 0.001 = 26.25 (stored as NUMERIC(18,4))
```

### 4. Price API Downtime

**Problem**: Stock price API is unavailable

**Solution**: Caching with fallback

```go
func (rs *RewardService) GetCurrentPrice(symbol string) float64 {
    // Try cache first
    cachedPrice := getFromCache(symbol)
    if cachedPrice > 0 {
        return cachedPrice
    }
    
    // Try external API
    price, err := fetchFromAPI(symbol)
    if err != nil {
        // Use hypothetical price
        price = baseHypotheticalPrices[symbol]
        log.Warn("Using hypothetical price due to API downtime")
    }
    
    // Cache it
    cachePrice(symbol, price)
    return price
}
```

### 5. Adjustments/Refunds

**Problem**: Need to refund a previously given reward

**Solution**: Reverse entries without deletion

```sql
-- Original reward remains
SELECT * FROM rewards WHERE id = 'reward_id';  -- Still exists

-- Add reversal ledger entries
INSERT INTO ledger_entries (reward_id, user_id, account_type, stock_symbol, amount, description)
VALUES (
    'reward_id',
    'user_id',
    'stock_holding',
    'RELIANCE',
    -10.5,  -- Negative reversal
    'Reward reversal - refund'
);
```

Net calculation: 10.5 + (-10.5) = 0 shares

### 6. User Doesn't Exist

**Problem**: Reward for non-existent user

**Solution**: Auto-create user

```go
func (rs *RewardService) EnsureUserExists(userID string) {
    err := db.QueryRow("SELECT id FROM users WHERE id = $1", userID).Scan()
    
    if err == sql.ErrNoRows {
        // Auto-create
        email := fmt.Sprintf("user_%s@stocky.com", userID[:8])
        db.Exec("INSERT INTO users (id, email) VALUES ($1, $2)", userID, email)
    }
}
```

---

## Scalability Strategy

### 1. Database Level

```
Current:
- Single PostgreSQL instance
- Connection pool: max 25, idle 5

Scale to:
- Read replicas for analytics queries
- Write to primary, read from replicas
- Connection pool tuning based on load
- Partitioning by user_id for very large datasets
```

### 2. Application Level

```
Current:
- Single server instance

Scale to:
- Horizontal scaling: multiple instances behind load balancer
- All instances are stateless
- Shared database connection pool
- Session affinity not needed
```

### 3. Caching Layer

```
Current:
- Database caching only

Scale to:
- Redis for stock price cache
  - TTL: 1 hour
  - Key: "stock_price:{symbol}"
- Redis for user portfolio cache
  - TTL: 5 minutes
  - Key: "portfolio:{user_id}"
```

### 4. Background Jobs

```
Add Cron Jobs:
- Every 1 hour: Update all stock prices
- Every 24 hours (midnight): Calculate historical valuations
- Every 7 days: Archive old ledger entries
- Every 30 days: Generate reports
```

### 5. Async Processing

```
For heavy operations:
- Reward creation: Calculate fees in background
- Valuation updates: Batch update in background
- Price fetch: Queue for async processing
```

### 6. Monitoring & Alerting

```
Add:
- Prometheus metrics
- DataDog APM
- Log aggregation (ELK stack)
- Alert on:
  - Database connection pool near max
  - Slow queries (> 1 sec)
  - Price API downtime
  - High error rates
```

---

## Summary

Stocky's architecture is designed for:
- ✅ **Reliability**: ACID transactions, immutable ledger
- ✅ **Precision**: Fixed decimal types for financial data
- ✅ **Auditability**: Complete transaction history
- ✅ **Idempotency**: Duplicate detection
- ✅ **Scalability**: Stateless API, database-backed
- ✅ **Maintainability**: Clear separation of concerns

The system can be extended with caching, read replicas, and async processing for higher throughput.
