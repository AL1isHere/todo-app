# Swagger API Documentation Setup

## Installation

Install swag CLI tool:

```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

Pastikan `$GOPATH/bin` sudah ada di PATH environment variable.

## Generate Swagger Docs

### 1. ms-auth Service

```bash
cd ms-auth
go mod tidy
swag init -g cmd/server/main.go -o docs
```

### 2. ms-user-management Service

```bash
cd ms-user-management
go mod tidy
swag init -g cmd/server/main.go -o docs
```

### 3. Jalankan Services

```bash
# Terminal 1 - User Management Service
cd ms-user-management
go run ./cmd/server

# Terminal 2 - Auth Service  
cd ms-auth
go run ./cmd/server

# Terminal 3 - Gateway
cd ms-gateway
go run ./cmd/server
```

## Access Swagger UI

### ms-auth (Port 8080)
```
http://localhost:8080/swagger/index.html
```

**Endpoints:**
- `POST /auth/register` - Register new user
- `POST /auth/login` - User login

### ms-user-management (Port 8081)
```
http://localhost:8081/swagger/index.html
```

**Endpoints:**
- `POST /internal/users` - Create user (requires X-Internal-Token)
- `POST /internal/users/validate` - Validate credentials (requires X-Internal-Token)
- `GET /users/:id` - Get user by ID (requires JWT Bearer token)

### Via Gateway (Port 8000)
```
http://localhost:8000/auth/register
http://localhost:8000/auth/login
http://localhost:8000/users/1
```

## Testing Endpoints via Swagger UI

### 1. Register User
1. Buka http://localhost:8080/swagger/index.html
2. Expand `POST /auth/register`
3. Click "Try it out"
4. Isi request body:
```json
{
  "email": "agent@example.com",
  "password": "password123",
  "name": "Agent User",
  "role": "agent"
}
```
5. Click "Execute"
6. Copy `token` dari response

### 2. Login
1. Expand `POST /auth/login`
2. Click "Try it out"
3. Isi request body:
```json
{
  "email": "agent@example.com",
  "password": "password123"
}
```
4. Click "Execute"
5. Copy `token` dari response

### 3. Get User (Protected Endpoint)
1. Buka http://localhost:8081/swagger/index.html
2. Click tombol "Authorize" di kanan atas
3. Masukkan token: `Bearer <your-token-here>`
4. Click "Authorize"
5. Expand `GET /users/{id}`
6. Click "Try it out"
7. Isi id: `1`
8. Click "Execute"

## API Contract Examples

### Success Response Format
```json
{
  "data": {
    "id": 1,
    "email": "agent@example.com",
    "name": "Agent User",
    "role": "agent",
    "created_at": "2025-12-02T09:00:00Z",
    "updated_at": "2025-12-02T09:00:00Z"
  }
}
```

### Error Response Format
```json
{
  "error": "email already exists"
}
```

### Login Response Format
```json
{
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "email": "agent@example.com",
      "name": "Agent User",
      "role": "agent",
      "created_at": "2025-12-02T09:00:00Z",
      "updated_at": "2025-12-02T09:00:00Z"
    }
  }
}
```

## Role Enum Values
- `customer` - Default role for end users
- `agent` - Support/customer service agents
- `admin` - System administrators  
- `super_admin` - Super administrators

## Security

### JWT Bearer Authentication
Used for public endpoints like `/users/:id`
- Header: `Authorization: Bearer <token>`

### Internal Token
Used for internal service-to-service communication
- Header: `X-Internal-Token: <internal-token>`

## Regenerate Docs After Code Changes

Setiap kali ada perubahan pada handler atau model, jalankan:

```bash
cd ms-auth
swag init -g cmd/server/main.go -o docs

cd ../ms-user-management  
swag init -g cmd/server/main.go -o docs
```

## Troubleshooting

### Error: "swag: command not found"
```bash
# Pastikan GOPATH/bin ada di PATH
export PATH=$PATH:$(go env GOPATH)/bin

# Atau install ulang
go install github.com/swaggo/swag/cmd/swag@latest
```

### Error: "missing go.sum entry"
```bash
go mod tidy
```

### Swagger UI tidak muncul
- Pastikan service sudah running
- Check browser di http://localhost:8080/swagger/index.html
- Check logs terminal untuk errors

## API Contract First Workflow

1. **Backend**: Tambah Swagger annotations di handler
2. **Backend**: Generate docs dengan `swag init`
3. **Backend**: Share URL Swagger ke Frontend (Riana)
4. **Frontend**: Akses Swagger UI, copy JSON responses
5. **Frontend**: Buat mock data berdasarkan response structure
6. **Frontend**: Develop UI dengan mock data (paralel)
7. **Backend**: Implement business logic
8. **Integration**: Frontend ganti mock ke real API

---

**Created by**: Backend Team (Damar, Abiel, Arifin)  
**Date**: December 2, 2025  
**Sprint**: Sprint 1 - FASE 1
