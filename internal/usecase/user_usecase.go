package usecase

import (
	"errors"
	"goquestion-gameapp/internal/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type UserUsecase interface {
	GetUser(id int64) (*models.User, error)
	Register(name, email, password string) (*models.User, error)
	Login(email, password string) (string, error)
}

type userUsecase struct {
	repo      UserRepository
	jwtSecret string
}

type UserRepository interface {
	GetByID(id int64) (*models.User, error)
	GetByEmail(email string) (*models.User, error)
	Create(user *models.User) error
}

func NewUserUsecase(repo UserRepository, jwtSecret string) UserUsecase {
	return &userUsecase{repo: repo, jwtSecret: jwtSecret}
}

func (uc *userUsecase) GetUser(id int64) (*models.User, error) {
	return uc.repo.GetByID(id)
}

func (uc *userUsecase) Register(name, email, password string) (*models.User, error) {
	// check if email exists
	existing, err := uc.repo.GetByEmail(email)
	if existing != nil {
		return nil, errors.New("email already registered")
	}
	if err != nil {
		return nil, errors.New(err.Error())
	}
	// hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user := &models.User{
		Name:     name,
		Email:    email,
		Password: string(hashedPassword),
	}
	err = uc.repo.Create(user)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (uc *userUsecase) Login(email, password string) (string, error) {
	user, err := uc.repo.GetByEmail(email)
	if err != nil {
		return "", errors.New(err.Error())
	}
	// compare password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", errors.New(err.Error())
	}
	// Generate JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	})
	tokenString, err := token.SignedString([]byte(uc.jwtSecret))
	if err != nil {
		return "", err
	}
	return tokenString, nil
}
