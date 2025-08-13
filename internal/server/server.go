package server

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"microservice/internal/dao"
	"microservice/internal/database"
	"microservice/internal/handlers"
)

type Server struct {
	router      *mux.Router
	port        string
	db          *sql.DB
	userHandler *handlers.UserHandler
}

func New() *Server {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Initialize database
	db, err := database.InitSQLite()
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	// Initialize DAOs
	userDAO := dao.NewUserDAO(db)

	// Initialize handlers
	userHandler := handlers.NewUserHandler(userDAO)

	s := &Server{
		router:      mux.NewRouter(),
		port:        port,
		db:          db,
		userHandler: userHandler,
	}

	s.setupRoutes()
	return s
}

func (s *Server) setupRoutes() {
	s.router.HandleFunc("/health", handlers.HealthHandler).Methods("GET")
	s.router.HandleFunc("/users", s.userHandler.CreateUser).Methods("POST")
}

func (s *Server) Start() error {
	fmt.Printf("Microservice started on http://localhost:%s\n", s.port)
	fmt.Println("Available endpoints:")
	fmt.Println("  GET  /health - Health check")
	fmt.Println("  POST /users  - Create user")
	return http.ListenAndServe(":"+s.port, s.router)
}