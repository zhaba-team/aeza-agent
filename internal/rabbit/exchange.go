package rabbit

import amqp "github.com/rabbitmq/amqp091-go"

func Exchange(exchangeName string, ch *amqp.Channel) error {
	return ch.ExchangeDeclare(
		exchangeName, // name
		"fanout",     // type
		true,         // durable
		false,        // auto-deleted
		false,        // internal
		false,        // no-wait
		nil,          // arguments
	)
}
