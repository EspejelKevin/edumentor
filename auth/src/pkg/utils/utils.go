package utils

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
	"golang.org/x/crypto/bcrypt"
)

func ValidationErrors(err error) []string {
	errors := make([]string, 0)
	for _, e := range err.(validator.ValidationErrors) {
		errors = append(errors, fmt.Sprintf(
			"Field validation for '%s' of type '%s' failed on the '%s' tag",
			strings.ToLower(e.Field()), e.Kind(), e.ActualTag()))
	}
	return errors
}

func HashPassword(password string) string {
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hashedPassword)
}

func VerifyPassword(password string, hashedPassword string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password)) == nil
}
