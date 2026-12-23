# Job Market Intelligence

A job market intelligence platform designed to collect, normalize, and analyze job listings from multiple sources.

The project is being developed as a portfolio project, with a focus on backend engineering, data integration, and scalable application architecture.

## Technology Stack

- **Go** — Backend API
- **React** — Frontend (planned)
- **PostgreSQL** — Database (planned)
- **Apache Kafka** — Event streaming (planned)

## Project Structure

```text
job-market-intelligence/
└── backend/
    └── go-api/
        ├── go.mod
        └── main.go
```

## Requirements

- Go 1.27.5 or compatible version

Check your Go installation:

```bash
go version
```

## Build

From the Go API directory:

```bash
cd backend/go-api
go build -o go-api .
```

This generates an executable named `go-api` in the current directory.

## Run

Start the API directly:

```bash
go run .
```

Or run the compiled executable:

```bash
./go-api
```

The server listens on port **8080**.

## API Endpoints

### Health Check

#### `GET /health`

Checks whether the API is running.

**Response:** `200 OK`

```json
{
  "status": "ok",
  "application": "job-market-intelligence"
}
```

#### `POST /health`

Currently provides a basic POST endpoint for testing HTTP method routing.

**Response:** `200 OK`

```text
Health check received!
```

### Testing the Endpoints

Using `curl`:

```bash
curl http://localhost:8080/health
```

```bash
curl -X POST http://localhost:8080/health
```

Unsupported HTTP methods are rejected by Go's HTTP router with `405 Method Not Allowed` when the path matches a registered route.

## Development

Run the application:

```bash
go run .
```

Build the application:

```bash
go build .
```

Run tests:

```bash
go test ./...
```

## Project Status

The project is under active development.

Current functionality:
- Basic HTTP server.
- HTTP method-based routing.
- JSON health-check response.

Planned functionality:
- Integration with external job listing sources.
- Job listing normalization.
- Persistent storage.
- REST API for job listing queries and insights.
- Event-driven processing with Apache Kafka.
- Frontend application.