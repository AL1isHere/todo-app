# ms-auth

Authentication Microservice - handles user registration, login, and JWT token generation.

## Features

- User registration (via User Management Service)
- User login with JWT token generation
- Password validation (via User Management Service)
- Stateless authentication with JWT
- Internal communication with User Management Service

## Setup

```bash
cd ms-auth
cp .env.example .env
# Edit .env with your configuration
```

### Environment Variables

| Key | Description | Example |
| --- | --- | --- |
| `APP_PORT` | HTTP server port | `8080` |
| `JWT_SECRET` | Secret key for JWT signing (must match User service) | `your-secret-key` |
| `JWT_EXPIRES_IN` | JWT token expiration duration | `24h` |
| `INTERNAL_TOKEN` | Token for internal service calls | `internal-secret-token` |
| `USER_SERVICE_URL` | URL of User Management Service | `http://localhost:8081` |

## Run

```bash
cd ms-auth
go mod tidy
go run ./cmd/server
```

Service will start on port `8080` (or `APP_PORT` from .env).

## Endpoints

### Public Endpoints

| Method | Path | Description | Auth |
| --- | --- | --- | --- |
| `POST` | `/auth/register` | Register new user | None |
| `POST` | `/auth/login` | Login and get JWT token | None |
| `GET` | `/health` | Health check | None |

## API Examples

### Register

```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123",
    "name": "John Doe",
    "role": "customer"
  }'
```

**Valid roles** (optional): `customer` (default), `agent`, `admin`, `super_admin`

Response:
```json
{
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "email": "user@example.com",
      "name": "John Doe",
      "role": "customer"
    }
  }
}
```

### Login

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'
```

Response:
```json
{
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "email": "user@example.com",
      "name": "John Doe",
      "role": "user"
    }
  }
}
```

## Architecture

```
┌─────────┐
│ Client  │
└────┬────┘
     │
     ▼
┌─────────────┐      (internal token)      ┌──────────────────┐
│ Auth Service│─────────────────────────────▶│ User Management  │
└─────────────┘                              └──────────────────┘
     │                                                 │
     │ (JWT token)                                     ▼
     ▼                                           ┌──────────┐
┌─────────┐                                     │PostgreSQL│
│ Client  │                                     └──────────┘
└─────────┘
```

## Flow

1. **Register**:
   - Client sends registration data to Auth Service
   - Auth Service calls User Management Service to create user
   - Auth Service generates JWT token
   - Returns token + user data to client

2. **Login**:
   - Client sends credentials to Auth Service
   - Auth Service calls User Management Service to validate credentials
   - If valid, Auth Service generates JWT token
   - Returns token + user data to client

3. **Access Protected Resources**:
   - Client includes JWT token in Authorization header
   - Target service validates JWT using shared secret
   - If valid, allows access to resource

## Project Structure

```
ms-auth/
├── cmd/
│   └── server/
│       └── main.go          # Entry point
├── internal/
│   ├── client/
│   │   └── user_client.go   # HTTP client for User service
│   ├── handler/
│   │   └── auth_handler.go  # HTTP handlers
│   ├── jwt/
│   │   └── jwt.go           # JWT utilities
│   ├── model/
│   │   └── auth.go          # Request/Response models
│   └── service/
│       └── auth_service.go  # Business logic
├── .env.example
├── go.mod
└── README.md
```

## Dependencies

- User Management Service must be running on `USER_SERVICE_URL`
- `JWT_SECRET` must match across all services
- `INTERNAL_TOKEN` must match User Management Service
