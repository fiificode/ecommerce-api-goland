# Ecommerce API

A Golang REST API for an e-commerce platform.

**Module:** `github.com/fiificode/ecom-api-golang`
**Go Version:** 1.26.2

## Project Structure

```
ecommerce-api/
├── cmd/
│   ├── main.go          # Application entry point
│   ├── api/
│   │   └── api.go       # APIServer struct and Run() method
│   └── migrate/         # Migration scripts directory
├── config/
│   └── env.go           # Configuration struct and environment loading
├── database/
│   └── db.go            # MySQL database connection setup
├── services/
│   └── user/
│       └── routes.go    # User handler and route registration
├── bin/                 # Compiled binary output
├── .env                 # Environment variables
├── go.mod
├── go.sum
└── Makefile
```

## Packages

### `cmd/main.go`
Application entry point. Initializes MySQL database, creates and starts API server on port 8080.

### `cmd/api/api.go`
Defines `APIServer` struct with `address` and `db` (*sql.DB). `NewAPIServer()` creates instances, `Run()` registers routes under `/api/v1` prefix using Gorilla Mux.

### `config/env.go`
Loads environment variables from `.env` using godotenv. `Config` struct holds:
- `PublicHost` (default: `http://localhost`)
- `Port` (default: `8080`)
- `DBUser`, `DBPassword`, `DBAddress`, `DBName`

### `database/db.go`
`NewMySQLStorage()` creates and returns a *sql.DB connection to MySQL.

### `services/user/routes.go`
User service handlers. `Handler` struct, `NewHandler()`, `RegisterRoutes()` registers:
- `POST /api/v1/login` -> `handleLogin`
- `POST /api/v1/register` -> `handleRegister`

## Environment Variables

```env
DB_USER=root
DB_PASSWORD=NewPassword123
DB_HOST=127.0.0.1
DB_PORT=3306
DB_NAME=ecommerce_golang
```

## Dependencies

- `github.com/go-sql-driver/mysql v1.9.3` — MySQL driver
- `github.com/gorilla/mux v1.8.1` — HTTP router
- `github.com/joho/godotenv v1.5.1` — .env loading

## Build & Run

```bash
make build    # Compile to bin/ecommerce-api
make run      # Build and run
make test     # Run tests
```

## API Endpoints

| Method | Path | Handler |
|--------|------|---------|
| POST | `/api/v1/login` | `handleLogin` (stub) |
| POST | `/api/v1/register` | `handleRegister` (stub) |

## Missing / TODO

- No database models or schema defined
- No authentication middleware
- Login/register handlers are empty stubs
- No migration system in `cmd/migrate/`
- No additional services (products, orders, etc.)
