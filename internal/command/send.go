package command

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	_ "github.com/joho/godotenv/autoload"
	"github.com/spf13/cobra"
	"sourcecraft.dev/zhaba-team/aeza-agent/configs/constname"
	"sourcecraft.dev/zhaba-team/aeza-agent/internal/rabbit"
	"sourcecraft.dev/zhaba-team/aeza-agent/pkg/message"
)

// SendCmd Command for example send
var sendCmd = &cobra.Command{
	Use:   constname.UseSendCmd,
	Short: constname.ShortSendCmd,
	Long:  constname.LongSendCmd,
	RunE: func(cmd *cobra.Command, args []string) error {
		channel := os.Getenv("CHANNEL_READ")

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

		var forever chan struct{}

		go func() {
			for {
				readMessage := message.ReadMessage{
					Address: "yandex.ru",
					Type:    "http",
				}

				jsonData, err := json.Marshal(readMessage)
				if err != nil {
					fmt.Printf("Error marshal message: %v\n", err)
				}

				err = rabbit.Send(ch, q.Name, jsonData)
				if err != nil {
					fmt.Printf("Error sending message: %v\n", err)
				} else {
					fmt.Printf("Message sent: %s\n", jsonData)
				}

				time.Sleep(10 * time.Second)
			}
		}()

		<-forever

		return nil
	},
}
