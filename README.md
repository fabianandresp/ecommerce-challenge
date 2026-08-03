# E-Commerce Code Challenge

This repository contains an e-commerce application created as part of a code challenge.

The goal is to meet the requested requirements while keeping the implementation simple, readable and easy to extend.

## Current Features

- Product CRUD
- Product search
- CSV product import
- Row-level validation during CSV imports
- Product purchase flow
- Simulated payment processing
- Order and order-item persistence
- Transactional stock updates
- Local SQLite database
- Versioned REST API
- Structured application logs
- Request identifiers
- Server timeouts
- Graceful shutdown
- Health check endpoint

The frontend and Docker configuration are still being implemented.

## Tech Stack

### Backend

- Go
- Chi
- GORM
- SQLite

### Frontend

- JavaScript frontend to be added

### Infrastructure

- Docker
- Docker Compose

## Project Structure

The backend uses a lightweight layered architecture:

```text
HTTP Handler
    ↓
Service
    ↓
Repository
    ↓
Database
```

The project is organized by feature instead of grouping all handlers, services and repositories into global folders.

Current backend structure:

```text
backend/
├── cmd/
│   └── api/
├── internal/
│   ├── health/
│   ├── importer/
│   │   └── productcsv/
│   ├── order/
│   ├── payment/
│   ├── product/
│   ├── router/
│   └── shared/
│       ├── config/
│       ├── database/
│       ├── httpx/
│       ├── logger/
│       └── middleware/
└── requests/
```

## Approach

The application was developed incrementally.

The first step was to create a small API foundation with configuration, routing and a health endpoint. After that, SQLite and GORM were added, followed by the Product domain, product search, CSV import and the purchase flow.

Business logic is kept inside services, while handlers are responsible for HTTP concerns and repositories are responsible for persistence.

This approach keeps the implementation structured without introducing unnecessary complexity for the size of the challenge.

## Decisions

### Go

Go was selected because it is the backend language I am most comfortable with and it allows the API to remain lightweight and easy to run.

### Chi

Chi was selected as the HTTP router because it works directly with Go's standard `net/http` package and provides simple route grouping and middleware support.

Gorilla Mux was also considered, but Chi was preferred for this new project because of its lightweight and idiomatic API.

### SQLite

SQLite was selected because the challenge requires a local database and it avoids requiring a separate database installation.

For a production environment, PostgreSQL would be a likely alternative.

### GORM

GORM was used to reduce persistence boilerplate and keep the repository implementations simple.

Using the standard `database/sql` package was considered, but it would require more query and mapping code for the scope of this challenge.

### Lightweight Layered Architecture

The backend uses handlers, services and repositories.

Handlers manage HTTP input and output. Services contain application rules. Repositories manage database operations.

A traditional MVC structure was considered, but the layered structure makes the business logic easier to isolate and test.

A full Clean Architecture implementation was also considered, but it would add unnecessary abstractions for this project's current size.

### Feature-Based Organization

The code is grouped by feature, such as `product`, `order` and `productcsv`.

This keeps related handlers, services, models and repositories close together instead of spreading each feature across global folders.

### Prices

Product and order prices are stored as integer cents in the database.

The API accepts and returns decimal prices, but values are converted before persistence.

This avoids common floating-point precision issues when working with money.

### Product Search

Product search uses optional query parameters on the product listing endpoint.

Examples include general text search, SKU filtering and category filtering.

A separate `/search` endpoint was considered, but filtering through `GET /products` keeps the API simpler.

### CSV Import

CSV imports use partial processing.

Valid rows are imported while invalid rows are reported individually. One invalid row does not reject the complete file.

The response includes:

- Total processed rows
- Imported rows
- Failed rows
- Row number
- SKU
- Invalid field
- Error message

The importer is separated from the Product HTTP handler and reuses the Product service.

This means manual product creation and CSV imports use the same validation and duplicate SKU rules.

A fully transactional import was considered, but partial processing was selected because it provides more useful feedback and preserves valid records.

### Duplicate SKUs

SKU values are unique.

During CSV imports, duplicate products are reported and skipped instead of updating existing products automatically.

An upsert strategy was considered, but explicit creation was selected to avoid accidentally overwriting existing product information.

### Purchase Processing

A purchase creates an order, stores its order item and reduces the product stock.

The stock update and order creation run inside a database transaction so they either complete together or are rolled back together.

The stock update includes a conditional inventory check to prevent the resulting stock from becoming negative when concurrent requests attempt to purchase the same product.

### Simulated Payment

Payment processing is represented by a service interface even though the current implementation always approves the payment.

This keeps the order flow independent from the payment implementation and allows a real payment provider to replace the simulated service later.

### Historical Order Data

Order items store a copy of the product name, SKU and unit price at the time of purchase.

This preserves historical order information if the original product is renamed or its price changes later.

### Structured Logging

The application uses Go's standard `log/slog` package.

Development logs use a readable text format, while non-development environments use structured JSON logs.

A third-party logging library was considered, but `slog` was sufficient for this project and avoids adding another dependency.

### Request Identification

Each HTTP request receives a unique request ID.

