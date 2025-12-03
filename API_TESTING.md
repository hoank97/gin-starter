# API Testing Guide

This guide shows how to test the Gin API endpoints using curl.

## Prerequisites

Make sure PostgreSQL is running on:
- Host: localhost
- Port: 5432
- Database: gin_db
- User: postgres
- Password: postgres

## Start the Server

```bash
# Option 1: Using make
make run

# Option 2: Direct command
go run cmd/api/main.go
```

## 1. Health Check

```bash
curl -X GET http://localhost:8080/health
```

Expected Response:
```json
{
  "status": "ok",
  "message": "Service is running"
}
```

## 2. Register a New User

```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john.doe@example.com",
    "username": "johndoe",
    "password": "password123",
    "first_name": "John",
    "last_name": "Doe"
  }'
```

Expected Response:
```json
{
  "id": 1,
  "email": "john.doe@example.com",
  "username": "johndoe",
  "first_name": "John",
  "last_name": "Doe",
  "role": "user",
  "is_active": true
}
```

## 3. Login

```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "johndoe",
    "password": "password123"
  }'
```

Expected Response:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "email": "john.doe@example.com",
    "username": "johndoe",
    "first_name": "John",
    "last_name": "Doe",
    "role": "user",
    "is_active": true
  }
}
```

**Save the token for the next requests!**

## 4. Get User Profile (Protected)

```bash
# Replace YOUR_TOKEN with the token from login
curl -X GET http://localhost:8080/api/users/profile \
  -H "Authorization: Bearer YOUR_TOKEN"
```

Expected Response:
```json
{
  "id": 1,
  "email": "john.doe@example.com",
  "username": "johndoe",
  "first_name": "John",
  "last_name": "Doe",
  "role": "user",
  "is_active": true
}
```

## 5. Update User Profile (Protected)

```bash
curl -X PUT http://localhost:8080/api/users/profile \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "first_name": "Jonathan",
    "last_name": "Doe Jr."
  }'
```

## 6. Get All Users (Protected)

```bash
curl -X GET "http://localhost:8080/api/users?limit=10&offset=0" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

Expected Response:
```json
{
  "data": [
    {
      "id": 1,
      "email": "john.doe@example.com",
      "username": "johndoe",
      "first_name": "Jonathan",
      "last_name": "Doe Jr.",
      "role": "user",
      "is_active": true
    }
  ],
  "total": 1,
  "limit": 10,
  "offset": 0
}
```

## 7. Get User by ID (Protected)

```bash
curl -X GET http://localhost:8080/api/users/1 \
  -H "Authorization: Bearer YOUR_TOKEN"
```

## 8. Delete User (Protected)

```bash
curl -X DELETE http://localhost:8080/api/users/1 \
  -H "Authorization: Bearer YOUR_TOKEN"
```

Expected Response: HTTP 204 No Content

## Testing Without Authorization

Try accessing a protected endpoint without a token:

```bash
curl -X GET http://localhost:8080/api/users/profile
```

Expected Response:
```json
{
  "error": "Authorization header is required"
}
```

## Testing with Invalid Token

```bash
curl -X GET http://localhost:8080/api/users/profile \
  -H "Authorization: Bearer invalid-token"
```

Expected Response:
```json
{
  "error": "Invalid or expired token"
}
```

## Validation Errors

Try registering with invalid email:

```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "invalid-email",
    "username": "testuser",
    "password": "123",
    "first_name": "Test",
    "last_name": "User"
  }'
```

Expected Response:
```json
{
  "error": "Key: 'CreateUserRequest.Email' Error:Field validation for 'Email' failed on the 'email' tag\nKey: 'CreateUserRequest.Password' Error:Field validation for 'Password' failed on the 'min' tag"
}
```

## Using Postman

Import these endpoints into Postman:

1. Create a new Collection "Gin API"
2. Add environment variable `baseUrl`: `http://localhost:8080`
3. Add environment variable `token`: (will be set after login)
4. Import all endpoints above
5. Use `{{baseUrl}}` and `{{token}}` in your requests

## Using HTTPie (Alternative to curl)

Install HTTPie: `brew install httpie`

```bash
# Register
http POST localhost:8080/api/auth/register \
  email=john@example.com \
  username=johndoe \
  password=password123 \
  first_name=John \
  last_name=Doe

# Login
http POST localhost:8080/api/auth/login \
  username=johndoe \
  password=password123

# Get Profile
http GET localhost:8080/api/users/profile \
  "Authorization:Bearer YOUR_TOKEN"
```

## Troubleshooting

### Database Connection Error

If you see: `Failed to connect to database`

1. Make sure PostgreSQL is installed and running
2. Check your `.env` file for correct database credentials
3. Create the database if it doesn't exist:
   ```bash
   psql -U postgres -c "CREATE DATABASE gin_db;"
   ```

### Port Already in Use

If port 8080 is already in use, change `SERVER_PORT` in `.env` file.

### Invalid Token

Tokens expire after 24 hours by default. Login again to get a new token.
