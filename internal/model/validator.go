package model

import (
	"errors"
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

func ValidateName(name string) error {
	if name == "" {
		return errors.New("name cannot be empty")
	}
	if len(name) > 50 {
		return errors.New("name too long")
	}
	if !NameRegex.MatchString(name) {
		return errors.New("name does not match regex")
	}
	return nil
}

func ValidateID(id string) error {
	if id == "" {
		return errors.New("id cannot be empty")
	}
	if len(id) > 50 {
		return errors.New("id too long")
	}
	if !NameRegex.MatchString(id) {
		return errors.New("id does not match regex")
	}

	return nil
}
