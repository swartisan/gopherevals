package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// templateCmd represents the template command
var templateCmd = &cobra.Command{
	Use:   "template [type]",
	Short: "Generate configuration templates",
	Long: `Generate configuration file templates for common use cases.
Available template types help you get started quickly with different
model providers and evaluation scenarios.`,
	Aliases: []string{"init", "scaffold"},
	Example: `  # Generate basic template
  gopherevals template basic

  # Generate OpenAI-specific template
  gopherevals template openai

  # Generate AWS Bedrock template
  gopherevals template bedrock

  # Generate complete template with all options
  gopherevals template full`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		templateType := "basic"
		if len(args) > 0 {
			templateType = args[0]
		}
		
		return app.generateTemplateCobra(templateType)
	},
}

// generateTemplateCobra generates configuration templates using Cobra
func (app *App) generateTemplateCobra(templateType string) error {
	template := app.getTemplate(templateType)
	if template == "" {
		return fmt.Errorf("unknown template type: %s\nAvailable types: basic, openai, bedrock, full", templateType)
	}
	
	// Output template directly without headers for piping to files
	fmt.Print(template)
	return nil
}