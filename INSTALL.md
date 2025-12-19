# Installation & Setup Guide

## Prerequisites

Before starting, ensure you have the following installed:

- **Go** (version 1.21 or higher)
  - [Download Go](https://golang.org/dl/)
  - Verify: `go version`

- **PostgreSQL** (version 12 or higher)
  - [Download PostgreSQL](https://www.postgresql.org/download/)
  - Verify: `psql --version`

- **Git**
  - [Download Git](https://git-scm.com/)
  - Verify: `git --version`

- **Postman** (optional, for testing APIs)
  - [Download Postman](https://www.postman.com/downloads/)

---

## Step-by-Step Installation

### Step 1: Clone the Repository

```bash
git clone https://github.com/yourusername/stocky.git
cd stocky
```

### Step 2: Install Go Dependencies

```bash
# Download dependencies
go mod download

# Verify dependencies
go mod verify

# Tidy up (remove unused)
go mod tidy
```

**Expected output:**
```
go: downloading github.com/gin-gonic/gin v1.9.1
go: downloading github.com/lib/pq v1.10.9
...
```

### Step 3: Setup PostgreSQL Database

#### On Windows (using Command Prompt/PowerShell):

```powershell
# Login to PostgreSQL
psql -U postgres

# In psql prompt, create database
CREATE DATABASE assignment;

# Verify creation
\l

# Exit psql
\q
```

#### On macOS/Linux:

```bash
# Create database
createdb -U postgres assignment

# Verify
psql -U postgres -l | grep assignment
```

### Step 4: Verify Database Connection

```bash
# Test connection
psql -U postgres -d assignment -c "SELECT version();"

# You should see PostgreSQL version output
```

### Step 5: Configure Environment Variables

Create or update `.env` file in project root:

```env
# Database Configuration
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

**Note**: Update credentials if your PostgreSQL setup is different.

### Step 6: Build the Application

```bash
# Build binary
go build -o stocky ./cmd/server

# Verify build was successful
ls -la stocky
```

**On Windows:**
```powershell
go build -o stocky.exe .\cmd\server
```

### Step 7: Run the Application

```bash
# Run the application
./stocky

# Or on Windows
stocky.exe
```

**Expected output:**
```
time="2025-12-19T10:30:00Z" level=info msg="Starting Stocky server" 
                                             db_host=localhost db_port=5432 server_port=8080
time="2025-12-19T10:30:01Z" level=info msg="Database connection established"
time="2025-12-19T10:30:01Z" level=info msg="Migrations completed successfully"
time="2025-12-19T10:30:01Z" level=info msg="Starting HTTP server" port=8080
```

### Step 8: Verify Server is Running

In a new terminal:

```bash
# Health check
curl http://localhost:8080/health

# Or on Windows PowerShell
Invoke-RestMethod -Uri "http://localhost:8080/health"
```

**Expected response:**
```json
{
  "status": "healthy",
  "service": "stocky",
  "timestamp": "2025-12-19T10:30:00Z"
}
```

---

## Testing the APIs

### Using curl

```bash
# Create a reward
curl -X POST http://localhost:8080/reward \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "stock_symbol": "RELIANCE",
    "quantity": 10.5,
    "rewarded_at": "2025-12-19T10:00:00Z",
    "idempotency_key": "reward-001"
  }'

# Get portfolio
curl http://localhost:8080/portfolio/550e8400-e29b-41d4-a716-446655440000
```

### Using Postman

1. Open Postman
2. Import collection: `postman/Stocky.postman_collection.json`
3. Run requests from the collection

---

## Troubleshooting

### Issue: Database connection refused

**Error**: `failed to connect to database: connection refused`

**Solutions**:
1. Verify PostgreSQL is running
   - Windows: Check Windows Services for PostgreSQL
   - macOS: `brew services list | grep postgres`
   - Linux: `sudo systemctl status postgresql`

2. Verify correct credentials in `.env`
3. Check database exists: `psql -U postgres -l`

### Issue: Port 8080 already in use

**Error**: `listen tcp :8080: bind: address already in use`

**Solutions**:
1. Change port in `.env`: `SERVER_PORT=8081`
2. Or kill process using port:
   - Windows: `netstat -ano | findstr :8080`
   - macOS/Linux: `lsof -i :8080`

### Issue: Go module not found

**Error**: `go: could not find module`

**Solutions**:
```bash
# Clear go cache
go clean -modcache

# Re-download
go mod download
go mod tidy
```

### Issue: Invalid UUID format error

**Error**: `invalid user_id format, must be UUID`

**Solution**: Use valid UUID format. Generate one at:
```bash
# Generate UUID on command line
go run -c 'import "github.com/google/uuid"; fmt.Println(uuid.New())'

# Or use: https://www.uuidgenerator.net/
```

---

## Development Workflow

### Running Tests

```bash
# Run all tests
go test ./...

# Run with verbose output
go test -v ./...

# Run specific package tests
go test ./internal/services
```

### Code Formatting

```bash
# Format code
go fmt ./...

# Or use gofmt
gofmt -s -w .
```

### Linting

```bash
# Install golangci-lint
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run linter
golangci-lint run
```

### Hot Reload (Development)

Install and use `air` for hot reload:

```bash
go install github.com/cosmtrek/air@latest

# Run with air
air
```

---

## Docker Setup (Optional)

### Build Docker Image

```dockerfile
# Dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o stocky ./cmd/server

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/stocky .
COPY .env .
EXPOSE 8080
CMD ["./stocky"]
```

### Build and Run

```bash
# Build image
docker build -t stocky:latest .

# Run container with PostgreSQL
docker run \
  --name stocky \
  -p 8080:8080 \
  -e DB_HOST=host.docker.internal \
  -e DB_USER=postgres \
  -e DB_PASSWORD=postgres \
  -e DB_NAME=assignment \
  stocky:latest
```

---

## Production Deployment

### Build for Production

```bash
# Create production build
GOOS=linux GOARCH=amd64 go build -o stocky-prod ./cmd/server

# Or for Windows
GOOS=windows GOARCH=amd64 go build -o stocky-prod.exe ./cmd/server
```

### Environment Variables for Production

```env
# Database Configuration
DB_HOST=prod-database.example.com
DB_PORT=5432
DB_USER=stocky_prod
DB_PASSWORD=<secure-password>
DB_NAME=stocky_production

# Server Configuration
SERVER_PORT=8080
SERVER_ENV=production

# Logging
LOG_LEVEL=warn
```

### SSL/TLS Setup

Use a reverse proxy (Nginx, Apache) or update Gin router:

```go
router.RunTLS(":8443", "/path/to/cert.pem", "/path/to/key.pem")
```

### Monitoring

Set up monitoring for:
- Application logs
- Database performance
- API response times
- Error rates
- Stock price API calls

---

## Support

For issues or questions:
1. Check the [API_SPECIFICATIONS.md](API_SPECIFICATIONS.md)
2. Check the [ARCHITECTURE.md](ARCHITECTURE.md)
3. Review [README.md](README.md)
4. Create an issue on GitHub

---

## Quick Reference

| Command | Purpose |
|---------|---------|
| `go mod download` | Install dependencies |
| `go build -o stocky ./cmd/server` | Build binary |
| `./stocky` | Run application |
| `go test ./...` | Run tests |
| `go fmt ./...` | Format code |
| `psql -U postgres -d assignment` | Access database |
| `curl http://localhost:8080/health` | Health check |

---

## Next Steps

After successful installation:

1. **Test APIs** using Postman collection
2. **Review API specs** in [API_SPECIFICATIONS.md](API_SPECIFICATIONS.md)
3. **Understand architecture** in [ARCHITECTURE.md](ARCHITECTURE.md)
4. **Explore database schema** using pgAdmin or psql
5. **Customize** for your needs

---

**Version**: 1.0.0  
**Last Updated**: December 19, 2025
