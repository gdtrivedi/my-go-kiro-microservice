FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o microservice cmd/server/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates sqlite
WORKDIR /app

# Create data directory for SQLite database
RUN mkdir -p /app/data

COPY --from=builder /app/microservice .

# Set environment variable for database path
ENV DB_PATH=/app/data/microservice.db

EXPOSE 8080
CMD ["./microservice"]