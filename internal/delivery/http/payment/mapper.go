package payment

import (
	"fmt"
	"marketplace/pkg/domain"
)

const (
	paymentTypeFPS  = "fps"
	paymentTypeCard = "card"
	paymentTypeCash = "cash"
)

type PaymentTypeConverter struct{}

func NewPaymentTypeConverter() *PaymentTypeConverter {
	return &PaymentTypeConverter{}
}

func (p *PaymentTypeConverter) ToDomain(paymentType string) (domain.PaymentType, error) {
	switch paymentType {
	case paymentTypeFPS:
		return domain.PaymentTypeFPS, nil
	case paymentTypeCard:
		return domain.PaymentTypeCard, nil
	case paymentTypeCash:
		return domain.PaymentTypeCash, nil
	default:
		return 0, fmt.Errorf("specified payment type is unknown: %s", paymentType)
	}
}

func (p *PaymentTypeConverter) FromDomain(paymentType domain.PaymentType) (string, error) {
	switch paymentType {
	case domain.PaymentTypeFPS:
		return paymentTypeFPS, nil
	case domain.PaymentTypeCard:
		return paymentTypeCard, nil
	case domain.PaymentTypeCash:
		return paymentTypeCash, nil
	default:
		return "", fmt.Errorf("specified payment type is unknown: %s", paymentType)
	}
}

const (
	paymentStatusCreated    = "created"
	paymentStatusInProgress = "in_progress"
	paymentStatusCompleted  = "completed"
	paymentStatusCancelled  = "cancelled"
)

type PaymentStatusConverter struct{}

func NewPaymentStatusConverter() *PaymentStatusConverter {
	return &PaymentStatusConverter{}
}

func (p *PaymentStatusConverter) ToDomain(paymentStatus string) (domain.PaymentStatus, error) {
	switch paymentStatus {
	case paymentStatusCreated:
		return domain.PaymentStatusCreated, nil
	case paymentStatusInProgress:
		return domain.PaymentStatusInProgress, nil
	case paymentStatusCompleted:
		return domain.PaymentStatusCompleted, nil
	case paymentStatusCancelled:
		return domain.PaymentStatusCancelled, nil
	default:
		return 0, fmt.Errorf("specified payment Status is unknown: %s", paymentStatus)
	}
}

func (p *PaymentStatusConverter) FromDomain(paymentStatus domain.PaymentStatus) (string, error) {
	switch paymentStatus {
	case domain.PaymentStatusCreated:
		return paymentStatusCreated, nil
	case domain.PaymentStatusInProgress:
		return paymentStatusInProgress, nil
	case domain.PaymentStatusCompleted:
		return paymentStatusCompleted, nil
	case domain.PaymentStatusCancelled:
		return paymentStatusCancelled, nil
	default:
		return "", fmt.Errorf("specified payment Status is unknown: %s", paymentStatus)
	}
}
