# Quick Start Guide

Get your Gin API up and running in 5 minutes!

## 🚀 Quick Setup

### Step 1: Install PostgreSQL

**macOS:**
```bash
brew install postgresql@16
brew services start postgresql@16
```

**Or use Docker (if Docker is running):**
```bash
docker-compose up -d postgres
```

### Step 2: Create Database

```bash
# Connect to PostgreSQL
psql -U postgres

# In psql:
CREATE DATABASE gin_db;
\q
```

**Note:** If you get authentication error, you may need to set a password:
```bash
psql -U postgres
ALTER USER postgres PASSWORD 'postgres';
\q
```

### Step 3: Run the Application

```bash
# The .env file is already created
# Just run the application
go run cmd/api/main.go
```

You should see:
```
Database connection established
Starting server on localhost:8080
```

### Step 4: Test the API

Open another terminal and test:

```bash
# Health check
curl http://localhost:8080/health

# Register a user
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "username": "testuser",
    "password": "password123",
    "first_name": "Test",
    "last_name": "User"
  }'
```

## 📋 What's Included

✅ **User Authentication System**
- User registration with validation
- JWT-based login
- Password hashing with bcrypt
- Token-based authentication

✅ **RESTful API Endpoints**
- `POST /api/auth/register` - Register user
- `POST /api/auth/login` - Login user
- `GET /api/users/profile` - Get profile (protected)
- `PUT /api/users/profile` - Update profile (protected)
- `GET /api/users` - List users (protected)
- `GET /api/users/:id` - Get user by ID (protected)
- `DELETE /api/users/:id` - Delete user (protected)

✅ **Clean Architecture**
- Handler → Service → Repository → Database
- Clear separation of concerns
- Easy to test and maintain

✅ **Security Features**
- JWT authentication
- Password hashing
- CORS support
- Input validation

✅ **Developer Tools**
- Environment-based configuration
- Database auto-migration
- Logging middleware
- Docker support

## 🎯 Next Steps

### 1. Explore the API

See [`API_TESTING.md`](./API_TESTING.md) for detailed API testing examples.

### 2. Understand the Architecture

Read [`ARCHITECTURE.md`](./ARCHITECTURE.md) to understand:
- Clean Architecture principles
- Design patterns used
- Best practices implemented
- Security considerations

### 3. Extend the Application

Add new features by following the same pattern:

**Example: Adding a "Product" entity**

1. Create model: `internal/model/product.go`
```go
type Product struct {
    ID          uint
    Name        string
    Description string
    Price       float64
}
```

2. Create DTOs: `internal/model/dto/product_dto.go`
```go
type CreateProductRequest struct {
    Name        string  `json:"name" binding:"required"`
    Description string  `json:"description"`
    Price       float64 `json:"price" binding:"required,gt=0"`
}
```

3. Create repository: `internal/repository/product_repository.go`
```go
type ProductRepository interface {
    Create(product *model.Product) error
    FindAll(limit, offset int) ([]model.Product, error)
}
```

4. Create service: `internal/service/product_service.go`
```go
type ProductService interface {
    CreateProduct(req *dto.CreateProductRequest) (*model.Product, error)
    GetProducts(limit, offset int) ([]model.Product, error)
}
```

5. Create handler: `internal/handler/product_handler.go`
```go
func (h *ProductHandler) CreateProduct(c *gin.Context) {
    // Handle request
}
```

6. Register routes in `internal/router/router.go`
```go
products := api.Group("/products")
products.Use(middleware.AuthMiddleware(r.jwtCfg))
{
    products.POST("", r.productHandler.CreateProduct)
    products.GET("", r.productHandler.GetProducts)
}
```

7. Add migration in `cmd/api/main.go`
```go
database.GetDB().AutoMigrate(&model.User{}, &model.Product{})
```

## 🛠️ Common Commands

```bash
# Run the application
make run

# Build binary
make build

# Run tests
make test

# Clean build artifacts
make clean

# Download dependencies
make deps

# Start Docker services
make docker-up

# Stop Docker services
make docker-down
```

## 🔧 Configuration

Edit `.env` file to configure:

- **Server:** `SERVER_PORT`, `GIN_MODE`
- **Database:** `DB_HOST`, `DB_PORT`, `DB_NAME`, etc.
- **JWT:** `JWT_SECRET`, `JWT_EXPIRATION`
- **Logging:** `LOG_LEVEL`

## 🐛 Troubleshooting

### "Failed to connect to database"

1. Make sure PostgreSQL is running:
   ```bash
   brew services list
   ```

2. Check database exists:
   ```bash
   psql -U postgres -l | grep gin_db
   ```

3. Verify credentials in `.env` file

### "Port 8080 already in use"

Change `SERVER_PORT` in `.env`:
```env
SERVER_PORT=3000
```

### "go: no module declaration"

Make sure you're in the project directory:
```bash
cd /Users/hoank/Documents/Study/Gin
```

## 📚 Additional Resources

- [README.md](./README.md) - Full project documentation
- [API_TESTING.md](./API_TESTING.md) - API testing guide
- [ARCHITECTURE.md](./ARCHITECTURE.md) - Architecture deep dive
- [Gin Documentation](https://gin-gonic.com/docs/)
- [GORM Documentation](https://gorm.io/docs/)

## 🎓 Learning Path

1. ✅ **Run the application** (You are here!)
2. 📖 Test all API endpoints (see API_TESTING.md)
3. 🏗️ Understand the architecture (see ARCHITECTURE.md)
4. 🔨 Add a new feature (follow the example above)
5. 🧪 Write tests for your feature
6. 🚀 Deploy to production

## 💡 Tips

- Use Postman or Insomnia for easier API testing
- Check logs for debugging
- Use `GIN_MODE=release` in production
- Change `JWT_SECRET` in production
- Use environment variables for sensitive data
- Enable HTTPS in production
- Set up database backups
- Use connection pooling for better performance

---

**Happy Coding! 🎉**

If you have any questions, check the documentation or explore the code. 
The codebase is well-organized and follows best practices!
