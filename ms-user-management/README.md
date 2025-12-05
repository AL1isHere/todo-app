# ms-user-management

User Management Microservice - handles user data and authentication validation.

## Features

- User CRUD operations
- Password hashing with bcrypt
- **Role-based system** with enum: `customer`, `agent`, `admin`, `super_admin`
- Internal API for Auth Service
- JWT-protected public endpoints
- PostgreSQL database with GORM

## Setup

```bash
cd ms-user-management
cp .env.example .env
# Edit .env with your configuration
```

### Environment Variables

| Key | Description | Example |
| --- | --- | --- |
| `APP_PORT` | HTTP server port | `8081` |
| `DATABASE_URL` | PostgreSQL connection string | `postgres://user:pass@localhost:5432/user_db?sslmode=disable` |
| `JWT_SECRET` | Shared JWT secret (same as Auth service) | `your-secret-key` |
| `INTERNAL_TOKEN` | Token for internal service calls | `internal-secret-token` |

## Run

```bash
cd ms-user-management
go mod tidy
go run ./cmd/server
```

Service will start on port `8081` (or `APP_PORT` from .env).

## Endpoints

### Internal Endpoints (require `X-Internal-Token` header)

| Method | Path | Description | Auth |
| --- | --- | --- | --- |
| `POST` | `/internal/users` | Create new user | Internal Token |
| `POST` | `/internal/users/validate` | Validate user credentials | Internal Token |

### Public Endpoints (require JWT Bearer token)

| Method | Path | Description | Auth |
| --- | --- | --- | --- |
| `GET` | `/users/:id` | Get user by ID | JWT |
| `GET` | `/health` | Health check | None |

## API Examples

### Create User (Internal)

```bash
curl -X POST http://localhost:8081/internal/users \
  -H "Content-Type: application/json" \
  -H "X-Internal-Token: internal-secret-token" \
  -d '{
    "email": "user@example.com",
    "password": "password123",
    "name": "John Doe",
    "role": "customer"
  }'
```

**Valid roles**: `customer` (default), `agent`, `admin`, `super_admin`

### Validate User (Internal)

```bash
curl -X POST http://localhost:8081/internal/users/validate \
  -H "Content-Type: application/json" \
  -H "X-Internal-Token: internal-secret-token" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'
```

### Get User (Public)

```bash
curl -X GET http://localhost:8081/users/1 \
  -H "Authorization: Bearer <jwt-token>"
```

## Architecture

```
┌─────────────┐
│   Gateway   │
└──────┬──────┘
       │
       ├─────────────────────┐
       │                     │
       ▼                     ▼
┌─────────────┐      ┌──────────────────┐
│Auth Service │─────▶│ User Management  │
└─────────────┘      └──────────────────┘
  (internal token)            │
                              ▼
                        ┌──────────┐
                        │PostgreSQL│
                        └──────────┘
```

## Project Structure

```
ms-user-management/
├── cmd/
│   └── server/
│       └── main.go          # Entry point
├── internal/
│   ├── config/
│   │   └── database.go      # DB config
│   ├── handler/
│   │   └── user_handler.go  # HTTP handlers
│   ├── middleware/
│   │   └── auth.go          # Auth middleware
│   ├── model/
│   │   └── user.go          # User model
│   ├── repository/
│   │   └── user_repository.go
│   └── service/
│       └── user_service.go  # Business logic
├── .env.example
├── go.mod
└── README.md
```
