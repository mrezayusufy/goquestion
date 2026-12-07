package repository

import (
	"database/sql"
	"errors"
	"goquestion-gameapp/internal/models"
)

type UserRepository interface {
	GetByID(id int64) (*models.User, error)
	GetByEmail(email string) (*models.User, error)
	Create(user *models.User) error
}

type userRepo struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepo{db: db}
}

// Create implements [UserRepository].
func (u *userRepo) Create(user *models.User) error {
	return u.db.
		QueryRow("INSERT INTO users (name, email, password) VALUES($1, $2, $3) RETURNING id, created_at",
			user.Name, user.Email, user.Password).
		Scan(&user.ID, &user.CreatedAt)
}

// GetByID implements [UserRepository].
func (u *userRepo) GetByID(id int64) (*models.User, error) {
	user := &models.User{}
	err := u.db.
		QueryRow("SELECT id, name, email, created_at FROM users WHERE id=$1", id).
		Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return user, err
}

// GetByID implements [UserRepository].
func (u *userRepo) GetByEmail(email string) (*models.User, error) {
	user := &models.User{}
	err := u.db.
		QueryRow("SELECT id, name, email, password, created_at FROM users WHERE email=$1", email).
		Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return user, err
}
