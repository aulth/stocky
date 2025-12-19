# API Specifications - Stocky

## Overview

This document provides detailed specifications for all Stocky REST APIs.

## Base URL
```
http://localhost:8080
```

## Common Response Format

All API responses follow a standard format:

### Success Response
```json
{
  "status": "success",
  "data": {
    // Response data
  }
}
```

### Error Response
```json
{
  "error": "Error message"
}
```

---

## API Endpoints

### 1. Health Check

#### Endpoint
```
GET /health
```

#### Description
Returns the health status of the API server.

#### Response
- **Status Code**: 200 OK
- **Body**:
```json
{
  "status": "healthy",
  "service": "stocky",
  "timestamp": "2025-12-19T10:30:00Z"
}
```

---

### 2. Create Reward

#### Endpoint
```
POST /reward
```

#### Description
Records a stock reward for a user. Supports duplicate detection via idempotency key.

#### Request Headers
```
Content-Type: application/json
```

#### Request Body
```json
{
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "stock_symbol": "RELIANCE",
  "quantity": 10.5,
  "rewarded_at": "2025-12-19T10:00:00Z",
  "idempotency_key": "reward-001-unique-key"
}
```

#### Request Parameters

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| user_id | UUID | Yes | Unique user identifier | Must be valid UUID format |
| stock_symbol | String | Yes | Stock symbol (e.g., RELIANCE, TCS) | 1-10 characters |
| quantity | Number | Yes | Number of shares rewarded | > 0, max 6 decimal places |
| rewarded_at | ISO 8601 Timestamp | Yes | When the reward was given | Must not be in future |
| idempotency_key | String | No | Unique key for duplicate detection | Auto-generated if not provided |

#### Response
- **Status Code**: 201 Created
- **Body**:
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

#### Error Cases

| Status Code | Error | Description |
|-------------|-------|-------------|
| 400 | Invalid request | Missing required fields or invalid format |
| 400 | invalid user_id format | user_id is not a valid UUID |
| 400 | rewarded_at cannot be in the future | Timestamp is in the future |
| 500 | failed to create reward | Server error during reward creation |

#### Notes
- If `idempotency_key` is already used, the existing reward is returned (idempotent operation)
- System auto-creates the user if they don't exist
- Double-entry ledger entries are automatically created for tracking fees:
  - Stock holding entry
  - Brokerage fee entry (0.1%)
  - STT fee entry (0.003%)
  - GST fee entry (18% on brokerage)
  - Cash outflow entry

---

### 3. Get Today's Stock Rewards

#### Endpoint
```
GET /today-stocks/{userId}
```

#### Description
Returns all stock rewards for a user on the current day.

#### Path Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| userId | UUID | Yes | User identifier |

#### Response
- **Status Code**: 200 OK
- **Body**:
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

#### Error Cases

| Status Code | Error | Description |
|-------------|-------|-------------|
| 400 | invalid user_id format | userId is not a valid UUID |
| 500 | failed to get today's rewards | Server error |

---

### 4. Get Historical INR Valuations

#### Endpoint
```
GET /historical-inr/{userId}
```

#### Description
Returns historical INR valuations of the user's portfolio for all past days (excluding today).

#### Path Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| userId | UUID | Yes | User identifier |

#### Response
- **Status Code**: 200 OK
- **Body**:
```json
{
  "status": "success",
  "data": {
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "history": [
      {
        "date": "2025-12-18T00:00:00Z",
        "total_inr": 157500.5000,
        "holdings": [
          {
            "stock_symbol": "RELIANCE",
            "quantity": 10.5,
            "current_price": 2500.0000,
            "current_value": 26250.0000
          },
          {
            "stock_symbol": "TCS",
            "quantity": 5.0,
            "current_price": 3500.0000,
            "current_value": 17500.0000
          }
        ]
      }
    ]
  }
}
```

#### Notes
- Returns data for dates before today
- Holdings are sorted by stock_symbol
- Prices are historical prices as of that date
- If no historical data exists for a date, returns calculated current valuations

#### Error Cases

| Status Code | Error | Description |
|-------------|-------|-------------|
| 400 | invalid user_id format | userId is not a valid UUID |
| 500 | failed to get historical INR | Server error |

---

### 5. Get User Statistics

#### Endpoint
```
GET /stats/{userId}
```

#### Description
Returns aggregated statistics for a user including today's rewards and current portfolio value.

#### Path Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| userId | UUID | Yes | User identifier |

#### Response
- **Status Code**: 200 OK
- **Body**:
```json
{
  "status": "success",
  "data": {
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "total_shares_rewarded_today": {
      "RELIANCE": 10.5,
      "TCS": 5.0
    },
    "current_portfolio_value": 157500.5000,
    "as_of_date": "2025-12-19T10:30:00Z"
  }
}
```

#### Field Descriptions

