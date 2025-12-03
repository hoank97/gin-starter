# Architecture & Best Practices

This document explains the architectural decisions and best practices implemented in this project.

## 🏗️ Clean Architecture

### Overview

The project follows **Clean Architecture** (also known as Hexagonal Architecture or Ports and Adapters), which separates the application into distinct layers with clear boundaries.

```
┌─────────────────────────────────────────────────────┐
│                   Presentation Layer                 │
│              (Handlers, Middleware, Router)          │
└───────────────────┬─────────────────────────────────┘
                    │ DTOs
┌───────────────────▼─────────────────────────────────┐
│                  Business Logic Layer                │
│                     (Services)                       │
└───────────────────┬─────────────────────────────────┘
                    │ Models
┌───────────────────▼─────────────────────────────────┐
│                  Data Access Layer                   │
│                   (Repositories)                     │
└───────────────────┬─────────────────────────────────┘
                    │
┌───────────────────▼─────────────────────────────────┐
│                     Database                         │
│                   (PostgreSQL)                       │
└─────────────────────────────────────────────────────┘
```

### Layer Responsibilities

#### 1. Presentation Layer (`internal/handler/`, `internal/middleware/`, `internal/router/`)

**Responsibilities:**
- Handle HTTP requests and responses
- Validate input data
- Serialize/deserialize JSON
- Manage routing
- Apply middleware
- Return appropriate HTTP status codes

**Example:**
```go
func (h *UserHandler) Register(c *gin.Context) {
    var req dto.CreateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    // Call service layer
    user, err := h.userService.Register(&req)
    // Handle response
}
```

**Rules:**
- ✅ No business logic
- ✅ Use DTOs for data transfer
- ✅ Depend on service interfaces
- ❌ No direct database access
- ❌ No direct model manipulation

#### 2. Business Logic Layer (`internal/service/`)

**Responsibilities:**
- Implement business rules
- Orchestrate data flow
- Handle transactions
- Validate business constraints
- Transform data between DTOs and models

**Example:**
```go
func (s *userService) Register(req *dto.CreateUserRequest) (*dto.UserResponse, error) {
    // Business rule: Check if user exists
    if _, err := s.userRepo.FindByEmail(req.Email); err == nil {
        return nil, ErrUserAlreadyExists
    }
    
    // Business logic: Hash password
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    
    // Create user
    user := &model.User{...}
    err = s.userRepo.Create(user)
    
    return s.mapToUserResponse(user), nil
}
```

**Rules:**
- ✅ Framework-agnostic
- ✅ Contains business rules
- ✅ Uses repository interfaces
- ✅ Returns domain errors
- ❌ No HTTP concerns
- ❌ No direct database access

#### 3. Data Access Layer (`internal/repository/`)

**Responsibilities:**
- Abstract database operations
- Implement CRUD operations
- Handle database queries
- Manage database transactions

**Example:**
```go
type UserRepository interface {
    Create(user *model.User) error
    FindByID(id uint) (*model.User, error)
    FindByEmail(email string) (*model.User, error)
    // ... other methods
}

func (r *userRepository) Create(user *model.User) error {
    return r.db.Create(user).Error
}
```

**Rules:**
- ✅ Use interfaces for testability
- ✅ Return models
- ✅ Handle database errors
- ❌ No business logic
- ❌ No HTTP concerns

#### 4. Model Layer (`internal/model/`)

**Responsibilities:**
- Define domain entities
- Define database schema
- Define DTOs for data transfer

**Example:**
```go
// Domain Model
type User struct {
    ID        uint
    Email     string
    Username  string
    Password  string
    // ... other fields
}

// DTO for API
type CreateUserRequest struct {
    Email     string `json:"email" binding:"required,email"`
    Username  string `json:"username" binding:"required"`
    Password  string `json:"password" binding:"required,min=6"`
}
```

## 🎯 Design Patterns

### 1. Dependency Injection

All dependencies are injected through constructors:

```go
func NewUserService(userRepo repository.UserRepository, jwtCfg *config.JWTConfig) UserService {
    return &userService{
        userRepo: userRepo,
        jwtCfg:   jwtCfg,
    }
}
```

**Benefits:**
- Easy testing (mock dependencies)
- Loose coupling
- Clear dependencies
- Better code organization

### 2. Repository Pattern

Abstract data access behind interfaces:

```go
type UserRepository interface {
    Create(user *model.User) error
    FindByID(id uint) (*model.User, error)
    // ... other methods
}
```

**Benefits:**
- Testable (can mock)
- Swappable implementations
- Clear data access API

### 3. Interface Segregation

Use interfaces to depend on abstractions:

```go
type UserService interface {
    Register(req *dto.CreateUserRequest) (*dto.UserResponse, error)
    Login(req *dto.LoginRequest) (*dto.LoginResponse, error)
    // ... other methods
}
```

**Benefits:**
- Testability
- Flexibility
- Decoupling

## 🔐 Security Best Practices

### 1. Password Hashing

```go
// Never store plain text passwords
hashedPassword, err := bcrypt.GenerateFromPassword(
    []byte(req.Password), 
    bcrypt.DefaultCost,
)
```

### 2. JWT Authentication

