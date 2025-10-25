package rabbit

import amqp "github.com/rabbitmq/amqp091-go"

func Queue(chName string, ch *amqp.Channel) (*amqp.Queue, error) {
	q, err := ch.QueueDeclare(
		chName,
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return nil, err
	}

	return &q, nil
}

func QueueBind(exchangeName string, queueName string, ch *amqp.Channel) error {
	return ch.QueueBind(
		queueName,    // queue name
		"",           // routing key
		exchangeName, // exchange
		false,
		nil,
	)
}