| Field | Type | Description |
|-------|------|-------------|
| user_id | UUID | The user identifier |
| total_shares_rewarded_today | Object | Aggregated shares by stock symbol rewarded today |
| current_portfolio_value | Number | Current INR value of entire portfolio |
| as_of_date | ISO 8601 Timestamp | Timestamp of calculation |

#### Error Cases

| Status Code | Error | Description |
|-------------|-------|-------------|
| 400 | invalid user_id format | userId is not a valid UUID |
| 500 | failed to get stats | Server error |

---

### 6. Get User Portfolio (Bonus)

#### Endpoint
```
GET /portfolio/{userId}
```

#### Description
Returns the user's current portfolio with all holdings, quantities, and valuations.

#### Path Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| userId | UUID | Yes | User identifier |

#### Response
- **Status Code**: 200 OK
- **Body**:
```json
{
  "status": "success",
  "data": {
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "holdings": [
      {
        "stock_symbol": "RELIANCE",
        "quantity": 10.5,
        "current_price": 2500.0000,
        "current_value": 26250.0000
      },
      {
        "stock_symbol": "TCS",
        "quantity": 5.0,
        "current_price": 3500.0000,
        "current_value": 17500.0000
      }
    ],
    "total_inr": 43750.0000,
    "as_of_date": "2025-12-19T10:30:00Z"
  }
}
```

#### Field Descriptions

| Field | Type | Description |
|-------|------|-------------|
| user_id | UUID | The user identifier |
| holdings | Array | Array of user holdings by stock |
| holdings[].stock_symbol | String | Stock symbol |
| holdings[].quantity | Number | Total quantity held (up to 6 decimals) |
| holdings[].current_price | Number | Current price in INR (up to 4 decimals) |
| holdings[].current_value | Number | Current valuation (quantity × price) |
| total_inr | Number | Total portfolio value in INR |
| as_of_date | ISO 8601 Timestamp | Timestamp of calculation |

#### Notes
- Holdings are sorted by stock_symbol
- Prices are fetched from cache or hypothetical service
- Portfolio valuation is automatically saved to historical valuations

#### Error Cases

| Status Code | Error | Description |
|-------------|-------|-------------|
| 400 | invalid user_id format | userId is not a valid UUID |
| 500 | failed to get portfolio | Server error |

---

## Data Types

### UUID
Standard UUID v4 format, example: `550e8400-e29b-41d4-a716-446655440000`

### Timestamps
ISO 8601 format: `2025-12-19T10:30:00Z`

### Numeric Types
- **Quantities**: NUMERIC(18, 6) - Up to 18 digits with 6 decimal places
- **INR Amounts**: NUMERIC(18, 4) - Up to 18 digits with 4 decimal places

### Stock Symbol
1-10 characters, uppercase alphanumeric (e.g., RELIANCE, TCS, INFOSYS)

---

## Error Handling

### Standard Error Response
```json
{
  "error": "Descriptive error message"
}
```

### Common HTTP Status Codes

| Code | Meaning |
|------|---------|
| 200 | Success - GET request |
| 201 | Created - POST request successful |
| 400 | Bad Request - Invalid input |
| 500 | Internal Server Error - Server side issue |

---

## Rate Limiting

Currently no rate limiting is implemented, but the following can be added:
- IP-based rate limiting: 100 requests/minute
- User-based rate limiting: 1000 requests/hour

---

## Authentication

Currently no authentication is implemented. In production, add:
- API Keys
- JWT Bearer Tokens
- OAuth 2.0

---

## Version History

| Version | Date | Changes |
|---------|------|---------|
| 1.0.0 | 2025-12-19 | Initial release with core endpoints |

---

## Examples

### Example 1: Create a Reward and Check Portfolio

```bash
# Step 1: Create a reward
curl -X POST http://localhost:8080/reward \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "stock_symbol": "RELIANCE",
    "quantity": 10.5,
    "rewarded_at": "2025-12-19T10:00:00Z",
    "idempotency_key": "reward-001"
  }'

# Step 2: Get portfolio
curl http://localhost:8080/portfolio/550e8400-e29b-41d4-a716-446655440000

# Step 3: Get today's rewards
curl http://localhost:8080/today-stocks/550e8400-e29b-41d4-a716-446655440000

# Step 4: Get statistics
curl http://localhost:8080/stats/550e8400-e29b-41d4-a716-446655440000
```

### Example 2: Test Idempotent Reward Creation

```bash
# First request
curl -X POST http://localhost:8080/reward \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "stock_symbol": "TCS",
    "quantity": 5,
    "rewarded_at": "2025-12-19T11:00:00Z",
    "idempotency_key": "unique-key-123"
  }'

# Second request with same key - returns same reward (idempotent)
curl -X POST http://localhost:8080/reward \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "stock_symbol": "TCS",
    "quantity": 5,
    "rewarded_at": "2025-12-19T11:00:00Z",
    "idempotency_key": "unique-key-123"
  }'
```
