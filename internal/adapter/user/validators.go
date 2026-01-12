package auser

import (
	"context"
	"fmt"
	"marketplace/pkg/domain"
	"strings"
)

type CreateUserValidator struct {
}

func NewCreateUserValidator() *CreateUserValidator {
	return &CreateUserValidator{}
}

func (v *CreateUserValidator) Validate(ctx context.Context, user domain.User) error {
	if strings.TrimSpace(user.Name()) == "" {
		return fmt.Errorf("user name is empty")
	}

	return nil
}

// ..
type UpdateUserValidator struct{}

func NewUpdateUserValidator() *UpdateUserValidator {
	return &UpdateUserValidator{}
}

func (v *UpdateUserValidator) Validate(ctx context.Context, user domain.User) error {

}

type DeleteUserValidator struct{}

// ...
