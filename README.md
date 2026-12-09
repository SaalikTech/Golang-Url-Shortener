# Go URL Shortener

A REST API for creating and managing short links, built with **Go**, **Gorilla Mux**, **GORM**, and **PostgreSQL**. It includes user registration, bcrypt password hashing, JWT-based authentication, link management, click tracking, optional expiry dates, and redirection.

## Features

- Register users and securely hash passwords with bcrypt.
- Log in and receive a signed JWT.
- Protect URL-management endpoints with Bearer-token authentication.
- Create short links for valid HTTP and HTTPS URLs.
- List the authenticated user's links.
- Delete only links owned by the authenticated user.
- Redirect short codes to their original URLs.
- Track redirect clicks.
- Optionally set an expiry date for a short link.
- Automatically migrate PostgreSQL tables using GORM.

## Tech stack

- Go
- PostgreSQL
- GORM
- Gorilla Mux
- JWT (`golang-jwt/jwt/v5`)
- bcrypt (`golang.org/x/crypto`)
- godotenv

## Project structure

```text
.
├── database/
│   └── db.go
├── handlers/
│   └── handlers.go
├── middleware/
│   └── auth.go
├── models/
│   └── models.go
├── utils/
│   ├── password.go
│   └── password_test.go
├── handlers/
│   └── handlers_test.go
├── middleware/
│   └── auth_test.go
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
└── main.go
```

## Prerequisites

- Go 1.22 or later
- PostgreSQL 12 or later
- Git

## Setup

### 1. Clone the repository

```bash
git clone https://github.com/YOUR-USERNAME/go-url-shortener.git
cd go-url-shortener
```

### 2. Create a PostgreSQL database

For example, create a database named `urlshortener` using your PostgreSQL client.

### 3. Configure environment variables

Copy `.env.example` to `.env` and edit the values for your local database.

```bash
cp .env.example .env
```

On Windows PowerShell:

```powershell
Copy-Item .env.example .env
```

Set a long random `JWT_SECRET` (at least 32 characters). Never commit `.env` or real credentials. The `.gitignore` excludes `.env`.

### 4. Install dependencies

```bash
go mod tidy
```

### 5. Run the server

```bash
go run .
```

The API listens on `http://localhost:8080` by default. GORM creates or updates the required tables at startup.

## API reference

All request and response bodies use JSON unless noted.

| Method | Endpoint | Auth | Description |
|---|---|---|---|
| `GET` | `/` | No | Health check |
| `POST` | `/register` | No | Create an account |
| `POST` | `/login` | No | Log in and receive a JWT |
| `POST` | `/api/v1/urls` | Yes | Create a short URL |
| `GET` | `/api/v1/urls` | Yes | List your URLs |
| `DELETE` | `/api/v1/urls/{id}` | Yes | Delete one of your URLs |
| `POST` | `/api/v1/logout` | Yes | Logout acknowledgement |
| `GET` | `/{code}` | No | Redirect to the original URL |

### Register

```bash
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"first_name":"Alex","last_name":"Taylor","email":"alex@example.com","password":"change-this-password"}'
```

### Login

```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"email":"alex@example.com","password":"change-this-password"}'
```

The response contains a `token`. Use it in the `Authorization` header for protected endpoints:

```text
Authorization: Bearer YOUR_JWT_TOKEN
```

### Create a short URL

```bash
curl -X POST http://localhost:8080/api/v1/urls \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{"url":"https://www.example.com"}'
```

Optional expiry date (RFC 3339):

```json
{
  "url": "https://www.example.com",
  "expires_at": "2030-01-01T00:00:00Z"
}
```

The response includes the generated `short_code` and full `short_url`.

### List your URLs

```bash
curl http://localhost:8080/api/v1/urls \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### Delete a short URL

```bash
curl -X DELETE http://localhost:8080/api/v1/urls/1 \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### Follow a short link

Open the returned short URL in a browser, or request it with curl:

```bash
curl -i http://localhost:8080/SHORT_CODE
```

The service responds with an HTTP redirect to the original URL.

## Configuration reference

| Variable | Purpose |
|---|---|
| `DB_HOST` | PostgreSQL host |
| `DB_USER` | PostgreSQL username |
| `DB_PASSWORD` | PostgreSQL password |
| `DB_PORT` | PostgreSQL port (usually `5432`) |
| `DB_NAME` | Database name |
| `SSL_MODE` | PostgreSQL SSL mode |
| `JWT_SECRET` | Secret used to sign JWTs (minimum 32 characters) |
| `BASE_URL` | Public base URL used when constructing short links |
| `PORT` | HTTP server port (default `8080`) |

## Security notes

- Passwords are stored as bcrypt hashes, not plain text.
- Protected endpoints require a valid, unexpired JWT.
- URL deletion is scoped to the authenticated user's records.
- Only HTTP and HTTPS destination URLs are accepted.
- Use HTTPS and a securely managed secret in production.
- JWT logout is client-side in this implementation: clients must discard their token. Server-side token revocation is not implemented.
- This project is a learning/demo API and has not been independently security-audited.

## Tests

Run the Go test suite with:

```bash
go test ./...
```

Unit tests are included for password hashing, JWT creation and parsing, and short-code generation. Database-backed integration tests for registration, login, URL creation, ownership checks, expiry, click tracking, and redirects should be added before relying on this service in production.

## Future improvements

- Add automated unit and PostgreSQL integration tests.
- Add rate limiting and abuse prevention.
- Add collision-aware short-code generation with a database uniqueness retry.
- Add token revocation or refresh-token support.
- Add pagination and URL analytics.
- Add Docker Compose for local PostgreSQL and application setup.
- Add API request examples or an OpenAPI specification.

## License

No licence has been selected yet. Add a `LICENSE` file if you intend to publish this project under an open-source licence.

## Author

**Your Name**  
GitHub: [@YOUR-USERNAME](https://github.com/YOUR-USERNAME)
