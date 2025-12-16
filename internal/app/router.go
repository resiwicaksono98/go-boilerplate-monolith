package app

import (
	"database/sql"

	"github.com/gofiber/fiber/v2"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"

	"go-boilerplate-monolith/internal/health"
	"go-boilerplate-monolith/internal/modules/user"
)

func SetupRoutes(app *fiber.App, logger *zap.Logger, db *sql.DB, v *validator.Validate) {
	app.Get("/health", health.Handler())
	user.RegisterRoutes(app, db, v)
	_ = logger
}

