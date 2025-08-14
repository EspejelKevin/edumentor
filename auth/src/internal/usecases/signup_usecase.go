package usecases

import (
	"io"
	"log"
	"mime/multipart"
	"net/http"

	"github.com/EspejelKevin/edumentor/src/internal/domain"
	"github.com/EspejelKevin/edumentor/src/pkg/utils"
	"github.com/EspejelKevin/edumentor/src/pkg/validator"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type SignUpUseCase struct {
	service   domain.DBRepository
	validator *validator.Validator
}

func NewSignUpUseCase(service domain.DBRepository, validator *validator.Validator) *SignUpUseCase {
	return &SignUpUseCase{service, validator}
}

func (usecase *SignUpUseCase) Execute(ctx *gin.Context) {
	var multiPartRequest domain.MultiPartRequest

	if err := ctx.ShouldBindWith(&multiPartRequest, binding.FormMultipart); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid input data, try again"})
		return
	}

	if err := usecase.validator.Validate.Struct(multiPartRequest); err != nil {
		errors := utils.ValidationErrors(err)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": errors})
		return
	}

	photoBytes := usecase.getPhotoBytes(multiPartRequest.Photo)
	if photoBytes == nil {
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to open photo"})
		return
	}

	user := multiPartRequest.User
	if usecase.userExists(user.Email) {
		ctx.AbortWithStatusJSON(http.StatusConflict, gin.H{"error": "user already exists, try again"})
		return
	}

	userModel := usecase.mapping(user, photoBytes)
	err := usecase.service.CreateUser(userModel)
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed to register user"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "user registered, we sent an email to verify your account"})
}

func (usecase *SignUpUseCase) userExists(email string) bool {
	_, err := usecase.service.GetUserByEmail(email)
	return err == nil
}

func (usecase *SignUpUseCase) getPhotoBytes(photo *multipart.FileHeader) []byte {
	file, err := photo.Open()
	if err != nil {
		log.Println("error while opening photo:", err)
		return nil
	}
	defer file.Close()

	photoBytes, err := io.ReadAll(file)
	if err != nil {
		log.Println("error while reading photo:", err)
		return nil
	}

	return photoBytes
}

func (usecase *SignUpUseCase) mapping(user domain.SignUp, photoBytes []byte) domain.User {
	return domain.User{
		Name:       user.Name,
		LastName:   user.LastName,
		Email:      user.Email,
		UserName:   user.UserName,
		Enrollment: user.Enrollment,
		Password:   utils.HashPassword(user.Password),
		Phone:      user.Phone,
		Age:        user.Age,
		Photo:      photoBytes,
		RolID:      domain.Roles[user.Rol],
	}
}
