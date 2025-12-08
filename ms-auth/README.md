# 🔐 ms-auth - Authentication Service

**Version**: 2.0 (RBAC Edition)  
**Port**: 8080  
**Purpose**: Authentication and authorization microservice with role-based access control

##  Overview

Authentication service yang menangani user authentication, JWT token generation, dan role-based user registration. Service ini berkomunikasi dengan ms-user-management untuk validasi user dan pembuatan akun.

##  Features

-  **User Login** with JWT token generation (includes role)
-  **Protected User Registration** (Admin/Super Admin only)
-  **Super Admin Registration** (with secret key)
-  **Role-Based User Creation**:
  - Admin can create: `customer`, `agent`
  - Super Admin can create: `customer`, `agent`, `admin`
  - Customer/Agent cannot create accounts
-  **JWT Token** with user_id, email, and role claims
-  **Custom Validation Errors** (user-friendly messages)
-  **Swagger Documentation** at `/swagger/*`
-  **Internal Service Communication** (with User Management Service)

## Setup

```bash
cd ms-auth
cp .env.example .env
# Edit .env with your configuration
```

### Environment Variables

| Key | Description | Example | Required |
| --- | --- | --- | --- |
| `APP_PORT` | HTTP server port | `8080` | Yes |
| `JWT_SECRET` | Secret key for JWT signing (**must match User service**) | `Q9vM0sLh1gU2JxE7c...` | Yes |
| `JWT_EXPIRES_IN` | JWT token expiration duration | `24h` | Yes |
| `INTERNAL_TOKEN` | Token for internal service calls (**must match User service**) | `internal-secret-token` | Yes |
| `USER_SERVICE_URL` | URL of User Management Service | `http://localhost:8081` | Yes |
| `SUPER_ADMIN_SECRET` | Secret key for super admin registration | `keykurahasia...` | Yes |

### .env Example

```env
APP_PORT=8080
JWT_SECRET=Q9vM0sLh1gU2JxE7cWb4TnR9pZk6YfD3hVt8NrQ2sFm5GxP0aKd7LjB1qHs9WcX
JWT_EXPIRES_IN=24h
INTERNAL_TOKEN=internal-secret-token-change-this
USER_SERVICE_URL=http://localhost:8081
SUPER_ADMIN_SECRET=keykurahasiawlewlewleeaeaeaeaeaeaeaea
```

** Important**: 
- `JWT_SECRET` must be **identical** across ms-auth and ms-user-management
- `INTERNAL_TOKEN` must be **identical** across all services
- Change all secrets in production!

## Run

```bash
cd ms-auth
go mod tidy
go run ./cmd/server
```

Service will start on port `8080` (or `APP_PORT` from .env).

## 📡 Endpoints

### Public Endpoints

| Method | Path | Description | Auth |
| --- | --- | --- | --- |
| `POST` | `/auth/login` | Login and get JWT token | None |
| `GET` | `/health` | Health check | None |
| `GET` | `/swagger/*` | Swagger API documentation | None |

### Protected Endpoints

| Method | Path | Description | Auth | Allowed Roles |
| --- | --- | --- | --- | --- |
| `POST` | `/auth/register` | Register new user | JWT Required | Admin (customer/agent only), Super Admin (all) |
| `POST` | `/auth/super` | Register super admin | Secret Header | System Only |

### Authorization Rules

- **Admin** can create: `customer`, `agent`
- **Super Admin** can create: `customer`, `agent`, `admin`
- **Customer/Agent** cannot create any accounts
- **Super Admin** creation requires `X-Super-Admin-Secret` header

##  API Examples

### 1. Login (Public)

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@test.com",
    "password": "AdminPass123!"
  }'
```

**Success Response (200)**:
```json
{
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 3,
      "email": "admin@test.com",
      "name": "Admin User",
      "role": "admin",
      "created_at": "2025-12-08T10:00:00Z"
    }
  }
}
```

**JWT Token Claims**:
```json
{
  "user_id": 3,
  "email": "admin@test.com",
  "role": "admin",
  "exp": 1702208220,
  "iat": 1702121820
}
```

### 2. Register User (Protected - Requires JWT)

**Admin Creates Customer**:
```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -d '{
    "email": "customer1@test.com",
    "password": "Pass123!",
    "name": "Customer One",
    "role": "customer"
  }'
```

**Super Admin Creates Admin**:
```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $SUPERADMIN_TOKEN" \
  -d '{
    "email": "admin2@test.com",
    "password": "AdminPass123!",
    "name": "Admin Two",
    "role": "admin"
  }'
