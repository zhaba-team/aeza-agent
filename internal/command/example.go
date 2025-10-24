package command

import (
	"github.com/spf13/cobra"
	"sourcecraft.dev/zhaba-team/aeza-agent/configs/constname"
	"sourcecraft.dev/zhaba-team/aeza-agent/internal/component/form"
	"sourcecraft.dev/zhaba-team/aeza-agent/internal/component/output"
)

// exampleCmd Command for build pipeline
var exampleCmd = &cobra.Command{
	Use:   constname.UseExampleCmd,
	Short: constname.ShortExampleCmd,
	Long:  constname.LongExampleCmd,
	RunE: func(cmd *cobra.Command, args []string) error {
		fields, err := form.Run()
		if err != nil {
			return err
		}

		output.Green("Success green output: ", fields.ExampleInput)
		output.Red("This command will be run successfully")

		return nil
	},
}
