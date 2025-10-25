package rabbit

import (
	"encoding/json"
	"fmt"
	"os"

	amqp "github.com/rabbitmq/amqp091-go"

	"sourcecraft.dev/zhaba-team/aeza-agent/internal/component/output"
	"sourcecraft.dev/zhaba-team/aeza-agent/pkg/check"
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

	var forever chan struct{}

	go func() {
		for d := range msgs {
			mess := new(message.ReadMessage)

			err = json.Unmarshal(d.Body, &mess)
			if err != nil {
				fmt.Printf("Error unmarshal message: %v\n", err)
				continue
			}

			fmt.Printf("Received a message: %v\n", mess)

			if mess == nil {
				fmt.Printf("Error: unmarshalled message is nil\n")
				continue
			}

			pushMessage, err := check.Check(mess)
			if err != nil || pushMessage == nil {
				pushMessage = &message.PushMessage{}
				pushMessage.Type = message.Negative
				pushMessage.Content = err.Error()

				fmt.Printf("Error check: %v\n", err)
			}

			pushMessage.TaskId = mess.Id
			pushMessage.AgentId = os.Getenv("AGENT_ID")

			err = sendReadeMessage(pushMessage)
			if err != nil {
				fmt.Printf("Error sendReadeMessage: %v\n", err)
			}
		}
	}()

	output.Green("\n[*] Waiting for messages. To exit press CTRL+C")
	<-forever

	return nil
}

func sendReadeMessage(pushMessage *message.PushMessage) error {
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

	jsonData, err := json.Marshal(pushMessage)
	if err != nil {
		return err
	}

	return Send(ch, q.Name, jsonData)
}
