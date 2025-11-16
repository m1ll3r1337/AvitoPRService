package service

import (
	"context"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/m1ll3r1337/AvitoPRService/internal/model"
)

type teamRepo interface {
	CreateTeamWithMembers(ctx context.Context, team *model.Team) (*model.Team, error)
	GetTeamWithUsers(ctx context.Context, teamName string) (*model.Team, error)
}
type TeamService struct {
	repo     teamRepo
	validate *validator.Validate
}

func NewTeamService(repo teamRepo, validate *validator.Validate) *TeamService {
	return &TeamService{repo: repo, validate: validate}
}

func (s *TeamService) CreateTeamWithMembers(ctx context.Context, team *model.Team) (*model.Team, error) {
	err := team.Validate(s.validate)
	if err != nil {
		return nil, fmt.Errorf("validate team: %w", model.ErrValidation)
	}

	repoTeam, err := s.repo.CreateTeamWithMembers(ctx, team)
	if err != nil {
		return nil, fmt.Errorf("create team: %w", err)
	}

	return repoTeam, nil
}

func (s *TeamService) GetTeamWithUsers(ctx context.Context, team string) (*model.Team, error) {
	err := model.ValidateName(team)
	if err != nil {
		return nil, fmt.Errorf("validate team name: %w", model.ErrValidation)
	}

	repoTeam, err := s.repo.GetTeamWithUsers(ctx, team)
	if err != nil {
		return nil, fmt.Errorf("get team with users: %w", err)
	}

	return repoTeam, nil
}
