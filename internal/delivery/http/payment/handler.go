package payment

import (
	"marketplace/internal/usecase/payment"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	createPayment payment.CreatePaymentUseCase
}

func NewHandler(createPayment payment.CreatePaymentUseCase) *Handler {
	return &Handler{createPayment: createPayment}
}

func (h *Handler) Route(parentGroup fiber.Router) error {
	paymentGroup := parentGroup.Group("/payment")

	paymentGroup.Post("/", h.CreatePayment)

	return nil
}
