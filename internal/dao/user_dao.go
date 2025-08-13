package dao

import (
	"database/sql"
	"time"

	"golang.org/x/crypto/bcrypt"
	"microservice/internal/models"
)

type UserDAO struct {
	db *sql.DB
}

func NewUserDAO(db *sql.DB) *UserDAO {
	return &UserDAO{db: db}
}

func (dao *UserDAO) CreateUser(req *models.CreateUserRequest) (*models.User, error) {
	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	query := `
		INSERT INTO users (user_name, password, created_at, updated_at)
		VALUES (?, ?, ?, ?)
	`

	result, err := dao.db.Exec(query, req.UserName, string(hashedPassword), now, now)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &models.User{
		ID:        int(id),
		UserName:  req.UserName,
		Password:  string(hashedPassword),
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func (dao *UserDAO) GetUserByUsername(username string) (*models.User, error) {
	query := `
		SELECT id, user_name, password, created_at, updated_at
		FROM users
		WHERE user_name = ?
	`

	var user models.User
	err := dao.db.QueryRow(query, username).Scan(
		&user.ID,
		&user.UserName,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}