package postgres

import (
	"context"
	"fmt"

	"github.com/m1ll3r1337/AvitoPRService/internal/model"
	"github.com/m1ll3r1337/AvitoPRService/internal/repository/sqlc/gen"
	"go.uber.org/zap"
)

type TeamRepo struct {
	logger *zap.Logger
	store  *SQLStore
}

func NewTeamRepository(logger *zap.Logger, store *SQLStore) *TeamRepo {
	return &TeamRepo{
		logger: logger,
		store:  store,
	}
}

func (r *TeamRepo) CreateTeamWithMembers(ctx context.Context, team *model.Team) (*model.Team, error) {
	r.logger.Info("CreateTeam", zap.String("name", team.Name))
	createdTeam := &model.Team{
		Name: team.Name,
	}

	err := r.store.execTx(ctx, func(q *gen.Queries) error {
		_, err := q.CreateTeam(ctx, team.Name)
		if err != nil {
			r.logger.Error("CreateTeam", zap.Error(err))
			return fmt.Errorf("create team: %w", err)
		}

		for _, member := range team.Members {
			params := gen.CreateOrUpdateUserParams{
				ID:       member.ID,
				Username: member.Username,
				TeamName: team.Name,
				IsActive: member.IsActive,
			}
			_, err := q.CreateOrUpdateUser(ctx, params)
			if err != nil {
				r.logger.Error("CreateOrUpdateUser", zap.Error(err))
				return fmt.Errorf("create user %s: %w", member.ID, err)
			}
		}

		teamWithMembers, err := q.GetTeamWithUsers(ctx, team.Name)
		if err != nil {
			r.logger.Error("GetTeamWithUsers", zap.Error(err))
			return fmt.Errorf("get team with users: %w", err)
		}
		for _, v := range teamWithMembers {
			createdTeam.Members = append(createdTeam.Members, toModelUser(v))
		}

		return nil
	})

	r.logger.Info("Team created successfully", zap.String("name", createdTeam.Name))
	return createdTeam, err
}

func (r *TeamRepo) GetTeamWithUsers(ctx context.Context, teamName string) (*model.Team, error) {
	r.logger.Info("GetTeamWithUsers", zap.String("name", teamName))
	team := &model.Team{
		Name: teamName,
	}

	dbTeam, err := r.store.GetTeamWithUsers(ctx, teamName)
	if err != nil {
		r.logger.Error("GetTeamWithUsers", zap.Error(err))
		return nil, fmt.Errorf("get team with users: %w", err)
	}

	team.Name = teamName
	for _, v := range dbTeam {
		team.Members = append(team.Members, toModelUser(v))
	}

	return team, nil
}