```

**Success Response (201)**:
```json
{
  "message": "user registered successfully by admin",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 5,
      "email": "customer1@test.com",
      "name": "Customer One",
      "role": "customer",
      "created_at": "2025-12-08T10:15:00Z"
    }
  }
}
```

**Error Responses**:

**401 Unauthorized** (No Token):
```json
{
  "error": "unauthorized",
  "message": "authorization header required"
}
```

**403 Forbidden** (Admin tries to create Admin):
```json
{
  "error": "forbidden",
  "message": "admin can only create customer or agent accounts"
}
```

**403 Forbidden** (Customer tries to register):
```json
{
  "error": "forbidden",
  "message": "only admin or super_admin can create user accounts"
}
```

**400 Validation Error**:
```json
{
  "error": "validation failed",
  "message": "please check your input",
  "fields": {
    "email": "email is required and must be valid",
    "password": "password must be at least 6 characters"
  }
}
```

### 3. Register Super Admin (System Only)

```bash
curl -X POST http://localhost:8080/auth/super \
  -H "Content-Type: application/json" \
  -H "X-Super-Admin-Secret: keykurahasiawlewlewleeaeaeaeaeaeaeaea" \
  -d '{
    "email": "superadmin@test.com",
    "password": "SuperPass123!",
    "name": "Super Admin"
  }'
```

**Success Response (201)**:
```json
{
  "message": "super admin registered successfully",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "email": "superadmin@test.com",
      "name": "Super Admin",
      "role": "super_admin",
      "created_at": "2025-12-08T09:00:00Z"
    }
  }
}
```


## Architecture

```
┌──────────┐
│  Client  │
└─────┬────┘
      │
      │ 1. Login/Register
      ▼
