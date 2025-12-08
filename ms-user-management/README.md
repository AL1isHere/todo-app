# ms-user-management - User Management Service

**Version**: 2.0 (RBAC Edition)  
**Port**: 8081  
**Purpose**: User management and RBAC (Role-Based Access Control) microservice

## Overview

User Management Service menangani semua operasi terkait user data, role management, permission management, dan RBAC enforcement. Service ini menggunakan PostgreSQL sebagai database dan berkomunikasi dengan ms-auth untuk authentication.

## Features

- **User Management**:
  - Create, Read, Update, Delete users
  - Password hashing with bcrypt
  - User profile management
  - Change user role (Super Admin only)
  
- **Role-Based Access Control (RBAC)**:
  - System roles: `customer`, `agent`, `admin`, `super_admin`
  - Custom role creation
  - Role hierarchy with levels (1-10)
  - Role CRUD operations
  - Permission assignment to roles
  
- **Permission Management**:
  - Permission CRUD operations
  - Action-based permissions (view, create, update, delete)
  - Resource-based permissions (users, tickets, roles, permissions)
  - Permission search and filtering
  
- **Middleware**:
  - JWT authentication
  - Role-based authorization
  - Permission-based authorization
  - Internal token validation
  
- **Database**:
  - PostgreSQL with GORM
  - Automated migrations
  - Foreign key constraints
  - Indexes for performance

## Setup

```bash
cd ms-user-management
cp .env.example .env
# Edit .env with your configuration
```

### Environment Variables

| Key | Description | Example | Required |
| --- | --- | --- | --- |
| `APP_PORT` | HTTP server port | `8081` | Yes |
| `DATABASE_URL` | PostgreSQL connection string | `postgres://user:pass@localhost:5432/user_db?sslmode=disable` | Yes |
| `JWT_SECRET` | JWT secret key (must match Auth service) | `Q9vM0sLh1gU2JxE7c...` | Yes |
| `INTERNAL_TOKEN` | Token for internal service calls | `internal-secret-token` | Yes |

### .env Example

```env
APP_PORT=8081
DATABASE_URL=postgres://root:damar@localhost:5432/user_db?sslmode=disable
JWT_SECRET=Q9vM0sLh1gU2JxE7cWb4TnR9pZk6YfD3hVt8NrQ2sFm5GxP0aKd7LjB1qHs9WcX
INTERNAL_TOKEN=internal-secret-token-change-this
```

**Important**: 
- `JWT_SECRET` must be identical across ms-auth and ms-user-management
- `INTERNAL_TOKEN` must be identical across all services
- Change all secrets in production

### Database Setup

```bash
# Create PostgreSQL database
createdb user_db

# Run migrations (automatic on startup)
go run cmd/server/main.go
```

### Database Migrations

Migrations are located in `database/migrations/`:
- `001_create_roles_table.sql` - System roles (customer, agent, admin, super_admin)
- `002_create_permissions_table.sql` - Default permissions
- `003_create_role_permissions_table.sql` - Role-permission assignments
- `004_alter_users_table_add_role_id.sql` - Add role_id foreign key to users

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

### User Endpoints (require JWT)

| Method | Path | Description | Auth | Allowed Roles |
| --- | --- | --- | --- | --- |
| `GET` | `/users/me` | Get own profile | JWT | All authenticated users |
| `GET` | `/users/me/permissions` | Get own permissions | JWT | All authenticated users |
| `GET` | `/users/:id` | Get user by ID | JWT | Admin, Super Admin |
| `PUT` | `/users/:id` | Update user | JWT | Admin, Super Admin |
| `DELETE` | `/users/:id` | Delete user | JWT | Super Admin only |
| `GET` | `/users/:id/permissions` | Get user permissions | JWT | Admin, Super Admin |
| `PATCH` | `/users/:id/role` | Change user role | JWT | Super Admin only |

### Role Endpoints (require JWT)

