# Variables
APP_NAME = microservice
IMAGE_NAME = $(APP_NAME)
TAG = latest
PORT = 8080

# Default target
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  build       - Build the Go binary"
	@echo "  run         - Run the application locally"
	@echo "  test        - Run tests"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-run  - Run Docker container"
	@echo "  docker-stop - Stop and remove Docker container"
	@echo "  clean       - Clean build artifacts"

# Build the Go binary
.PHONY: build
build: deps
	@echo "Building $(APP_NAME)..."
	@mkdir -p bin
	@go build -o bin/$(APP_NAME) cmd/server/main.go
	@echo "Build complete: bin/$(APP_NAME)"

# Run the application locally
.PHONY: run
run: deps
	@echo "Running $(APP_NAME)..."
	@go run cmd/server/main.go

# Run tests
.PHONY: test
test: deps
	@echo "Running tests..."
	@go test ./...

# Build Docker image
.PHONY: docker-build
docker-build: deps
	@echo "Building Docker image $(IMAGE_NAME):$(TAG)..."
	@docker build -t $(IMAGE_NAME):$(TAG) .
	@echo "Docker image built successfully"

# Run Docker container
.PHONY: docker-run
docker-run: docker-build
	@echo "Running Docker container..."
	@docker run -d \
		--name $(APP_NAME) \
		-p $(PORT):$(PORT) \
		-v $(PWD)/data:/app/data \
		$(IMAGE_NAME):$(TAG)
	@echo "Container started on http://localhost:$(PORT)"
	@echo "Container name: $(APP_NAME)"

# Stop and remove Docker container
.PHONY: docker-stop
docker-stop:
	@echo "Stopping Docker container..."
	@docker stop $(APP_NAME) || true
	@docker rm $(APP_NAME) || true
	@echo "Container stopped and removed"

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@rm -f *.db
	@echo "Clean complete"

# Install dependencies
.PHONY: deps
deps:
	@echo "Installing dependencies..."
	@go mod tidy
	@go mod download