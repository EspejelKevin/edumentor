package domain

type QueueRepository interface {
	SendMessage()
	ReceiveMessage()
}
