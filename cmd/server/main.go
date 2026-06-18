// cmd/server/main.go

package main

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"
	"go.uber.org/zap"

	"github.com/aditya/go-user-api/config"
	db "github.com/aditya/go-user-api/db/sqlc"
	"github.com/aditya/go-user-api/internal/handler"
	"github.com/aditya/go-user-api/internal/logger"
	"github.com/aditya/go-user-api/internal/middleware"
	"github.com/aditya/go-user-api/internal/repository"
	"github.com/aditya/go-user-api/internal/routes"
	"github.com/aditya/go-user-api/internal/service"
)

func main() {
	// ── 1. Logger ────────────────────────────────────────────────────────────
	logger.Init()
	defer logger.Log.Sync()

	// ── 2. Config ────────────────────────────────────────────────────────────
	cfg := config.Load()

	// ── 3. Database ──────────────────────────────────────────────────────────
	sqlDB, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatal("failed to open DB:", err)
	}
	defer sqlDB.Close()

	if err := sqlDB.Ping(); err != nil {
		log.Fatal("failed to ping DB:", err)
	}
	logger.Log.Info("Connected to PostgreSQL")

	// ── 4. Wire layers ───────────────────────────────────────────────────────
	queries := db.New(sqlDB)
	repo    := repository.NewUserRepository(queries)
	svc     := service.NewUserService(repo)
	h       := handler.NewUserHandler(svc)

	// ── 5. Fiber app ─────────────────────────────────────────────────────────
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	// ── 6. Global middleware ─────────────────────────────────────────────────
	app.Use(middleware.RequestID())
	app.Use(middleware.RequestLogger())

	// ── 7. Health check ──────────────────────────────────────────────────────
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// ── 8. Routes ────────────────────────────────────────────────────────────
	routes.RegisterRoutes(app, h)

	// ── 9. Start ─────────────────────────────────────────────────────────────
	addr := fmt.Sprintf(":%s", cfg.AppPort)
	logger.Log.Info("Server starting", zap.String("port", cfg.AppPort))

	if err := app.Listen(addr); err != nil {
		log.Fatal("server error:", err)
	}
}
