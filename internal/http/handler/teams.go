package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/m1ll3r1337/AvitoPRService/internal/http/apierror"
	"github.com/m1ll3r1337/AvitoPRService/internal/model"
)

type TeamService interface {
	CreateTeamWithMembers(context.Context, *model.Team) (*model.Team, error)
	GetTeamWithUsers(context.Context, string) (*model.Team, error)
}

type TeamHandler struct {
	service TeamService
}

func NewTeamHandler(service TeamService) *TeamHandler {
	return &TeamHandler{
		service: service,
	}
}

type TeamMember struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	IsActive bool   `json:"is_active"`
}
type CreateTeamRequest struct {
	Name    string        `json:"team_name"`
	Members []*TeamMember `json:"members"`
}

type CreateTeamResponse struct {
	Name    string        `json:"team_name"`
	Members []*TeamMember `json:"members"`
}

func (h *TeamHandler) CreateTeam(ctx *gin.Context) {
	var req CreateTeamRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.Error(apierror.NewBadRequestError())
		return
	}

	team := &model.Team{
		Name: req.Name,
	}
	for _, member := range req.Members {
		user := &model.User{
			ID:       member.UserID,
			Username: member.Username,
			TeamName: team.Name,
			IsActive: member.IsActive,
		}
		team.Members = append(team.Members, user)
	}

	newTeam, err := h.service.CreateTeamWithMembers(ctx, team)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrTeamExists):
			ctx.Error(apierror.NewTeamExistsError())
			return
		case errors.Is(err, model.ErrValidation):
			ctx.Error(apierror.NewBadRequestError())
			return
		}

		ctx.Error(err)
		return
	}

	resp := &CreateTeamResponse{
		Name: team.Name,
	}
	for _, member := range newTeam.Members {
		resp.Members = append(resp.Members, &TeamMember{
			UserID:   member.ID,
			Username: member.Username,
			IsActive: member.IsActive,
		})
	}

	ctx.JSON(http.StatusCreated, resp)
}

type GetTeamWithMembersResponse struct {
	Name    string        `json:"team_name"`
	Members []*TeamMember `json:"members"`
}

func (h *TeamHandler) GetTeamWithMembers(ctx *gin.Context) {
	teamName := ctx.Query("team_name")

	newTeam, err := h.service.GetTeamWithUsers(ctx, teamName)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrTeamNotFound):
			ctx.Error(apierror.NewNotFoundError(apierror.Team))
			return
		case errors.Is(err, model.ErrValidation):
			ctx.Error(apierror.NewBadRequestError())
			return
		}
		ctx.Error(err)
		return
	}

	resp := &GetTeamWithMembersResponse{
		Name:    teamName,
		Members: make([]*TeamMember, 0),
	}
	for _, member := range newTeam.Members {
		resp.Members = append(resp.Members, &TeamMember{
			UserID:   member.ID,
			Username: member.Username,
			IsActive: member.IsActive,
		})
	}

	ctx.JSON(http.StatusOK, resp)
}
