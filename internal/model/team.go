package model

import (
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
