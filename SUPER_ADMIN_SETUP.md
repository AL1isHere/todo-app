# Super Admin Registration - Security Documentation

## Overview

The **Super Admin Registration** endpoint is a highly secure endpoint designed for creating super administrator accounts. This endpoint is protected by an additional security layer using a **secret header** to prevent unauthorized access.

---

## 🔒 Security Architecture

```mermaid
sequenceDiagram
    participant Admin as System Administrator<br/>(Trusted Person)
    participant Gateway as ms-gateway<br/>:8000
    participant Auth as ms-auth<br/>:8080
    participant User as ms-user-management<br/>:8081
    participant DB as user_db<br/>(PostgreSQL)
    
    Note over Admin,DB: === SUPER ADMIN REGISTRATION (Secure) ===
    
    Admin->>Gateway: POST /auth/super<br/>Header: X-Super-Admin-Secret: <secret><br/>{email, password, name}
    
    Gateway->>Auth: Forward request
    
    Auth->>Auth: ① SuperAdminAuth() Middleware<br/>Check X-Super-Admin-Secret header
    
    alt Missing Secret Header
        Auth-->>Gateway: 401 Unauthorized<br/>"super admin secret required"
        Gateway-->>Admin: 401 Unauthorized
    else Invalid Secret
        Auth-->>Gateway: 401 Unauthorized<br/>"invalid super admin secret"
        Gateway-->>Admin: 401 Unauthorized
    else Valid Secret
        Auth->>Auth: ② Validate input (Gin Binding)
        Auth->>Auth: Force role = "super_admin"
        
        Auth->>User: POST /internal/users<br/>Header: X-Internal-Token<br/>{email, password, name, role: "super_admin"}
        
        User->>User: Check Internal Token
        User->>User: Hash password (bcrypt)
        User->>DB: INSERT INTO users<br/>(role='super_admin')
        DB-->>User: Created
        User-->>Auth: User data
        
        Auth->>Auth: Generate JWT Token<br/>Claims: {id, email}
        Auth-->>Gateway: 201 Created<br/>{token, user}
        Gateway-->>Admin: Super Admin created successfully
    end
```

---

## 📋 Endpoint Details

### **POST /auth/super**

**Description**: Create a new super administrator account

**Protected By**:
1. ✅ **X-Super-Admin-Secret** header (First layer)
2. ✅ **X-Internal-Token** (Second layer - ms-auth → ms-user)

**Headers**:
```
X-Super-Admin-Secret: super-secret-create-admin-token-change-in-production
Content-Type: application/json
```

**Request Body**:
```json
{
  "email": "superadmin@company.com",
  "password": "SecurePassword123!",
  "name": "Super Administrator"
}
```

**Success Response (201 Created)**:
```json
{
  "message": "super admin registered successfully",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "email": "superadmin@company.com",
      "name": "Super Administrator",
      "role": "super_admin",
      "created_at": "2025-12-04T13:00:00Z",
      "updated_at": "2025-12-04T13:00:00Z"
    }
  }
}
```

**Error Responses**:

**401 Unauthorized - Missing Secret**:
```json
{
  "error": "super admin secret required",
  "message": "X-Super-Admin-Secret header is missing"
}
```

**401 Unauthorized - Invalid Secret**:
```json
{
  "error": "invalid super admin secret",
  "message": "X-Super-Admin-Secret header is invalid"
}
```

**400 Bad Request - Invalid Input**:
```json
{
  "error": "Key: 'RegisterRequest.Email' Error:Field validation for 'Email' failed on the 'required' tag"
}
```

**500 Internal Server Error**:
```json
{
  "error": "email already exists"
}
```

---

## 🔐 Environment Configuration

### ms-auth/.env
```env
APP_PORT=8080
JWT_SECRET=Q9vM0sLh1gU2JxE7cWb4TnR9pZk6YfD3hVt8NrQ2sFm5GxP0aKd7LjB1qHs9WcX
JWT_EXPIRES_IN=24h
INTERNAL_TOKEN=internal-secret-token-change-this
USER_SERVICE_URL=http://localhost:8081
SUPER_ADMIN_SECRET=super-secret-create-admin-token-change-in-production
```

⚠️ **CRITICAL SECURITY NOTES**:
1. **NEVER commit** `.env` to Git
2. **Change default secret** in production
3. **Use strong random tokens** (minimum 32 characters)
4. **Store securely** in environment variables or secrets manager

---

## 🛠️ Generate Secure Secret Token

### Using OpenSSL (Recommended)
```bash
# Generate 32-byte random token (64 hex characters)
openssl rand -hex 32
# Output: a7b8c9d0e1f2g3h4i5j6k7l8m9n0o1p2q3r4s5t6u7v8w9x0y1z2a3b4c5d6e7f8

# Use this as SUPER_ADMIN_SECRET
```

### Using Node.js
```bash
node -e "console.log(require('crypto').randomBytes(32).toString('hex'))"
```

### Using Python
```bash
python -c "import secrets; print(secrets.token_hex(32))"
```

---

