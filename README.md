# 📚 Bookstore API

RESTful API for managing Books, Authors, and Publishers.

**Tech Stack:** Go Gin • GORM • PostgreSQL • JWT Authentication

## Installation

How to run this project:

1. Clone the repo
   ```zsh
   git clone <repo-url> && cd bookstore-api
   ```

2. Install dependencies
   ```zsh
   go mod tidy
   ```

3. Copy the env file and update with your configuration
   ```zsh
   cp .env.example .env
   ```

4. Create the database
   ```zsh
   createdb bookstore
   ```

5. Run migration
   ```zsh
   go run ./cmd/api migrate
   ```

6. (Optional) Seed demo data
   ```zsh
   go run ./cmd/api seed
   ```

7. Run the project
   ```zsh
   go run ./cmd/api server
   ```

8. Visit the health check
   ```zsh
   http://localhost:8080/health-check
   ```

### Docker

```zsh
docker-compose up --build -d
docker-compose exec api ./server migrate-seed
```

### Makefile

```zsh
make run           # Start server
make migrate       # Run database migrations
make seed          # Run database seeder
make migrate-seed  # Run migrations + seed
make build         # Build binary with version info
make docker-up     # Docker compose up
make docker-down   # Docker compose down
make test          # Run tests
make tidy          # go mod tidy
make run-linter    # Run golangci-lint
```

### CLI Commands

```zsh
go run ./cmd/api server         # Start REST server
go run ./cmd/api migrate        # Run database migrations
go run ./cmd/api seed           # Run database seeder
go run ./cmd/api migrate-seed   # Run migrations then seed
```

## Project Structure

```
bookstore-api/
├── cmd/api/main.go              # Entry point (CLI: server, seed)
├── app/
│   ├── app.go                   # Init(), Shutdown() lifecycle
│   └── router.go                # Route registration
├── config/
│   ├── config.go                # Init(), Validate(), env helpers
│   ├── app.go                   # AppConfig
│   ├── database.go              # DatabaseConfig + ConnectionURL()
│   └── jwt.go                   # JWTConfig
├── handler/
│   ├── handler.go               # Handler struct + NewHandler() DI
│   ├── auth_handler.go          # Register, Login, Me
│   ├── author_handler.go        # CRUD Authors
│   ├── book_handler.go          # CRUD Books
│   ├── publisher_handler.go     # CRUD Publishers
│   └── health_handler.go        # HealthCheck, Ping
├── internal/
│   ├── author/                  # dto.go, model.go, repository.go, service.go
│   ├── book/                    # dto.go, model.go, repository.go, service.go
│   ├── publisher/               # dto.go, model.go, repository.go, service.go
│   ├── user/                    # dto.go, model.go, repository.go, service.go
│   ├── database/database.go     # InitDB(), Shutdown(), DBConnection registry
│   └── health_checks/handler.go # Service struct + GetStatus()
├── database/
│   ├── migration/migration.go   # GORM AutoMigrate
│   └── seeder/seeder.go         # Demo data
├── pkg/
│   ├── db/database.go           # NewDB(), WithTimeout(), WithDefaultTimeout()
│   ├── helper/                  # response, pagination, validation, errors
│   └── middleware/              # JWT auth, CORS
├── docs/                        # Postman collection
├── Dockerfile
├── docker-compose.yml
├── Makefile
└── .env.example
```

## Environment Variables

| Variable | Required | Default | Description |
|---|---|---|---|
| `APP_NAME` | No | `bookstore-api` | Application name |
| `APP_PORT` | No | `8080` | HTTP listen port |
| `APP_ENV` | No | `development` | `development` / `production` |
| `APP_VERSION` | No | `1.0.0` | App version |
| `DB_NAME` | **Yes** | — | PostgreSQL database name |
| `DB_HOST` | **Yes** | — | Database host |
| `DB_USER` | **Yes** | — | Database user |
| `DB_PASSWORD` | **Yes** | — | Database password |
| `DB_PORT` | **Yes** | — | Database port |
| `DB_POOL_SIZE` | No | `25` | Max connection pool size |
| `DB_READ_TIMEOUT` | No | `5000` | Read timeout (ms) |
| `DB_WRITE_TIMEOUT` | No | `5000` | Write timeout (ms) |
| `DB_CONNECTION_MAX_LIFETIME_MINUTE` | No | `30` | Connection max lifetime (min) |
| `DB_SSLMODE` | No | `disable` | SSL mode |
| `JWT_SECRET` | **Yes** | — | JWT signing secret |
| `JWT_EXPIRY_HOURS` | No | `24` | Token expiry in hours |

## API Endpoints

Base URL: `http://localhost:8080`

### Public

| Method | Endpoint | Description |
|---|---|---|
| GET | `/ping` | Ping |
| GET | `/health-check` | Health check + DB status |
| POST | `/api/v1/auth/register` | Register user |
| POST | `/api/v1/auth/login` | Login & get JWT |

### Protected (Bearer Token Required)

| Method | Endpoint | Description |
|---|---|---|
| GET | `/api/v1/auth/me` | Current user info |
| POST | `/api/v1/authors` | Create author |
| GET | `/api/v1/authors` | List authors (paginated) |
| GET | `/api/v1/authors/:id` | Author detail + books |
| PUT | `/api/v1/authors/:id` | Update author |
| DELETE | `/api/v1/authors/:id` | Soft delete author |
| POST | `/api/v1/publishers` | Create publisher |
| GET | `/api/v1/publishers` | List publishers (paginated) |
| GET | `/api/v1/publishers/:id` | Publisher detail + books |
| PUT | `/api/v1/publishers/:id` | Update publisher |
| DELETE | `/api/v1/publishers/:id` | Soft delete publisher |
| POST | `/api/v1/books` | Create book |
| GET | `/api/v1/books` | List books (filterable) |
| GET | `/api/v1/books/:id` | Book with author/publisher |
| PUT | `/api/v1/books/:id` | Update book |
| DELETE | `/api/v1/books/:id` | Soft delete book |

### Query Parameters (List Endpoints)

| Param | Default | Description |
|---|---|---|
| `page` | `1` | Page number |
| `per_page` | `10` | Items per page (max 100) |
| `sort` | `created_at` | Sort field (whitelisted) |
| `order` | `desc` | `asc` or `desc` |
| `search` | — | Search name/title (ILIKE) |
| `author_id` | — | Filter books by author |
| `publisher_id` | — | Filter books by publisher |

## Response Format

```json
{
  "success": true,
  "message": "books retrieved successfully",
  "data": [],
  "meta": { "page": 1, "per_page": 10, "total": 8, "total_pages": 1 }
}
```

```json
{
  "success": false,
  "message": "validation error",
  "errors": [{ "field": "title", "message": "title is required" }]
}
```

## Demo Credentials (Seeder)

| Email | Password |
|---|---|
| admin@bookstore.com | password123 |
| john@bookstore.com | password123 |

## Postman Collection

Import `docs/bookstore-api.postman_collection.json` into Postman.

Auto-saves JWT token and entity IDs after create/login requests.