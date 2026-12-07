package router

import (
	"database/sql"
	"goquestion-gameapp/internal/config"
	"goquestion-gameapp/internal/handlers"
	"goquestion-gameapp/internal/middleware"
	"goquestion-gameapp/internal/repository"
	"goquestion-gameapp/internal/usecase"

	"github.com/labstack/echo/v5"
	mw "github.com/labstack/echo/v5/middleware"
)

func Setup(db *sql.DB, cfg *config.Config) *echo.Echo {
	e := echo.New()
	e.Use(mw.RequestLogger())
	e.Use(mw.Recover())
	// e.Use(mw.CORS("*"))

	userRepo := repository.NewUserRepository(db)
	userUC := usecase.NewUserUsecase(userRepo, cfg.JWTSecret)
	userHandler := handlers.NewUserHandler(userUC)
	authHandler := handlers.NewAuthHandler(userUC)
	// api routes
	e.GET("/health-check", func(c *echo.Context) error {
		return c.JSON(200, map[string]string{
			"msg": "Hello world",
		})
	})
	api := e.Group("/api")
	// public routes
	api.POST("/register", authHandler.Register)
	api.POST("/login", authHandler.Login)
	// protected routes
	protected := api.Group("", middleware.JWTAuth(cfg.JWTSecret))
	protected.GET("/me", func(c *echo.Context) error {
		return c.JSON(200, map[string]interface{}{
			"user_id": c.Get("user_id"),
			"email":   c.Get("email"),
		})
	})
	protected.GET("/users/:id", userHandler.Get)
	return e
}
