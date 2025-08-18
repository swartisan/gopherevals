package cli

import (
	"github.com/spf13/cobra"
)

// configCmd represents the config command
var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage configuration profiles and settings",
	Long: `Manage configuration profiles, aliases, and global settings.
This command provides subcommands for setting up and managing your
GopherEvals configuration environment.`,
	Example: `  # Set a configuration profile
  gopherevals config profile set production --model-provider=openai

  # Create an alias for common commands
  gopherevals config alias set quick "run -c quick.yaml"

  # Show current configuration
  gopherevals config show`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return app.configCommands.HandleConfigCommand(args)
	},
}