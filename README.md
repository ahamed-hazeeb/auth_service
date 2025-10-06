# Points Auth Service

Authentication and user management microservice for Virtual Points Transfer System.

## Features

- User registration & authentication
- JWT token generation & validation
- User points management
- Password hashing with bcrypt

## API Endpoints

- `POST /register` - User registration
- `POST /login` - User login
- `POST /validate` - Token validation
- `GET /users/:id` - Get user by ID
- `PUT /users/:id/points` - Update user points

## Tech Stack

- **Go** with Gin framework
- **PostgreSQL** with GORM
- **JWT** for authentication
- **bcrypt** for password security

## Quick Start

```bash
git clone https://github.com/ahamed-hazeeb/auth-service.git
cd auth-service
go run main.go
```