## 📝 Usage Examples

### Using cURL

```bash
# Create first super admin
curl -X POST http://localhost:8080/auth/super \
  -H "Content-Type: application/json" \
  -H "X-Super-Admin-Secret: super-secret-create-admin-token-change-in-production" \
  -d '{
    "email": "admin@company.com",
    "password": "SecurePass123!",
    "name": "System Administrator"
  }'
```

### Using Postman

1. **Method**: POST
2. **URL**: `http://localhost:8080/auth/super`
3. **Headers**:
   - `Content-Type`: `application/json`
   - `X-Super-Admin-Secret`: `super-secret-create-admin-token-change-in-production`
4. **Body** (raw JSON):
   ```json
   {
     "email": "admin@company.com",
     "password": "SecurePass123!",
     "name": "System Administrator"
   }
   ```

### Using HTTPie

```bash
http POST http://localhost:8080/auth/super \
  X-Super-Admin-Secret:super-secret-create-admin-token-change-in-production \
  email=admin@company.com \
  password=SecurePass123! \
  name="System Administrator"
```

---

## 🔍 Security Comparison

### Regular Registration (`/auth/register`)
```
Client → Gateway → ms-auth → ms-user-management
                      ↓              ↓
              Block super_admin   Force allowed roles only
              Allowed: customer, agent, admin
              Anyone can register
```

**Security Enforcement**:
```go
// In auth_service.go Register()
if role == "super_admin" {
    return error: "cannot create super_admin via public registration"
}

// Only allow: customer, agent, admin
allowedRoles := map[string]bool{
    "customer": true,
    "agent":    true,
    "admin":    true,
}
```

### Super Admin Registration (`/auth/super`)
```
Trusted Admin → Gateway → ms-auth (check secret) → ms-user-management
                             ↓                            ↓
                    Verify X-Super-Admin-Secret    Force role = "super_admin"
                    Only with secret key           Only from ms-auth
```

**Security Enforcement**:
```go
// In auth_handler.go RegisterSuperAdmin()
middleware.SuperAdminAuth(superAdminSecret) // Check header

// In auth_service.go RegisterSuperAdmin()
Role: "super_admin" // Force super_admin (hardcoded)
```

---

## 🎯 When to Use This Endpoint

### ✅ Use Cases:
1. **Initial System Setup** - Create the first super admin
2. **Disaster Recovery** - Recreate super admin if all access is lost
3. **Adding New Super Admins** - When authorized by C-level management
4. **Migration** - When migrating from another system

