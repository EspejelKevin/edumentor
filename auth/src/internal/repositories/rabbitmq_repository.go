package repositories

import (
	"fmt"

	"github.com/EspejelKevin/edumentor/src/internal/queue"
)

type RabbitMQRepository struct {
	queue queue.Queue
}

func NewRabbitMQRepository(queue queue.Queue) *RabbitMQRepository {
	return &RabbitMQRepository{queue}
}

func (rabbitmq *RabbitMQRepository) SendMessage() {
	conn := rabbitmq.queue.GetConnection()
	fmt.Println(conn)
}

func (rabbitmq *RabbitMQRepository) ReceiveMessage() {
	con := rabbitmq.queue.GetConnection()
	fmt.Println(con)
}
