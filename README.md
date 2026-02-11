# Internal Transfers System

A Go-based HTTP service for managing financial transfers between accounts with PostgreSQL persistence.

## Features

- **Account Management**: Create accounts with initial balances and query account information
- **Secure Transfers**: Atomic transactions between accounts with optimistic locking
- **Data Integrity**: ACID-compliant operations with balance validation
- **High Precision**: Decimal arithmetic for accurate financial calculations
- **Clean Architecture**: Layered design with separation of concerns
- **Observability**: OpenTelemetry metrics with Prometheus exporter for monitoring
- **Structured Logging**: JSON-formatted logs with request correlation IDs
- **Graceful Shutdown**: Zero-downtime deployments with connection draining
- **Health Checks**: Kubernetes-ready liveness and readiness probes
- **Connection Pooling**: Optimized database connection management

## Prerequisites

- Go 1.25 or higher
- Docker and Docker Compose (recommended)
- PostgreSQL 15+ (if running without Docker)

## Installation & Setup

### Option 1: Using Docker Compose (Recommended)

1. Clone the repository:
```bash
git clone <repository-url>
cd internal-ltransfer
```

2. Start the application:
```bash
docker-compose up --build
```

The API will be available at `http://localhost:8080`

### Option 2: Local Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd internal-ltransfer
```

2. Install dependencies:
```bash
go mod download
```

3. Set up PostgreSQL database:
```bash
createdb transfers
```

4. Configure environment variables (copy and modify `.env.example`):
```bash
cp .env.example .env
# Edit .env with your database credentials
```

5. Run the application:
```bash
go run main.go
```

## API Endpoints

### Health Check
```
GET /health
```
Returns detailed service health including database connectivity.

**Response:**
```json
{
  "status": "ok",
  "checks": {
    "database": "healthy"
  },
  "timestamp": "2026-02-11T15:30:00Z"
}
```

### Readiness Probe (Kubernetes)
```
GET /ready
```
Returns 200 if service is ready to accept traffic.

### Liveness Probe (Kubernetes)
```
GET /live
```
Returns 200 if service is alive.

### Metrics
```
GET /metrics
```
Returns Prometheus-formatted metrics for monitoring and observability.

### Create Account
```
POST /accounts
Content-Type: application/json

{
  "account_id": 123,
  "initial_balance": "100.23344"
}
```

**Success Response**: `201 Created`

**Error Responses**:
- `400 Bad Request` - Invalid input
  ```json
  {
    "error": "initial_balance cannot be negative",
    "code": "INVALID_BALANCE",
    "message": "initial_balance cannot be negative"
  }
  ```
- `409 Conflict` - Account already exists
  ```json
  {
    "error": "Account already exists",
    "code": "ACCOUNT_ALREADY_EXISTS",
    "message": "Account already exists"
  }
  ```

### Get Account
```
GET /accounts/{account_id}
```

**Success Response**: `200 OK`
```json
{
  "account_id": 123,
  "balance": "100.23344",
  "version": 5
}
```

**Error Responses**:
- `400 Bad Request` - Invalid account ID
  ```json
  {
    "error": "Invalid account ID",
    "code": "INVALID_ACCOUNT_ID",
    "message": "Invalid account ID"
  }
  ```
- `404 Not Found` - Account not found
  ```json
  {
    "error": "Account not found",
    "code": "ACCOUNT_NOT_FOUND",
    "message": "Account not found"
  }
  ```

### Create Transaction
```
POST /transactions
Content-Type: application/json

{
  "source_account_id": 123,
  "destination_account_id": 456,
  "amount": "100.12345"
}
```

**Success Response**: `201 Created`

**Error Responses**:
- `400 Bad Request` - Invalid input, insufficient balance, or accounts not found
  ```json
  {
    "error": "Insufficient balance in source account",
    "code": "INSUFFICIENT_BALANCE",
    "message": "Insufficient balance in source account"
  }
  ```
- `409 Conflict` - Concurrent modification detected (optimistic lock failure), retry required
  ```json
  {
    "error": "Concurrent modification detected, please retry the transaction",
    "code": "CONCURRENT_MODIFICATION",
    "message": "Concurrent modification detected, please retry the transaction"
  }
  ```

## Error Codes Reference

All error responses follow this format:
```json
{
  "error": "Human-readable error message",
  "code": "ERROR_CODE",
  "message": "Detailed error description"
}
```

### Account Error Codes
| Code | HTTP Status | Description |
|------|-------------|-------------|
| `ACCOUNT_NOT_FOUND` | 404 | The requested account does not exist |
| `ACCOUNT_ALREADY_EXISTS` | 409 | Account with this ID already exists |
| `INVALID_ACCOUNT_ID` | 400 | Account ID is invalid or malformed |
| `INVALID_BALANCE` | 400 | Balance value is invalid (e.g., negative) |

### Transaction Error Codes
| Code | HTTP Status | Description |
|------|-------------|-------------|
| `INSUFFICIENT_BALANCE` | 400 | Source account has insufficient funds |
| `INVALID_AMOUNT` | 400 | Transaction amount is invalid |
| `SAME_ACCOUNT` | 400 | Source and destination accounts are the same |
| `CONCURRENT_MODIFICATION` | 409 | Another transaction modified the account, retry required |
| `TRANSACTION_FAILED` | 400 | Generic transaction failure |

### General Error Codes
| Code | HTTP Status | Description |
|------|-------------|-------------|
| `INVALID_REQUEST` | 400 | Request body is malformed or invalid |
| `INTERNAL_ERROR` | 500 | Internal server error |

## Usage Examples

### Using cURL

1. Create accounts:
```bash
curl -X POST http://localhost:8080/accounts \
  -H "Content-Type: application/json" \
  -d '{"account_id": 1, "initial_balance": "1000.00"}'

