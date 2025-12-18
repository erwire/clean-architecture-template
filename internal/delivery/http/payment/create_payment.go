package payment

import (
	"errors"
	"fmt"
	"marketplace/internal/usecase/payment"
	"marketplace/pkg/domain"

	"github.com/gofiber/fiber/v2"
)

type createPaymentRequest struct {
	UserID      string `json:"user_id"`
	OrderID     string `json:"order_id"`
	Amount      int64  `json:"Amount"`
	PaymentType string `json:"payment_type"`
}

func (cpr createPaymentRequest) validate() error {
	if cpr.UserID == "" {
		return errors.New("user ID is required")
	}

	if cpr.OrderID == "" {
		return errors.New("order ID is required")
	}

	if cpr.Amount < 0 {
		return errors.New("Amount is invalid")
	}

	if cpr.PaymentType == "" {
		return errors.New("payment type is required")
	}

	return nil
}

func (cpr createPaymentRequest) toCreatePaymentInput() (*payment.CreatePaymentInput, error) {
	userID, err := domain.NewUserID(cpr.UserID)
	if err != nil {
		return nil, fmt.Errorf("new user ID: %w", err)
	}

	orderID, err := domain.NewOrderID(cpr.OrderID)
	if err != nil {
		return nil, fmt.Errorf("new order ID: %w", err)
	}

	paymentType, err := NewPaymentTypeConverter().ToDomain(cpr.PaymentType)
	if err != nil {
		return nil, fmt.Errorf("convert payment type: %w", err)
	}

	p := domain.NewPaymentInfo(userID, orderID, cpr.Amount, paymentType)

	return payment.NewCreatePaymentInput(p), nil
}

type CreatePaymentResponse struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	OrderID     string `json:"order_id"`
	Amount      int64  `json:"amount"`
	PaymentType string `json:"payment_type"`
	Status      string `json:"status"`
	Link        string `json:"link,omitempty"`
}

func NewCreatePaymentResponse(output *payment.CreatePaymentOutput) (*CreatePaymentResponse, error) {
	paymentType, err := NewPaymentTypeConverter().FromDomain(output.Payment.Type())
	if err != nil {
		return nil, fmt.Errorf("convert payment type: %w", err)
	}

	status, err := NewPaymentStatusConverter().FromDomain(output.Payment.Status())
	if err != nil {
		return nil, fmt.Errorf("convert payment Status: %w", err)
	}

	return &CreatePaymentResponse{
		ID:          output.Payment.ID().String(),
		UserID:      output.Payment.UserID().String(),
		OrderID:     output.Payment.OrderID().String(),
		Amount:      output.Payment.Amount(),
		PaymentType: paymentType,
		Status:      status,
		Link:        output.Payment.Link(),
	}, nil
}

func (h *Handler) CreatePayment(fctx *fiber.Ctx) error {
	var reqModel createPaymentRequest
	if err := fctx.BodyParser(&reqModel); err != nil {
		return err
	}

	if err := reqModel.validate(); err != nil {
		return err
	}

	input, err := reqModel.toCreatePaymentInput()
	if err != nil {
		return err
	}

	output, err := h.createPayment.Execute(fctx.UserContext(), input)
	if err != nil {
		return err
	}

	response, err := NewCreatePaymentResponse(output)
	if err != nil {
		return err
	}

	return fctx.JSON(response)
}
