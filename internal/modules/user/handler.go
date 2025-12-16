package user

import (
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	Service   *Service
	Validator *validator.Validate
}

func NewHandler(s *Service, v *validator.Validate) *Handler {
	return &Handler{Service: s, Validator: v}
}

type createReq struct {
	Email string `json:"email" validate:"required,email"`
	Name  string `json:"name" validate:"required"`
}

func (h *Handler) Create(c *fiber.Ctx) error {
	var req createReq
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid_body")
	}
	if err := h.Validator.Struct(req); err != nil {
		return fiber.NewError(fiber.StatusUnprocessableEntity, "validation_error")
	}
	u := &User{Email: req.Email, Name: req.Name}
	if err := h.Service.Create(c.Context(), u); err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": u})
}

func (h *Handler) GetByID(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid_id")
	}
	u, err := h.Service.GetByID(c.Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"data": u})
}

