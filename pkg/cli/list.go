package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var (
	filterType     string
	filterCategory string
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list [component]",
	Short: "List available components",
	Long: `List available framework components including evaluators, 
model providers, and output formats. You can filter results by type 
or category for more targeted information.`,
	Aliases: []string{"ls"},
	Example: `  # List all components
  gopherevals list

  # List only evaluators
  gopherevals list evaluators

  # List evaluators filtered by type
  gopherevals list evaluators --type=llm-judge

  # List evaluators filtered by category
  gopherevals list evaluators --category=safety

  # List model providers
  gopherevals list providers

  # List supported output formats
  gopherevals list formats`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		componentType := "all"
		if len(args) > 0 {
			componentType = args[0]
		}
		
		return app.listComponentsCobra(componentType, filterType, filterCategory)
	},
}

func init() {
	listCmd.Flags().StringVar(&filterType, "type", "", "Filter evaluators by type (rule-based, llm-judge, rag, agent, domain-specific)")
	listCmd.Flags().StringVar(&filterCategory, "category", "", "Filter evaluators by category (quality, safety, performance, etc.)")
}

// listComponentsCobra lists available framework components using Cobra
func (app *App) listComponentsCobra(componentType, filterType, filterCategory string) error {
	app.formatter.Header("Available Components")

	switch strings.ToLower(componentType) {
	case "evaluators", "evaluator":
		if filterType != "" {
			app.listEvaluatorsFiltered(filterType, "type")
		} else if filterCategory != "" {
			app.listEvaluatorsFiltered(filterCategory, "category")
		} else {
			app.listEvaluators()
		}
	case "providers", "provider":
		if filterType != "" {
			app.listProvidersFiltered(filterType)
		} else {
			app.listProviders()
		}
	case "formats", "format":
		app.listFormats()
	case "all":
		if filterType == "" && filterCategory == "" {
			app.listEvaluators()
			app.listProviders()
			app.listFormats()
		} else {
			app.formatter.Info("Filters only apply to specific component types")
			app.listEvaluators()
			app.listProviders()
			app.listFormats()
		}
	default:
		return fmt.Errorf("unknown component type: %s\nAvailable types: evaluators, providers, formats, all", componentType)
	}

	return nil
}