# Setup Guide

## Prerequisites

- Go 1.22+
- MongoDB Atlas account (or a local MongoDB instance)

## 1. Clone & Install Dependencies

```bash
git clone <repo-url>
cd <repo-directory>
go mod download
```

## 2. Environment Variables

Copy the example file and fill in your values:

```bash
cp .env.example .env
```

| Variable | Default | Description |
|---|---|---|
| `SERVER_PORT` | `8080` | HTTP server port |
| `MONGO_URI` | — | MongoDB connection string |
| `MONGO_DB` | `user_management` | Database name |
| `JWT_SECRET` | — | Secret key for signing JWT tokens |
| `JWT_EXPIRY_HOURS` | `24` | Token lifetime in hours |

### MongoDB Atlas URI format

```
mongodb+srv://<username>:<password>@<cluster-host>/?appName=<app>
```

> **Network Access**: make sure your IP is whitelisted in Atlas → Network Access.

## 3. Run Locally

```bash
# Export env vars and start the server
export $(grep -v '^#' .env | xargs)
go run ./cmd/api
```

Server starts on `http://localhost:8080` by default.

## 4. Run with Docker

```bash
docker compose up --build
```

The `docker-compose.yml` reads variables from `.env` automatically.

## 5. Run Tests

```bash
go test ./...
```

Tests use an in-memory mock — no database connection needed.

## 6. Example API Calls

```bash
# Register
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","email":"alice@example.com","password":"secret123"}'

# Login
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@example.com","password":"secret123"}'

# List users (replace <token> with the JWT from login)
curl http://localhost:8080/users \
  -H "Authorization: Bearer <token>"

# Bulk create
curl -X POST http://localhost:8080/users/bulk \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '[{"name":"Bob","email":"bob@example.com","password":"pass001"},{"name":"Carol","email":"carol@example.com","password":"pass002"}]'
```
