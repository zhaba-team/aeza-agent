package command

import (
	"encoding/json"
	"fmt"
	"os"

	amqp "github.com/rabbitmq/amqp091-go"
	"sourcecraft.dev/zhaba-team/aeza-agent/internal/component/output"
	"sourcecraft.dev/zhaba-team/aeza-agent/pkg/message"

	_ "github.com/joho/godotenv/autoload"
	"github.com/spf13/cobra"
	"sourcecraft.dev/zhaba-team/aeza-agent/configs/constname"
	"sourcecraft.dev/zhaba-team/aeza-agent/internal/rabbit"
)

// readCmd Command for build pipeline
var readCmd = &cobra.Command{
	Use:   constname.UseReadCmd,
	Short: constname.ShortReadCmd,
	Long:  constname.LongReadCmd,
	RunE: func(cmd *cobra.Command, args []string) error {
		channel := os.Getenv("CHANNEL_PUSH")

		connect, err := rabbit.Connect()
		if err != nil {
			return err
		}
		defer func(conn *amqp.Connection) {
			err = conn.Close()
			if err != nil {
				panic(err)
			}
		}(connect)

		ch, err := rabbit.Channel(connect)
		if err != nil {
			return err
		}
		defer func(ch *amqp.Channel) {
			err = ch.Close()
			if err != nil {
				panic(err)
			}
		}(ch)

		q, err := rabbit.Queue(channel, ch)
		if err != nil {
			return err
		}

		msgs, err := ch.Consume(
			q.Name, // queue
			"",     // consumer
			true,   // auto-ack
			false,  // exclusive
			false,  // no-local
			false,  // no-wait
			nil,    // args
		)
		if err != nil {
			return err
		}

		go func() {
			for d := range msgs {
				mess := new(message.PushMessage)

				err = json.Unmarshal(d.Body, &mess)
				if err != nil {
					fmt.Printf("Error unmarshal message: %v\n", err)
					continue
				}

				if mess == nil {
					fmt.Printf("Error: Message is nill\n")
					continue
				}

				fmt.Println(mess.HttpResponse.Status)
			}
		}()

		output.Green("\n[*] Waiting for messages. To exit press CTRL+C")

		forever := make(chan struct{})
		<-forever

		return nil
	},
}