┌─────────────────┐
│   ms-gateway    │ (Port 8000)
│  (API Gateway)  │
└────────┬────────┘
         │
         │ 2. Route /auth/*
         ▼
┌─────────────────┐        3. Internal Call          ┌──────────────────────┐
│    ms-auth      │◄──────(X-Internal-Token)────────▶│ ms-user-management  │
│  (Port 8080)    │                                   │    (Port 8081)       │
└────────┬────────┘                                   └──────────┬───────────┘
         │                                                       │
         │ 4. JWT Token                                          │
         │    (user_id, email, role)                            ▼
         ▼                                                 ┌──────────┐
      Client                                               │PostgreSQL│
                                                            └──────────┘
```

## Authentication Flows

### **Login Flow**:
1. Client → Gateway → Auth Service (POST /auth/login)
2. Auth Service → User Management (Internal: validate credentials)
3. User Management → Database (check email/password)
4. Auth Service ← User Management (user data)
5. Auth Service generates JWT token (includes role)
6. Client ← JWT token + user data

### **Protected Registration Flow**:
1. Client → Gateway → Auth Service (POST /auth/register + JWT)
2. Auth Service validates JWT (extracts role from token)
3. Auth Service checks authorization:
   - Admin can create: customer, agent
   - Super Admin can create: customer, agent, admin
4. Auth Service → User Management (Internal: create user)
5. User Management → Database (insert user)
6. Auth Service generates JWT token for new user
7. Client ← JWT token + new user data

### **Super Admin Registration Flow**:
1. System → Auth Service (POST /auth/super + X-Super-Admin-Secret)
2. Auth Service validates secret header
3. Auth Service → User Management (Internal: create super admin)
4. User Management → Database (insert super admin)
5. Auth Service generates JWT token
6. System ← JWT token + super admin data

### **Token Usage Flow**:
1. Client sends request with JWT in Authorization header
2. Gateway validates token format (basic check)
3. Service validates token signature and expiry
4. Service extracts user_id, email, role from claims
5. Service checks role-based permissions
6. Service processes request if authorized

## Project Structure

```
ms-auth/
├── cmd/
│   └── server/
│       └── main.go              # Entry point, dependency injection
├── internal/
│   ├── client/
│   │   └── user_client.go       # HTTP client for User Management Service
│   ├── handler/
│   │   └── auth_handler.go      # HTTP handlers (Register, Login, RegisterSuperAdmin)
│   ├── jwt/
│   │   └── jwt.go               # JWT generation and validation
│   ├── middleware/
│   │   ├── auth.go              # JWT authentication middleware
│   │   └── super_admin.go       # Super admin secret validation
│   ├── model/
│   │   └── auth.go              # Request/Response models
│   ├── service/
│   │   └── auth_service.go      # Business logic
│   └── utils/
│       └── validation.go        # Custom validation error formatting
├── docs/                        # Swagger generated docs
├── .env                         # Environment variables (gitignored)
├── .env.example                 # Environment template
├── go.mod
├── go.sum
└── README.md
```

##  Dependencies

### Service Dependencies:
-  **ms-user-management** must be running on `USER_SERVICE_URL` (default: http://localhost:8081)
-  **ms-gateway** (optional but recommended for production)

### Configuration Requirements:
-  `JWT_SECRET` must be **identical** across ms-auth and ms-user-management
-  `INTERNAL_TOKEN` must be **identical** across all services
-  `SUPER_ADMIN_SECRET` must be kept secure (used only for initial setup)

### Go Dependencies:
```bash
go get github.com/gin-gonic/gin
go get github.com/golang-jwt/jwt/v5
go get github.com/joho/godotenv
go get github.com/go-playground/validator/v10
go get github.com/swaggo/gin-swagger
go get github.com/swaggo/files
```

## 🧪 Testing

### Quick Test Flow:

```bash
# 1. Start ms-user-management first
cd ../ms-user-management
go run cmd/server/main.go

# 2. Start ms-auth (in new terminal)
cd ms-auth
go run cmd/server/main.go

# 3. Create super admin
curl -X POST http://localhost:8080/auth/super \
  -H "Content-Type: application/json" \
  -H "X-Super-Admin-Secret: keykurahasiawlewlewleeaeaeaeaeaeaeaea" \
  -d '{"email":"superadmin@test.com","password":"SuperPass123!","name":"Super Admin"}'

# 4. Login as super admin
SUPERADMIN_TOKEN=$(curl -s -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"superadmin@test.com","password":"SuperPass123!"}' \
  | jq -r '.data.token')

# 5. Create admin user
curl -X POST http://localhost:8080/auth/register \
  -H "Authorization: Bearer $SUPERADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@test.com","password":"AdminPass123!","name":"Admin User","role":"admin"}'

# 6. Login as admin
ADMIN_TOKEN=$(curl -s -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@test.com","password":"AdminPass123!"}' \
  | jq -r '.data.token')

# 7. Admin creates customer
curl -X POST http://localhost:8080/auth/register \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"email":"customer@test.com","password":"Pass123!","name":"Customer One","role":"customer"}'
```

##  Security Notes

1. **JWT Token Security**:
   - Tokens include user_id, email, and role
   - Tokens expire after `JWT_EXPIRES_IN` (default: 24h)
   - Use HTTPS in production
   - Store tokens securely on client (httpOnly cookies recommended)

2. **Password Security**:
   - Passwords are hashed with bcrypt in User Management Service
   - Minimum 6 characters required
   - Never logged or exposed

3. **Internal Communication**:
   - Uses `X-Internal-Token` header
   - Not exposed via API Gateway
   - Token must match across services

4. **Super Admin**:
   - Requires `X-Super-Admin-Secret` header
   - Only for initial setup
   - Keep secret secure
   - Rotate secret after setup

5. **Production Checklist**:
   - [ ] Change all secrets (JWT_SECRET, INTERNAL_TOKEN, SUPER_ADMIN_SECRET)
   - [ ] Use environment-specific secrets
   - [ ] Enable HTTPS/TLS
   - [ ] Implement rate limiting
   - [ ] Add input sanitization
   - [ ] Enable CORS properly
   - [ ] Monitor for suspicious activity
   - [ ] Regular security audits

##  Documentation

- **Swagger UI**: http://localhost:8080/swagger/index.html
- **API Contract**: See `/docformd/API_CONTRACT_SPECIFICATION_V2.txt`
- **Architecture**: See project root for architecture diagrams

##  Troubleshooting

### "User Management Service unavailable"
**Solution**: Ensure ms-user-management is running on `USER_SERVICE_URL`

### "Invalid JWT secret"
**Solution**: Verify `JWT_SECRET` matches across ms-auth and ms-user-management

### "Invalid internal token"
**Solution**: Verify `INTERNAL_TOKEN` matches across all services

### "Cannot create super_admin via register"
**Solution**: Use `/auth/super` endpoint with `X-Super-Admin-Secret` header

### "Admin cannot create admin"
**Solution**: This is by design. Only super_admin can create admin accounts

## Team

Backend Team 

---

**Last Updated**: December 8, 2025  
**Version**: 2.0 (RBAC Edition)
