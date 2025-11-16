package model

import (
	"regexp"

	"github.com/go-playground/validator/v10"
)

var NameRegex = regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)
var IDRegex = regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)


func IDString(fl validator.FieldLevel) bool {
	return IDRegex.MatchString(fl.Field().String())
}

func NameString(fl validator.FieldLevel) bool {
	return NameRegex.MatchString(fl.Field().String())
}

func RegisterCustomValidators(validate *validator.Validate) error {
	err := validate.RegisterValidation("name", NameString)
	if err != nil {
		return err
	}

	err = validate.RegisterValidation("id", IDString)
	if err != nil {
		return err
	}

	return nil
}
