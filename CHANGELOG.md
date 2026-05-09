# Changelog

All notable changes to this project will be documented in this file.

## [1.0.0] - 2026-05-09

### Added

- CRUD endpoints for products (Create, Read, Update, Delete)
- Search products by name (case-insensitive)
- Filter products by type (Sayuran, Protein, Buah, Snack)
- Sort products by name, price, or created_at (asc/desc)
- Redis caching with decorator pattern (cache hit/miss on FindAll and FindByID)
- Cache invalidation on Create, Update, and Delete operations
- SQL auto-migration using GORM
- Database seeder with 12 sample products
- Input validation with detailed error responses
- UUID format validation on path parameters
- Swagger API documentation at /swagger/index.html
- Environment variable configuration with defaults
- Structured logging using slog
- Dockerfile with multi-stage build
- Docker Compose for full-stack deployment (PostgreSQL, Redis, App)
- Unit tests for usecase layer (10 test cases)
