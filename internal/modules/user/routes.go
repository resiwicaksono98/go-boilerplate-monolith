package user

import (
	"database/sql"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(app *fiber.App, db *sql.DB, v *validator.Validate) {
	repo := NewRepository(db)
	svc := NewService(repo)
	h := NewHandler(svc, v)
	g := app.Group("/api/v1/users")
	g.Post("/", h.Create)
	g.Get("/:id", h.GetByID)
}