```go
// Secure token generation with expiration
claims := jwt.MapClaims{
    "user_id": user.ID,
    "exp":     time.Now().Add(24 * time.Hour).Unix(),
}
```

### 3. Input Validation

```go
type CreateUserRequest struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required,min=6"`
}
```

### 4. SQL Injection Protection

GORM automatically protects against SQL injection:

```go
// Safe - GORM uses parameterized queries
db.Where("email = ?", email).First(&user)
```

### 5. Sensitive Data Hiding

```go
type User struct {
    Password  string `gorm:"not null" json:"-"` // Hidden from JSON
    DeletedAt gorm.DeletedAt `gorm:"index" json:"-"` // Hidden from JSON
}
```

## 📊 Error Handling

### Custom Error Types

```go
var (
    ErrUserNotFound      = errors.New("user not found")
    ErrInvalidCredentials = errors.New("invalid credentials")
    ErrUserAlreadyExists = errors.New("user already exists")
)
```

### Error Handling Flow

```go
// Service layer returns domain errors
if err == service.ErrUserNotFound {
    c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
    return
}

// Generic errors
c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
```

## 🗄️ Database Best Practices

### 1. Soft Deletes

```go
type User struct {
    DeletedAt gorm.DeletedAt `gorm:"index"`
}

// Soft delete
db.Delete(&User{}, id) // Sets deleted_at
```

### 2. Indexes

```go
type User struct {
    Email    string `gorm:"uniqueIndex;not null"`
    Username string `gorm:"uniqueIndex;not null"`
}
```

### 3. Auto Migration

```go
db.AutoMigrate(&model.User{})
```

### 4. Connection Management

```go
// Proper cleanup
defer database.Close()
```

## 🧪 Testing Strategy

### Unit Testing

**Service Layer:**
```go
func TestUserService_Register(t *testing.T) {
    mockRepo := &MockUserRepository{}
    service := NewUserService(mockRepo, &config.JWTConfig{})
    
    // Test registration
    user, err := service.Register(&dto.CreateUserRequest{
        Email: "test@example.com",
        // ... other fields
    })
    
    assert.NoError(t, err)
    assert.NotNil(t, user)
}
```

**Repository Layer:**
```go
func TestUserRepository_Create(t *testing.T) {
    // Use in-memory SQLite for testing
    db := setupTestDB()
    repo := NewUserRepository(db)
    
    user := &model.User{
        Email: "test@example.com",
        // ... other fields
    }
    
    err := repo.Create(user)
    assert.NoError(t, err)
}
```

### Integration Testing

```go
func TestUserAPI_Register(t *testing.T) {
    router := setupTestRouter()
    
    w := httptest.NewRecorder()
    req, _ := http.NewRequest("POST", "/api/auth/register", body)
    router.ServeHTTP(w, req)
    
    assert.Equal(t, 201, w.Code)
}
```

## 📝 Code Organization

### Package Structure

```
internal/
├── database/       # Database connection
├── handler/        # HTTP handlers
├── middleware/     # HTTP middleware
├── model/          # Domain models
│   └── dto/       # Data Transfer Objects
├── repository/     # Data access layer
├── router/         # Route definitions
└── service/        # Business logic
```

### File Naming Conventions

- `user_handler.go` - User HTTP handlers
- `user_service.go` - User business logic
- `user_repository.go` - User data access
- `user_dto.go` - User DTOs
- `user.go` - User model

## 🚀 Performance Optimization

### 1. Database Connection Pooling

```go
sqlDB, err := db.DB()
sqlDB.SetMaxIdleConns(10)
sqlDB.SetMaxOpenConns(100)
```

### 2. Pagination

```go
func (r *userRepository) FindAll(limit, offset int) ([]model.User, error) {
    var users []model.User
    err := r.db.Limit(limit).Offset(offset).Find(&users).Error
    return users, err
}
```

### 3. Selective Field Loading

```go
db.Select("id", "email", "username").Find(&users)
```

## 🔄 Middleware Chain

```go
router.Use(middleware.CORSMiddleware())
router.Use(middleware.LoggerMiddleware())
router.Use(gin.Recovery())
router.Use(middleware.AuthMiddleware(jwtCfg))
```

**Order matters!**
1. CORS (first)
2. Logger
3. Recovery
4. Authentication
5. Authorization

## 📈 Scalability Considerations

### Horizontal Scaling

- **Stateless Design**: JWT tokens (no session storage)
- **Database Connection Pooling**: Efficient resource usage
- **Load Balancing Ready**: No server-side state

### Vertical Scaling

- **Efficient Queries**: Use proper indexes
- **Connection Limits**: Configure max connections
- **Memory Management**: Proper cleanup and GC

## 🎓 Learning Resources

- [Clean Architecture by Robert C. Martin](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Go Project Layout](https://github.com/golang-standards/project-layout)
- [GORM Documentation](https://gorm.io/)
- [Gin Framework Documentation](https://gin-gonic.com/)

---

**Remember:** The goal of Clean Architecture is to create a system that is:
- **Independent of Frameworks** - Business logic doesn't depend on Gin or GORM
- **Testable** - Can test business logic without UI, database, or external dependencies
- **Independent of UI** - Can change UI without changing business logic
- **Independent of Database** - Can swap databases without affecting business logic
- **Maintainable** - Easy to understand and modify
