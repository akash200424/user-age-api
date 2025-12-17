package routes

import (
	"user-age-api/internal/handler"

	"github.com/gofiber/fiber/v2"
)

func RegisterUserRoutes(app *fiber.App, handler *handler.UserHandler) {
	app.Get("/users/:id", handler.GetUserByID)
	app.Post("/users", handler.CreateUser)
}
