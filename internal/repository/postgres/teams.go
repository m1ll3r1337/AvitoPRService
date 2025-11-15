package postgres

import (
	"github.com/m1ll3r1337/AvitoPRService/internal/repository/sqlc/gen"
	"go.uber.org/zap"
)

type TeamRepo struct {
	logger  *zap.Logger
	queries *gen.Queries
}

func NewTeamRepository(logger *zap.Logger, queries *gen.Queries) *TeamRepo {
	return &TeamRepo{
		logger:  logger,
		queries: queries,
	}
}
