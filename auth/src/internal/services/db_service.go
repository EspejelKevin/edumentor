package services

import "github.com/EspejelKevin/edumentor/src/internal/domain"

type DBService struct {
	repository domain.DBRepository
}

func NewDBService(repository domain.DBRepository) *DBService {
	return &DBService{repository}
}

func (service *DBService) GetUserByEmail(email string) (*domain.User, error) {
	return service.repository.GetUserByEmail(email)
}

func (service *DBService) CreateUser(user domain.User) error {
	return service.repository.CreateUser(user)
}
