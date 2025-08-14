package internal

import (
	"github.com/EspejelKevin/edumentor/src/internal/database"
	"github.com/EspejelKevin/edumentor/src/internal/repositories"
	"github.com/EspejelKevin/edumentor/src/internal/services"
	"github.com/EspejelKevin/edumentor/src/internal/usecases"
	"github.com/EspejelKevin/edumentor/src/pkg/config"
	"github.com/EspejelKevin/edumentor/src/pkg/jwt"
	"github.com/EspejelKevin/edumentor/src/pkg/validator"
)

type DatabasesContainer struct {
	MySQL *database.MySQL
}

func NewDatabasesContainer(config *config.Config) *DatabasesContainer {
	return &DatabasesContainer{MySQL: database.NewMySQL(config.DSN)}
}

type RepositoriesContainer struct {
	MySQLRepository *repositories.MySQLRepository
}

func NewRepositoriesContainer(databases *DatabasesContainer) *RepositoriesContainer {
	return &RepositoriesContainer{MySQLRepository: repositories.NewMySQLRepository(databases.MySQL)}
}

type ServicesContainer struct {
	DBService *services.DBService
}

func NewServicesContainer(repositories *RepositoriesContainer) *ServicesContainer {
	return &ServicesContainer{DBService: services.NewDBService(repositories.MySQLRepository)}
}

type UseCasesContainer struct {
	LogIn       *usecases.LogInUseCase
	SignUp      *usecases.SignUpUseCase
	VerifyToken *usecases.VerifyTokenUseCase
}

func NewUseCasesContainer(services *ServicesContainer, validator *validator.Validator, jwt *jwt.JWT) *UseCasesContainer {
	return &UseCasesContainer{
		LogIn:       usecases.NewLogInUseCase(services.DBService, validator, jwt),
		SignUp:      usecases.NewSignUpUseCase(services.DBService, validator),
		VerifyToken: usecases.NewVerifyTokenUseCase(jwt),
	}
}

type AppContainer struct {
	UseCases *UseCasesContainer
}

func NewAppContainer(config *config.Config) *AppContainer {
	validator := validator.NewValidator()
	jwt := jwt.NewJWT(config.DURATION, config.SECRET_KEY, config.TIME_FORMAT, config.SERVICE_NAME)

	databases := NewDatabasesContainer(config)
	repositories := NewRepositoriesContainer(databases)
	services := NewServicesContainer(repositories)
	usecases := NewUseCasesContainer(services, validator, jwt)

	return &AppContainer{UseCases: usecases}
}
