# ms-gateway - API Gateway Service

**Version**: 2.0 (RBAC Edition)  
**Port**: 8000  
**Purpose**: API Gateway for microservices routing and centralized access control

## Overview

API Gateway service yang berfungsi sebagai single entry point untuk semua microservices. Gateway menangani routing, JWT validation, CORS, logging, dan request forwarding ke appropriate services.

## Features

- **Centralized Routing**:
  - Route `/auth/*` to ms-auth (8080)
  - Route `/users/*` to ms-user-management (8081)
  - Route `/roles/*` to ms-user-management (8081)
  - Route `/permissions/*` to ms-user-management (8081)
  
- **Security**:
  - JWT token validation (format check)
  - CORS middleware
  - Request logging
  - Header forwarding
  
- **Request Forwarding**:
  - Transparent proxy to backend services
  - Preserve all headers
  - Preserve query parameters
  - Preserve request body
  
- **Monitoring**:
  - Health check endpoint
  - Request/response logging
  - Service availability check

## Setup

```bash
cd ms-gateway
cp .env.example .env
# Edit .env with your configuration
```

### Environment Variables

| Key | Description | Example | Required |
| --- | --- | --- | --- |
| `APP_PORT` | Gateway HTTP server port | `8000` | Yes |
| `AUTH_SERVICE_URL` | URL of Auth Service | `http://localhost:8080` | Yes |
| `USER_SERVICE_URL` | URL of User Management Service | `http://localhost:8081` | Yes |

### .env Example

```env
APP_PORT=8000
AUTH_SERVICE_URL=http://localhost:8080
USER_SERVICE_URL=http://localhost:8081
```

**Important**: 
- Gateway does NOT need JWT_SECRET (only validates format)
- Gateway does NOT need INTERNAL_TOKEN (not used for internal calls)
- Backend services handle full JWT validation

## Run

```bash
cd ms-gateway
go mod tidy
go run ./cmd/server
```

Gateway will start on port `8000` (or `APP_PORT` from .env).

## Routing Table

| Gateway Path | Backend Service | Backend Port | Auth Required |
| --- | --- | --- | --- |
| `/health` | Gateway itself | 8000 | No |
| `/auth/*` | ms-auth | 8080 | Optional (handled by service) |
| `/users/*` | ms-user-management | 8081 | Yes (JWT) |
| `/roles/*` | ms-user-management | 8081 | Yes (JWT) |
| `/permissions/*` | ms-user-management | 8081 | Yes (JWT) |

## Endpoints

### Gateway Health Check

| Method | Path | Description | Auth |
| --- | --- | --- | --- |
| `GET` | `/health` | Gateway health check | None |

**Example**:
```bash
curl http://localhost:8000/health
```

**Response**:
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

### Authentication Routes (via ms-auth)

| Method | Path | Description | Auth |
| --- | --- | --- | --- |
| `POST` | `/auth/login` | User login | None |
| `POST` | `/auth/register` | Register new user | JWT Required |
| `POST` | `/auth/super` | Register super admin | Secret Header |

**Example**:
```bash
# Login (public)
curl -X POST http://localhost:8000/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@test.com","password":"AdminPass123!"}'

# Register (protected)
curl -X POST http://localhost:8000/auth/register \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"email":"customer@test.com","password":"Pass123!","name":"Customer","role":"customer"}'
```

### User Routes (via ms-user-management)

| Method | Path | Description | Auth |
| --- | --- | --- | --- |
| `GET` | `/users/me` | Get own profile | JWT Required |
| `GET` | `/users/me/permissions` | Get own permissions | JWT Required |
| `GET` | `/users/:id` | Get user by ID | JWT Required (Admin+) |
| `PUT` | `/users/:id` | Update user | JWT Required (Admin+) |
| `DELETE` | `/users/:id` | Delete user | JWT Required (Super Admin) |
| `PATCH` | `/users/:id/role` | Change user role | JWT Required (Super Admin) |