| Method | Path | Description | Auth | Allowed Roles |
| --- | --- | --- | --- | --- |
| `GET` | `/roles` | List all roles | JWT | Admin, Super Admin |
| `GET` | `/roles/:id` | Get role by ID | JWT | Admin, Super Admin |
| `POST` | `/roles` | Create new role | JWT | Super Admin only |
| `PUT` | `/roles/:id` | Update role | JWT | Super Admin only |
| `DELETE` | `/roles/:id` | Delete role | JWT | Super Admin only |
| `GET` | `/roles/:id/permissions` | Get role permissions | JWT | Admin, Super Admin |
| `POST` | `/roles/:id/permissions` | Assign permissions to role | JWT | Super Admin only |
| `DELETE` | `/roles/:id/permissions` | Remove permissions from role | JWT | Super Admin only |

### Permission Endpoints (require JWT)

| Method | Path | Description | Auth | Allowed Roles |
| --- | --- | --- | --- | --- |
| `GET` | `/permissions` | List all permissions | JWT | Admin, Super Admin |
| `GET` | `/permissions/:id` | Get permission by ID | JWT | Admin, Super Admin |
| `POST` | `/permissions` | Create new permission | JWT | Super Admin only |
| `PUT` | `/permissions/:id` | Update permission | JWT | Super Admin only |
| `DELETE` | `/permissions/:id` | Delete permission | JWT | Super Admin only |

### Health Check

| Method | Path | Description | Auth |
| --- | --- | --- | --- |
| `GET` | `/health` | Health check | None |

## API Examples

### 1. Get My Profile

```bash
curl -X GET http://localhost:8081/users/me \
  -H "Authorization: Bearer $TOKEN"
```

**Success Response (200)**:
```json
{
  "data": {
    "id": 5,
    "email": "customer@test.com",
    "name": "Customer One",
    "role": {
      "id": 1,
      "name": "customer",
      "description": "Regular customer user with basic access",
      "level": 1,
      "is_system_role": true
    },
    "created_at": "2025-12-08T10:00:00Z",
    "updated_at": "2025-12-08T10:00:00Z"
  }
}
```

### 2. Get My Permissions

```bash
curl -X GET http://localhost:8081/users/me/permissions \
  -H "Authorization: Bearer $TOKEN"
```

**Success Response (200)**:
```json
{
  "data": {
    "user_id": 5,
    "role": "customer",
    "permissions": [
      {
        "id": 1,
        "name": "view_tickets",
        "action": "view",
        "resource": "tickets",
        "description": "View tickets"
      },
      {
        "id": 2,
        "name": "create_tickets",
        "action": "create",
        "resource": "tickets",
        "description": "Create new tickets"
      }
    ]
  }
}
```

### 3. List All Roles (Admin/Super Admin)

```bash
curl -X GET http://localhost:8081/roles \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

**Success Response (200)**:
```json
{
  "data": [
    {
      "id": 1,
      "name": "customer",
      "description": "Regular customer user with basic access",
      "level": 1,
      "is_system_role": true,
      "created_at": "2025-12-08T10:00:00Z",
      "updated_at": "2025-12-08T10:00:00Z"
    },
    {
      "id": 2,
      "name": "agent",
      "description": "Support agent with ticket management access",
      "level": 2,
      "is_system_role": true,
      "created_at": "2025-12-08T10:00:00Z",
      "updated_at": "2025-12-08T10:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 4
  }
}
```

### 4. Create Custom Role (Super Admin Only)

```bash
curl -X POST http://localhost:8081/roles \
  -H "Authorization: Bearer $SUPERADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "manager",
    "description": "Team manager with special permissions",
    "level": 6
  }'
```

**Success Response (201)**:
```json
{
  "message": "role created successfully",
  "data": {
    "id": 5,
    "name": "manager",
    "description": "Team manager with special permissions",
    "level": 6,
    "is_system_role": false,
    "created_at": "2025-12-08T14:55:00Z",
    "updated_at": "2025-12-08T14:55:00Z"
  }
}
```

### 5. Assign Permissions to Role (Super Admin Only)

```bash
curl -X POST http://localhost:8081/roles/5/permissions \
  -H "Authorization: Bearer $SUPERADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "permission_ids": [1, 2, 3, 5, 7, 8, 9]
  }'
