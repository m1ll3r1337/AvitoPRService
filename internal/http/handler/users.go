package handler

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/m1ll3r1337/AvitoPRService/internal/http/apierror"
	"github.com/m1ll3r1337/AvitoPRService/internal/model"
)

type UserService interface {
	SetUserIsActive(ctx context.Context, userID string, isActive bool) (*model.User, error)
	GetUserPRs(ctx context.Context, userID string) ([]*model.PullRequest, error)
}

type UserHandler struct {
	service UserService
}

func NewUserHandler(service UserService) *UserHandler {
	return &UserHandler{service: service}
}

type SetUserIsActive struct {
	UserID   string `json:"user_id"`
	IsActive bool   `json:"is_active"`
}

type User struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	TeamName string `json:"team_name"`
	IsActive bool   `json:"is_active"`
}
type SetUserIsActiveResponse struct {
	User User `json:"user"`
}

func (h *UserHandler) SetUserIsActive(ctx *gin.Context) {
	var req SetUserIsActive
	if err := ctx.ShouldBindJSON(&req); err != nil {
		log.Printf("Bind error: %v", err)
		ctx.Error(apierror.NewBadRequestError())
		return
	}

	svcUser, err := h.service.SetUserIsActive(ctx, req.UserID, req.IsActive)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrUserNotFound):
			ctx.Error(apierror.NewNotFoundError())
			return
		case errors.Is(err, model.ErrValidation):
			ctx.Error(apierror.NewBadRequestError())
			return
		}

		ctx.Error(err)
		return
	}

	resp := SetUserIsActiveResponse{
		User: User{
			UserID:   svcUser.ID,
			Username: svcUser.Username,
			TeamName: svcUser.TeamName,
			IsActive: svcUser.IsActive,
		},
	}

	ctx.JSON(http.StatusOK, resp)
}

type PullRequests struct {
	PullRequestID   string `json:"pull_request_id"`
	PullRequestName string `json:"pull_request_name"`
	AuthorID        string `json:"author_id"`
	Status          string `json:"status"`
}
type GetUserPRsResponse struct {
	UserID       string         `json:"user_id"`
	PullRequests []PullRequests `json:"pull_requests"`
}

func (h *UserHandler) GetUserPRs(ctx *gin.Context) {
	userID := ctx.Query("user_id")

	prs, err := h.service.GetUserPRs(ctx, userID)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrValidation):
			ctx.Error(apierror.NewBadRequestError())
			return
		}

		ctx.Error(err)
		return
	}

	respPRs := make([]PullRequests, 0)
	for _, pr := range prs {
		respPRs = append(respPRs, PullRequests{
			PullRequestID:   pr.ID,
			PullRequestName: pr.Name,
			AuthorID:        pr.AuthorID,
			Status:          string(pr.Status),
		})
	}

	resp := GetUserPRsResponse{
		UserID:       userID,
		PullRequests: respPRs,
	}

	ctx.JSON(http.StatusOK, resp)
}
