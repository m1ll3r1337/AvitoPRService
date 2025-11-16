package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/m1ll3r1337/AvitoPRService/internal/model"
)

type tokenService interface {
	CreateToken(userID string, userType model.UserType, duration time.Duration) (string, error)
}

type TokenHandler struct {
	service tokenService
}

func NewTokenHandler(service tokenService) *TokenHandler {
	return &TokenHandler{service: service}
}

func (h *TokenHandler) CreateAdminToken(ctx *gin.Context) {
	userID := ctx.Query("user_id")
	tkn, err := h.service.CreateToken(userID, model.Admin, 1*time.Hour) //magic number for simplicity
	if err != nil {
		ctx.Error(err)
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"token": tkn})
}