```

**Success Response (200)**:
```json
{
  "message": "permissions assigned successfully",
  "data": {
    "role_id": 5,
    "assigned_permissions": [1, 2, 3, 5, 7, 8, 9]
  }
}
```

### 6. Change User Role (Super Admin Only)

```bash
curl -X PATCH http://localhost:8081/users/10/role \
  -H "Authorization: Bearer $SUPERADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "role_id": 5
  }'
```

**Success Response (200)**:
```json
{
  "message": "user role changed successfully",
  "data": {
    "id": 10,
    "email": "user@test.com",
    "name": "User Name",
    "role_id": 5,
    "role": "manager",
    "updated_at": "2025-12-08T15:00:00Z"
  }
}
```

### 7. List Permissions with Filters

```bash
# Filter by action
curl -X GET "http://localhost:8081/permissions?action=view" \
  -H "Authorization: Bearer $ADMIN_TOKEN"

# Filter by resource
curl -X GET "http://localhost:8081/permissions?resource=tickets" \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

## Architecture

```
┌──────────┐
│  Client  │
└─────┬────┘
      │
      │ 1. Request with JWT
      ▼
┌─────────────────┐
│   ms-gateway    │ (Port 8000)
│  (API Gateway)  │
└────────┬────────┘
         │
         │ 2. Route /users/*, /roles/*, /permissions/*
         ▼
┌─────────────────────┐        3. Internal Call        ┌─────────────────┐
│ ms-user-management  │◄──────(X-Internal-Token)───────│    ms-auth      │
│    (Port 8081)      │                                 │  (Port 8080)    │
└──────────┬──────────┘                                 └─────────────────┘
           │
           │ 4. Database Operations
           ▼
     ┌──────────┐
     │PostgreSQL│
     │          │
     │ - users  │
     │ - roles  │
     │ - perms  │
     └──────────┘
```

## Database Schema

### users table
```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    role_id INT NOT NULL,
    role VARCHAR(50) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE RESTRICT
);
```

