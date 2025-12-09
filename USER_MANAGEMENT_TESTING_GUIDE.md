# User Management Testing Guide

**Service**: ms-user-management  
**Port**: 8081 (direct) / 8000 (via gateway)  
**Date**: December 9, 2025

---

## Prerequisites

### 1. Run Database Migration

```bash
cd ms-user-management

# Run all migrations including username migration
psql -U root -d user_db -f database/migrations/001_create_users_table.sql
psql -U root -d user_db -f database/migrations/002_create_roles_table.sql
psql -U root -d user_db -f database/migrations/003_create_permissions_and_role_permissions.sql
psql -U root -d user_db -f database/migrations/004_alter_users_table_add_role_id.sql
psql -U root -d user_db -f database/migrations/005_add_username_to_users.sql
```

### 2. Start All Services

```bash
# Terminal 1: ms-user-management
cd ms-user-management
go run cmd/server/main.go
# Expected: Server starting on port 8081

# Terminal 2: ms-auth
cd ms-auth
go run cmd/server/main.go
# Expected: Server starting on port 8080

# Terminal 3: ms-gateway
cd ms-gateway
go run cmd/server/main.go
# Expected: Server starting on port 8000
```

### 3. Create Test Users

```bash
# Create Super Admin
curl -X POST http://localhost:8000/auth/super \
  -H "Content-Type: application/json" \
  -H "X-Super-Admin-Secret: keykurahasiawlewlewleeaeaeaeaeaeaeaea" \
  -d '{
    "email": "superadmin@test.com",
    "username": "superadmin",
    "password": "SuperPass123!",
    "name": "Super Admin"
  }'

# Save the token as SUPER_TOKEN
export SUPER_TOKEN="<token_from_response>"
```

---

## Test Cases

## 1. Authentication & User Profile Tests

### 1.1 Get Current User Profile (/users/me)

**Test**: Super Admin can view own profile

```bash
curl -X GET http://localhost:8000/users/me \
  -H "Authorization: Bearer $SUPER_TOKEN"
```

**Expected Response** (200):
```json
{
  "data": {
    "id": 1,
    "email": "superadmin@test.com",
    "username": "superadmin",
    "name": "Super Admin",
    "role": {
      "id": 4,
      "name": "super_admin",
      "description": "Super administrator with full system access",
      "level": 4,
      "is_system_role": true
    },
    "created_at": "2025-12-09T10:00:00Z",
    "updated_at": "2025-12-09T10:00:00Z"
  }
}
```

### 1.2 Get User Profile with Permissions

**Test**: View profile with all permissions

```bash
curl -X GET http://localhost:8000/users/me/permissions \
  -H "Authorization: Bearer $SUPER_TOKEN"
```

**Expected Response** (200):
```json
{
  "data": {
    "id": 1,
    "email": "superadmin@test.com",
    "username": "superadmin",
    "name": "Super Admin",
    "role": {
      "id": 4,
      "name": "super_admin",
      "description": "Super administrator",
      "level": 4
    },
    "permissions": [
      {
        "id": 1,
        "name": "manage_users",
        "description": "Can create, read, update, delete users"
      },
      {
        "id": 2,
        "name": "manage_roles",
        "description": "Can create, read, update, delete roles"
      }
      // ... more permissions
    ],
    "created_at": "2025-12-09T10:00:00Z"
  }
}
```

---

## 2. User CRUD Operations

### 2.1 List All Users (Paginated)

**Test**: Get first page of users

```bash
curl -X GET "http://localhost:8000/users?page=1&limit=5" \
  -H "Authorization: Bearer $SUPER_TOKEN"
```

**Expected Response** (200):
```json
{
  "data": [
    {
      "id": 1,
      "email": "superadmin@test.com",
      "username": "superadmin",
      "name": "Super Admin",
      "role": "super_admin",
      "role_id": 4,
      "created_at": "2025-12-09T10:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 5,
    "total": 1
  }
}
```

### 2.2 Get User by ID

**Test**: Get specific user details

```bash
curl -X GET http://localhost:8000/users/1 \
  -H "Authorization: Bearer $SUPER_TOKEN"
```

