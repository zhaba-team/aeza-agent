package rabbit

import (
	"errors"

	amqp "github.com/rabbitmq/amqp091-go"
)

func Channel(conn *amqp.Connection) (*amqp.Channel, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, errors.New("failed to open a channel")
	}

	return ch, nil
}
