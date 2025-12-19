# Stocky - Quick Start Guide

Get Stocky running in 5 minutes!

## Prerequisites Check
- Go installed? → `go version`
- PostgreSQL running? → `psql --version`
- Git installed? → `git --version`

## 5-Minute Setup

### Step 1: Database (1 minute)
```bash
psql -U postgres -c "CREATE DATABASE assignment;"
```

### Step 2: Clone & Configure (1 minute)
```bash
cd d:\Backend\Stocky

# Verify .env exists (already created)
cat .env
```

### Step 3: Get Dependencies (1 minute)
```bash
go mod download
```

### Step 4: Build (1 minute)
```bash
go build -o stocky ./cmd/server
```

### Step 5: Run (1 minute)
```bash
./stocky
```

**Expected output:**
```
time="2025-12-19T10:30:00Z" level=info msg="Starting Stocky server"
...
time="2025-12-19T10:30:01Z" level=info msg="Starting HTTP server" port=8080
```

## Test It

**In a new terminal:**

```bash
# Health check
curl http://localhost:8080/health

# Create a reward
curl -X POST http://localhost:8080/reward \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "stock_symbol": "RELIANCE",
    "quantity": 10.5,
    "rewarded_at": "2025-12-19T10:00:00Z",
    "idempotency_key": "test-reward-001"
  }'

# Get portfolio
curl http://localhost:8080/portfolio/550e8400-e29b-41d4-a716-446655440000
```

## Import Postman Collection

1. Open Postman
2. Click "Import"
3. Select `postman/Stocky.postman_collection.json`
4. Run all requests!

---

## API Endpoints

| Method | Endpoint | Purpose |
|--------|----------|---------|
| GET | `/health` | Check server status |
| POST | `/reward` | Create a stock reward |
| GET | `/today-stocks/{userId}` | Get today's rewards |
| GET | `/historical-inr/{userId}` | Get historical valuations |
| GET | `/stats/{userId}` | Get user statistics |
| GET | `/portfolio/{userId}` | Get current portfolio |

---

## Common Issues

### Port 8080 already in use?
Change in `.env`: `SERVER_PORT=8081`

### Database connection error?
1. Check PostgreSQL is running
2. Verify credentials in `.env`
3. Create database: `psql -U postgres -c "CREATE DATABASE assignment;"`

### Need help?
1. Read [README.md](README.md) for complete overview
2. Check [API_SPECIFICATIONS.md](API_SPECIFICATIONS.md) for endpoint details
3. Review [INSTALL.md](INSTALL.md) for detailed setup
4. Study [ARCHITECTURE.md](ARCHITECTURE.md) for system design

---

## Example Workflow

```bash
# 1. Create rewards for user 1
curl -X POST http://localhost:8080/reward \
  -H "Content-Type: application/json" \
  -d '{"user_id":"550e8400-e29b-41d4-a716-446655440000","stock_symbol":"RELIANCE","quantity":10.5,"rewarded_at":"2025-12-19T10:00:00Z","idempotency_key":"reward-001"}'

curl -X POST http://localhost:8080/reward \
  -H "Content-Type: application/json" \
  -d '{"user_id":"550e8400-e29b-41d4-a716-446655440000","stock_symbol":"TCS","quantity":5.0,"rewarded_at":"2025-12-19T11:00:00Z","idempotency_key":"reward-002"}'

# 2. Check today's rewards
curl http://localhost:8080/today-stocks/550e8400-e29b-41d4-a716-446655440000

# 3. View portfolio
curl http://localhost:8080/portfolio/550e8400-e29b-41d4-a716-446655440000

# 4. Get stats
curl http://localhost:8080/stats/550e8400-e29b-41d4-a716-446655440000

# 5. Check historical data
curl http://localhost:8080/historical-inr/550e8400-e29b-41d4-a716-446655440000

# 6. Test idempotency (send same reward again)
curl -X POST http://localhost:8080/reward \
  -H "Content-Type: application/json" \
  -d '{"user_id":"550e8400-e29b-41d4-a716-446655440000","stock_symbol":"RELIANCE","quantity":10.5,"rewarded_at":"2025-12-19T10:00:00Z","idempotency_key":"reward-001"}'
# Returns the same reward!
```

---

## Project Structure

```
stocky/
├── cmd/server/main.go              # Start here
├── internal/
│   ├── handlers/reward_handler.go  # API endpoints
│   ├── services/*.go               # Business logic
│   ├── models/models.go            # Data models
│   ├── db/                         # Database
│   └── config/config.go            # Configuration
├── migrations/                      # SQL files
├── postman/                        # API tests
├── .env                            # Configuration
└── README.md, API_SPECIFICATIONS.md, ARCHITECTURE.md, INSTALL.md
```

## Key Files

| File | Purpose |
|------|---------|
| `cmd/server/main.go` | Application entry point |
| `internal/handlers/reward_handler.go` | HTTP handlers |
| `internal/services/reward_service.go` | Reward logic |
| `internal/services/portfolio_service.go` | Portfolio logic |
| `internal/db/migrations.go` | Database setup |
| `.env` | Configuration |
| `README.md` | Complete documentation |

---

## Configuration

Edit `.env` to customize:

```env
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=assignment

# Server
SERVER_PORT=8080
SERVER_ENV=development

# Logging
LOG_LEVEL=info
```

---

## Development Commands

```bash
# Run tests
go test ./...

# Format code
go fmt ./...

# Build binary
go build -o stocky ./cmd/server

# Run with hot reload (requires 'air')
go install github.com/cosmtrek/air@latest
air

# Run linter (requires 'golangci-lint')
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
golangci-lint run
```

---

## Example User IDs (UUID v4)

Use these or generate your own at https://www.uuidgenerator.net/:

```
550e8400-e29b-41d4-a716-446655440000
550e8400-e29b-41d4-a716-446655440001
550e8400-e29b-41d4-a716-446655440002
```

---

## Stocks Available

System has base prices for:
- RELIANCE (₹2500)
- TCS (₹3500)
- INFOSYS (₹1500)
- WIPRO (₹400)
- HDFC (₹2800)
- ICICIBANK (₹950)
- SBIN (₹550)
- INFY (₹1600)

Or use any stock symbol!

---

## Push to GitHub

```bash
cd d:\Backend\Stocky

# Initialize git
git init
git config user.name "Your Name"
git config user.email "your@email.com"

# Commit
git add .
git commit -m "Initial commit: Stocky stock rewards platform"

# Add remote (create repo on github.com first)
git remote add origin https://github.com/yourusername/stocky.git
git branch -M main
git push -u origin main
```

---

**That's it! Stocky is running! 🚀**

For more details, see:
- [README.md](README.md) - Complete overview
- [API_SPECIFICATIONS.md](API_SPECIFICATIONS.md) - All endpoints
- [ARCHITECTURE.md](ARCHITECTURE.md) - System design
- [INSTALL.md](INSTALL.md) - Detailed setup
