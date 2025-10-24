package rabbit

import (
	"errors"
	"os"

	_ "github.com/joho/godotenv/autoload"
	amqp "github.com/rabbitmq/amqp091-go"
)

func Connect() (*amqp.Connection, error) {
	conn, err := amqp.Dial(os.Getenv("URL_RMQ"))
	if err != nil {
		return nil, errors.New("failed to connect to RabbitMQ")
	}

	return conn, err
}
