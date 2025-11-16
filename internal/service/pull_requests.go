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
	Reassign(ctx context.Context, prID string, oldReviewerID string) (*model.PullRequest, string, error)
}

type PullRequestService struct {
	repo     prRepo
	validate *validator.Validate
}

func NewPullRequestsService(repo prRepo, validate *validator.Validate) *PullRequestService {
	return &PullRequestService{
		repo:     repo,
		validate: validate,
	}
}

func (s *PullRequestService) CreatePR(ctx context.Context, pr *model.PullRequest) (*model.PullRequest, error) {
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

func (s *PullRequestService) Merge(ctx context.Context, prID string, status model.PRStatus) (*model.PullRequest, error) {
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

func (s *PullRequestService) Reassign(ctx context.Context, prID string, oldReviewerID string) (*model.PullRequest, string, error) {
	err := model.ValidateID(prID)
	if err != nil {
		return nil, "", fmt.Errorf("validate pr model: %w", model.ErrValidation)
	}
	err = model.ValidateID(oldReviewerID)
	if err != nil {
		return nil, "", fmt.Errorf("validate old pr model: %w", model.ErrValidation)
	}

	pr, replacement, err := s.repo.Reassign(ctx, prID, oldReviewerID)
	if err != nil {
		return nil, "", fmt.Errorf("reassign pr: %w", err)
	}

	return pr, replacement, nil
}
