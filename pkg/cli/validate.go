package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	validateConfigPath string
	strict             bool
)

// validateCmd represents the validate command
var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate configuration files",
	Long: `Validate configuration files for syntax and semantic correctness.
This command checks that your configuration file is properly formatted,
contains all required fields, and references valid evaluators and models.`,
	Aliases: []string{"check"},
	Example: `  # Validate configuration file
  gopherevals validate -c config.yaml

  # Validate with detailed output
  gopherevals validate -c config.yaml --strict`,
	PreRunE: func(cmd *cobra.Command, args []string) error {
		if validateConfigPath == "" {
			return fmt.Errorf("configuration file required, use -c or --config flag")
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		return app.validateConfigCobra(validateConfigPath, strict)
	},
}

func init() {
	validateCmd.Flags().StringVarP(&validateConfigPath, "config", "c", "", "Configuration file path (required)")
	validateCmd.Flags().BoolVar(&strict, "strict", false, "Enable strict validation with detailed output")
	
	validateCmd.MarkFlagRequired("config")
}

// validateConfigCobra validates a configuration file using Cobra
func (app *App) validateConfigCobra(configPath string, strict bool) error {
	app.formatter.Header("Configuration Validation")
	app.formatter.Info(fmt.Sprintf("Validating: %s", configPath))

	config, err := app.loadConfig(configPath)
	if err != nil {
		app.formatter.Error(fmt.Sprintf("Failed to load configuration: %v", err))
		return err
	}

	if err := app.validateConfiguration(config); err != nil {
		app.formatter.Error(fmt.Sprintf("Validation failed: %v", err))
		return err
	}

	app.formatter.Success("Configuration is valid!")

	if strict {
		app.formatter.Subheader("Configuration Details")
		app.formatter.KeyValue("Model Provider", config.Model.Provider)
		app.formatter.KeyValue("Model Name", config.Model.Name)
		app.formatter.KeyValue("Dataset Path", config.Dataset.Path)
		app.formatter.KeyValue("Evaluators", fmt.Sprintf("%d configured", len(config.Evaluators)))
		app.formatter.KeyValue("Output Format", config.Output.Format)
	}

	return nil
}