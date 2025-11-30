# URL Shortener

A high-performance URL shortening service built with Go, featuring user authentication, analytics tracking, and Redis caching.

## Features

- **URL Shortening**: Convert long URLs into short, shareable links
- **User Management**: User registration and JWT-based authentication
- **Analytics**: Track clicks with detailed analytics (IP, user agent, referrer, timestamp)
- **Caching**: Redis-based caching for improved performance
- **Expiration**: Optional URL expiration dates
- **Click Counting**: Real-time click tracking per URL

## Tech Stack

- **Language**: Go 1.24.3
- **Web Framework**: Chi Router v5
- **Database**: PostgreSQL 15
- **Cache**: Redis 7
- **Authentication**: JWT (golang-jwt/jwt v5)
- **Configuration**: Viper
- **Migrations**: golang-migrate
- **Containerization**: Docker & Docker Compose

## Project Structure

```
url-shortener/
├── cmd/                    # Application entry point
├── internal/
│   ├── config/            # Configuration management
│   ├── delivery/http/     # HTTP handlers, middleware, routes
│   ├── domain/            # Domain models (user, url_mapping, analytic)
│   ├── repository/        # Data access layer
│   ├── service/           # Business logic layer
│   └── infrastructure/    # Database and cache setup
├── pkg/                   # Reusable packages (logger)
├── migrations/            # Database migrations
├── config/                # Configuration files
├── scripts/               # Utility scripts
├── docker-compose.yml     # Docker services definition
└── makefile              # Build and deployment commands
```

## Prerequisites

- Go 1.24.3 or higher
- Docker & Docker Compose
- Make (for using Makefile commands)
- golang-migrate CLI

## Getting Started

### 1. Install golang-migrate

```bash
make migrate-install
```

### 2. Start Infrastructure Services

```bash
make docker-up
```

This starts:
- PostgreSQL on port 5433
- Redis on port 6379

### 3. Run Database Migrations

```bash
make migrate-up
```

### 4. Start Development Server

```bash
make dev
```

The API will be available at `http://localhost:8080` (check your config file for the actual port).

## Available Make Commands

### Database Migrations
- `make migrate-up` - Run all pending migrations
- `make migrate-down` - Rollback last migration
- `make migrate-create NAME=migration_name` - Create new migration
- `make migrate-version` - Show current migration version
- `make db-reset` - Reset database (destructive)

### Development
- `make dev` - Start development server
- `make build` - Build application binary
- `make test` - Run tests
- `make clean` - Clean build artifacts

### Docker
- `make docker-up` - Start PostgreSQL and Redis
- `make docker-down` - Stop containers
- `make docker-logs` - View PostgreSQL logs

## API Endpoints

### User Management
- `POST /api/v1/users/register` - Register new user
- `POST /api/v1/users/login` - User login (returns JWT)

### URL Shortening (requires authentication)
- `POST /api/v1/urls` - Create short URL
- `GET /api/v1/urls/{shortCode}` - Get URL details
- `GET /{shortCode}` - Redirect to original URL

### Analytics
- Click analytics are automatically tracked on each redirect

## Configuration

Environment-specific configuration files are located in the `config/` directory:
- `config-local.yaml` - Local development
- `config-development.yaml` - Development environment
- `config-staging.yaml` - Staging environment
- `config-production.yaml` - Production environment

Use `ENV` variable to switch environments:
```bash
make migrate-up ENV=staging
```

## Database Schema

### Tables
- **users**: User accounts with authentication
- **url_mappings**: Short URL to original URL mappings
- **click_analytics**: Detailed click tracking

See `migrations/000001_init_database.up.sql` for the complete schema.

## Testing

```bash
make test
```

### Upcoming Features

- **URL Management**: List, update, and delete URLs
- **Analytics Dashboard**: Detailed click statistics and referrer tracking
- **Validation**: URL format validation and sanitization
- **Caching**: Redis integration for frequently accessed URLs
- **Security**: Rate limiting, CORS, and token refresh
- **Testing**: Comprehensive unit and integration tests
- **API Documentation**: Swagger/OpenAPI specification

## License

Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE) file for details.

---

**Note**: This is a learning project for exploring Go web development, clean architecture patterns, and microservices infrastructure.
