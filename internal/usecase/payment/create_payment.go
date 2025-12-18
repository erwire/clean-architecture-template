package payment

import (
	"context"
	"errors"
	"fmt"
	"marketplace/internal/usecase"
	"marketplace/pkg/domain"
)

var (
	UserIsBlockedErr    = errors.New("user is blocked")
	OrderIsBlockedErr   = errors.New("order is blocked")
	PaymentIsFreezedErr = errors.New("payment is freezed")
)

type CreatePaymentInput struct {
	payment domain.Payment
}

func NewCreatePaymentInput(payment *domain.Payment) *CreatePaymentInput {
	return &CreatePaymentInput{
		payment: *payment,
	}
}

type CreatePaymentOutput struct {
	Payment domain.Payment
}

type CreatePaymentUseCase usecase.InputBoundary[CreatePaymentInput, CreatePaymentOutput]

type UserCheckGateway interface {
	IsBlocked(ctx context.Context, userID domain.UserID) (bool, error)
}

type OrderCheckGateway interface {
	IsBlocked(ctx context.Context, orderID domain.OrderID) (bool, error)
}

type PaymentGateway interface {
	IsFreezed(ctx context.Context) (bool, error)
	CreatePayment(ctx context.Context, input *domain.Payment) error
}

type LinkGateway interface {
	CreatePaymentLink(ctx context.Context, payment domain.Payment) (string, error)
}

type CreatePaymentService struct {
	userChecker    UserCheckGateway
	orderChecker   OrderCheckGateway
	paymentGateway PaymentGateway
	linkGateway    LinkGateway
}

func NewCreatePaymentService(
	userChecker UserCheckGateway,
	orderChecker OrderCheckGateway,
	paymentGateway PaymentGateway,
	linkGateway LinkGateway,
) *CreatePaymentService {
	return &CreatePaymentService{
		userChecker:    userChecker,
		orderChecker:   orderChecker,
		paymentGateway: paymentGateway,
		linkGateway:    linkGateway,
	}
}

func (c *CreatePaymentService) Execute(ctx context.Context, input *CreatePaymentInput) (*CreatePaymentOutput, error) {
	paymentIsFreezed, err := c.paymentGateway.IsFreezed(ctx)
	if err != nil {
		return nil, fmt.Errorf("payment gateway is freezed: %w", err)
	}

	if paymentIsFreezed {
		return nil, PaymentIsFreezedErr
	}

	userIsBlocked, err := c.userChecker.IsBlocked(ctx, input.payment.UserID())
	if err != nil {
		return nil, fmt.Errorf("user is blocked: %w", err)
	}

	if userIsBlocked {
		return nil, UserIsBlockedErr
	}

	orderIsBlocked, err := c.orderChecker.IsBlocked(ctx, input.payment.OrderID())
	if err != nil {
		return nil, fmt.Errorf("order is blocked: %w", err)
	}

	if orderIsBlocked {
		return nil, OrderIsBlockedErr
	}

	payment := input.payment

	if err = c.paymentGateway.CreatePayment(ctx, &payment); err != nil {
		return nil, fmt.Errorf("create payment: %w", err)
	}

	if payment.Type() != domain.PaymentTypeCash {
		link, err := c.linkGateway.CreatePaymentLink(ctx, payment)
		if err != nil {
			return nil, fmt.Errorf("create payment link: %w", err)
		}

		payment.SetLink(link)
	}

	return &CreatePaymentOutput{Payment: payment}, nil
}
