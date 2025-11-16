package handler

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/m1ll3r1337/AvitoPRService/internal/http/apierror"
	"github.com/m1ll3r1337/AvitoPRService/internal/model"
)

type prService interface {
	CreatePR(ctx context.Context, pr *model.PullRequest) (*model.PullRequest, error)
	Merge(ctx context.Context, prID string, status model.PRStatus) (*model.PullRequest, error)
}

type PRHandler struct {
	service prService
}

func NewPRHandler(prService prService) *PRHandler {
	return &PRHandler{service: prService}
}

type CreatePRRequest struct {
	ID       string `json:"pull_request_id"`
	PRName   string `json:"pull_request_name"`
	AuthorID string `json:"author_id"`
}

type CreatePRResponse struct {
	PR PR `json:"pr"`
}

type PR struct {
	ID                string    `json:"pull_request_id"`
	Name              string    `json:"pull_request_name"`
	AuthorID          string    `json:"author_id"`
	Status            string    `json:"status"`
	AssignedReviewers []string  `json:"assigned_reviewers"`
	MergedAt          time.Time `json:"merged_at,omitempty"`
}

func (r *PRHandler) CreatePRWithAutoAssign(ctx *gin.Context) {
	var req CreatePRRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.Error(apierror.NewBadRequestError())
		return
	}

	mPr := model.PullRequest{
		ID:       req.ID,
		Name:     req.PRName,
		AuthorID: req.AuthorID,
		Status:   model.PRStatusOpen,
	}

	pr, err := r.service.CreatePR(ctx, &mPr)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrPRExists):
			ctx.Error(apierror.NewPRExistsError())
			return
		case errors.Is(err, model.ErrValidation):
			ctx.Error(apierror.NewBadRequestError())
			return
		case errors.Is(err, model.ErrUserNotFound):
			ctx.Error(apierror.NewNotFoundError())
			return
		case errors.Is(err, model.ErrTeamNotFound):
			ctx.Error(apierror.NewNotFoundError())
			return
		}

		ctx.Error(err)
		return
	}

	resp := CreatePRResponse{
		PR: PR{
			ID:                pr.ID,
			Name:              pr.Name,
			AuthorID:          pr.AuthorID,
			Status:            string(pr.Status),
			AssignedReviewers: pr.AssignedReviewers,
		},
	}

	ctx.JSON(http.StatusCreated, resp)
}

type MergePRRequest struct {
	ID string `json:"pull_request_id"`
}

type MergePRResponse struct {
	PR PR `json:"pr"`
}

func (h *PRHandler) MergePR(ctx *gin.Context) {
	var req MergePRRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.Error(apierror.NewBadRequestError())
		return
	}

	mPr, err := h.service.Merge(ctx, req.ID, model.PRStatusMerged)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrValidation):
			ctx.Error(apierror.NewBadRequestError())
			return
		case errors.Is(err, model.ErrPRNotFound):
			ctx.Error(apierror.NewNotFoundError())
			return
		}

		ctx.Error(err)
		return
	}

	resp := MergePRResponse{
		PR: PR{
			ID:                mPr.ID,
			Name:              mPr.Name,
			AuthorID:          mPr.AuthorID,
			Status:            string(mPr.Status),
			AssignedReviewers: mPr.AssignedReviewers,
			MergedAt:          mPr.MergedAt,
		},
	}

	ctx.JSON(http.StatusOK, resp)
}
