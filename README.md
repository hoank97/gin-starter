# Gin API - Clean Architecture Backend

A production-ready RESTful API backend built with Gin framework, PostgreSQL, and GORM following Clean Architecture principles.

## 🏗️ Architecture

This project follows **Clean Architecture** pattern with clear separation of concerns:

```
.
├── cmd/                    # Application entry points
│   └── api/               # Main API application
├── config/                # Configuration management
├── internal/              # Private application code
│   ├── database/         # Database connection
│   ├── handler/          # HTTP handlers (presentation layer)
│   ├── middleware/       # HTTP middleware
│   ├── model/           # Domain models
│   │   └── dto/         # Data Transfer Objects
│   ├── repository/      # Data access layer
│   ├── router/          # Route definitions
│   └── service/         # Business logic layer
├── .env.example         # Environment variables template
├── docker-compose.yml   # Docker services configuration
├── go.mod              # Go module definition
└── Makefile            # Common tasks automation
```

## 🎯 Key Features

- ✅ **Clean Architecture** - Separation of concerns with layers
- ✅ **RESTful API** - Standard HTTP methods and status codes
- ✅ **JWT Authentication** - Secure token-based authentication
- ✅ **Password Hashing** - Bcrypt for secure password storage
- ✅ **Database Migration** - Auto-migration with GORM
- ✅ **Middleware** - CORS, logging, authentication, role-based access
- ✅ **Error Handling** - Consistent error responses
- ✅ **Validation** - Request validation using Gin binding
- ✅ **Pagination** - Built-in pagination support
- ✅ **Docker Support** - Easy deployment with Docker Compose
- ✅ **Graceful Shutdown** - Proper cleanup on shutdown

## 📋 Prerequisites

- Go 1.21 or higher
- PostgreSQL 12 or higher
- Docker & Docker Compose (optional)

## 🚀 Getting Started

### 1. Clone and Setup

```bash
cd /Users/hoank/Documents/Study/Gin

# Copy environment variables
cp .env.example .env

# Edit .env with your configuration
# Update DB_PASSWORD, JWT_SECRET, etc.
```

### 2. Start PostgreSQL (using Docker)

```bash
make docker-up
```

Or manually:
```bash
docker-compose up -d
```

### 3. Install Dependencies

```bash
make deps
```

Or manually:
```bash
go mod download
go mod tidy
```

### 4. Run the Application

```bash
make run
```

Or manually:
```bash
go run cmd/api/main.go
```

The server will start on `http://localhost:8080`

## 📚 API Endpoints

### Health Check
```
GET /health
```

### Authentication
```
POST   /api/auth/register    - Register new user
POST   /api/auth/login       - Login user
```

### Users (Protected)
```
GET    /api/users/profile    - Get current user profile
PUT    /api/users/profile    - Update current user profile
GET    /api/users            - Get all users (with pagination)
GET    /api/users/:id        - Get user by ID
DELETE /api/users/:id        - Delete user by ID
```

## 🔐 Authentication

The API uses JWT (JSON Web Tokens) for authentication. To access protected endpoints:

1. Register a new user or login
2. Use the returned token in the `Authorization` header:
   ```
   Authorization: Bearer <your-token>
   ```

## 💾 Database Schema

### Users Table
```sql
CREATE TABLE users (
    id         SERIAL PRIMARY KEY,
    created_at TIMESTAMP,
    updated_at TIMESTAMP,
    deleted_at TIMESTAMP,
    email      VARCHAR UNIQUE NOT NULL,
    username   VARCHAR UNIQUE NOT NULL,
    password   VARCHAR NOT NULL,
    first_name VARCHAR,
    last_name  VARCHAR,
    role       VARCHAR DEFAULT 'user',
    is_active  BOOLEAN DEFAULT true
);
```

## 🧪 Testing

Run tests:
```bash
make test
```

## 🏗️ Build

Build the binary:
```bash
make build
```

The binary will be created in `bin/api`

## 🐳 Docker Commands

```bash
make docker-up      # Start services
make docker-down    # Stop services
make docker-logs    # View logs
```

## 📦 Project Structure Explanation

### Layers

1. **Handler Layer** (`internal/handler/`)
   - Handles HTTP requests and responses
   - Validates input
   - Calls service layer
   - Returns appropriate HTTP status codes

2. **Service Layer** (`internal/service/`)
   - Contains business logic
   - Independent of HTTP framework
   - Orchestrates data flow between handlers and repositories
   - Handles transactions

3. **Repository Layer** (`internal/repository/`)
   - Data access layer
   - Abstracts database operations
   - Uses interfaces for testability
   - Direct interaction with GORM

4. **Model Layer** (`internal/model/`)
   - Domain entities
   - Database models
   - DTOs (Data Transfer Objects)

### Dependency Flow

```
Handler → Service → Repository → Database
   ↓         ↓          ↓
  DTOs    Business    Models
          Logic
```

## 🔧 Configuration

All configuration is managed through environment variables. See `.env.example` for available options.

Key configurations:
- `SERVER_PORT` - API server port
- `DB_HOST`, `DB_PORT`, `DB_NAME` - Database connection
- `JWT_SECRET` - Secret key for JWT signing
- `JWT_EXPIRATION` - Token expiration time
- `GIN_MODE` - Gin mode (debug, release, test)

## 📝 Best Practices Implemented

1. **Separation of Concerns** - Each layer has a single responsibility
2. **Dependency Injection** - Dependencies injected through constructors
3. **Interface-Based Design** - Repositories use interfaces for flexibility
4. **Error Handling** - Consistent error responses and logging
5. **Security** - Password hashing, JWT authentication, input validation
6. **Configuration Management** - Environment-based configuration
7. **Code Organization** - Clear package structure
8. **Middleware** - Reusable middleware for cross-cutting concerns
9. **Graceful Shutdown** - Proper cleanup on application termination
10. **Database Migrations** - Automated schema management

## 🗄️ Database Management

Access Adminer (Web-based DB Manager):
- URL: http://localhost:8081
- System: PostgreSQL
- Server: postgres
- Username: postgres
- Password: postgres
- Database: gin_db

## 📈 Extending the Application

### Adding a New Entity

1. Create model in `internal/model/`
2. Create DTOs in `internal/model/dto/`
3. Create repository interface and implementation in `internal/repository/`
4. Create service interface and implementation in `internal/service/`
5. Create handler in `internal/handler/`
6. Register routes in `internal/router/router.go`
7. Update database migration in `cmd/api/main.go`

## 🤝 Contributing

1. Follow the existing code structure
2. Write tests for new features
3. Update documentation
4. Follow Go best practices and idioms

## 📄 License

MIT License

## 🙋‍♂️ Support

For issues and questions, please open an issue on GitHub.

---

Built with ❤️ using Gin, GORM, and PostgreSQL
