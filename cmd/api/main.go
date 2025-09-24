package main

import (
	"log"
	"log/slog"

	"github.com/mauvalente/go-crud-mvc/internal/users/handlers"
	"github.com/mauvalente/go-crud-mvc/internal/users/repository"
	"github.com/mauvalente/go-crud-mvc/internal/users/services"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	userRepository := repository.NewUserRepository()
	userService := services.NewUserService(userRepository)

	userHandler := handlers.NewUserHandler(*userService)

	apiRouter := router.Group("/api")

	userHandler.RegisterRouter(apiRouter)

	slog.Info("Initializing service on", "port", 8080)

	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Error initializing service %w", err)
	}
}
