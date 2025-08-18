package queue

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Queue interface {
	GetConnection() *amqp.Connection
}

type RabbitMQ struct {
	queue *amqp.Connection
}

func NewRabbitMQ(url string) *RabbitMQ {
	conn, err := amqp.Dial(url)
	if err != nil {
		log.Fatalln("error while connecting with RabbitMQ:", err)
	}

	return &RabbitMQ{conn}
}

func (rabbitmq *RabbitMQ) GetConnection() *amqp.Connection {
	return rabbitmq.queue
}
