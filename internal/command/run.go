package command

import (
	"os"

	amqp "github.com/rabbitmq/amqp091-go"

	_ "github.com/joho/godotenv/autoload"
	"sourcecraft.dev/zhaba-team/aeza-agent/internal/server"

	"github.com/spf13/cobra"
	"sourcecraft.dev/zhaba-team/aeza-agent/configs/constname"
	"sourcecraft.dev/zhaba-team/aeza-agent/internal/rabbit"
)

// runCmd Command for build pipeline
var runCmd = &cobra.Command{
	Use:   constname.UseRunCmd,
	Short: constname.ShortRunCmd,
	Long:  constname.LongRunCmd,
	RunE: func(cmd *cobra.Command, args []string) error {
		channel := os.Getenv("CHANNEL_READ")
		exchange := os.Getenv("EXCHANGE_NAME")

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

		err = rabbit.Exchange(exchange, ch)
		if err != nil {
			return err
		}

		q, err := rabbit.Queue(channel, ch)
		if err != nil {
			return err
		}

		err = rabbit.QueueBind(exchange, q.Name, ch)
		if err != nil {
			return err
		}

		monitor := rabbit.NewMonitor(connect, ch, q.Name)

		httpServer := server.NewServer(monitor)
		go httpServer.Start()

		err = rabbit.Receive(ch, q.Name)
		if err != nil {
			return err
		}

		return nil
	},
}
