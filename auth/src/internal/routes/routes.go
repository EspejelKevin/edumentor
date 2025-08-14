package routes

import (
	"github.com/EspejelKevin/edumentor/src/internal"
	"github.com/gin-gonic/gin"
)

type Router struct {
	engine     *gin.Engine
	controller *internal.Controller
}

func NewRouter(engine *gin.Engine, controller *internal.Controller) *Router {
	return &Router{engine, controller}
}

func (router *Router) RegisterRoutes() {
	{
		healthcheck := router.engine.Group("/api/v1")
		healthcheck.GET("/liveness", router.controller.Liveness)
	}
	{
		auth := router.engine.Group("/api/v1")
		auth.POST("/login", router.controller.LogIn)
		auth.POST("/signup", router.controller.SignUp)
		auth.GET("/verify-token", router.controller.VerifyToken)
	}
}
