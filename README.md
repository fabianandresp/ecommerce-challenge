# E-Commerce Challenge

![Dashboard](assets/dashboard.png)

Full-stack e-commerce application built with **Go** and **React**, following a layered architecture.

![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go)
![React](https://img.shields.io/badge/React-19-61DAFB?logo=react)
![SQLite](https://img.shields.io/badge/SQLite-3-003B57?logo=sqlite)
![Material UI](https://img.shields.io/badge/MUI-7-007FFF?logo=mui)
![Docker](https://img.shields.io/badge/Docker-Enabled-2496ED?logo=docker)

---

# Overview

This project implements a simple e-commerce application that allows users to:

- Manage products
- Search products
- Import products from CSV
- Purchase products using a simulated payment provider

The solution was designed following a layered architecture with clear separation of responsibilities.

---

# Features

## Backend

- REST API built with Go
- SQLite database
- Product CRUD
- Product Search
- CSV Product Import
- Row-by-row validation
- Simulated Payment Provider
- Purchase Workflow
- Order Creation
- Inventory Management
- Request ID Middleware
- Graceful Shutdown
- Docker Support

## Frontend

- React + Vite
- Material UI
- Dashboard
- Product CRUD
- Product Search
- CSV Import
- Purchase Dialog
- Responsive Design

---

# Screenshots

## Dashboard

Displays product metrics, search functionality and the product catalog.

![Dashboard](assets/dashboard.png)

---

## Create / Edit Product

Create or update products.

![Product Form](assets/product-form.png)

---

## Purchase Product

Purchase products using the simulated payment provider.

![Purchase](assets/purchase.png)

---

## CSV Import

Import products from CSV with row-level validation.

![CSV Import](assets/import-products.png)

---

# Architecture

```text
HTTP Request
      │
      ▼
   Handler
      │
      ▼
   Service
      │
      ▼
 Repository
      │
      ▼
   SQLite
```

Each domain is organized into:

- Handler
- Service
- Repository
- DTO
- Mapper
- Validator
- Model

---

# Project Structure

```text
ecommerce-challenge/
│
├── backend/
│   ├── cmd/
│   ├── internal/
│   │   ├── importer/
│   │   ├── order/
│   │   ├── payment/
│   │   ├── product/
│   │   └── shared/
│   ├── requests/
│   └── .env.example
│
├── frontend/
│   ├── public/
│   └── src/
│
├── assets/
│
├── docker-compose.yml
│
└── README.md
```

---

# CSV Import

Expected CSV format:

| Column | Type |
|---------|------|
| name | string |
| sku | string |
| description | string |
| category | string |
| price | decimal |
| stock | integer |
| weight_kg | decimal |

Each row is validated independently.

An invalid row does **not** stop the import process.

The API returns:

- Imported rows
- Failed rows
- Validation errors

---

# Purchase Flow

The purchase process performs the following steps:

1. Validate product exists
2. Validate available stock
3. Simulate payment
4. Create order
5. Update inventory
6. Return purchase confirmation

The payment provider is intentionally simulated because integrating a real provider is outside the scope of this challenge.

---

# Technologies

## Backend

- Go 1.25
- Chi Router
- SQLite
- UUID
- Docker

## Frontend

- React
- Vite
- Material UI
- Axios
- Nginx (Docker)

---

# Running Locally

## Requirements

- Go 1.25+
- Node.js 22+
- npm

---

## Backend

Create the environment configuration:

### Linux / macOS

```bash
cp .env.example .env
```

### Windows PowerShell

```powershell
Copy-Item .env.example .env
```

Then run:

```bash
cd backend

go mod tidy

go run ./cmd/api
```

Backend available at:

```
http://localhost:8080
```

Health endpoint:

```
GET /api/v1/health
```

---

## Frontend

```bash
cd frontend

npm install

npm run dev
```

Frontend available at:

```
http://localhost:5173
```

---

# Running with Docker

The entire application can be started with a single command.

```bash
docker compose up --build
```

Application URLs:

Frontend

```
http://localhost:3000
```

Backend

```
http://localhost:8080
```

Health

```
http://localhost:8080/api/v1/health
```

---

# API Examples

Sample HTTP requests are available in:

```
backend/requests/
```

Including:

- api.http
- product.http
- order.http

---

# Sample CSV

The sample CSV used during development was downloaded on:

**July 30, 2026**

---

# Design Decisions

Some important architectural decisions:

- Layered architecture (Handler → Service → Repository)
- SQLite to keep the project self-contained
- Payment abstraction through a dedicated service
- Row-by-row CSV validation
- Reusable React components
- Dockerized backend and frontend
- Persistent SQLite volume when running with Docker

---

# Future Improvements

Given more time, I would implement:

- Authentication & Authorization
- Pagination
- Unit Tests
- Integration Tests
- OpenAPI / Swagger
- Background CSV processing
- Redis caching
- CI/CD Pipeline
- Metrics & Monitoring

---

# AI Usage

AI tools were used as an engineering assistant to discuss architectural decisions, review code, improve documentation, and accelerate implementation.

All generated code was reviewed, adapted, tested, and integrated before being included in the final solution.

---

# Author

**Fabián Andrés Pimiento Díaz**