### ❌ DO NOT Use For:
1. Regular user creation (use `/auth/register`)
2. Admin creation (use super admin's user management endpoints)
3. Agent creation (use admin's user management endpoints)
4. Testing (create test super admin once, reuse it)

---

## 🛡️ Security Best Practices

### 1. Secret Token Management

**Development**:
```env
SUPER_ADMIN_SECRET=super-secret-create-admin-token-change-in-production
```

**Production** (AWS Secrets Manager):
```bash
aws secretsmanager create-secret \
  --name prod/ticketing/super-admin-secret \
  --secret-string "$(openssl rand -hex 32)"
```

**Production** (Docker Secrets):
```yaml
services:
  ms-auth:
    secrets:
      - super_admin_secret
    environment:
      SUPER_ADMIN_SECRET_FILE: /run/secrets/super_admin_secret

secrets:
  super_admin_secret:
    external: true
```

### 2. Access Control

- ✅ **Limit access** to secret token to CTO/DevOps lead only
- ✅ **Rotate secret** every 90 days in production
- ✅ **Audit logs** for all super admin creations
- ✅ **2FA required** for super admin accounts (future enhancement)
- ✅ **IP whitelist** for super admin creation (future enhancement)

### 3. Monitoring & Alerts

```bash
# Alert on super admin creation
LOG: "Super admin created: email=admin@company.com, ip=203.0.113.1, timestamp=2025-12-04T13:00:00Z"

# Monitor failed attempts
LOG: "Failed super admin creation attempt: ip=203.0.113.5, reason=invalid_secret"
```

---

## 🧪 Testing

### Test Case 1: Create Super Admin (Valid Secret)
```bash
curl -X POST http://localhost:8080/auth/super \
  -H "X-Super-Admin-Secret: super-secret-create-admin-token-change-in-production" \
  -H "Content-Type: application/json" \
  -d '{"email":"test@admin.com","password":"Pass123!","name":"Test Admin"}'

# Expected: 201 Created
# Response: {"message":"super admin registered successfully", "data":{...}}
```

### Test Case 2: Missing Secret Header
```bash
curl -X POST http://localhost:8080/auth/super \
  -H "Content-Type: application/json" \
  -d '{"email":"test@admin.com","password":"Pass123!","name":"Test Admin"}'

# Expected: 401 Unauthorized
# Response: {"error":"super admin secret required"}
```

### Test Case 3: Invalid Secret
```bash
curl -X POST http://localhost:8080/auth/super \
  -H "X-Super-Admin-Secret: wrong-secret" \
  -H "Content-Type: application/json" \
  -d '{"email":"test@admin.com","password":"Pass123!","name":"Test Admin"}'

# Expected: 401 Unauthorized
# Response: {"error":"invalid super admin secret"}
```

### Test Case 4: Duplicate Email
```bash
# Create first super admin
curl -X POST http://localhost:8080/auth/super \
  -H "X-Super-Admin-Secret: super-secret-create-admin-token-change-in-production" \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@test.com","password":"Pass123!","name":"Admin 1"}'

# Try to create with same email
curl -X POST http://localhost:8080/auth/super \
  -H "X-Super-Admin-Secret: super-secret-create-admin-token-change-in-production" \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@test.com","password":"Pass123!","name":"Admin 2"}'

# Expected: 500 Internal Server Error
# Response: {"error":"email already exists"}
```

### Test Case 5: Attempt to Create Super Admin via Regular Registration (BLOCKED)
```bash
# Try to create super_admin via /auth/register (should FAIL)
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email":"hacker@evil.com",
    "password":"Pass123!",
    "name":"Hacker",
    "role":"super_admin"
  }'

# Expected: 403 Forbidden
# Response: {
#   "error": "cannot create super_admin via public registration, use /auth/super endpoint",
#   "message": "super_admin role can only be created via /auth/super endpoint with X-Super-Admin-Secret header"
# }
```

### Test Case 6: Regular Registration with Allowed Roles (SUCCESS)
```bash
# Customer (default)
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"customer@test.com","password":"Pass123!","name":"Customer User"}'
# Expected: 201 Created (role: customer)

# Agent
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"agent@test.com","password":"Pass123!","name":"Agent User","role":"agent"}'
# Expected: 201 Created (role: agent)

# Admin
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@test.com","password":"Pass123!","name":"Admin User","role":"admin"}'
# Expected: 201 Created (role: admin)
```

---

## 📊 Implementation Summary

### Files Modified/Created:

1. **ms-auth/.env**
   - Added: `SUPER_ADMIN_SECRET`

2. **ms-auth/internal/middleware/super_admin.go** (NEW)
   - `SuperAdminAuth()` middleware
   - Validates `X-Super-Admin-Secret` header

3. **ms-auth/internal/handler/auth_handler.go**
   - Added: `RegisterSuperAdmin()` handler
   - Updated: Constructor to accept `superAdminSecret`
   - Updated: `Register()` handler to return 403 for super_admin attempts

4. **ms-auth/internal/service/auth_service.go**
   - Added: `RegisterSuperAdmin()` method (forces role to `super_admin`)
   - Updated: `Register()` method with security checks:
     - ✅ Block `super_admin` role explicitly
     - ✅ Only allow: `customer`, `agent`, `admin`
     - ✅ Default to `customer` for invalid roles

5. **ms-auth/cmd/server/main.go**
   - Load `SUPER_ADMIN_SECRET` from env
   - Pass to `AuthHandler`

### Route Registration:
```go
auth.POST("/super", middleware.SuperAdminAuth(superAdminSecret), handler.RegisterSuperAdmin)
```

---

## 🚀 Deployment Checklist

### Before Production:

- [ ] Generate secure random token (32+ bytes)
- [ ] Store in secrets manager (AWS/Azure/GCP)
- [ ] Update production .env (never commit!)
- [ ] Test endpoint with valid secret
- [ ] Test endpoint with invalid secret
- [ ] Document who has access to secret
- [ ] Set up monitoring/alerting
- [ ] Create audit log for super admin actions
- [ ] Establish secret rotation policy (90 days)
- [ ] Create disaster recovery procedure

### Initial Setup:

```bash
# 1. Generate production secret
SUPER_SECRET=$(openssl rand -hex 32)

# 2. Set in production environment
export SUPER_ADMIN_SECRET=$SUPER_SECRET

# 3. Create first super admin
curl -X POST https://api.company.com/auth/super \
  -H "X-Super-Admin-Secret: $SUPER_SECRET" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "cto@company.com",
    "password": "VerySecurePassword123!@#",
    "name": "CTO Name"
  }'

# 4. Verify login
curl -X POST https://api.company.com/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "cto@company.com",
    "password": "VerySecurePassword123!@#"
  }'

# 5. SECURELY STORE the secret token in password manager
```

---

## 🔗 Related Documentation

- [Main Architecture](./MICROSERVICES_AUTH_ARCHITECTURE.md)
- [RBAC Documentation](./RBAC_FLOW_DOCUMENTATION.md)
- [Swagger Setup](./SWAGGER_SETUP.md)

---

## 📞 Emergency Access

If all super admin accounts are lost:

1. Access production server with SSH
2. Retrieve `SUPER_ADMIN_SECRET` from environment
3. Use `/auth/super` endpoint to create new super admin
4. Immediately change all secrets and rotate tokens
5. Investigate how access was lost
6. Update security procedures

---

**Document Version**: 1.0  
**Last Updated**: December 4, 2025  
**Security Level**: CRITICAL  
**Access**: CTO, Lead DevOps Engineer Only
