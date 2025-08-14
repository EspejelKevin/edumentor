package domain

import "mime/multipart"

type LogIn struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,validate_password"`
}

type SignUp struct {
	Name       string `json:"name" validate:"required,alpha"`
	LastName   string `json:"lastname" validate:"required,alpha"`
	Email      string `json:"email" validate:"required,email"`
	UserName   string `json:"username" validate:"required,alphanum,min=5,max=20,lowercase"`
	Enrollment string `json:"enrollment" validate:"required,uuid"`
	Password   string `json:"password" validate:"required,validate_password"`
	Phone      string `json:"phone" validate:"required,e164"`
	Age        int    `json:"age" validate:"required,number,gte=18,lt=100"`
	Rol        string `json:"rol" validate:"required,oneof=student teacher"`
}

type MultiPartRequest struct {
	Photo *multipart.FileHeader `form:"photo" validate:"required,validate_photo"`
	User  SignUp                `form:"user" validate:"required"`
}

var Roles = map[string]int{
	"teacher": 1,
	"student": 2,
}

var IDRoles = map[int]string{
	1: "teacher",
	2: "student",
}
