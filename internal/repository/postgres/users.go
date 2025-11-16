package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/m1ll3r1337/AvitoPRService/internal/model"
	"github.com/m1ll3r1337/AvitoPRService/internal/repository/sqlc/gen"
)

type UserRepo struct {
	store *SQLStore
}

func NewUserRepository(store *SQLStore) *UserRepo {
	return &UserRepo{store: store}
}

func (r *UserRepo) SetIsActive(ctx context.Context, userID string, isActive bool) (*model.User, error) {
	dbUser, err := r.store.SetUserIsActive(ctx, gen.SetUserIsActiveParams{
		ID:       userID,
		IsActive: isActive,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrUserNotFound
		}
		return nil, fmt.Errorf("store SetIsActive: %w", err)
	}

	return &model.User{
		ID:       dbUser.ID,
		Username: dbUser.Username,
		TeamName: dbUser.TeamName,
		IsActive: dbUser.IsActive,
	}, nil
}
