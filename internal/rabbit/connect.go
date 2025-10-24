package rabbit

import (
	"errors"

	amqp "github.com/rabbitmq/amqp091-go"
)

func Connect() (*amqp.Connection, error) {
	conn, err := amqp.Dial("amqp://user:password@localhost:5672/")
	if err != nil {
		return nil, errors.New("failed to connect to RabbitMQ")
	}

	return conn, err
}
