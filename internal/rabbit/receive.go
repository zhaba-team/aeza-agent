package rabbit

import (
	"fmt"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"sourcecraft.dev/zhaba-team/aeza-agent/internal/component/output"
)

func Receive(chRead *amqp.Channel, queue string) error {
	msgs, err := chRead.Consume(
		queue, // queue
		"",    // consumer
		true,  // auto-ack
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,   // args
	)
	if err != nil {
		return err
	}

	//todo delete after test
	channel := os.Getenv("CHANNEL_PUSH")

	connect, err := Connect()
	if err != nil {
		return err
	}
	defer func(conn *amqp.Connection) {
		err = conn.Close()
		if err != nil {
			panic(err)
		}
	}(connect)

	ch, err := Channel(connect)
	if err != nil {
		return err
	}
	defer func(ch *amqp.Channel) {
		err = ch.Close()
		if err != nil {
			panic(err)
		}
	}(ch)

	q, err := Queue(channel, ch)
	if err != nil {
		return err
	}

	go func() {
		for {
			message := "Hello World - " + time.Now().Format("2006-01-02 15:04:05")
			err = Send(ch, q.Name, message)
			if err != nil {
				fmt.Printf("Error sending message: %v\n", err)
			} else {
				fmt.Printf("Message sent: %s\n", message)
			}
			time.Sleep(5 * time.Second)
		}
	}()
	//todo delete after test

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
