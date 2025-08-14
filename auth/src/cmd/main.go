package main

import (
	"github.com/EspejelKevin/edumentor/src/internal"
	"github.com/EspejelKevin/edumentor/src/internal/routes"
	"github.com/EspejelKevin/edumentor/src/pkg/config"
	"github.com/gin-gonic/gin"
)

func main() {
	config := config.NewConfig()
	app := internal.NewAppContainer(config)
	controller := internal.NewController(app)

	engine := gin.Default()
	router := routes.NewRouter(engine, controller)
	router.RegisterRoutes()

	engine.Run(config.PORT)
}
