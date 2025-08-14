package internal

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	app *AppContainer
}

func NewController(app *AppContainer) *Controller {
	return &Controller{app}
}

func (controller *Controller) Liveness(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "service is up"})
}

func (controller *Controller) LogIn(ctx *gin.Context) {
	controller.app.UseCases.LogIn.Execute(ctx)
}

func (controller *Controller) SignUp(ctx *gin.Context) {
	controller.app.UseCases.SignUp.Execute(ctx)
}

func (controller *Controller) VerifyToken(ctx *gin.Context) {
	controller.app.UseCases.VerifyToken.Execute(ctx)
}
