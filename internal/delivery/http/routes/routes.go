package routes

import (
	"refresh-token/internal/delivery/http/handler"
	"refresh-token/internal/delivery/http/middleware"
	"refresh-token/internal/domain/contract"

	"github.com/labstack/echo/v4"
)

func RegisterRoutes(e *echo.Echo, authUsecase contract.AuthUsecase) {
	// Buat instance handler
	authHandler := handler.NewAuthHandler(authUsecase)

	// Public routes (tidak memerlukan JWT)
	e.POST("/register", authHandler.Register)
	e.POST("/login", authHandler.Login)
	e.POST("/refresh-token", authHandler.RefreshToken)

	// Restricted group (memerlukan JWT)
	r := e.Group("/api/v1")
	r.Use(middleware.JWTAuthMiddleware)
	r.GET("/profile", authHandler.GetMyProfile)
	r.POST("/logout", authHandler.Logout)
	r.POST("/logout-all", authHandler.RevokeAllSessions)
}
