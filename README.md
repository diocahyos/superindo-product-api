# Superindo Product API

REST API for managing supermarket products built with Go.

## Tech Stack

- Go 1.25
- Gin (HTTP framework)
- GORM (ORM)
- PostgreSQL (database)
- Redis (caching)
- Swagger (API documentation)
- Docker

## Project Structure

```
cmd/api/            → Application entrypoint
internal/product/   → Product module (entity, repository, usecase, handler)
pkg/                → Shared packages (config, database, redis, logger, response, error)
seeder/             → Database seeder
docs/               → Swagger generated docs
```

## Getting Started

### Using Docker Compose

```bash
docker-compose up --build
```

API will be available at `http://localhost:8080`

### Manual Setup

Prerequisites: PostgreSQL and Redis running locally.

```bash
cp .env.example .env
go mod download
go run cmd/api/main.go
```

## API Endpoints

| Method | Endpoint       | Description         |
|--------|----------------|---------------------|
| POST   | /products      | Create a product    |
| GET    | /products      | Get all products    |
| GET    | /products/:id  | Get product by ID   |
| PUT    | /products/:id  | Update a product    |
| DELETE | /products/:id  | Delete a product    |

### Query Parameters (GET /products)

| Param    | Description                                    |
|----------|------------------------------------------------|
| name     | Search by name                                 |
| type     | Filter by type (Sayuran, Protein, Buah, Snack) |
| sort_by  | Sort by field (name, price, created_at)        |
| sort_dir | Sort direction (asc, desc)                     |

## API Documentation

Swagger UI: `http://localhost:8080/swagger/index.html`

## Running Tests

```bash
go test ./...
```