The identifier is returned through the `X-Request-ID` response header, making it easier to correlate client errors with server activity.

### Server Timeouts

The HTTP server defines read-header, read, write and idle timeouts.

This provides safer defaults than using `http.ListenAndServe` directly without server configuration.

### Graceful Shutdown

The API listens for operating-system termination signals and attempts to complete active requests before shutting down.

A shutdown timeout is used so the process does not wait indefinitely.

## Example CSV

The example CSV provided for the challenge was downloaded on:

```text
2026-07-30
```

Expected CSV structure:

```csv
name,sku,description,category,price,stock,weight_kg
```

Example:

```csv
Wireless Mouse,WM-001,Ergonomic wireless mouse,Electronics,29.99,25,0.18
USB-C Hub,HUB-001,Seven port USB-C hub,Electronics,49.99,12,0.25
```

## Backend Requirements

- Go installed
- GCC available when running SQLite locally on Windows
- CGO enabled

On Windows, verify:

```powershell
gcc --version
go env CGO_ENABLED
```

If CGO is disabled:

```powershell
go env -w CGO_ENABLED=1
```

## Environment Variables

Create a `.env` file inside the `backend` directory:

```env
APP_NAME=ecommerce-challenge
APP_VERSION=1.0.0
ENVIRONMENT=development
PORT=8080
DATABASE_PATH=./ecommerce.db
```

## Run the Backend Locally

Open a terminal inside the `backend` directory:

```bash
go mod tidy
go run ./cmd/api
```

On Windows PowerShell:

```powershell
go mod tidy
go run .\cmd\api
```

The API runs by default at:

```text
http://localhost:8080/api/v1
```

## Health Check

```http
GET /api/v1/health
```

Example response:

```json
{
  "status": "UP",
  "service": "ecommerce-challenge",
  "version": "1.0.0",
  "environment": "development",
  "time": "2026-08-03T00:40:00Z"
}
```

## API Endpoints

### Products

```http
GET    /api/v1/products
GET    /api/v1/products/{id}
POST   /api/v1/products
PUT    /api/v1/products/{id}
DELETE /api/v1/products/{id}
```

### Product Search

```http
GET /api/v1/products?query=keyboard
GET /api/v1/products?sku=KEY-001
GET /api/v1/products?category=Electronics
GET /api/v1/products?query=mechanical&category=Electronics
```

### CSV Import

```http
POST /api/v1/products/import
```

The request must use `multipart/form-data` with a field named:

```text
file
```

Example response:

```json
{
  "success": true,
  "totalRows": 95,
  "imported": 84,
  "failed": 11,
  "errors": [
    {
      "row": 4,
      "sku": "WM-042",
      "field": "price",
      "message": "price must be a valid decimal"
    }
  ]
}
```

### Orders

```http
POST /api/v1/orders
GET  /api/v1/orders/{id}
```

Create order request:

```json
{
  "productId": 1,
  "quantity": 2
}
```

Example response:

```json
{
  "id": 1,
  "status": "paid",
  "total": 59.98,
  "paymentTransactionId": "PAY-123456789",
  "items": [
    {
      "id": 1,
      "productId": 1,
      "productName": "Wireless Mouse",
      "productSku": "WM-001",
      "quantity": 2,
      "unitPrice": 29.99,
      "total": 59.98
    }
  ],
  "createdAt": "2026-08-03T00:35:00Z"
}
```

## Testing Requests

The `backend/requests` directory contains `.http` files that can be executed using the REST Client extension for Visual Studio Code.

Example files:

```text
requests/
├── health.http
├── product.http
├── import.http
├── order.http
└── products.csv
```

Open one of the `.http` files and select `Send Request` above the request you want to execute.

## Error Format

API errors use a consistent structure:

```json
{
  "error": {
    "code": "PRODUCT_NOT_FOUND",
    "message": "product not found"
  }
}
```

Examples of error codes:

```text
INVALID_REQUEST_BODY
VALIDATION_ERROR
PRODUCT_NOT_FOUND
SKU_ALREADY_EXISTS
INVALID_CSV
INSUFFICIENT_STOCK
PAYMENT_REJECTED
ORDER_NOT_FOUND
INTERNAL_ERROR
```

## Alternatives Considered

- PostgreSQL instead of SQLite
- Standard `database/sql` instead of GORM
- Gorilla Mux instead of Chi
- Traditional MVC instead of a lightweight layered architecture
- Full Clean Architecture instead of the simplified current structure
- Separate search endpoint instead of product query parameters
- Transactional CSV import instead of partial processing
- Updating existing products during import instead of rejecting duplicate SKUs
- Third-party logger instead of `log/slog`
- Direct payment implementation instead of a payment service interface

## Future Improvements

Possible improvements outside the current challenge scope:

- Authentication and authorization
- Pagination and sorting
- Multiple products per purchase request
- Inventory reservation
- Product images
- Audit history
- OpenAPI or Swagger documentation
- Unit tests
- Integration tests
- CI/CD pipeline
- PostgreSQL support
- Real payment provider integration
- More advanced product categories
- Rate limiting