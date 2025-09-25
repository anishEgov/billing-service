# DIGIT Billing Service 3.0

A comprehensive billing service implementation that complies with the DIGIT Billing-Payment-3.0 OpenAPI specification. Built with Go, Gin, and PostgreSQL following industry best practices.

## Features

- **Complete CRUD Operations**: Business Services, Tax Heads, and Demands management
- **OpenAPI 3.0 Compliant**: Fully implements the Billing-Payment-3.0 specification
- **Industry Best Practices**: Clean architecture with repository pattern, service layer, and comprehensive logging
- **Database Migrations**: Automated database schema management
- **Comprehensive Testing**: Unit tests, integration tests, and API tests
- **Docker Support**: Containerized deployment with Docker Compose
- **Structured Logging**: JSON-based structured logging with contextual information
- **API Documentation**: Postman collection for easy API testing

## Architecture

The service follows a clean architecture pattern:

```
├── cmd/server/          # Application entry point
├── internal/
│   ├── config/          # Configuration management
│   ├── handler/         # HTTP handlers (controllers)
│   ├── middleware/      # HTTP middleware
│   ├── models/          # Domain models and DTOs
│   ├── repository/      # Data access layer
│   └── service/         # Business logic layer
├── pkg/
│   ├── database/        # Database connection and utilities
│   ├── logger/          # Structured logging
│   └── validator/       # Input validation
├── migrations/          # Database migrations
├── test/               # Integration tests
└── docs/               # API documentation
```

## API Endpoints

### Business Services
- `POST /billing/v3/business-services` - Create business services
- `GET /billing/v3/business-services` - Search business services
- `GET /billing/v3/business-services/{code}` - Get business service by code
- `PUT /billing/v3/business-services/{code}` - Update business service
- `PATCH /billing/v3/business-services/{code}` - Partially update business service
- `DELETE /billing/v3/business-services/{code}` - Soft delete business service

### Tax Heads
- `POST /billing/v3/tax-heads` - Create tax head
- `GET /billing/v3/tax-heads` - Search tax heads
- `GET /billing/v3/tax-heads/{code}` - Get tax head by code
- `PUT /billing/v3/tax-heads/{code}` - Update tax head
- `PATCH /billing/v3/tax-heads/{code}` - Partially update tax head
- `DELETE /billing/v3/tax-heads/{code}` - Soft delete tax head

### Demands
- `POST /billing/v3/demands` - Create demands (bulk)
- `PUT /billing/v3/demands` - Update demands (bulk)
- `GET /billing/v3/demands` - Search demands
- `GET /billing/v3/demands/{id}` - Get demand by ID
- `PATCH /billing/v3/demands/{id}` - Partially update demand
- `POST /billing/v3/demands/{id}:freeze` - Freeze demand
- `POST /billing/v3/demands/{id}:cancel` - Cancel demand

### Health Check
- `GET /health` - Service health check

## Quick Start

### Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose
- PostgreSQL (if running locally)
- Make (optional, for using Makefile commands)

### Using Docker (Recommended)

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd billing-service
   ```

2. **Start the services**
   ```bash
   make docker-up
   # or
   docker-compose up -d
   ```

3. **Check service health**
   ```bash
   curl http://localhost:8080/health
   ```

### Local Development

1. **Set up environment variables**
   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

2. **Start PostgreSQL**
   ```bash
   # Using Docker
   docker run -d \
     --name postgres \
     -e POSTGRES_DB=billing_db \
     -e POSTGRES_USER=billing_user \
     -e POSTGRES_PASSWORD=billing_pass \
     -p 5432:5432 \
     postgres:15-alpine
   ```

3. **Install dependencies**
   ```bash
   make deps
   # or
   go mod download
   ```

4. **Run database migrations**
   ```bash
   make migrate
   ```

5. **Run the service**
   ```bash
   make run
   # or
   go run ./cmd/server
   ```

## Configuration

The service can be configured using environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `8080` |
| `HOST` | Server host | `0.0.0.0` |
| `DB_HOST` | Database host | `localhost` |
| `DB_PORT` | Database port | `5432` |
| `DB_USER` | Database user | `billing_user` |
| `DB_PASSWORD` | Database password | `billing_pass` |
| `DB_NAME` | Database name | `billing_db` |
| `LOG_LEVEL` | Logging level | `INFO` |
| `GIN_MODE` | Gin mode | `debug` |

## Testing

### Unit Tests
```bash
make test
# or
go test ./...
```

### Integration Tests
```bash
make test-integration
# or
DB_HOST=localhost go test ./test/...
```

### Test Coverage
```bash
make test-coverage
```

### API Testing with Postman

1. Import the Postman collection from `docs/Billing-Service.postman_collection.json`
2. Set up environment variables:
   - `baseUrl`: `http://localhost:8080/billing/v3`
   - `tenantId`: `test-tenant`
   - `authToken`: `test-token`
