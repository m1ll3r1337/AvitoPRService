package service

import (
	"context"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/m1ll3r1337/AvitoPRService/internal/model"
)

type userRepo interface {
	SetIsActive(ctx context.Context, userID string, isActive bool) (*model.User, error)
	GetUserPRs(ctx context.Context, userID string) ([]*model.PullRequest, error)
}
type UserService struct {
	repo     userRepo
	validate *validator.Validate
}

func NewUserService(repo userRepo, validate *validator.Validate) *UserService {
	return &UserService{repo: repo, validate: validate}
}

func (s *UserService) SetUserIsActive(ctx context.Context, userID string, isActive bool) (*model.User, error) {
	err := model.ValidateID(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user id: %w", model.ErrValidation)
	}
	return s.repo.SetIsActive(ctx, userID, isActive)
}

func (s *UserService) GetUserPRs(ctx context.Context, userID string) ([]*model.PullRequest, error) {
	err := model.ValidateID(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user id: %w", model.ErrValidation)
	}

	return s.repo.GetUserPRs(ctx, userID)
}
