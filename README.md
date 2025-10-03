# OTS74 API - Go Implementation

A high-performance REST API for OTS Website built with Go, Fiber v3, and MySQL.

## 🏗️ Project Structure

```
api-go/
├── cmd/
│   └── api/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration management
│   ├── database/
│   │   └── database.go          # Database connection and utilities
│   └── models/                  # Data models (to be added)
├── pkg/
│   └── utils/
│       └── response.go          # HTTP response utilities
├── .env.example                 # Example environment variables
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

## 🔧 Configuration

Edit `.env` file:

```env
# Application
APP_PORT=3000

# Database
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=otserver

# CORS
FRONTEND_URL=http://localhost:5173

# Game Server
GAME_SERVER_IP=127.0.0.1
GAME_SERVER_PORT=7171
GAME_SERVER_TIMEOUT=5000
```

### Run with auto-reload (requires air)

```bash
# Install air
go install github.com/air-verse/air@latest

# Run with auto-reload
air
```

### Run tests

```bash
go test ./...
```

### Format code

```bash
go fmt ./...
```

### Lint code

```bash
# Install golangci-lint
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run linter
golangci-lint run
```
