package cli

import (
	"github.com/spf13/cobra"
)

// troubleshootCmd represents the troubleshoot command
var troubleshootCmd = &cobra.Command{
	Use:   "troubleshoot",
	Short: "Show troubleshooting guide",
	Long: `Display the troubleshooting guide with solutions to common
problems, debugging tips, and diagnostic information for resolving
issues with the GopherEvals framework.`,
	Example: `  # Show troubleshooting guide
  gopherevals troubleshoot`,
	RunE: func(cmd *cobra.Command, args []string) error {
		app.helpSystem.ShowTroubleshooting()
		return nil
	},
}