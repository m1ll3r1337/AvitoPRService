package postgres

import (
	"github.com/m1ll3r1337/AvitoPRService/internal/model"
	"github.com/m1ll3r1337/AvitoPRService/internal/repository/sqlc/gen"
)

func toModelUser(u gen.User) *model.User {
	return &model.User{
		ID:        u.ID,
		Username:  u.Username,
		TeamName:  u.TeamName,
		IsActive:  u.IsActive,
	}
}