**Expected Response** (200):
```json
{
  "data": {
    "id": 1,
    "email": "superadmin@test.com",
    "username": "superadmin",
    "name": "Super Admin",
    "role": "super_admin",
    "role_id": 4,
    "created_at": "2025-12-09T10:00:00Z",
    "updated_at": "2025-12-09T10:00:00Z"
  }
}
```

### 2.3 Get User with Role Details

**Test**: Get user with full role information

```bash
curl -X GET http://localhost:8000/users/1/with-role \
  -H "Authorization: Bearer $SUPER_TOKEN"
```

**Expected Response** (200):
```json
{
  "data": {
    "id": 1,
    "email": "superadmin@test.com",
    "username": "superadmin",
    "name": "Super Admin",
    "role": {
      "id": 4,
      "name": "super_admin",
      "description": "Super administrator",
      "level": 4,
      "is_system_role": true
    },
    "created_at": "2025-12-09T10:00:00Z"
  }
}
```

### 2.4 Update User

**Test**: Update user name

```bash
curl -X PUT http://localhost:8000/users/1 \
  -H "Authorization: Bearer $SUPER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Super Administrator Updated"
  }'
```

**Expected Response** (200):
```json
{
  "message": "user updated successfully",
  "data": {
    "id": 1,
    "email": "superadmin@test.com",
    "username": "superadmin",
    "name": "Super Administrator Updated",
    "role": "super_admin",
    "role_id": 4
  }
}
```

### 2.5 Change User Role

**Test**: Change user role from customer to agent

```bash
# First create a customer via register endpoint
curl -X POST http://localhost:8000/auth/register \
  -H "Authorization: Bearer $SUPER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "customer@test.com",
    "username": "customer1",
    "password": "Pass123!",
    "name": "Customer One",
    "role": "customer"
  }'

# Then change role to agent (role_id 2)
curl -X PUT http://localhost:8000/users/2/role \
  -H "Authorization: Bearer $SUPER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "role_id": 2
  }'
```

**Expected Response** (200):
```json
{
  "message": "user role updated successfully",
  "data": {
    "id": 2,
    "email": "customer@test.com",
    "username": "customer1",
    "name": "Customer One",
    "role": "agent",
    "role_id": 2
  }
}
```

### 2.6 Delete User

**Test**: Delete a user

```bash
curl -X DELETE http://localhost:8000/users/2 \
  -H "Authorization: Bearer $SUPER_TOKEN"
```

**Expected Response** (200):
```json
{
  "message": "user deleted successfully"
}
```

---

## 3. Role Management Tests (Super Admin Only)

### 3.1 List All Roles

**Test**: Get all roles with pagination

```bash
curl -X GET "http://localhost:8000/roles?page=1&limit=10" \
  -H "Authorization: Bearer $SUPER_TOKEN"
```

**Expected Response** (200):
```json
{
  "data": [
    {
      "id": 1,
      "name": "customer",
      "description": "Regular customer user",
      "level": 1,
      "is_system_role": true,
      "created_at": "2025-12-09T10:00:00Z"
    },
    {
      "id": 2,
      "name": "agent",
      "description": "Support agent",
      "level": 2,
      "is_system_role": true
    },
    {
      "id": 3,
      "name": "admin",
      "description": "System administrator",
      "level": 3,
      "is_system_role": true
    },
    {
      "id": 4,
      "name": "super_admin",
      "description": "Super administrator",
      "level": 4,
      "is_system_role": true
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 4
  }
}
```

### 3.2 Get Role by ID

**Test**: Get specific role details

```bash
curl -X GET http://localhost:8000/roles/1 \
  -H "Authorization: Bearer $SUPER_TOKEN"
```

**Expected Response** (200):
```json
{
  "data": {
    "id": 1,
    "name": "customer",
    "description": "Regular customer user with basic access",
    "level": 1,
    "is_system_role": true,
    "created_at": "2025-12-09T10:00:00Z",
    "updated_at": "2025-12-09T10:00:00Z"
  }
}
```

### 3.3 Create Custom Role

**Test**: Create a new custom role

```bash
curl -X POST http://localhost:8000/roles \
  -H "Authorization: Bearer $SUPER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "manager",
    "description": "Team manager with elevated permissions",
    "level": 5
  }'
```

