package handlers

import (
	"goquestion-gameapp/internal/models"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
)

type UserHandler struct {
	usecase UserUsecase
}

type UserUsecase interface {
	GetUser(id int64) (*models.User, error)
	Register(name, email, password string) (*models.User, error)
	Login(email, password string) (string, error)
}

func NewUserHandler(uc UserUsecase) *UserHandler {
	return &UserHandler{usecase: uc}
}

func (h *UserHandler) Get(c *echo.Context) error {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	user, err := h.usecase.GetUser(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "not found"})
	}
	return c.JSON(http.StatusOK, user)
}
