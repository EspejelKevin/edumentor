package usecases

import (
	"net/http"
	"strings"

	"github.com/EspejelKevin/edumentor/src/pkg/jwt"
	"github.com/gin-gonic/gin"
)

type VerifyTokenUseCase struct {
	jwt *jwt.JWT
}

func NewVerifyTokenUseCase(jwt *jwt.JWT) *VerifyTokenUseCase {
	return &VerifyTokenUseCase{jwt}
}

func (usecase *VerifyTokenUseCase) Execute(ctx *gin.Context) {
	authorization := ctx.GetHeader("Authorization")

	if authorization == "" {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "missing Authorization header or empty value"})
		return
	}

	format := strings.Split(authorization, " ")

	if len(format) != 2 {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid format token bearer"})
		return
	}

	if format[0] != "Bearer" {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid format token bearer"})
		return
	}

	token := format[1]
	claims, err := usecase.jwt.VerifyToken(token)

	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token, try again"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"message": "valid token", "payload": claims.Payload})
}
