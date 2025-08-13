#!/bin/bash

echo "Building microservice..."
go build -o bin/microservice cmd/server/main.go
echo "Build complete: bin/microservice"