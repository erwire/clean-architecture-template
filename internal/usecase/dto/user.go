package dto

import (
	"time"
)

type UpdateUserInputBuilder struct {
	name      *string
	birthDate *time.Time
}

func NewUpdateUserInputBuilder() *UpdateUserInputBuilder {
	return &UpdateUserInputBuilder{}
}

func (b *UpdateUserInputBuilder) Name(name string) *UpdateUserInputBuilder {
	b.name = &name
	return b
}

func (b *UpdateUserInputBuilder) BirthDate(birthDate time.Time) *UpdateUserInputBuilder {
	b.birthDate = &birthDate
	return b
}

func (b *UpdateUserInputBuilder) Build() *UpdateUserInput {
	return &UpdateUserInput{
		name:      b.name,
		birthDate: b.birthDate,
	}
}

type UpdateUserInput struct {
	name      *string
	birthDate *time.Time
}

func (u *UpdateUserInput) Name() (string, bool) {
	if u.name != nil {
		return *u.name, true
	}

	return "", false
}

func (u *UpdateUserInput) BirthDate() (time.Time, bool) {
	if u.birthDate != nil {
		return *u.birthDate, true
	}

	return time.Time{}, false
}
