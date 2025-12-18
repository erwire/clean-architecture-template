package http

import (
	"marketplace/internal/delivery/http/payment"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	payment *payment.Handler
}

func NewHandler(payment *payment.Handler) *Handler {
	return &Handler{
		payment: payment,
	}
}

func (h *Handler) Route(app *fiber.App) error {
	api := app.Group("/api")

	// Подключаем маршруты группы Payment
	_ = h.payment.Route(api)

	return nil
}