**Example**:
```bash
# Get my profile
curl -X GET http://localhost:8000/users/me \
  -H "Authorization: Bearer $TOKEN"

# Get user by ID (admin)
curl -X GET http://localhost:8000/users/5 \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

### Role Routes (via ms-user-management)

| Method | Path | Description | Auth |
| --- | --- | --- | --- |
| `GET` | `/roles` | List all roles | JWT Required (Admin+) |
| `GET` | `/roles/:id` | Get role by ID | JWT Required (Admin+) |
| `POST` | `/roles` | Create new role | JWT Required (Super Admin) |
| `PUT` | `/roles/:id` | Update role | JWT Required (Super Admin) |
| `DELETE` | `/roles/:id` | Delete role | JWT Required (Super Admin) |
| `GET` | `/roles/:id/permissions` | Get role permissions | JWT Required (Admin+) |
| `POST` | `/roles/:id/permissions` | Assign permissions | JWT Required (Super Admin) |
| `DELETE` | `/roles/:id/permissions` | Remove permissions | JWT Required (Super Admin) |

**Example**:
```bash
# List roles
curl -X GET http://localhost:8000/roles \
  -H "Authorization: Bearer $ADMIN_TOKEN"

# Create role (super admin)
curl -X POST http://localhost:8000/roles \
  -H "Authorization: Bearer $SUPERADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"manager","description":"Team manager","level":6}'
```

### Permission Routes (via ms-user-management)

| Method | Path | Description | Auth |
| --- | --- | --- | --- |
| `GET` | `/permissions` | List all permissions | JWT Required (Admin+) |
| `GET` | `/permissions/:id` | Get permission by ID | JWT Required (Admin+) |
| `POST` | `/permissions` | Create new permission | JWT Required (Super Admin) |
| `PUT` | `/permissions/:id` | Update permission | JWT Required (Super Admin) |
| `DELETE` | `/permissions/:id` | Delete permission | JWT Required (Super Admin) |

**Example**:
```bash
# List permissions
curl -X GET http://localhost:8000/permissions \
  -H "Authorization: Bearer $ADMIN_TOKEN"

# Filter by action
curl -X GET "http://localhost:8000/permissions?action=view" \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

## Architecture

```
┌──────────┐
│  Client  │
│(Browser, │
│  Mobile) │
└─────┬────┘
      │
      │ All requests via port 8000
      ▼
┌─────────────────┐
│   ms-gateway    │ (Port 8000)
│                 │
│ - JWT Check     │
│ - CORS          │
│ - Logging       │
│ - Routing       │
└────────┬────────┘
         │
         ├─────────────────────┬─────────────────────┐
         │                     │                     │
         ▼                     ▼                     ▼
  ┌─────────────┐      ┌─────────────────────┐    ...
  │   ms-auth   │      │ ms-user-management  │
  │ (Port 8080) │      │    (Port 8081)      │
  └─────────────┘      └─────────────────────┘
```

## Request Flow

### 1. Public Request (Login)
```
Client → Gateway (8000) → ms-auth (8080) → Response
```

### 2. Protected Request (Get Profile)
```
Client → Gateway (8000) 
       → JWT Validation (format check)
       → ms-user-management (8081)
       → JWT Validation (signature check)
       → Database
       → Response
```

### 3. Role-Based Request (Create Role)
```
Client → Gateway (8000)
       → JWT Validation (format check)
       → ms-user-management (8081)
       → JWT Validation (signature check)
       → Role Check (Super Admin required)
       → Database
       → Response
```

## Middleware

### 1. CORS Middleware
- Allows cross-origin requests
- Configurable allowed origins
- Handles preflight requests

### 2. Logger Middleware
- Logs all incoming requests
- Logs response status
- Logs request duration

### 3. JWTAuth Middleware
- Validates JWT token format
- Extracts user_id, email, role from token
- Does NOT verify signature (done by backend services)
- Sets user info in context

### 4. OptionalJWTAuth Middleware
- Same as JWTAuth but allows requests without token
- Used for `/auth/*` routes

## Project Structure

```
ms-gateway/
├── cmd/
│   └── server/
│       └── main.go              # Entry point, routing setup
├── internal/
│   ├── middleware/
│   │   ├── auth.go              # JWT validation middleware
│   │   ├── cors.go              # CORS middleware
│   │   └── logger.go            # Request logging middleware
│   └── proxy/
│       └── proxy.go             # Request forwarding logic
├── .env                         # Environment variables (gitignored)
├── .env.example                 # Environment template
├── go.mod
├── go.sum
└── README.md
```

## Dependencies

### Service Dependencies:
- **ms-auth** must be running on AUTH_SERVICE_URL
- **ms-user-management** must be running on USER_SERVICE_URL

### Go Dependencies:
```bash
go get github.com/gin-gonic/gin
go get github.com/golang-jwt/jwt/v5
go get github.com/joho/godotenv
```

## Testing

### Quick Test Flow:

