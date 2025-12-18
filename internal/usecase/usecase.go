package usecase

import "context"

type InputBoundary[T, Z any] interface {
	Execute(ctx context.Context, input *T) (*Z, error)
}
