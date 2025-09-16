package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"refresh-token/config"
	"refresh-token/internal/container"
	"refresh-token/internal/delivery/http/routes"
	"refresh-token/internal/infrastructure"
	"refresh-token/migration"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
)

func main() {
	// Load config
	config.InitConfig()

	// Init DB dengan pooling
	infrastructure.InitDB()

	// Run migration
	migration.AutoMigrate(infrastructure.GetDB())

	// Build DI container
	c := container.NewContainer()

	// Init Echo
	e := echo.New()

	// Register routes
	routes.RegisterRoutes(e, c.AuthUsecase)

	// Custom HTTP server
	server := &http.Server{
		Addr:    ":" + config.AppConfig.Server.Port,
		Handler: e,
	}

	// Start server di goroutine
	go func() {
		if err := e.StartServer(server); err != nil && err != http.ErrServerClosed {
			e.Logger.Fatalf("shutting down the server: %v", err)
		}
	}()

	// Listen signal OS
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit
	fmt.Println("Shutting down server...")

	// Context timeout untuk shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Shutdown Echo
	if err := e.Shutdown(ctx); err != nil {
		e.Logger.Fatal("Server forced to shutdown:", err)
	}

	// Tutup DB pool
	infrastructure.CloseDB()
	fmt.Println("Database connection closed.")

	fmt.Println("Server exited gracefully")
}
