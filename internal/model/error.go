package model

import "errors"

var (
	ErrTeamExists   = errors.New("team already exists")
	ErrTeamNotFound = errors.New("team not found")
	ErrUserNotFound = errors.New("user not found")
	ErrValidation   = errors.New("validation error")
	ErrPRExists     = errors.New("pr already exists")
	ErrPRNotFound   = errors.New("pr not found")
	ErrNotAssigned  = errors.New("not assigned")
	ErrPRMerged     = errors.New("pr merged")
	ErrNoCandidates = errors.New("no candidates")
	ErrExpiredToken = errors.New("expired token")
	ErrInvalidToken = errors.New("invalid token")
)
