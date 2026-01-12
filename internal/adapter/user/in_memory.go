package auser

import (
	"context"
	"database/sql"
	"fmt"
	"marketplace/internal/usecase/dto"
	"marketplace/pkg/domain"
	"strings"
	"time"
)

type updateUserResult struct {
	id        int64     `sql:"id"`
	name      string    `sql:"name"`
	firstName string    `sql:"first_name"`
	lastName  string    `sql:"last_name"`
	birthDate time.Time `sql:"birth_date"`
}

func (u updateUserResult) ToModel() (*domain.User, error) {
	return domain.NewUser(u.id, u.name, u.firstName, u.lastName, u.birthDate), nil
}

type InMemory struct {
	db *sql.DB
}

func NewInMemory(db *sql.DB) *InMemory {
	return &InMemory{
		db: db,
	}
}

func (im *InMemory) UpdateUser(ctx context.Context, input dto.UpdateUserInput, id domain.UserID) (*domain.User, error) {
	var query string

	query = "UPDATE users SET "

	var (
		queryArgs []string
		args      []any
	)

	if name, ok := input.Name(); ok {
		queryArgs = append(queryArgs, "name = ?")
		args = append(args, name)
	}

	if birthDate, ok := input.BirthDate(); ok {
		queryArgs = append(queryArgs, "birth_date = ?")
		args = append(args, birthDate)
	}

	if len(args) == 0 {
		return nil, fmt.Errorf("no update fields")
	}

	args = append(args, id)

	query += strings.Join(queryArgs, " AND ") + " WHERE id = ? RETURNING *"

	var updateResult updateUserResult

	err := im.db.
		QueryRowContext(ctx, query, args...).
		Scan(
			&updateResult.id,
			&updateResult.name,
			&updateResult.firstName,
			&updateResult.lastName,
			&updateResult.birthDate,
		)
	if err != nil {
		return nil, fmt.Errorf("db exec context: %w", err)
	}

	user, err := updateResult.ToModel()
	if err != nil {
		return nil, fmt.Errorf("update user: %w", err)
	}

	return user, nil
}
