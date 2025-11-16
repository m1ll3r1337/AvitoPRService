package model

import (
	"errors"

	"github.com/go-playground/validator/v10"
)

type Team struct {
	Name    string  `validate:"required,min=1,max=50,name"`
	Members []*User `validate:"required,dive"`
}

func (u *Team) Validate(validate *validator.Validate) error {
	if err := validate.Struct(u); err != nil {
		return err
	}
	return nil
}

func ValidateTeamName(name string) error {
	if name == "" {
		return errors.New("team name cannot be empty")
	}
	if len(name) > 50 {
		return errors.New("team name too long")
	}
	if !NameRegex.MatchString(name) {
		return errors.New("team name does not match regex")
	}
	return nil
}
