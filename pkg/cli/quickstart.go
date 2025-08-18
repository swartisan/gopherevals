package cli

import (
	"github.com/spf13/cobra"
)

// quickstartCmd represents the quickstart command
var quickstartCmd = &cobra.Command{
	Use:   "quickstart",
	Short: "Show quickstart guide",
	Long: `Display the quickstart guide with common usage patterns,
examples, and step-by-step instructions for getting started with
GopherEvals evaluation framework.`,
	Example: `  # Show quickstart guide
  gopherevals quickstart`,
	RunE: func(cmd *cobra.Command, args []string) error {
		app.helpSystem.ShowQuickStart()
		return nil
	},
}