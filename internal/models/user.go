package models

import "time"

type User struct {
	ID        int       `json:"id"`
	UserName  string    `json:"user_name"`
	Password  string    `json:"-"` // Don't include in JSON responses
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateUserRequest struct {
	UserName string `json:"user_name"`
	Password string `json:"password"`
}

type CreateUserResponse struct {
	ID        int       `json:"id"`
	UserName  string    `json:"user_name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}