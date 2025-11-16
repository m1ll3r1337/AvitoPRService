package model

import "github.com/go-playground/validator/v10"

type User struct {
	ID       string `validate:"required,min=1,max=50,id"`
	Username string `validate:"required,min=1,max=50,name"`
	TeamName string `validate:"required,min=1,max=50,name"`
	IsActive bool   `validate:"required"`
}

func (u *User) Validate(validate *validator.Validate) error {
	if err := validate.Struct(u); err != nil {
		return err
	}
	return nil
}

type UserType string

const (
	Admin UserType = "Admin"
)
