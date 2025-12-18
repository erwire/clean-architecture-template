package apayment

import (
	"context"
	"errors"
	"marketplace/pkg/domain"
	"sync/atomic"

	"github.com/google/uuid"
)

// Состав хранимых полей отличается от сущности Payment
// (например, link не хранится, поскольку генерируется каждый раз из paymentID и time.Now()) в linkAdapter

type inMemoryPayment struct {
	userID      domain.UserID
	orderID     domain.OrderID
	amount      int64
	paymentType domain.PaymentType
	status      domain.PaymentStatus
}

func newInMemoryPayment(payment domain.Payment) *inMemoryPayment {
	return &inMemoryPayment{
		userID:      payment.UserID(),
		orderID:     payment.OrderID(),
		amount:      payment.Amount(),
		paymentType: payment.Type(),
		status:      payment.Status(),
	}
}

func (p *inMemoryPayment) toDomain() *domain.Payment {
	return domain.NewPaymentInfo(p.userID, p.orderID, p.amount, p.paymentType)
}

const (
	uuidAttempts = 10
)

type InMemory struct {
	isFreezed atomic.Bool
	memory    map[domain.PaymentID]domain.Payment
}

func (i InMemory) IsFreezed(ctx context.Context) (bool, error) {
	return i.isFreezed.Load(), nil
}

func (i InMemory) CreatePayment(ctx context.Context, input *domain.Payment) error {
	var id *domain.PaymentID
	for range uuidAttempts {
		guid, err := uuid.NewUUID()
		if err != nil {
			continue
		}
		idRes, err := domain.NewPaymentID(guid.String())
		if err != nil {
			continue
		}

		id = &idRes

		break
	}

	if id == nil {
		return errors.New("can't generate payment id")
	}

	input.SetID(*id)
	input.SetStatus(domain.PaymentStatusCreated)

	i.memory[*id] = *input

	return nil
}

func NewInMemory() *InMemory {
	return &InMemory{
		memory: make(map[domain.PaymentID]domain.Payment),
	}
}
