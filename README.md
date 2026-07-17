# GIF Downloader

A Go REST API service that searches and downloads GIFs from [Giphy](https://giphy.com/), saves them to local storage, and tracks them in a PostgreSQL database.

## Features

- Search GIFs by keyword via the Giphy API
- Downloads GIF files to local `./downloads/` directory
- Stores GIF metadata (name, local path, rank) in PostgreSQL
- Returns cached results from DB on repeat searches (avoids duplicate API calls)
- Structured logging with Zap
- Optional API key authentication

## Tech Stack

- **Language:** Go 1.18+
- **Framework:** [Gin](https://github.com/gin-gonic/gin)
- **Database:** PostgreSQL + [sqlx](https://github.com/jmoiron/sqlx)
- **GIF API:** [Giphy](https://developers.giphy.com/) via [gogiphy](https://github.com/icehtwoo/gogiphy)
- **Logging:** [Zap](https://github.com/uber-go/zap)

## Project Structure

```
gif-downloader/
├── cmd/
│   └── main.go                  # Entry point
├── api/
│   ├── handler/gif.go           # HTTP handler (routes)
│   ├── usecase/gif.go           # Business logic (search, download, save)
│   └── repository/gif.go        # Database queries
├── domain/
│   ├── dto/gif.go               # Data models
│   └── interfaces/gif.go        # Interface definitions
├── internal/
│   ├── config/config.go         # Environment config
│   ├── database/
│   │   ├── connection.go        # PostgreSQL connection
│   │   └── migrations/          # SQL migration files
│   └── logging/                 # Zap logger setup
├── middleware/auth.go           # API key auth middleware
├── downloads/                   # GIF files saved here (auto-created)
├── MakeFile                     # DB migration commands
└── go.mod
```

## Setup

### 1. Prerequisites

- Go 1.18+
- PostgreSQL running locally

### 2. Create the database

```bash
createdb giphy
```

### 3. Run migrations

```bash
make migrate-prepare    # Install golang-migrate (one-time)
make db-migrateup       # Create tables
```

### 4. Environment variables

All variables have sensible defaults for local development:

| Variable       | Default                              | Description              |
|----------------|--------------------------------------|--------------------------|
| `DB_HOST`      | `localhost`                          | PostgreSQL host          |
| `DB_USER`      | `postgres`                           | Database user            |
| `DB_PASS`      | `testing123`                         | Database password        |
| `DB_NAME`      | `giphy`                              | Database name            |
| `HTTP_ADDR`    | `8070`                               | Server port              |
| `GIPHY_API_KEY`| *(built-in default)*                 | Giphy API key            |
| `API_KEY`      | *(unset = open access)*              | Optional API key for auth|

### 5. Get a Giphy API Key

The app needs a Giphy API key to search and download GIFs. A free key is sufficient.

1. Go to [developers.giphy.com](https://developers.giphy.com/)
2. Click **Create an Account** (or log in)
3. Go to **Dashboard** → **Create an App**
4. Select **API** (not SDK)
5. Give your app a name and description
6. Copy the **API Key** shown on the dashboard

Set it as an environment variable:

```bash
export GIPHY_API_KEY=your_api_key_here
```

> **Note:** A default key is built into the config for quick local testing, but it may be rate-limited. Use your own key for reliable usage.

### 6. Run the server

```bash
go run cmd/main.go
```

## API

### Health Check

```
GET /_health
```

Response: `{"message": "Ok"}`

### Search & Download GIFs

```
POST /api/v1/gif/search?name=cats&limit=3
```

| Parameter | Type   | Required | Description                     |
|-----------|--------|----------|---------------------------------|
| `name`    | string | Yes      | Search keyword                  |
| `limit`   | int    | No       | Number of GIFs (default: 1)     |

**Response:**
```json
{
  "gif_url": [
    "./downloads/cats-Funny_Cat.gif",
    "./downloads/cats-Cat_Jump.gif",
    "./downloads/cats-Sleepy_Kitty.gif"
  ]
}
```

Downloaded GIFs are saved in the `./downloads/` directory and their paths are cached in the database.

### Authentication (Optional)

Set the `API_KEY` environment variable to enable API key auth:

```bash
export API_KEY=my-secret-key
```

Then pass the key in requests:
```
X-API-Key: my-secret-key
```

If `API_KEY` is not set, all requests are allowed (open access).

## Database Migrations

```bash
make db-migrateup      # Apply migrations
make db-migratedown    # Rollback migrations
make db-migrateforce   # Force migration version
```
