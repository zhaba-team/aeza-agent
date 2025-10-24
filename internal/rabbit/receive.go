package rabbit

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"

	"sourcecraft.dev/zhaba-team/aeza-agent/internal/component/output"
)

func Receive(ch *amqp.Channel, queue string) error {
	msgs, err := ch.Consume(
		queue, // queue
		"",    // consumer
		true,  // auto-ack
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,   // args
	)
	if err != nil {
		fmt.Println(2)
		return err
	}

	var forever chan struct{}

	go func() {
		for d := range msgs {
			fmt.Printf("Received a message: %s\n", d.Body)
		}
	}()

	output.Green("\n[*] Waiting for messages. To exit press CTRL+C")
	<-forever

	return nil
}
