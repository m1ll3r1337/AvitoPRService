package service

import (
	"fmt"
	"time"

	"github.com/m1ll3r1337/AvitoPRService/internal/model"
	"github.com/m1ll3r1337/AvitoPRService/internal/token"
)

type TokenMaker interface {
	CreateToken(userID string, userType model.UserType, duration time.Duration) (string, *token.Payload, error)
}

type TokenService struct {
	maker TokenMaker
}

func NewTokenService(maker TokenMaker) *TokenService {
	return &TokenService{
		maker: maker,
	}
}

func (s *TokenService) CreateToken(userID string, userType model.UserType, duration time.Duration) (string, error) {
	err := model.ValidateID(userID)
	tkn, _, err := s.maker.CreateToken(userID, userType, duration)
	if err != nil {
		return "", fmt.Errorf("error creating token: %w", err)
	}

	return tkn, nil
}
