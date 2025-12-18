package alink

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"marketplace/pkg/domain"
	"time"
)

const paymentLinkHost = "https://marketplace.example.com/payment/%s"

type InMemory struct{}

func NewInMemory() *InMemory {
	return &InMemory{}
}

func (i *InMemory) CreatePaymentLink(ctx context.Context, payment domain.Payment) (string, error) {
	if payment.ID().IsEmpty() {
		return "", errors.New("payment id is empty")
	}

	idStr := payment.ID().String()
	timestamp := time.Now().UnixNano()

	data := fmt.Sprintf("%s%d", idStr, timestamp)
	hash := sha256.Sum256([]byte(data))

	// Используем hex кодирование
	shortLink := hex.EncodeToString(hash[:6]) // 6 байт = 12 символов hex

	return fmt.Sprintf(paymentLinkHost, shortLink), nil
}
