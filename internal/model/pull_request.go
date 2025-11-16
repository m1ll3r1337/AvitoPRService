package model

import (
	"time"

	"github.com/go-playground/validator/v10"
)

type PullRequest struct {
	ID                string    `validate:"required,min=1,max=50,id"`
	Name              string    `validate:"required,min=1,max=50,name"`
	AuthorID          string    `validate:"required,min=1,max=50,id"`
	Status            PRStatus  `validate:"required,oneof=OPEN MERGED"`
	AssignedReviewers []string  `validate:"max=2"`
	CreatedAt         time.Time `validate:"required"`
	MergedAt          time.Time `validate:"omitempty"`
}

type PRStatus string

const (
	PRStatusOpen   PRStatus = "OPEN"
	PRStatusMerged PRStatus = "MERGED"
)

func (u *PullRequest) Validate(validate *validator.Validate) error {
	if err := validate.Struct(u); err != nil {
		return err
	}
	return nil
}
