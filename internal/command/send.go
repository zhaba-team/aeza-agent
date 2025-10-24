package command

import (
	"os"

	_ "github.com/joho/godotenv/autoload"
	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/spf13/cobra"
	"sourcecraft.dev/zhaba-team/aeza-agent/configs/constname"
	"sourcecraft.dev/zhaba-team/aeza-agent/internal/component/output"
	"sourcecraft.dev/zhaba-team/aeza-agent/internal/rabbit"
)

// SendCmd Command for example send
var SendCmd = &cobra.Command{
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

		message := "Hello World"

		err = rabbit.Send(ch, q.Name, message)
		if err != nil {
			return err
		}

		output.Green("Susses send message: " + message)

		return nil
	},
}
