# Code Examples & Patterns

This document provides code examples and patterns used in the project to help you understand and extend the application.

## 📋 Table of Contents

1. [Creating a New Entity](#creating-a-new-entity)
2. [Adding Validation](#adding-validation)
3. [Custom Middleware](#custom-middleware)
4. [Error Handling](#error-handling)
5. [Database Queries](#database-queries)
6. [Testing Examples](#testing-examples)

---

## 1. Creating a New Entity

Let's create a "Product" entity step by step.

### Step 1: Define the Model

**File: `internal/model/product.go`**

```go
package model

import (
	"time"
	"gorm.io/gorm"
)

type Product struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	Name        string         `gorm:"not null" json:"name"`
	Description string         `json:"description"`
	Price       float64        `gorm:"not null" json:"price"`
	Stock       int            `gorm:"default:0" json:"stock"`
	UserID      uint           `gorm:"not null" json:"user_id"` // Foreign key
	User        User           `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (Product) TableName() string {
	return "products"
}
```

### Step 2: Create DTOs

**File: `internal/model/dto/product_dto.go`**

```go
package dto

type CreateProductRequest struct {
	Name        string  `json:"name" binding:"required,min=3,max=100"`
	Description string  `json:"description" binding:"max=500"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	Stock       int     `json:"stock" binding:"omitempty,gte=0"`
}

type UpdateProductRequest struct {
	Name        string  `json:"name" binding:"omitempty,min=3,max=100"`
	Description string  `json:"description" binding:"omitempty,max=500"`
	Price       float64 `json:"price" binding:"omitempty,gt=0"`
	Stock       int     `json:"stock" binding:"omitempty,gte=0"`
}

type ProductResponse struct {
	ID          uint    `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
	UserID      uint    `json:"user_id"`
}
```

### Step 3: Create Repository

**File: `internal/repository/product_repository.go`**

```go
package repository

import (
	"github.com/hoank/gin-api/internal/model"
	"gorm.io/gorm"
)

type ProductRepository interface {
	Create(product *model.Product) error
	FindByID(id uint) (*model.Product, error)
	FindByUserID(userID uint, limit, offset int) ([]model.Product, error)
	FindAll(limit, offset int) ([]model.Product, error)
	Update(product *model.Product) error
	Delete(id uint) error
	Count() (int64, error)
}

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) Create(product *model.Product) error {
	return r.db.Create(product).Error
}

func (r *productRepository) FindByID(id uint) (*model.Product, error) {
	var product model.Product
	err := r.db.Preload("User").First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *productRepository) FindByUserID(userID uint, limit, offset int) ([]model.Product, error) {
	var products []model.Product
	err := r.db.Where("user_id = ?", userID).
		Limit(limit).
		Offset(offset).
		Find(&products).Error
	return products, err
}

func (r *productRepository) FindAll(limit, offset int) ([]model.Product, error) {
	var products []model.Product
	err := r.db.Preload("User").
		Limit(limit).
		Offset(offset).
		Find(&products).Error
	return products, err
}

func (r *productRepository) Update(product *model.Product) error {
	return r.db.Save(product).Error
}

func (r *productRepository) Delete(id uint) error {
	return r.db.Delete(&model.Product{}, id).Error
}

func (r *productRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&model.Product{}).Count(&count).Error
	return count, err
}
```

### Step 4: Create Service

**File: `internal/service/product_service.go`**

```go
package service

import (
	"errors"
	"github.com/hoank/gin-api/internal/model"
	"github.com/hoank/gin-api/internal/model/dto"
	"github.com/hoank/gin-api/internal/repository"
	"gorm.io/gorm"
)

var (
	ErrProductNotFound = errors.New("product not found")
	ErrUnauthorized    = errors.New("unauthorized to modify this product")
)

type ProductService interface {
	CreateProduct(userID uint, req *dto.CreateProductRequest) (*dto.ProductResponse, error)
	GetProductByID(id uint) (*dto.ProductResponse, error)
	GetAllProducts(limit, offset int) ([]dto.ProductResponse, int64, error)
	GetUserProducts(userID uint, limit, offset int) ([]dto.ProductResponse, error)
	UpdateProduct(userID, productID uint, req *dto.UpdateProductRequest) (*dto.ProductResponse, error)
	DeleteProduct(userID, productID uint) error
}

type productService struct {
	productRepo repository.ProductRepository
}

func NewProductService(productRepo repository.ProductRepository) ProductService {
	return &productService{productRepo: productRepo}
}

func (s *productService) CreateProduct(userID uint, req *dto.CreateProductRequest) (*dto.ProductResponse, error) {
	product := &model.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		UserID:      userID,
	}

	if err := s.productRepo.Create(product); err != nil {
		return nil, err
	}

	return s.mapToProductResponse(product), nil
}

func (s *productService) GetProductByID(id uint) (*dto.ProductResponse, error) {
	product, err := s.productRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	return s.mapToProductResponse(product), nil
}

func (s *productService) GetAllProducts(limit, offset int) ([]dto.ProductResponse, int64, error) {
	products, err := s.productRepo.FindAll(limit, offset)
	if err != nil {
		return nil, 0, err
	}

	count, err := s.productRepo.Count()
	if err != nil {
		return nil, 0, err
	}

	responses := make([]dto.ProductResponse, len(products))
	for i, product := range products {
		responses[i] = *s.mapToProductResponse(&product)
	}

	return responses, count, nil
}

func (s *productService) GetUserProducts(userID uint, limit, offset int) ([]dto.ProductResponse, error) {
	products, err := s.productRepo.FindByUserID(userID, limit, offset)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.ProductResponse, len(products))
	for i, product := range products {
		responses[i] = *s.mapToProductResponse(&product)
	}

	return responses, nil
}

func (s *productService) UpdateProduct(userID, productID uint, req *dto.UpdateProductRequest) (*dto.ProductResponse, error) {
	product, err := s.productRepo.FindByID(productID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}

	// Check ownership
	if product.UserID != userID {
		return nil, ErrUnauthorized
	}

	// Update fields if provided
	if req.Name != "" {
		product.Name = req.Name
	}
	if req.Description != "" {
		product.Description = req.Description
	}
	if req.Price > 0 {
		product.Price = req.Price
	}
	if req.Stock >= 0 {
		product.Stock = req.Stock
	}

	if err := s.productRepo.Update(product); err != nil {
		return nil, err
	}

	return s.mapToProductResponse(product), nil
}

func (s *productService) DeleteProduct(userID, productID uint) error {
	product, err := s.productRepo.FindByID(productID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrProductNotFound
		}
		return err
	}

	// Check ownership
	if product.UserID != userID {
		return ErrUnauthorized
	}

	return s.productRepo.Delete(productID)
}

func (s *productService) mapToProductResponse(product *model.Product) *dto.ProductResponse {
	return &dto.ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
		UserID:      product.UserID,
	}
}
```

### Step 5: Create Handler

**File: `internal/handler/product_handler.go`**

```go
package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hoank/gin-api/internal/model/dto"
	"github.com/hoank/gin-api/internal/service"
)