curl -X POST http://localhost:8080/accounts \
  -H "Content-Type: application/json" \
  -d '{"account_id": 2, "initial_balance": "500.00"}'
```

2. Transfer funds:
```bash
curl -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d '{"source_account_id": 1, "destination_account_id": 2, "amount": "150.50"}'
```

3. Check balances:
```bash
curl http://localhost:8080/accounts/1
curl http://localhost:8080/accounts/2
```

4. View metrics:
```bash
curl http://localhost:8080/metrics
```

## Configuration

Environment variables can be set in `.env` file or passed directly:

| Variable | Default | Description |
|----------|---------|-------------|
| `DB_HOST` | localhost | PostgreSQL host |
| `DB_PORT` | 5432 | PostgreSQL port |
| `DB_USER` | postgres | Database user |
| `DB_PASSWORD` | postgres | Database password |
| `DB_NAME` | transfers | Database name |
| `DB_SSLMODE` | disable | SSL mode for database connection |
| `SERVER_PORT` | 8080 | HTTP server port |

## Architecture

```
internal-ltransfer/
├── internal/
│   ├── config/          # Configuration management
│   ├── database/        # Database connection and schema
│   ├── handler/         # HTTP request handlers
│   ├── models/          # Data models
│   ├── repository/      # Database operations
│   └── service/         # Business logic
├── main.go              # Application entry point
├── Dockerfile
└── docker-compose.yml
```

### Design Decisions

1. **Layered Architecture**: Separates concerns into handlers, services, repositories
2. **Decimal Precision**: Uses `shopspring/decimal` for accurate financial calculations
3. **Transaction Safety**: Database transactions ensure atomicity
4. **Optimistic Locking**: Version-based concurrency control for high throughput in low-contention scenarios
5. **Error Handling**: Comprehensive validation and error responses, including conflict detection
6. **Observability**: OpenTelemetry metrics with Prometheus exporter for monitoring application health and performance

## Telemetry & Monitoring

The application includes built-in telemetry using OpenTelemetry with Prometheus exporter. The following metrics are tracked:

### Available Metrics

- **`accounts.created`**: Counter - Total number of accounts created
- **`transactions.processed`**: Counter - Total number of successful transactions
- **`transactions.failed`**: Counter - Total number of failed transactions with failure reasons
- **`transaction.amount`**: Histogram - Distribution of transaction amounts
- **`http.requests.total`**: Counter - Total HTTP requests
- **`http.request.duration`**: Histogram - HTTP request duration in milliseconds

### Accessing Metrics

Metrics are exposed at `/metrics` endpoint in Prometheus format:

```bash
curl http://localhost:8080/metrics
```

### Integration with Prometheus

Add the following to your `prometheus.yml`:

```yaml
scrape_configs:
  - job_name: 'internal-transfers'
    static_configs:
      - targets: ['localhost:8080']
```

## Testing

Run tests:
```bash
go test ./...
```

Run tests with coverage:
```bash
go test -cover ./...
```

## Assumptions

- All accounts use the same currency
- Account IDs are positive integers
- Balances cannot be negative
- Transaction amounts must be positive
- No authentication/authorization required
- Concurrent transfers use optimistic locking (conflicts are rare)
- Clients should retry on 409 Conflict responses

## Concurrency Control

This application uses **optimistic locking** for concurrent transaction handling:

- Each account has a `version` field that increments on every update
- Transactions read the current version before updating
- Updates only succeed if the version hasn't changed
- If a concurrent modification is detected, the transaction fails with a **409 Conflict** error
- Clients should retry failed transactions

**Why Optimistic Locking?**
- Higher throughput in low-contention scenarios
- No blocking waits for locks
- Simpler than distributed locks in microservices architectures

**Trade-off**: In high-contention scenarios (e.g., many concurrent transfers on the same account), you may see more conflict errors. For such cases, consider implementing client-side retry logic with exponential backoff.

## Stopping the Application

If using Docker Compose:
```bash
docker-compose down
```

To remove volumes as well:
```bash
docker-compose down -v
```

## Troubleshooting

### Database Connection Issues
- Ensure PostgreSQL is running
- Verify database credentials in `.env`
- Check that the database exists

### Port Already in Use
- Change `SERVER_PORT` in `.env` or docker-compose.yml
- Kill the process using port 8080: `lsof -ti:8080 | xargs kill`

## License

This project is provided as-is for evaluation purposes.
