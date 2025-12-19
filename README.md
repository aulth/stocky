# Stocky - Stock Rewards Platform

A comprehensive backend system for managing stock rewards to users. Built with Go, Gin, and PostgreSQL, Stocky tracks user stock rewards with a double-entry ledger system and provides APIs to query holdings and valuations.

## Table of Contents

- [Overview](#overview)
- [System Architecture](#system-architecture)
- [Database Schema](#database-schema)
- [API Specifications](#api-specifications)
- [Setup Instructions](#setup-instructions)
- [Edge Cases & Handling](#edge-cases--handling)
- [Scaling Considerations](#scaling-considerations)
- [Project Structure](#project-structure)

## Overview

### What is Stocky?

Stocky is a hypothetical company that rewards users with shares of Indian stocks (e.g., Reliance, TCS, Infosys) for actions like onboarding, referrals, or trading milestones. The system tracks:

1. **Stock Holdings**: All shares awarded to users (supports fractional shares)
2. **Fees**: Brokerage, STT (Securities Transaction Tax), and GST
3. **Valuations**: Daily INR value of user portfolios based on current market prices

### Key Features

- ✅ Duplicate reward detection using idempotency keys
- ✅ Double-entry ledger system for financial tracking
- ✅ Stock price caching with hourly updates
- ✅ Historical valuation tracking
- ✅ Fractional share support (up to 6 decimal places)
- ✅ Precise INR calculations (up to 4 decimal places)
- ✅ Comprehensive error handling

## System Architecture

```
┌─────────────┐
│   Gin API   │ (REST endpoints)
└──────┬──────┘
       │
┌──────▼──────────────────────┐
│  Handlers Layer             │ (Request/Response)
├─────────────────────────────┤
│  RewardHandler              │
└──────┬──────────────────────┘
       │
┌──────▼──────────────────────┐
│  Services Layer             │ (Business Logic)
├─────────────────────────────┤
│  RewardService              │
│  PortfolioService           │
└──────┬──────────────────────┘
       │
┌──────▼──────────────────────┐
│  Database Layer             │ (PostgreSQL)
├─────────────────────────────┤
│  users                      │
│  rewards                    │
│  ledger_entries             │
│  stock_prices               │
│  historical_valuations      │
└─────────────────────────────┘
```

## Database Schema

### Tables

#### 1. **users**
Stores user information.

```sql
CREATE TABLE users (
    id UUID PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

#### 2. **rewards**
Records every stock reward event with idempotency support.

```sql
CREATE TABLE rewards (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    stock_symbol VARCHAR(10) NOT NULL,
    quantity NUMERIC(18, 6) NOT NULL,  -- Supports fractional shares
    rewarded_at TIMESTAMP NOT NULL,
    idempotency_key VARCHAR(255) UNIQUE NOT NULL,  -- Duplicate detection
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
```

#### 3. **ledger_entries**
Double-entry ledger tracking stock units, cash outflows, and fees.

```sql
CREATE TABLE ledger_entries (
    id UUID PRIMARY KEY,
    reward_id UUID REFERENCES rewards(id),
    user_id UUID NOT NULL REFERENCES users(id),
    account_type VARCHAR(50),  -- 'stock_holding', 'cash_outflow', 'brokerage_fee', 'stt_fee', 'gst_fee'
    stock_symbol VARCHAR(10),
    amount NUMERIC(18, 6) NOT NULL,  -- Quantity for stocks, INR for fees
    description TEXT,
    transaction_date TIMESTAMP NOT NULL,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
```

#### 4. **stock_prices**
Caches latest stock prices for portfolio valuation.

```sql
CREATE TABLE stock_prices (
    id UUID PRIMARY KEY,
    stock_symbol VARCHAR(10) UNIQUE NOT NULL,
    price NUMERIC(18, 4) NOT NULL,  -- INR with 4 decimal places
    fetched_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
```

#### 5. **historical_valuations**
Daily snapshots of user portfolio valuations.

```sql
CREATE TABLE historical_valuations (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id),
    valuation_date DATE NOT NULL,
    total_inr NUMERIC(18, 4) NOT NULL,
    snapshot JSONB NOT NULL,  -- Holdings with prices
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
```

## API Specifications

### Base URL
```
http://localhost:8080
```

### 1. Health Check
```http
GET /health
```

**Response (200 OK):**
```json
{
  "status": "healthy",
  "service": "stocky",
  "timestamp": "2025-12-19T10:30:00Z"
}
```

### 2. Record Reward
```http
POST /reward
Content-Type: application/json
```

**Request Body:**
```json
{
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "stock_symbol": "RELIANCE",
  "quantity": 10.5,
  "rewarded_at": "2025-12-19T10:00:00Z",
  "idempotency_key": "reward-001-unique-key"
}
```

**Response (201 Created):**
```json
{
  "status": "success",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440001",
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "stock_symbol": "RELIANCE",
    "quantity": 10.5,
    "rewarded_at": "2025-12-19T10:00:00Z",
    "idempotency_key": "reward-001-unique-key",
    "created_at": "2025-12-19T10:30:00Z",
    "updated_at": "2025-12-19T10:30:00Z"
  }
}
```

**Notes:**
- `idempotency_key`: Used for duplicate detection. Sending the same key twice returns the same reward.
- `quantity`: Supports fractional shares up to 6 decimal places
- If duplicate detected, the existing reward is returned

### 3. Get Today's Stock Rewards
```http
GET /today-stocks/{userId}
```

**Response (200 OK):**
```json
{
  "status": "success",
  "data": {
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "date": "2025-12-19T00:00:00Z",
    "rewards": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440001",
        "user_id": "550e8400-e29b-41d4-a716-446655440000",
        "stock_symbol": "RELIANCE",
        "quantity": 10.5,
        "rewarded_at": "2025-12-19T10:00:00Z",
        "idempotency_key": "reward-001-unique-key",
        "created_at": "2025-12-19T10:30:00Z",
        "updated_at": "2025-12-19T10:30:00Z"
      }
    ]
  }
}
```

### 4. Get Historical INR Valuations
```http
GET /historical-inr/{userId}
```

**Response (200 OK):**
```json
{
  "status": "success",
  "data": {
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "history": [
      {
        "date": "2025-12-18T00:00:00Z",
        "total_inr": 157500.50,
        "holdings": [
          {
            "stock_symbol": "RELIANCE",
            "quantity": 10.5,
            "current_price": 2500.00,
            "current_value": 26250.00
          }
        ]
      }
    ]
  }
}
```

### 5. Get User Statistics
```http
GET /stats/{userId}
```

**Response (200 OK):**
```json
{
  "status": "success",
  "data": {
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "total_shares_rewarded_today": {
      "RELIANCE": 10.5,
      "TCS": 5.0
    },
    "current_portfolio_value": 157500.50,
    "as_of_date": "2025-12-19T10:30:00Z"
  }
}
```

### 6. Get User Portfolio (Bonus)
```http
GET /portfolio/{userId}
```

**Response (200 OK):**
```json
{
  "status": "success",
  "data": {
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "holdings": [
      {
        "stock_symbol": "RELIANCE",
        "quantity": 10.5,
        "current_price": 2500.00,
        "current_value": 26250.00
      },
      {
        "stock_symbol": "TCS",
        "quantity": 5.0,
        "current_price": 3500.00,
        "current_value": 17500.00
      }
    ],
    "total_inr": 43750.00,
    "as_of_date": "2025-12-19T10:30:00Z"
  }
}
```

## Setup Instructions

### Prerequisites

- Go 1.21+
- PostgreSQL 12+
- Git

### Step 1: Clone Repository
```bash
git clone https://github.com/yourusername/stocky.git
cd stocky
```

### Step 2: Install Dependencies
```bash
go mod download
go mod tidy
```

### Step 3: Configure Environment

Create/update `.env` file:
```env
# PostgreSQL Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=assignment

# Server Configuration
SERVER_PORT=8080
SERVER_ENV=development

# Stock Price Service
STOCK_PRICE_UPDATE_INTERVAL_MINUTES=60
STOCK_PRICE_API_TIMEOUT_SECONDS=10

# Logging
LOG_LEVEL=info
```

### Step 4: Setup PostgreSQL Database

```bash
# Create database
psql -U postgres -c "CREATE DATABASE assignment;"

# Verify connection
psql -U postgres -d assignment -c "\dt"
```

### Step 5: Run Application

```bash
# Build
go build -o stocky ./cmd/server

# Run
./stocky

# OR run directly
go run ./cmd/server/main.go
```

Server will start on `http://localhost:8080`

### Step 6: Verify Setup

```bash
# Health check
curl http://localhost:8080/health
```

## Edge Cases & Handling

### 1. Duplicate Reward Events / Replay Attacks
**Solution**: Idempotency keys

- Each reward must have a unique `idempotency_key`
- If the same key is sent twice, the system returns the existing reward (idempotent operation)
- Prevents accidental duplicate processing

**Example**:
```bash
# First request
curl -X POST http://localhost:8080/reward \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "stock_symbol": "RELIANCE",
    "quantity": 10.5,
    "rewarded_at": "2025-12-19T10:00:00Z",
    "idempotency_key": "unique-key-123"
  }'

# Second request with same key - returns same reward (idempotent)
curl -X POST http://localhost:8080/reward \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "stock_symbol": "RELIANCE",
    "quantity": 10.5,
    "rewarded_at": "2025-12-19T10:00:00Z",
    "idempotency_key": "unique-key-123"
  }'
```

### 2. Stock Splits, Mergers, or Delisting
**Solution**: Historical tracking with versioning

- All ledger entries are timestamped and immutable
- New ledger entries can record adjustments:
  ```sql
  INSERT INTO ledger_entries (user_id, account_type, stock_symbol, amount, description, transaction_date)
  VALUES ('user-id', 'adjustment', 'RELIANCE', adjustment_quantity, 'Stock split 1:2', now());
  ```

### 3. Rounding Errors in INR Valuation
**Solution**: Precise decimal types

- Uses `NUMERIC(18, 4)` for INR amounts (4 decimal places)
- Uses `NUMERIC(18, 6)` for quantities (6 decimal places for fractional shares)
- All calculations maintain precision throughout

**Example validation**:
```go
const MaxQuantityDecimals = 6
const MaxINRDecimals = 4

// Validate quantity precision
if !isValidDecimalPlaces(quantity, MaxQuantityDecimals) {
    return errors.New("quantity exceeds 6 decimal places")
}
```

### 4. Price API Downtime or Stale Data
**Solution**: Caching with timestamp tracking

- Stock prices are cached in `stock_prices` table with `fetched_at` timestamp
- If fetch fails, uses last cached price with a warning log
- If no cached price exists, uses hypothetical base prices
- Regular updates via hourly price fetch job (can be added as background task)

**Implementation**:
```go
func (rs *RewardService) GetCurrentPrice(stockSymbol string) (float64, error) {
    // Try to get cached price
    var price float64
    err := rs.db.QueryRow(
        "SELECT price FROM stock_prices WHERE stock_symbol = $1 ORDER BY fetched_at DESC LIMIT 1",
        stockSymbol,
    ).Scan(&price)
    
    if err == sql.ErrNoRows {
        // Fetch from external API
        price = rs.FetchStockPrice(stockSymbol)
        // Cache it
        rs.cachePrice(stockSymbol, price)
    }
    return price, nil
}
```

### 5. Adjustments/Refunds of Previously Given Rewards
**Solution**: Ledger adjustments without deletion

- Never delete reward records (audit trail)
- Create reversal entries in ledger:
  ```sql
  -- Reversal entry
  INSERT INTO ledger_entries (reward_id, user_id, account_type, stock_symbol, amount, description, transaction_date)
  VALUES (
      'original_reward_id',
      'user_id',
      'stock_holding',
      'RELIANCE',
      -10.5,  -- Negative to reverse
      'Reward reversal - refund',
      now()
  );
  ```

### 6. User Not Found
**Solution**: Auto-create users

- If a reward is created for non-existent user, the user is auto-created
- User email is generated as `user_{first_8_chars_of_id}@stocky.com`

## Scaling Considerations

### 1. Database Indexing
- Indexed on frequently queried columns: `user_id`, `stock_symbol`, `rewarded_at`, `idempotency_key`
- Compound index on `(user_id, valuation_date)` for historical lookups

### 2. Connection Pooling
- Uses connection pool with max 25 open connections, 5 idle
- Can be tuned based on load testing

### 3. Caching Layer
- Stock prices cached in database with hourly refresh
- Can add Redis for in-memory price caching
- Historical valuations cached in `JSONB` for fast retrieval

### 4. Read/Write Separation
- Can implement read replicas for analytics queries
- Write operations (rewards) go to primary database

### 5. Horizontal Scaling
- Stateless API servers can be load-balanced
- Multiple instances share the same PostgreSQL database
- No local state, all data in PostgreSQL

### 6. Background Jobs (Future Enhancement)
```go
// Hourly price update job
ticker := time.NewTicker(time.Hour)
go func() {
    for range ticker.C {
        updateAllStockPrices()  // Fetch from external API
        recalculatePortfolios() // Update historical valuations
    }
}()
```

### 7. Database Optimization
- Partition historical_valuations by user_id for large datasets
- Archive old ledger entries to separate tables
- Add materialized views for frequently accessed stats

## Project Structure

```
stocky/
├── cmd/
│   └── server/
│       └── main.go                 # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go              # Configuration management
│   ├── db/
│   │   ├── connection.go          # Database connection
│   │   └── migrations.go          # Database migrations
│   ├── handlers/
│   │   └── reward_handler.go      # HTTP request handlers
│   ├── models/
│   │   └── models.go              # Data models
│   └── services/
│       ├── reward_service.go      # Reward business logic
│       └── portfolio_service.go   # Portfolio business logic
├── migrations/
│   ├── 001_create_users_table.sql
│   ├── 002_create_rewards_table.sql
│   ├── 003_create_ledger_table.sql
│   ├── 004_create_stock_prices_table.sql
│   └── 005_create_historical_valuations_table.sql
├── postman/
│   └── Stocky.postman_collection.json
├── .env                           # Environment variables
├── .gitignore
├── go.mod                         # Go module file
├── go.sum
└── README.md                      # This file
```

## Development

### Running Tests
```bash
go test ./...
```

### Building for Production
```bash
go build -o stocky ./cmd/server
```

### Docker Support (Optional)
```dockerfile
FROM golang:1.21
WORKDIR /app
COPY . .
RUN go build -o stocky ./cmd/server
CMD ["./stocky"]
```

## License

MIT License - See LICENSE file for details

## Support

For issues or questions, please create an issue in the GitHub repository.

---

**Created**: December 19, 2025  
**Version**: 1.0.0
