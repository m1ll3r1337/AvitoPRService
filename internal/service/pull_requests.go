package service

import (
	"context"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/m1ll3r1337/AvitoPRService/internal/model"
)

type prRepo interface {
	CreatePRWithAutoAssign(ctx context.Context, pr *model.PullRequest) (*model.PullRequest, error)
	Merge(ctx context.Context, prID string, status string) (*model.PullRequest, error)
}

type PullRequestsService struct {
	repo     prRepo
	validate *validator.Validate
}

func NewPullRequestsService(repo prRepo, validate *validator.Validate) *PullRequestsService {
	return &PullRequestsService{
		repo:     repo,
		validate: validate,
	}
}

func (s *PullRequestsService) CreatePR(ctx context.Context, pr *model.PullRequest) (*model.PullRequest, error) {
	err := pr.Validate(s.validate)
	if err != nil {
		return nil, fmt.Errorf("validate pr model: %w", model.ErrValidation)
	}

	pr, err = s.repo.CreatePRWithAutoAssign(ctx, pr)
	if err != nil {
		return nil, fmt.Errorf("create pr: %w", err)
	}

	return pr, nil
}

func (s *PullRequestsService) Merge(ctx context.Context, prID string, status model.PRStatus) (*model.PullRequest, error) {
	err := model.ValidateID(prID)
	if err != nil {
		return nil, fmt.Errorf("validate pr model: %w", model.ErrValidation)
	}

	pr, err := s.repo.Merge(ctx, prID, string(status))
	if err != nil {
		return nil, fmt.Errorf("merge pr: %w", err)
	}

	return pr, nil
}
