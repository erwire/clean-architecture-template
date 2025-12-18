package domain

import (
	"fmt"
	"strconv"
)

type OrderID struct {
	val string
}

func NewOrderID[T int64 | string](val T) (OrderID, error) {
	switch v := any(val).(type) {
	case int64:
		return OrderID{val: strconv.Itoa(int(v))}, nil
	case string:
		return OrderID{val: v}, nil
	}

	return OrderID{}, fmt.Errorf("value type %T not supported", val)
}

func (o OrderID) String() string {
	return o.val
}