type ProductHandler struct {
	productService service.ProductService
}

func NewProductHandler(productService service.ProductService) *ProductHandler {
	return &ProductHandler{productService: productService}
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req dto.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product, err := h.productService.CreateProduct(userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, product)
}

func (h *ProductHandler) GetProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	product, err := h.productService.GetProductByID(uint(id))
	if err != nil {
		if err == service.ErrProductNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) GetAllProducts(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	products, total, err := h.productService.GetAllProducts(limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":   products,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

func (h *ProductHandler) GetMyProducts(c *gin.Context) {
	userID := c.GetUint("user_id")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	products, err := h.productService.GetUserProducts(userID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": products,
	})
}

func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	var req dto.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product, err := h.productService.UpdateProduct(userID, uint(id), &req)
	if err != nil {
		if err == service.ErrProductNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if err == service.ErrUnauthorized {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	if err := h.productService.DeleteProduct(userID, uint(id)); err != nil {
		if err == service.ErrProductNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if err == service.ErrUnauthorized {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}
```

### Step 6: Update Router

**Add to `internal/router/router.go`:**

```go
// Add to NewRouter parameters
func NewRouter(
	userHandler *handler.UserHandler,
	productHandler *handler.ProductHandler,  // Add this
	healthHandler *handler.HealthHandler,
	jwtCfg *config.JWTConfig,
) *Router {
	return &Router{
		userHandler:    userHandler,
		productHandler: productHandler,  // Add this
		healthHandler:  healthHandler,
		jwtCfg:        jwtCfg,
	}
}

// Add to Setup method
func (r *Router) Setup() *gin.Engine {
	// ... existing code ...

	api := router.Group("/api")
	{
		// ... existing auth routes ...

		// Product routes (protected)
		products := api.Group("/products")
		products.Use(middleware.AuthMiddleware(r.jwtCfg))
		{
			products.POST("", r.productHandler.CreateProduct)
			products.GET("", r.productHandler.GetAllProducts)
			products.GET("/my", r.productHandler.GetMyProducts)
			products.GET("/:id", r.productHandler.GetProduct)
			products.PUT("/:id", r.productHandler.UpdateProduct)
			products.DELETE("/:id", r.productHandler.DeleteProduct)
		}
	}

	return router
}
```

### Step 7: Update Main

**Add to `cmd/api/main.go`:**

```go
// Add migration
database.GetDB().AutoMigrate(&model.User{}, &model.Product{})

// Initialize repositories
productRepo := repository.NewProductRepository(database.GetDB())

// Initialize services
productService := service.NewProductService(productRepo)

// Initialize handlers
productHandler := handler.NewProductHandler(productService)

// Setup router with new handler
r := router.NewRouter(userHandler, productHandler, healthHandler, &cfg.JWT)
```

---

## 2. Adding Validation

### Custom Validation Rules

```go
package validator

import (
	"github.com/go-playground/validator/v10"
)

// RegisterCustomValidations registers custom validation rules
func RegisterCustomValidations(v *validator.Validate) {
	v.RegisterValidation("price", validatePrice)
	v.RegisterValidation("stock", validateStock)
}

func validatePrice(fl validator.FieldLevel) bool {
	price := fl.Field().Float()
	return price > 0 && price < 1000000 // Max price 1M
}

func validateStock(fl validator.FieldLevel) bool {
	stock := fl.Field().Int()
	return stock >= 0 && stock <= 10000 // Max stock 10k
}
```

---

## 3. Custom Middleware

### Rate Limiting Middleware

```go
package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type rateLimiter struct {
	visitors map[string]*visitor
	mu       sync.RWMutex
	rate     int
	window   time.Duration
}

type visitor struct {
	count      int
	lastAccess time.Time
}

func RateLimitMiddleware(rate int, window time.Duration) gin.HandlerFunc {
	limiter := &rateLimiter{
		visitors: make(map[string]*visitor),
		rate:     rate,
		window:   window,
	}

	// Cleanup old visitors
	go limiter.cleanup()

	return func(c *gin.Context) {
		ip := c.ClientIP()

		if !limiter.allow(ip) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func (rl *rateLimiter) allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	v, exists := rl.visitors[ip]
	now := time.Now()

	if !exists {
		rl.visitors[ip] = &visitor{
			count:      1,
			lastAccess: now,
		}
		return true
	}

	if now.Sub(v.lastAccess) > rl.window {
		v.count = 1
		v.lastAccess = now
		return true
	}

	if v.count >= rl.rate {
		return false
	}

	v.count++
	v.lastAccess = now
	return true
}

func (rl *rateLimiter) cleanup() {
	for {
		time.Sleep(rl.window)
		rl.mu.Lock()
		for ip, v := range rl.visitors {
			if time.Since(v.lastAccess) > rl.window {
				delete(rl.visitors, ip)
			}
		}
		rl.mu.Unlock()
	}
}
```

---

## 4. Error Handling

### Custom Error Types

```go
package errors

import "net/http"

type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

func (e *AppError) Error() string {
	return e.Message
}

func NewBadRequestError(message string) *AppError {
	return &AppError{
		Code:    http.StatusBadRequest,
		Message: message,
	}
}

func NewNotFoundError(message string) *AppError {
	return &AppError{
		Code:    http.StatusNotFound,
		Message: message,
	}
}

func NewUnauthorizedError(message string) *AppError {
	return &AppError{
		Code:    http.StatusUnauthorized,
		Message: message,
	}
}
```

---

## 5. Database Queries

### Advanced GORM Queries

```go
// Join queries
var products []model.Product
db.Joins("User").Where("price > ?", 100).Find(&products)

// Aggregate functions
var avgPrice float64
db.Model(&model.Product{}).Select("AVG(price)").Scan(&avgPrice)

// Transactions
db.Transaction(func(tx *gorm.DB) error {
	if err := tx.Create(&product).Error; err != nil {
		return err
	}
	if err := tx.Model(&user).Update("total_products", gorm.Expr("total_products + ?", 1)).Error; err != nil {
		return err
	}
	return nil
})

// Raw SQL
var result []map[string]interface{}
db.Raw("SELECT * FROM products WHERE price > ?", 100).Scan(&result)
```

---

## 6. Testing Examples

### Unit Test Example

```go
package service_test

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockProductRepository struct {
	mock.Mock
}

func (m *MockProductRepository) Create(product *model.Product) error {
	args := m.Called(product)
	return args.Error(0)
}

func TestProductService_CreateProduct(t *testing.T) {
	mockRepo := new(MockProductRepository)
	service := NewProductService(mockRepo)

	product := &model.Product{
		Name:  "Test Product",
		Price: 99.99,
	}

	mockRepo.On("Create", product).Return(nil)

	result, err := service.CreateProduct(1, &dto.CreateProductRequest{
		Name:  "Test Product",
		Price: 99.99,
	})

	assert.NoError(t, err)
	assert.NotNil(t, result)
	mockRepo.AssertExpectations(t)
}
```

---

## Summary

These examples demonstrate:
- ✅ Complete entity creation workflow
- ✅ Validation patterns
- ✅ Custom middleware
- ✅ Error handling
- ✅ Database operations
- ✅ Testing approaches

Use these patterns as templates when extending the application!
