package validator

import (
	"mime/multipart"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

type Validator struct {
	Validate *validator.Validate
}

func NewValidator() *Validator {
	validate := validator.New()
	validate.RegisterValidation("validate_password", ValidatePassword)
	validate.RegisterValidation("validate_photo", ValidatePhoto)
	return &Validator{validate}
}

func ValidatePassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()
	upper := regexp.MustCompile("[A-Z]").MatchString(password)
	lower := regexp.MustCompile("[a-z]").MatchString(password)
	number := regexp.MustCompile("[0-9]").MatchString(password)
	character := regexp.MustCompile(`[^\p{L}\p{N}\s]`).MatchString(password)
	return upper && lower && number && character
}

func ValidatePhoto(fl validator.FieldLevel) bool {
	photo, ok := fl.Field().Interface().(multipart.FileHeader)

	if !ok {
		return false
	}

	contentType := photo.Header.Get("Content-Type")
	allowedTypes := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
	}
	allowedFormats := map[string]bool{
		"jpeg": true,
		"png":  true,
		"jpg":  true,
	}
	maxPhotoSizeBytes := 5 * 1024 * 1024
	filename := photo.Filename
	parts := strings.Split(filename, ".")

	if !allowedTypes[contentType] {
		return false
	}

	if photo.Size > int64(maxPhotoSizeBytes) {
		return false
	}

	if len(parts) != 2 {
		return false
	}

	if !allowedFormats[parts[1]] {
		return false
	}

	return true
}
