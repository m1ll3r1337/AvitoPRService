package token

import (
	"time"

	"github.com/google/uuid"
	"github.com/m1ll3r1337/AvitoPRService/internal/model"
)

type Payload struct {
	ID        uuid.UUID      `json:"id"`
	UserID    string         `json:"user_id"`
	UserType  model.UserType `json:"user_type"`
	IssuedAt  time.Time      `json:"issued_at"`
	ExpiredAt time.Time      `json:"expired_at"`
}

func NewPayload(userID string, userType model.UserType, duration time.Duration) (*Payload, error) {
	tokenID, err := uuid.NewRandom()
	if err != nil {
		return nil, err
	}

	payload := &Payload{
		ID:        tokenID,
		UserID:    userID,
		UserType:  userType,
		IssuedAt:  time.Now(),
		ExpiredAt: time.Now().Add(duration),
	}
	return payload, nil
}

func (p *Payload) Valid() error {
	if time.Now().After(p.ExpiredAt) {
		return model.ErrExpiredToken
	}
	return nil
}
