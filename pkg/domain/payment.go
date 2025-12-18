package domain

import (
	"fmt"
	"strconv"
)

type PaymentID struct {
	val string
}

func NewPaymentID[T int64 | string](val T) (PaymentID, error) {
	switch v := any(val).(type) {
	case int64:
		return PaymentID{val: strconv.Itoa(int(v))}, nil
	case string:
		return PaymentID{val: v}, nil
	}

	return PaymentID{}, fmt.Errorf("value type %T not supported", val)
}

func (p PaymentID) String() string {
	return p.val
}

func (p PaymentID) IsEmpty() bool {
	return p.val == ""
}

type PaymentType int

const (
	PaymentTypeFPS = iota + 1
	PaymentTypeCard
	PaymentTypeCash
)

type PaymentStatus int

const (
	PaymentStatusCreated PaymentStatus = iota + 1
	PaymentStatusInProgress
	PaymentStatusCompleted
	PaymentStatusCancelled
)

type Payment struct {
	id          PaymentID
	userID      UserID
	orderID     OrderID
	amount      int64
	paymentType PaymentType
	status      PaymentStatus
	link        string
}

func (p *Payment) Link() string {
	return p.link
}

func (p *Payment) SetLink(link string) {
	p.link = link
}

func NewPaymentInfo(
	userID UserID,
	orderID OrderID,
	amount int64,
	paymentType PaymentType,
) *Payment {
	return &Payment{
		userID:      userID,
		orderID:     orderID,
		amount:      amount,
		paymentType: paymentType,
	}
}

func (p *Payment) ID() PaymentID {
	return p.id
}

func (p *Payment) SetID(id PaymentID) {
	p.id = id
}

func (p *Payment) UserID() UserID {
	return p.userID
}

func (p *Payment) SetUserID(userID UserID) {
	p.userID = userID
}

func (p *Payment) OrderID() OrderID {
	return p.orderID
}

func (p *Payment) SetOrderID(orderID OrderID) {
	p.orderID = orderID
}

func (p *Payment) Amount() int64 {
	return p.amount
}

func (p *Payment) SetAmount(amount int64) {
	p.amount = amount
}

func (p *Payment) Type() PaymentType {
	return p.paymentType
}

func (p *Payment) SetType(paymentType PaymentType) {
	p.paymentType = paymentType
}

func (p *Payment) Status() PaymentStatus {
	return p.status
}

func (p *Payment) SetStatus(status PaymentStatus) {
	p.status = status
}
