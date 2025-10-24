package command

import (
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/spf13/cobra"
	"sourcecraft.dev/zhaba-team/aeza-agent/internal/rabbit"

	"sourcecraft.dev/zhaba-team/aeza-agent/configs/constname"
)

// runCmd Command for build pipeline
var runCmd = &cobra.Command{
	Use:   constname.UseRunCmd,
	Short: constname.ShortRunCmd,
	Long:  constname.LongRunCmd,
	RunE: func(cmd *cobra.Command, args []string) error {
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

		q, err := rabbit.Queue("hello", ch)
		if err != nil {
			return err
		}

		err = rabbit.Send(ch, q.Name, "Hello World")
		if err != nil {
			return err
		}

		err = rabbit.Receive(ch, q.Name)
		if err != nil {
			return err
		}

		return nil
	},
}