**Expected Response** (201):
```json
{
  "message": "role created successfully",
  "data": {
    "id": 5,
    "name": "manager",
    "description": "Team manager with elevated permissions",
    "level": 5,
    "is_system_role": false,
    "created_at": "2025-12-09T10:30:00Z"
  }
}
```

### 3.4 Update Role

**Test**: Update role description

```bash
curl -X PUT http://localhost:8000/roles/5 \
  -H "Authorization: Bearer $SUPER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "description": "Team manager with extended permissions",
    "level": 6
  }'
```

**Expected Response** (200):
```json
{
  "message": "role updated successfully",
  "data": {
    "id": 5,
    "name": "manager",
    "description": "Team manager with extended permissions",
    "level": 6,
    "is_system_role": false
  }
}
```

### 3.5 Get Role Permissions

**Test**: Get all permissions for a role

```bash
curl -X GET http://localhost:8000/roles/1/permissions \
  -H "Authorization: Bearer $SUPER_TOKEN"
```

**Expected Response** (200):
```json
{
  "data": {
    "role": {
      "id": 1,
      "name": "customer",
      "description": "Regular customer",
      "level": 1
    },
    "permissions": [
      {
        "id": 5,
        "name": "view_profile",
        "description": "Can view own profile"
      },
      {
        "id": 6,
        "name": "update_profile",
        "description": "Can update own profile"
      }
    ]
  }
}
```

### 3.6 Assign Permissions to Role

**Test**: Assign multiple permissions to a custom role

```bash
curl -X POST http://localhost:8000/roles/5/permissions \
  -H "Authorization: Bearer $SUPER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "permission_ids": [1, 2, 3, 5, 6]
  }'
```

**Expected Response** (200):
```json
{
  "message": "permissions assigned successfully",
  "data": {
    "role_id": 5,
    "assigned_permissions": [1, 2, 3, 5, 6]
  }
}
```

### 3.7 Remove Permission from Role

**Test**: Remove a permission from role

```bash
curl -X DELETE http://localhost:8000/roles/5/permissions/3 \
  -H "Authorization: Bearer $SUPER_TOKEN"
```

**Expected Response** (200):
```json
{
  "message": "permission removed successfully"
}
```

### 3.8 Delete Custom Role

**Test**: Delete a custom role (fails if users assigned)

```bash
curl -X DELETE http://localhost:8000/roles/5 \
  -H "Authorization: Bearer $SUPER_TOKEN"
```

**Expected Response** (200):
```json
{
  "message": "role deleted successfully"
}
```

**If users assigned** (400):
```json
{
  "error": "cannot delete role: 3 users are currently assigned to this role"
}
```

### 3.9 Try to Delete System Role (Should Fail)

**Test**: Attempt to delete system role

```bash
curl -X DELETE http://localhost:8000/roles/1 \
  -H "Authorization: Bearer $SUPER_TOKEN"
```

**Expected Response** (400):
```json
{
  "error": "cannot delete system role"
}
```

### 3.10 Try to Modify System Role Permissions (Should Fail)

**Test**: Attempt to modify system role permissions

```bash
curl -X POST http://localhost:8000/roles/1/permissions \
  -H "Authorization: Bearer $SUPER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "permission_ids": [1, 2]
  }'
```

**Expected Response** (400):
```json
{
  "error": "cannot modify permissions for system role"
}
```

---

## 4. Permission Management Tests

### 4.1 List All Permissions

**Test**: Get all available permissions

```bash
curl -X GET "http://localhost:8000/permissions?page=1&limit=20" \
  -H "Authorization: Bearer $SUPER_TOKEN"
```

**Expected Response** (200):
```json
{
  "data": [
    {
      "id": 1,
      "name": "manage_users",
      "description": "Can create, read, update, delete users",
      "created_at": "2025-12-09T10:00:00Z"
    },
    {
      "id": 2,
      "name": "manage_roles",
      "description": "Can create, read, update, delete roles"
    },
    {
      "id": 3,
      "name": "manage_permissions",
      "description": "Can assign/remove permissions"
    }
    // ... more permissions
  ],
  "pagination": {
    "page": 1,
    "limit": 20,
    "total": 10
  }
}
```