```bash
# 1. Start backend services first
# Terminal 1: ms-user-management
cd ms-user-management
go run cmd/server/main.go

# Terminal 2: ms-auth
cd ms-auth
go run cmd/server/main.go

# Terminal 3: ms-gateway
cd ms-gateway
go run cmd/server/main.go

# 2. Test gateway health
curl http://localhost:8000/health

# 3. Test login via gateway
curl -X POST http://localhost:8000/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@test.com","password":"AdminPass123!"}'

# 4. Save token
TOKEN="<token_from_login>"

# 5. Test protected endpoints via gateway
curl -X GET http://localhost:8000/users/me \
  -H "Authorization: Bearer $TOKEN"

curl -X GET http://localhost:8000/roles \
  -H "Authorization: Bearer $TOKEN"

curl -X GET http://localhost:8000/permissions \
  -H "Authorization: Bearer $TOKEN"
```

## Complete Workflow Example

```bash
# 1. Login via gateway
TOKEN=$(curl -s -X POST http://localhost:8000/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"superadmin@test.com","password":"SuperPass123!"}' \
  | jq -r '.data.token')

# 2. Get my profile
curl -X GET http://localhost:8000/users/me \
  -H "Authorization: Bearer $TOKEN" | jq

# 3. List roles
curl -X GET http://localhost:8000/roles \
  -H "Authorization: Bearer $TOKEN" | jq

# 4. Create custom role
curl -X POST http://localhost:8000/roles \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"manager","description":"Team manager","level":6}' | jq

# 5. Assign permissions to role
curl -X POST http://localhost:8000/roles/5/permissions \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"permission_ids":[1,2,3,5,7,8,9]}' | jq

# 6. Create user with custom role (2-step process)
# Step 1: Create user
curl -X POST http://localhost:8000/auth/register \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"email":"manager@test.com","password":"Pass123!","name":"Manager","role":"customer"}' | jq

# Step 2: Change role
curl -X PATCH http://localhost:8000/users/10/role \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"role_id":5}' | jq
```

## Security Notes

1. **JWT Validation**:
   - Gateway performs basic format validation
   - Backend services perform full signature validation
   - Double validation for security

2. **No Secrets in Gateway**:
   - Gateway does NOT need JWT_SECRET
   - Gateway does NOT need INTERNAL_TOKEN
   - Gateway only routes requests

3. **CORS Configuration**:
   - Configure allowed origins in production
   - Restrict to specific domains
   - Handle preflight requests

4. **Rate Limiting** (Future):
   - Add rate limiting middleware
   - Prevent DDoS attacks
   - Protect backend services

5. **Production Checklist**:
   - [ ] Configure CORS properly
   - [ ] Add rate limiting
   - [ ] Enable HTTPS/TLS
   - [ ] Setup load balancer
   - [ ] Monitor gateway performance
   - [ ] Setup health check monitoring
   - [ ] Configure timeout values
   - [ ] Add circuit breaker pattern

## Benefits of Using Gateway

### 1. Single Entry Point
- Consistent URL for all services
- Easier for frontend developers
- Simplified API documentation

### 2. Security
- Centralized JWT validation
- CORS policies enforced
- Request logging and monitoring

### 3. Flexibility
- Easy to add new services
- Can route to different versions
- Load balancing (future)
- Service discovery (future)

### 4. Monitoring
- Centralized logging
- Request/response tracking
- Performance metrics
- Error tracking

### 5. Production Ready
- Services can be on different servers
- Microservices independence
- Horizontal scaling
- Zero-downtime deployment

## Troubleshooting

### "Service unavailable"
**Solution**: Ensure backend services are running on configured URLs

### "Connection refused"
**Solution**: Check AUTH_SERVICE_URL and USER_SERVICE_URL are correct

### "CORS error"
**Solution**: Configure CORS middleware with correct origins

### "404 Not Found"
**Solution**: Check routing configuration in main.go

### "Gateway timeout"
**Solution**: Increase timeout values or check backend service performance

## Port Summary

| Service | Port | URL | Access |
| --- | --- | --- | --- |
| **ms-gateway** | 8000 | http://localhost:8000 | Public (USE THIS) |
| ms-auth | 8080 | http://localhost:8080 | Internal only |
| ms-user-management | 8081 | http://localhost:8081 | Internal only |

**Always use port 8000 for all client requests!**

## Documentation

- **API Contract**: See `/docformd/API_CONTRACT_SPECIFICATION_V2.txt`
- **Architecture**: See project root for architecture diagrams

## License

MIT License - See LICENSE file for details

## Team

Backend Team - Enigma Camp Ticketing System

---

**Last Updated**: December 8, 2025  
**Version**: 2.0 (RBAC Edition)
