// internal/middleware/middleware.go

package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/aditya/go-user-api/internal/logger"
)

// RequestID injects a unique X-Request-ID header into every response
func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := uuid.New().String()
		c.Set("X-Request-ID", id)
		c.Locals("requestId", id)
		return c.Next()
	}
}

// RequestLogger logs method, path, status, and duration for every request
func RequestLogger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		err := c.Next() // process the request

		logger.Log.Info("Request completed",
			zap.String("requestId", c.Locals("requestId").(string)),
			zap.String("method",    c.Method()),
			zap.String("path",      c.Path()),
			zap.Int("status",       c.Response().StatusCode()),
			zap.Duration("duration", time.Since(start)),
		)
		return err
	}
}