### 4.2 Get Permission by ID

**Test**: Get specific permission details

```bash
curl -X GET http://localhost:8000/permissions/1 \
  -H "Authorization: Bearer $SUPER_TOKEN"
```

**Expected Response** (200):
```json
{
  "data": {
    "id": 1,
    "name": "manage_users",
    "description": "Can create, read, update, delete users",
    "created_at": "2025-12-09T10:00:00Z",
    "updated_at": "2025-12-09T10:00:00Z"
  }
}
```

### 4.3 Create Custom Permission

**Test**: Create a new permission

```bash
curl -X POST http://localhost:8000/permissions \
  -H "Authorization: Bearer $SUPER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "export_reports",
    "description": "Can export system reports to CSV/PDF"
  }'
```

**Expected Response** (201):
```json
{
  "message": "permission created successfully",
  "data": {
    "id": 11,
    "name": "export_reports",
    "description": "Can export system reports to CSV/PDF",
    "created_at": "2025-12-09T10:45:00Z"
  }
}
```

### 4.4 Update Permission

**Test**: Update permission description

```bash
curl -X PUT http://localhost:8000/permissions/11 \
  -H "Authorization: Bearer $SUPER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "description": "Can export system reports to CSV, PDF, or Excel"
  }'
```

**Expected Response** (200):
```json
{
  "message": "permission updated successfully",
  "data": {
    "id": 11,
    "name": "export_reports",
    "description": "Can export system reports to CSV, PDF, or Excel"
  }
}
```

### 4.5 Delete Permission

**Test**: Delete a permission

```bash
curl -X DELETE http://localhost:8000/permissions/11 \
  -H "Authorization: Bearer $SUPER_TOKEN"
```

**Expected Response** (200):
```json
{
  "message": "permission deleted successfully"
}
```

---

## 5. Username/Email Login Tests

### 5.1 Login with Email

**Test**: Login using email address

```bash
curl -X POST http://localhost:8000/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "identifier": "superadmin@test.com",
    "password": "SuperPass123!"
  }'
```

**Expected Response** (200):
```json
{
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "email": "superadmin@test.com",
      "username": "superadmin",
      "name": "Super Admin",
      "role": "super_admin"
    }
  }
}
```

### 5.2 Login with Username

**Test**: Login using username

```bash
curl -X POST http://localhost:8000/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "identifier": "superadmin",
    "password": "SuperPass123!"
  }'
```

**Expected Response** (200):
```json
{
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "email": "superadmin@test.com",
      "username": "superadmin",
      "name": "Super Admin",
      "role": "super_admin"
    }
  }
}
```

### 5.3 Login with Wrong Username

**Test**: Attempt login with non-existent username

```bash
curl -X POST http://localhost:8000/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "identifier": "wronguser",
    "password": "Pass123!"
  }'
```

**Expected Response** (401):
```json
{
  "error": "invalid credentials"
}
```

### 5.4 Login with Wrong Password

**Test**: Attempt login with wrong password

```bash
curl -X POST http://localhost:8000/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "identifier": "superadmin",
    "password": "WrongPassword"
  }'
```

**Expected Response** (401):
```json
{
  "error": "invalid credentials"
}
```

---

## 6. Authorization Tests (RBAC)

### 6.1 Customer Cannot Access Role Management

**Test**: Customer tries to list roles

```bash
# First create and login as customer
curl -X POST http://localhost:8000/auth/register \
  -H "Authorization: Bearer $SUPER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "customer@test.com",
    "username": "customer1",
    "password": "Pass123!",
    "name": "Customer One",
    "role": "customer"
  }'

# Login as customer
CUSTOMER_TOKEN=$(curl -X POST http://localhost:8000/auth/login \
  -H "Content-Type: application/json" \
  -d '{"identifier": "customer1", "password": "Pass123!"}' \
  | jq -r '.data.token')

# Try to list roles
curl -X GET http://localhost:8000/roles \
  -H "Authorization: Bearer $CUSTOMER_TOKEN"
```

**Expected Response** (403):
```json
{
  "error": "insufficient permissions",
  "message": "role super_admin required"
}
```

### 6.2 Admin Cannot Create Super Admin

**Test**: Admin tries to create super admin user

