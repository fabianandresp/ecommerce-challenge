# E-Commerce Challenge

Enterprise-grade e-commerce application built with **Go** and **React**.

![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go)
![React](https://img.shields.io/badge/React-19-61DAFB?logo=react)
![SQLite](https://img.shields.io/badge/SQLite-3-003B57?logo=sqlite)
![Material UI](https://img.shields.io/badge/MUI-7-007FFF?logo=mui)

---

## Overview

This project implements an enterprise-style e-commerce application that allows users to:

- Manage products
- Search products
- Import products from CSV
- Purchase products using a simulated payment provider

The project follows a layered architecture to keep responsibilities separated and the codebase maintainable.

---

# Features

## Backend

- REST API built with Go
- SQLite local database
- Product CRUD
- Product Search
- CSV Product Import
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

Displays the product summary, search functionality, and product catalog.

![Dashboard](assets/dashboard.png)

---

## Create / Edit Product

Create new products or update existing ones.

![Product Form](assets/product-form.png)

---

## Purchase Product

Purchase products through a simulated payment workflow.

![Purchase](assets/purchase.png)

---

## CSV Import

Import products from CSV and receive a complete validation summary.

![CSV Import](assets/import-products.png)

---

# Architecture

The backend follows a layered architecture.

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

Each module is organized into:

- Handler
- Service
- Repository
- DTO
- Mapper
- Validator
- Model

This separation improves maintainability, readability, and testability.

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
│   └── requests/
│
├── frontend/
│   ├── src/
│   │   ├── api/
│   │   ├── components/
│   │   ├── layouts/
│   │   ├── pages/
│   │   └── styles/
│
├── assets/
│
├── docker-compose.yml
│
└── README.md
```

---

# CSV Import

Expected CSV columns:

| Column | Type |
|----------|------|
| name | string |
| sku | string |
| description | string |
| category | string |
| price | decimal |
| stock | integer |
| weight_kg | decimal |

Each row is validated independently.

A validation error in one row **does not** stop the import process.

The API returns:

- Total rows processed
- Successfully imported rows
- Failed rows
- Validation errors by row

---

# Purchase Flow

The purchase process performs the following operations:

1. Validate product existence
2. Validate stock availability
3. Simulate payment
4. Create order
5. Update inventory
6. Return purchase confirmation

The payment provider is intentionally simulated because integrating a real payment gateway is outside the scope of this challenge.

---

# Technologies

## Backend

- Go 1.24
- Chi Router
- SQLite
- UUID
- Docker

## Frontend

- React
- Vite
- Material UI
- Axios

---

# Running Locally

## Requirements

- Go 1.24+
- Node.js 22+
- npm
- Docker Desktop (optional)

---

## Backend

```bash
cd backend

go mod tidy

go run ./cmd/api
```

API available at:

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

Application available at:

```
http://localhost:5173
```

---

# Docker

Run the complete application using Docker Compose.

```bash
docker compose up --build
```

---

# API Examples

Example HTTP requests are available in:

```
backend/requests/
```

Including:

- api.http
- product.http
- order.http

---

# CSV Sample

The official sample CSV used during development was downloaded on:

**July 30, 2026**

---

# Design Decisions

The following architectural decisions were made during development:

- Layered architecture (Handler → Service → Repository).
- SQLite selected to keep the project self-contained.
- Payment implemented behind a service abstraction to simplify future provider integrations.
- CSV validation performed independently for each row to maximize successful imports.
- Reusable React components to improve maintainability.
- Clear separation between backend and frontend applications.

---

# Future Improvements

With additional development time, the following enhancements would be implemented:

- Authentication & Authorization
- Pagination
- Category management
- Unit tests
- Integration tests
- OpenAPI / Swagger documentation
- Background CSV processing for large files
- Redis caching
- CI/CD pipeline
- Monitoring & Metrics

---

# AI Usage

AI tools were used during development as an engineering assistant to discuss architectural decisions, review code, and accelerate implementation.

All generated code was reviewed, tested, adapted, and integrated before being included in the final solution.

---

# Author

**Fabián Andrés Pimiento Díaz**