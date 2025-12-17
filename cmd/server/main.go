package main

import (
	"log"

	"user-age-api/config"
	"user-age-api/internal/handler"
	"user-age-api/internal/repository"
	"user-age-api/internal/routes"
	"user-age-api/internal/service"

	"user-age-api/internal/logger"
	"user-age-api/internal/middleware"

	"github.com/gofiber/fiber/v2"
)

func main() {
	// Init logger
	logger.Init()
	defer logger.Sync()

	logger.Log.Info("starting server")

	// DB
	db := config.ConnectDB()
	defer db.Close()

	// Layers
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	// Fiber app
	app := fiber.New()

	// Middlewares
	app.Use(middleware.RequestID())
	app.Use(middleware.RequestLogger())

	// Routes
	routes.RegisterUserRoutes(app, userHandler)

	logger.Log.Info("server running on :8080")
	log.Fatal(app.Listen(":8080"))
}
