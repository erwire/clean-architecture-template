package auser

import (
	"context"
	"marketplace/pkg/domain"
	"sync/atomic"
)

type InMemoryChecker struct {
	isBlocked atomic.Bool
}

func NewInMemoryChecker() *InMemoryChecker {
	checker := new(InMemoryChecker)

	checker.isBlocked.Store(false)

	return checker
}

func (c *InMemoryChecker) IsBlocked(ctx context.Context, userID domain.UserID) (bool, error) {
	return c.isBlocked.Load(), nil
}
