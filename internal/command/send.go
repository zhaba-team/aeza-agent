package command

import (
	_ "github.com/joho/godotenv/autoload"
	"github.com/spf13/cobra"
	"sourcecraft.dev/zhaba-team/aeza-agent/configs/constname"
	"sourcecraft.dev/zhaba-team/aeza-agent/pkg/check"
)

// SendCmd Command for example send
var SendCmd = &cobra.Command{
	Use:   constname.UseSendCmd,
	Short: constname.ShortSendCmd,
	Long:  constname.LongSendCmd,
	RunE: func(cmd *cobra.Command, args []string) error {
		domain := "http://check-host.net"
		return check.Get(domain)
	},
}
