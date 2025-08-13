# Go Microservice

A minimal Go microservice with HTTP API.

## Quick Start

```bash
# Install dependencies
go mod tidy

# Run the service
go run main.go

# Test health endpoint
curl http://localhost:8080/health
```

## Docker

```bash
# Build image
docker build -t microservice .

# Run container
docker run -p 8080:8080 microservice
```

## Endpoints

- `GET /health` - Health check endpoint