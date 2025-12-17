package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		requestID := uuid.New().String()

		c.Set("X-Request-Id", requestID)
		c.Locals("requestId", requestID)

		return c.Next()
	}
}
