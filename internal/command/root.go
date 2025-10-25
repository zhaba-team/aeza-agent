package command

import (
	"context"
	"os"

	"github.com/charmbracelet/fang"
	"github.com/spf13/cobra"
	"sourcecraft.dev/zhaba-team/aeza-agent/configs/constname"
	"sourcecraft.dev/zhaba-team/aeza-agent/internal/component/output"
	"sourcecraft.dev/zhaba-team/aeza-agent/internal/version"
)

// Run Start app with cobra cmd
func Run() {
	cmd := &cobra.Command{
		Use:     constname.UseRootCmd,
		Long:    constname.LongRootCmd,
		Example: constname.ExampleRootCmd,
	}

	// Disable default options cmd
	cmd.Root().CompletionOptions.DisableDefaultCmd = true

	// Add all command in your app
	cmd.AddCommand(
		runCmd,
		sendCmd,
		readCmd,
	)

	if err := fang.Execute(
		context.Background(),
		cmd,
		fang.WithVersion(version.Get()),
	); err != nil {
		output.Red("The app is broken")
		os.Exit(1)
	}
}