### roles table
```sql
CREATE TABLE roles (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL,
    description TEXT,
    level INT NOT NULL,
    is_system_role BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### permissions table
```sql
CREATE TABLE permissions (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL,
    action VARCHAR(50) NOT NULL,
    resource VARCHAR(50) NOT NULL,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### role_permissions table
```sql
CREATE TABLE role_permissions (
    id SERIAL PRIMARY KEY,
    role_id INT NOT NULL,
    permission_id INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE,
    FOREIGN KEY (permission_id) REFERENCES permissions(id) ON DELETE CASCADE,
    UNIQUE(role_id, permission_id)
);
```

## Project Structure

```
ms-user-management/
├── cmd/
│   └── server/
│       └── main.go                  # Entry point, dependency injection
├── database/
│   └── migrations/
│       ├── 001_create_roles_table.sql
│       ├── 002_create_permissions_table.sql
│       ├── 003_create_role_permissions_table.sql
│       └── 004_alter_users_table_add_role_id.sql
├── internal/
│   ├── handler/
│   │   ├── user_handler.go          # User endpoints
│   │   ├── role_handler.go          # Role endpoints
│   │   └── permission_handler.go    # Permission endpoints
│   ├── middleware/
│   │   ├── auth.go                  # JWT authentication
│   │   └── rbac.go                  # Role-based authorization
│   ├── model/
│   │   ├── user.go                  # User models
│   │   ├── role.go                  # Role models
│   │   └── permission.go            # Permission models
│   ├── repository/
│   │   ├── user_repository.go       # User database operations
│   │   ├── role_repository.go       # Role database operations
│   │   └── permission_repository.go # Permission database operations
│   └── service/
│       ├── user_service.go          # User business logic
│       ├── role_service.go          # Role business logic
│       └── permission_service.go    # Permission business logic
├── .env                             # Environment variables (gitignored)
├── .env.example                     # Environment template
├── go.mod
├── go.sum
└── README.md
```

## Role Hierarchy

| Role | Level | Description | Can Create |
| --- | --- | --- | --- |
| `super_admin` | 10 | Full system access | All roles except super_admin |
| `admin` | 8 | System administrator | customer, agent |
| `agent` | 5 | Support agent | None |
| `customer` | 1 | Regular customer | None |

## Default Permissions

### Ticket Permissions:
- `view_tickets` - View tickets
- `create_tickets` - Create new tickets
- `update_tickets` - Update tickets
- `delete_tickets` - Delete tickets
- `assign_tickets` - Assign tickets to agents

### User Permissions:
- `view_users` - View user list
- `create_users` - Create new users
- `update_users` - Update user information
- `delete_users` - Delete users

### Role Permissions:
- `view_roles` - View role list
- `manage_roles` - Create, update, delete roles

### Permission Permissions:
- `view_permissions` - View permission list
- `manage_permissions` - Create, update, delete permissions

## Dependencies

### Service Dependencies:
- **PostgreSQL** database must be running and accessible
- **ms-auth** (optional, for authentication flow)
- **ms-gateway** (optional but recommended for production)

### Configuration Requirements:
- `JWT_SECRET` must be identical across ms-auth and ms-user-management
- `INTERNAL_TOKEN` must be identical across all services
- Database must be created before starting service

### Go Dependencies:
```bash
go get github.com/gin-gonic/gin
go get github.com/golang-jwt/jwt/v5
go get gorm.io/gorm
go get gorm.io/driver/postgres
go get github.com/joho/godotenv
go get golang.org/x/crypto/bcrypt
```

## Testing

### Quick Test Flow:

```bash
# 1. Start PostgreSQL
# Make sure PostgreSQL is running

# 2. Create database
createdb user_db

# 3. Start ms-user-management
cd ms-user-management
go run cmd/server/main.go

# 4. Check health
curl http://localhost:8081/health

# 5. Test with JWT token (get from ms-auth)
# Login via ms-auth first to get token
TOKEN="<your_jwt_token>"

# 6. Test endpoints
curl -X GET http://localhost:8081/users/me \
  -H "Authorization: Bearer $TOKEN"

curl -X GET http://localhost:8081/roles \
  -H "Authorization: Bearer $TOKEN"

curl -X GET http://localhost:8081/permissions \
  -H "Authorization: Bearer $TOKEN"
```

## Security Notes

1. **JWT Validation**:
   - All public endpoints require valid JWT token
   - Token must include user_id, email, and role claims
   - Token signature verified using JWT_SECRET

2. **Role-Based Authorization**:
   - Middleware checks user role before allowing access
   - Super Admin has highest privileges
   - System roles cannot be deleted or modified

3. **Permission-Based Authorization**:
   - Fine-grained access control
   - Permissions assigned to roles, not individual users
   - Users inherit permissions from their role

4. **Internal Endpoints**:
   - Protected by X-Internal-Token header
   - Only accessible by other services
   - Not exposed via API Gateway

5. **Database Security**:
   - Foreign key constraints for data integrity
   - Indexes for performance
   - Bcrypt password hashing
   - SQL injection prevention via GORM

6. **Production Checklist**:
   - [ ] Change all secrets (JWT_SECRET, INTERNAL_TOKEN)
   - [ ] Use environment-specific database
   - [ ] Enable database SSL/TLS
   - [ ] Implement rate limiting
   - [ ] Add input sanitization
   - [ ] Enable CORS properly
   - [ ] Setup database backups
   - [ ] Monitor database performance
   - [ ] Regular security audits

## Troubleshooting

### "Database connection failed"
**Solution**: Verify DATABASE_URL is correct and PostgreSQL is running

### "Invalid JWT token"
**Solution**: Ensure JWT_SECRET matches ms-auth service

### "Role not found"
**Solution**: Run migrations to create default roles

### "Cannot delete system role"
**Solution**: System roles (customer, agent, admin, super_admin) are protected

### "Cannot delete role: users assigned"
**Solution**: Reassign users to different role before deleting

### "Permission denied"
**Solution**: Check user role has required permissions

## Documentation

- **API Contract**: See `/docformd/API_CONTRACT_SPECIFICATION_V2.txt`
- **RBAC Testing Guide**: See `/docformd/RBAC_TESTING_GUIDE.md`
- **Architecture**: See project root for architecture diagrams

## License

MIT License - See LICENSE file for details

## Team

Backend Team - Enigma Camp Ticketing System

---

**Last Updated**: December 8, 2025  
**Version**: 2.0 (RBAC Edition)
