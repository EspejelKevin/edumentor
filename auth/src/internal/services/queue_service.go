package services

import "github.com/EspejelKevin/edumentor/src/internal/domain"

type QueueService struct {
	repository domain.QueueRepository
}

func NewQueueService(repository domain.QueueRepository) *QueueService {
	return &QueueService{repository}
}

func (service *QueueService) SendMessage() {
	service.repository.SendMessage()
}

func (service *QueueService) ReceiveMessage() {
	service.repository.ReceiveMessage()
}
