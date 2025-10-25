package rabbit

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"sourcecraft.dev/zhaba-team/aeza-agent/internal/component/output"
	"sourcecraft.dev/zhaba-team/aeza-agent/pkg/message"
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
			readMessage := message.ReadMessage{
				Domain: "google.com",
			}

			jsonData, err := json.Marshal(readMessage)
			if err != nil {
				fmt.Printf("Error marshal message: %v\n", err)
			}

			err = Send(ch, q.Name, jsonData)
			if err != nil {
				fmt.Printf("Error sending message: %v\n", err)
			} else {
				fmt.Printf("Message sent: %s\n", jsonData)
			}
			time.Sleep(10 * time.Second)
		}
	}()
	//todo delete after test

	var forever chan struct{}

	go func() {
		for d := range msgs {
			mess := new(message.ReadMessage)

			err = json.Unmarshal(d.Body, &mess)
			if err != nil {
				fmt.Printf("Error unmarshal message: %v\n", err)
			}

			fmt.Printf("Received a domain: %s\n", mess.Domain)
		}
	}()

	output.Green("\n[*] Waiting for messages. To exit press CTRL+C")
	<-forever

	return nil
}
