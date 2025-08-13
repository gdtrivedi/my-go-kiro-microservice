package handlers

import (
	"encoding/json"
	"net/http"

	"microservice/internal/dao"
	"microservice/internal/models"
)

type UserHandler struct {
	userDAO *dao.UserDAO
}

func NewUserHandler(userDAO *dao.UserDAO) *UserHandler {
	return &UserHandler{userDAO: userDAO}
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req models.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate input
	if req.UserName == "" || req.Password == "" {
		http.Error(w, "user_name and password are required", http.StatusBadRequest)
		return
	}

	user, err := h.userDAO.CreateUser(&req)
	if err != nil {
		if err.Error() == "UNIQUE constraint failed: users.user_name" {
			http.Error(w, "Username already exists", http.StatusConflict)
			return
		}
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	response := models.CreateUserResponse{
		ID:        user.ID,
		UserName:  user.UserName,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}