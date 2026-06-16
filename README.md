# User Management API

REST API for user management built with Go, Gin, MongoDB Atlas, and JWT authentication.

## Tech Stack

| Layer | Technology |
|---|---|
| Language | Go 1.22 |
| Framework | Gin |
| Database | MongoDB Atlas |
| Auth | JWT HS256 (golang-jwt/jwt/v5) |
| Password | bcrypt |
| Architecture | Hexagonal (Ports & Adapters) |

## Project Structure

```
.
├── cmd/api/            # Entry point, server bootstrap
├── config/             # Config loader (env vars)
├── internal/
│   ├── domain/         # Core entities (User, UserInput)
│   ├── application/
│   │   ├── port/       # Interfaces (UserUsecase, UserRepository)
│   │   └── service/    # Business logic + unit tests
│   └── adapter/
│       ├── handler/http/   # Gin handlers, middleware, router
│       └── repository/mongodb/  # MongoDB implementation
└── pkg/jwt/            # JWT generate/validate helpers
```

## API Endpoints

### Auth (public)

| Method | Path | Description |
|---|---|---|
| `POST` | `/auth/register` | Register a new user |
| `POST` | `/auth/login` | Login and get JWT token |

### Users (JWT required)

| Method | Path | Description |
|---|---|---|
| `POST` | `/users` | Create a single user |
| `POST` | `/users/bulk` | Create multiple users at once |
| `GET` | `/users` | List all users |
| `GET` | `/users/:id` | Get user by ID |
| `PUT` | `/users/:id` | Update user name/email |
| `DELETE` | `/users/:id` | Delete user |

Pass the token in the `Authorization` header:
```
Authorization: Bearer <token>
```

### Request / Response Examples

**POST /auth/register**
```json
// Request
{ "name": "Alice", "email": "alice@example.com", "password": "secret123" }

// Response 201
{ "id": "...", "name": "Alice", "email": "alice@example.com", "created_at": "..." }
```

**POST /auth/login**
```json
// Request
{ "email": "alice@example.com", "password": "secret123" }

// Response 200
{ "token": "<jwt>" }
```

**POST /users/bulk**
```json
// Request
[
  { "name": "Bob",   "email": "bob@example.com",   "password": "pass001" },
  { "name": "Carol", "email": "carol@example.com", "password": "pass002" }
]

// Response 201 — array of created users
```

## Quick Start

See [SETUP.md](SETUP.md) for full setup instructions.

```bash
# 1. Copy and fill in env vars
cp .env.example .env

# 2. Run
go run ./cmd/api

# 3. Or with Docker
docker compose up --build
```

## Running Tests

```bash
go test ./...
```

All tests are unit tests using an in-memory mock repository — no database connection required.
