package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/swartisan/gopherevals/pkg/datasets"
	"github.com/swartisan/gopherevals/pkg/evaluation"
)

var (
	configPath   string
	outputPath   string
	outputFormat string
	parallel     bool
	dryRun       bool
)

// runCmd represents the run command
var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Execute an evaluation run",
	Long: `Execute an evaluation run using the specified configuration file.
This command loads the configuration, initializes the model and evaluators,
loads the dataset, and runs the evaluation pipeline.

The evaluation results will be displayed on the console and optionally saved
to a file based on the configuration or command-line flags.`,
	Aliases: []string{"execute", "eval"},
	Example: `  # Run evaluation with config file
  gopherevals run -c config.yaml

  # Run with custom output file and format
  gopherevals run -c config.yaml -o results.json -f json

  # Run in parallel mode
  gopherevals run -c config.yaml --parallel

  # Validate configuration without running
  gopherevals run -c config.yaml --dry-run`,
	PreRunE: func(cmd *cobra.Command, args []string) error {
		if configPath == "" {
			return fmt.Errorf("configuration file required, use -c or --config flag")
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		return app.runEvaluationCobra(configPath, outputPath, outputFormat, parallel, dryRun)
	},
}

func init() {
	runCmd.Flags().StringVarP(&configPath, "config", "c", "", "Configuration file path (required)")
	runCmd.Flags().StringVarP(&outputPath, "output", "o", "", "Output file path (overrides config)")
	runCmd.Flags().StringVarP(&outputFormat, "format", "f", "", "Output format: json, yaml, table (overrides config)")
	runCmd.Flags().BoolVarP(&parallel, "parallel", "p", false, "Enable parallel execution")
	runCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Validate configuration without running evaluation")
	
	runCmd.MarkFlagRequired("config")
}

// runEvaluationCobra handles the run command with Cobra-based flags
func (app *App) runEvaluationCobra(configPath, outputPath, outputFormat string, parallel, dryRun bool) error {
	app.formatter.Header("GopherEvals Execution")

	// Start progress tracking
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	app.progressTracker.Start(ctx)
	defer app.progressTracker.Stop()

	// Phase 1: Load and validate configuration
	_ = app.progressTracker.AddProgress("config", "Loading configuration", 100)
	app.progressTracker.UpdateProgress("config", 10, "Reading configuration file")

	config, err := app.loadConfig(configPath)
	if err != nil {
		app.progressTracker.FailProgress("config", fmt.Sprintf("Failed to load config: %v", err))
		return err
	}

	app.progressTracker.UpdateProgress("config", 50, "Validating configuration")
	if err := app.validateConfiguration(config); err != nil {
		app.progressTracker.FailProgress("config", fmt.Sprintf("Configuration validation failed: %v", err))
		return err
	}

	app.progressTracker.CompleteProgress("config", "Configuration loaded successfully")

	if dryRun {
		app.formatter.Success("Configuration is valid!")
		app.progressTracker.Summary()
		return nil
	}

	// Phase 2: Initialize components
	_ = app.progressTracker.AddProgress("init", "Initializing components", 100)

	app.progressTracker.UpdateProgress("init", 20, "Initializing tracing")
	if config.Tracing.Enabled {
		if err := app.initTracing(config.Tracing); err != nil {
			app.progressTracker.FailProgress("init", fmt.Sprintf("Tracing initialization failed: %v", err))
			return err
		}
	}

	app.progressTracker.UpdateProgress("init", 40, "Creating model client")
	model, err := app.createModel(config.Model)
	if err != nil {
		app.progressTracker.FailProgress("init", fmt.Sprintf("Model creation failed: %v", err))
		return err
	}

	app.progressTracker.UpdateProgress("init", 60, "Loading dataset")
	dataset, err := datasets.LoadDataset(config.Dataset.Path)
	if err != nil {
		app.progressTracker.FailProgress("init", fmt.Sprintf("Dataset loading failed: %v", err))
		return err
	}

	app.progressTracker.UpdateProgress("init", 80, "Creating evaluators")
	evaluators, err := app.createEvaluators(config.Evaluators, model)
	if err != nil {
		app.progressTracker.FailProgress("init", fmt.Sprintf("Evaluator creation failed: %v", err))
		return err
	}

	app.progressTracker.CompleteProgress("init", fmt.Sprintf("Components initialized: %d evaluators, %d test cases", len(evaluators), len(dataset.TestCases)))

	// Phase 3: Execute evaluation
	_ = app.progressTracker.AddProgress("exec", "Executing evaluation", len(dataset.TestCases))

	runConfig := &evaluation.RunConfig{
		Verbose:      app.verbose,
		OutputFile:   app.determineOutputFile(outputPath, config),
		OutputFormat: app.determineOutputFormat(outputFormat, config),
		Parallel:     parallel,
	}

	run, err := evaluation.Execute(ctx, model, dataset, evaluators, runConfig)
	if err != nil {
		app.progressTracker.FailProgress("exec", fmt.Sprintf("Evaluation failed: %v", err))
		return err
	}

	app.progressTracker.CompleteProgress("exec", "Evaluation completed successfully")

	// Phase 4: Save results if configured
	if config.Output.File != "" && app.resultsManager != nil {
		if savedPath, err := app.resultsManager.SaveRunResult(run, config.Output.Format); err == nil {
			app.logger.Info("Results saved", map[string]interface{}{"path": savedPath})
		} else {
			app.logger.Warn("Failed to save results", map[string]interface{}{"error": err})
		}
	}

	// Phase 5: Display results
	app.displayResults(run, config)
	app.progressTracker.Summary()

	return nil
}