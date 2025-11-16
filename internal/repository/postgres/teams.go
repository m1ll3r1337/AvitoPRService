package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/m1ll3r1337/AvitoPRService/internal/model"
	"github.com/m1ll3r1337/AvitoPRService/internal/repository/sqlc/gen"
)

type TeamRepo struct {
	store *SQLStore
}

func NewTeamRepository(store *SQLStore) *TeamRepo {
	return &TeamRepo{
		store: store,
	}
}

func (r *TeamRepo) CreateTeamWithMembers(ctx context.Context, team *model.Team) (*model.Team, error) {
	createdTeam := &model.Team{
		Name: team.Name,
	}

	err := r.store.execTx(ctx, func(q *gen.Queries) error {
		_, err := q.CreateTeam(ctx, team.Name)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) {
				if pgErr.Code == pgerrcode.UniqueViolation {
					return model.ErrTeamExists
				}
			}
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
				return fmt.Errorf("create user %s: %w", member.ID, err)
			}
		}

		teamWithMembers, err := q.GetTeamWithUsers(ctx, team.Name)
		if err != nil {
			return fmt.Errorf("get team with users: %w", err)
		}
		for _, v := range teamWithMembers {
			createdTeam.Members = append(createdTeam.Members, &model.User{
				ID:       v.ID.String,
				Username: v.Username.String,
				TeamName: v.TeamName.String,
				IsActive: v.IsActive.Bool,
			})
		}

		return nil
	})

	return createdTeam, err
}

func (r *TeamRepo) GetTeamWithUsers(ctx context.Context, teamName string) (*model.Team, error) {
	team := &model.Team{
		Name:    teamName,
		Members: make([]*model.User, 0),
	}

	dbTeam, err := r.store.GetTeamWithUsers(ctx, teamName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrTeamNotFound
		}
		return nil, fmt.Errorf("get team with users: %w", err)
	}
	if dbTeam == nil {
		return nil, model.ErrTeamNotFound
	}

	team.Name = teamName
	for _, v := range dbTeam {
		if !v.ID.Valid {
			continue
		}
		team.Members = append(team.Members, &model.User{
			ID:       v.ID.String,
			Username: v.Username.String,
			TeamName: v.TeamName.String,
			IsActive: v.IsActive.Bool,
		})
	}

	return team, nil
}
