package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	verbose  bool
	noColor  bool
	version  string
	app      *App
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "gopherevals",
	Short: "Advanced LLM/Agent Evaluation Framework",
	Long: `GopherEvals is a production-ready LLM evaluation framework written in Go.
It provides comprehensive tools for evaluating Large Language Models and agentic 
systems with a focus on performance, reliability, and developer experience.

Features:
  • Built-in evaluators for quality, safety, and RAG metrics
  • Support for OpenAI, Anthropic, AWS Bedrock, and more
  • Comprehensive observability with OpenTelemetry
  • Statistical analysis and experiment tracking
  • Multi-format dataset support (JSONL, JSON, CSV)
  • Rich CLI with progress tracking and colored output`,
	Version: version,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		// Initialize the app with global flags
		app = NewApp(version)
		if verbose {
			app.verbose = true
			app.logger = NewLogger(LogLevelDebug)
		}
		if noColor {
			app.formatter.SetUseColors(false)
		}
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute(ver string) {
	version = ver
	rootCmd.Version = ver
	
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "Disable colored output")
	
	// Add all subcommands
	rootCmd.AddCommand(runCmd)
	rootCmd.AddCommand(templateCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(validateCmd)
	rootCmd.AddCommand(configCmd)
	rootCmd.AddCommand(resultsCmd)
	rootCmd.AddCommand(serveCmd)
	rootCmd.AddCommand(quickstartCmd)
	rootCmd.AddCommand(troubleshootCmd)
}