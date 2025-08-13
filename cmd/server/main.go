package main

import (
	"log"
	"microservice/internal/server"
)

func main() {
	srv := server.New()
	if err := srv.Start(); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}