package validator

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func ValidateStruct(s interface{}) error {
	if err := validate.Struct(s); err != nil {
		if ve, ok := err.(validator.ValidationErrors); ok {
			return formatErrors(ve)
		}
		return err
	}
	return nil
}

func formatErrors(errors validator.ValidationErrors) error {
	msg := ""
	for _, e := range errors {
		msg += fmt.Sprintf(
			"field '%s' failed on '%s'; ",
			e.Field(),
			e.Tag(),
		)
	}
	return fmt.Errorf(msg)
}
