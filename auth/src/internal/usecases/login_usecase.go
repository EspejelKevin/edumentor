package usecases

import (
	"net/http"

	"github.com/EspejelKevin/edumentor/src/internal/domain"
	"github.com/EspejelKevin/edumentor/src/pkg/jwt"
	"github.com/EspejelKevin/edumentor/src/pkg/utils"
	"github.com/EspejelKevin/edumentor/src/pkg/validator"
	"github.com/gin-gonic/gin"
)

type LogInUseCase struct {
	service   domain.DBRepository
	validator *validator.Validator
	jwt       *jwt.JWT
}

func NewLogInUseCase(service domain.DBRepository, validator *validator.Validator, jwt *jwt.JWT) *LogInUseCase {
	return &LogInUseCase{service, validator, jwt}
}

func (usecase *LogInUseCase) Execute(ctx *gin.Context) {
	var userToLogIn domain.LogIn

	if err := ctx.ShouldBindBodyWithJSON(&userToLogIn); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid input data, try again"})
		return
	}

	if err := usecase.validator.Validate.Struct(userToLogIn); err != nil {
		errors := utils.ValidationErrors(err)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": errors})
		return
	}

	user, err := usecase.service.GetUserByEmail(userToLogIn.Email)
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "user not found, try again"})
		return
	}

	if !utils.VerifyPassword(userToLogIn.Password, user.Password) {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid password, try again"})
		return
	}

	if !user.Active || !user.Verified {
		ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "user no verified or active"})
		return
	}

	token, err := usecase.jwt.CreateToken(user)
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "failed creating token for user"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "user registered", "token": token})
}