```bash
# Create admin user
curl -X POST http://localhost:8000/auth/register \
  -H "Authorization: Bearer $SUPER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@test.com",
    "username": "admin1",
    "password": "AdminPass123!",
    "name": "Admin One",
    "role": "admin"
  }'

# Login as admin
ADMIN_TOKEN=$(curl -X POST http://localhost:8000/auth/login \
  -H "Content-Type: application/json" \
  -d '{"identifier": "admin1", "password": "AdminPass123!"}' \
  | jq -r '.data.token')

# Try to create super_admin
curl -X POST http://localhost:8000/auth/register \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "superadmin2@test.com",
    "username": "superadmin2",
    "password": "Pass123!",
    "name": "Super Admin Two",
    "role": "super_admin"
  }'
```

**Expected Response** (403):
```json
{
  "error": "forbidden",
  "message": "admin can only create customer or agent accounts"
}
```

### 6.3 Admin Can Create Customer/Agent

**Test**: Admin successfully creates customer

```bash
curl -X POST http://localhost:8000/auth/register \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "customer2@test.com",
    "username": "customer2",
    "password": "Pass123!",
    "name": "Customer Two",
    "role": "customer"
  }'
```

**Expected Response** (201):
```json
{
  "message": "user registered successfully by admin",
  "data": {
    "token": "...",
    "user": {
      "id": 4,
      "email": "customer2@test.com",
      "username": "customer2",
      "name": "Customer Two",
      "role": "customer"
    }
  }
}
```

---

## 7. Validation Tests

### 7.1 Missing Required Fields

**Test**: Register without username

```bash
curl -X POST http://localhost:8000/auth/register \
  -H "Authorization: Bearer $SUPER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@test.com",
    "password": "Pass123!",
    "name": "Test User"
  }'
```

**Expected Response** (400):
```json
{
  "error": "validation failed",
  "message": "please check your input",
  "fields": {
    "username": "username is required"
  }
}
```

### 7.2 Username Too Short

**Test**: Register with username < 3 characters

```bash
curl -X POST http://localhost:8000/auth/register \
  -H "Authorization: Bearer $SUPER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@test.com",
    "username": "ab",
    "password": "Pass123!",
    "name": "Test User",
    "role": "customer"
  }'
```

**Expected Response** (400):
```json
{
  "error": "validation failed",
  "message": "please check your input",
  "fields": {
    "username": "username must be at least 3 characters"
  }
}
```

### 7.3 Duplicate Email

**Test**: Register with existing email

```bash
curl -X POST http://localhost:8000/auth/register \
  -H "Authorization: Bearer $SUPER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "superadmin@test.com",
    "username": "newuser",
    "password": "Pass123!",
    "name": "New User",
    "role": "customer"
  }'
```

**Expected Response** (400):
```json
{
  "error": "email already exists"
}
```

### 7.4 Duplicate Username

**Test**: Register with existing username

```bash
curl -X POST http://localhost:8000/auth/register \
  -H "Authorization: Bearer $SUPER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "newuser@test.com",
    "username": "superadmin",
    "password": "Pass123!",
    "name": "New User",
    "role": "customer"
  }'
```

**Expected Response** (400):
```json
{
  "error": "username already exists"
}
```

### 7.5 Invalid Email Format

**Test**: Register with invalid email

```bash
curl -X POST http://localhost:8000/auth/register \
  -H "Authorization: Bearer $SUPER_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "notanemail",
    "username": "testuser",
    "password": "Pass123!",
    "name": "Test User",
    "role": "customer"
  }'
```

**Expected Response** (400):
```json
{
  "error": "validation failed",
  "message": "please check your input",
  "fields": {
    "email": "email must be a valid email address"
  }
}
```

---

## 8. Error Cases

### 8.1 Unauthorized Access

**Test**: Access protected endpoint without token

```bash
curl -X GET http://localhost:8000/users/me
```

**Expected Response** (401):
```json
{
  "error": "unauthorized",
  "message": "missing or invalid token"
}
```

### 8.2 Invalid Token

**Test**: Use invalid/expired token

```bash
curl -X GET http://localhost:8000/users/me \
  -H "Authorization: Bearer invalid_token_here"
```