3. Run the collection tests

## Authentication & Authorization

The service requires:
- **Bearer Token**: Provided in `Authorization` header
- **Tenant ID**: Provided in `X-Tenant-ID` header

For testing, use:
- Token: `test-token`
- Tenant ID: `test-tenant`

## Database Schema

The service uses PostgreSQL with the following main tables:

- **business_services**: Core billable services configuration
- **tax_heads**: Tax/fee components linked to business services
- **demands**: Billing demands for consumers
- **line_items**: Individual tax/fee line items within demands

## Development Commands

```bash
# Build the application
make build

# Run the application
make run

# Run tests
make test

# Run tests with coverage
make test-coverage

# Start Docker services
make docker-up

# Stop Docker services
make docker-down

# Format code
make fmt

# Run linter
make lint

# Clean build artifacts
make clean
```

## API Examples

### Create Business Service
```bash
curl -X POST http://localhost:8080/billing/v3/business-services \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer test-token" \
  -H "X-Tenant-ID: test-tenant" \
  -d '[{
    \"code\": \"PT\",
    \"name\": \"Property Tax\",
    \"module\": \"PT\",
    \"currency\": \"INR\",
    \"effectiveFrom\": \"2023-04-01T00:00:00Z\",
    \"isActive\": true
  }]'
```

### Create Tax Head
```bash
curl -X POST http://localhost:8080/billing/v3/tax-heads \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer test-token" \
  -H "X-Tenant-ID: test-tenant" \
  -d '{
    \"code\": \"PT_BASE\",
    \"name\": \"Property Tax Base\",
    \"businessServiceCode\": \"PT\",
    \"effectiveFrom\": \"2023-04-01T00:00:00Z\",
    \"isActive\": true
  }'
```

### Create Demand
```bash
curl -X POST http://localhost:8080/billing/v3/demands \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer test-token" \
  -H "X-Tenant-ID: test-tenant" \
  -d '[{
    \"businessServiceCode\": \"PT\",
    \"periodFrom\": \"2023-04-01\",
    \"periodTo\": \"2024-03-31\",
    \"consumerCode\": \"PROP-001\",
    \"lineItems\": [{
      \"taxHeadCode\": \"PT_BASE\",
      \"amount\": 5000.00
    }],
    \"status\": \"ACTIVE\"
  }]'
```

## Logging

The service uses structured JSON logging with the following fields:
- `timestamp`: ISO 8601 timestamp
- `level`: Log level (DEBUG, INFO, WARN, ERROR)
- `message`: Log message
- `request_id`: Unique request identifier
- `correlation_id`: Request correlation identifier
- `tenant_id`: Tenant identifier
- `user_id`: User identifier
- Additional contextual fields

## Error Handling

The service returns standardized error responses:

```json
{
  \"code\": \"ERROR_CODE\",
  \"message\": \"Human readable error message\",
  \"description\": \"Detailed error description\",
  \"params\": [
    {
      \"key\": \"field\",
      \"value\": \"field_name\"
    }
  ]
}
```

## Performance Considerations

- Database connection pooling with configurable limits
- Indexes on frequently queried columns
- JSONB indexes for metadata fields
- Pagination support for large datasets
- Request/response timeout configuration

## Security Features

- Bearer token authentication
- Tenant isolation
- Input validation
- SQL injection prevention via ORM
- CORS configuration
- Rate limiting headers

## Monitoring

The service exposes:
- Health check endpoint (`/health`)
- Structured logs for monitoring integration
- Response time headers
- Request/correlation ID tracking

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Run the test suite
6. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

For questions or issues, please:
1. Check the API documentation
2. Review the test examples
3. Check the logs for error details
4. Create an issue in the repository