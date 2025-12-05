# ms-gateway

API Gateway - single entry point for all microservices.

## Features

- Reverse proxy to Auth and User Management services
- Request/response forwarding
- **JWT token validation** untuk protected routes
- CORS handling
- Request logging
- Health check endpoint
- Route-based access control

## Setup

```bash
cd ms-gateway
cp .env.example .env
# Edit .env with your configuration
```

### Environment Variables

| Key | Description | Example |
| --- | --- | --- |
| `APP_PORT` | Gateway HTTP server port | `8000` |
| `AUTH_SERVICE_URL` | URL of Auth Service | `http://localhost:8080` |
| `USER_SERVICE_URL` | URL of User Management Service | `http://localhost:8081` |

## Run

```bash
cd ms-gateway
go mod tidy
go run ./cmd/server
```

Gateway will start on port `8000` (or `APP_PORT` from .env).

## Routing

| Gateway Path | Target Service | Description | Auth Required |
| --- | --- | --- | --- |
| `/auth/*` | Auth Service | Authentication endpoints (register, login) | No |
| `/users/*` | User Management Service | User management endpoints | **Yes (JWT)** |
| `/health` | Gateway | Health check | No |

## Token Validation

Gateway melakukan **validasi token awal** sebelum forward ke services:

- **`/auth/*`**: Optional JWT validation (auth service handle sendiri)
- **`/users/*`**: **Required JWT validation** (gateway block jika token invalid/missing)
- **`/health`**: No validation

Jika token invalid atau missing di `/users/*`, gateway return 401 Unauthorized tanpa forward ke user service.

## API Examples

All requests go through the gateway on port `8000`:

### Register (via Gateway)

```bash
curl -X POST http://localhost:8000/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123",
    "name": "John Doe"
  }'
```

### Login (via Gateway)

```bash
curl -X POST http://localhost:8000/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'
```

### Get User (via Gateway)

```bash
curl -X GET http://localhost:8000/users/1 \
  -H "Authorization: Bearer <jwt-token>"
```

### Health Check

```bash
curl http://localhost:8000/health
```

Response:
```json
{
  "status": "ok",
  "service": "ms-gateway",
  "services": {
    "auth": "http://localhost:8080",
    "user": "http://localhost:8081"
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
┌─────────────────────────────┐
│       API Gateway           │
│         :8000               │
└──────┬──────────────┬───────┘
       │              │
       │ /auth/*      │ /users/*
       │              │
       ▼              ▼
┌─────────────┐  ┌──────────────────┐
│Auth Service │  │ User Management  │
│    :8080    │  │      :8081       │
└─────────────┘  └──────────────────┘
```

## Features

### Request Forwarding
- Forwards all HTTP methods (GET, POST, PUT, DELETE, PATCH)
- Preserves request headers (including Authorization)
- Preserves query parameters
- Forwards request body

### Response Handling
- Forwards response status codes
- Forwards response headers
- Streams response body

### Middleware
- **CORS**: Handles cross-origin requests
- **Logger**: Logs all requests with method, path, status, and latency

## Project Structure

```
ms-gateway/
├── cmd/
│   └── server/
│       └── main.go          # Entry point
├── internal/
│   ├── middleware/
│   │   ├── cors.go          # CORS middleware
│   │   └── logger.go        # Request logger
│   └── proxy/
│       └── proxy.go         # Reverse proxy logic
├── .env.example
├── go.mod
└── README.md
```

## Running All Services

1. **Start User Management Service**:
   ```bash
   cd ms-user-management
   cp .env.example .env
   go run ./cmd/server
   # Running on :8081
   ```

2. **Start Auth Service**:
   ```bash
   cd ms-auth
   cp .env.example .env
   go run ./cmd/server
   # Running on :8080
   ```

3. **Start Gateway**:
   ```bash
   cd ms-gateway
   cp .env.example .env
   go run ./cmd/server
   # Running on :8000
   ```

4. **Test via Gateway**:
   ```bash
   # All requests go to :8000
   curl http://localhost:8000/health
   curl -X POST http://localhost:8000/auth/register -d '...'
   curl -X POST http://localhost:8000/auth/login -d '...'
   curl http://localhost:8000/users/1 -H "Authorization: Bearer <token>"
   ```

## Error Handling

- **502 Bad Gateway**: Target service is unavailable
- **500 Internal Server Error**: Failed to create proxy request
- Other status codes are forwarded from target services