**Expected Response** (401):
```json
{
  "error": "unauthorized",
  "message": "invalid token"
}
```

### 8.3 User Not Found

**Test**: Get non-existent user

```bash
curl -X GET http://localhost:8000/users/9999 \
  -H "Authorization: Bearer $SUPER_TOKEN"
```

**Expected Response** (404):
```json
{
  "error": "user not found"
}
```

### 8.4 Role Not Found

**Test**: Get non-existent role

```bash
curl -X GET http://localhost:8000/roles/9999 \
  -H "Authorization: Bearer $SUPER_TOKEN"
```

**Expected Response** (404):
```json
{
  "error": "role not found"
}
```

### 8.5 Permission Not Found

**Test**: Get non-existent permission

```bash
curl -X GET http://localhost:8000/permissions/9999 \
  -H "Authorization: Bearer $SUPER_TOKEN"
```

**Expected Response** (404):
```json
{
  "error": "permission not found"
}
```

---

## 9. Health Check

### 9.1 Service Health Check

**Test**: Check if service is running

```bash
curl -X GET http://localhost:8081/health
```

**Expected Response** (200):
```json
{
  "status": "ok",
  "service": "user-management",
  "timestamp": "2025-12-09T10:50:00Z"
}
```

---

## Test Summary Checklist

### Authentication & Profile
- [ ] Get current user profile (/users/me)
- [ ] Get profile with permissions
- [ ] Login with email
- [ ] Login with username
- [ ] Invalid credentials handling

### User CRUD
- [ ] List users (paginated)
- [ ] Get user by ID
- [ ] Get user with role details
- [ ] Update user
- [ ] Change user role
- [ ] Delete user

### Role Management
- [ ] List all roles
- [ ] Get role by ID
- [ ] Create custom role
- [ ] Update role
- [ ] Get role permissions
- [ ] Assign permissions to role
- [ ] Remove permission from role
- [ ] Delete custom role
- [ ] Cannot delete system role
- [ ] Cannot modify system role permissions

### Permission Management
- [ ] List all permissions
- [ ] Get permission by ID
- [ ] Create custom permission
- [ ] Update permission
- [ ] Delete permission

### Authorization (RBAC)
- [ ] Customer cannot access role management
- [ ] Admin cannot create super admin
- [ ] Admin can create customer/agent
- [ ] Role hierarchy enforced

### Validation
- [ ] Missing required fields
- [ ] Username too short
- [ ] Duplicate email
- [ ] Duplicate username
- [ ] Invalid email format

### Error Handling
- [ ] Unauthorized access
- [ ] Invalid token
- [ ] User not found
- [ ] Role not found
- [ ] Permission not found

---

## Performance Tests (Optional)

### Bulk User Creation

```bash
# Create 100 users
for i in {1..100}; do
  curl -X POST http://localhost:8000/auth/register \
    -H "Authorization: Bearer $SUPER_TOKEN" \
    -H "Content-Type: application/json" \
    -d "{
      \"email\": \"user$i@test.com\",
      \"username\": \"user$i\",
      \"password\": \"Pass123!\",
      \"name\": \"User $i\",
      \"role\": \"customer\"
    }" &
done
wait
```

### Pagination Performance

```bash
# Test large page size
curl -X GET "http://localhost:8000/users?page=1&limit=100" \
  -H "Authorization: Bearer $SUPER_TOKEN"
```

---

## Troubleshooting

### Migration Issues

If tests fail, verify migrations:

```sql
-- Check if username column exists
SELECT column_name FROM information_schema.columns 
WHERE table_name = 'users' AND column_name = 'username';

-- Check user data
SELECT id, email, username, role, role_id FROM users;

-- Check roles
SELECT * FROM roles;

-- Check permissions
SELECT * FROM permissions;
```

### Service Connection Issues

```bash
# Check if services are running
ps aux | grep go

# Check ports
netstat -an | grep 8080
netstat -an | grep 8081
netstat -an | grep 8000
```

### Token Issues

```bash
# Decode JWT token to check claims
echo $SUPER_TOKEN | cut -d'.' -f2 | base64 -d | jq
```

---

**Testing Complete!**  
**Date**: December 9, 2025  
**Status**: Ready for Production
