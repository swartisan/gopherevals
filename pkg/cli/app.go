package cli

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/swartisan/gopherevals/pkg/datasets"
	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/metrics"
	"github.com/swartisan/gopherevals/pkg/models"
	"github.com/swartisan/gopherevals/pkg/observability"
)

// App represents the main CLI application
type App struct {
	formatter       *Formatter
	helpSystem      *HelpSystem
	progressTracker *ProgressTracker
	logger          *Logger
	configManager   *ConfigManager
	configCommands  *ConfigCommands
	version         string
	verbose         bool
}

// NewApp creates a new CLI application
func NewApp(version string) *App {
	formatter := NewFormatter(os.Stdout)
	configManager := NewConfigManager(formatter)

	app := &App{
		formatter:       formatter,
		helpSystem:      NewHelpSystem(),
		progressTracker: NewProgressTracker(os.Stdout),
		logger:          NewLogger(LogLevelInfo),
		configManager:   configManager,
		version:         version,
	}

	app.configCommands = NewConfigCommands(configManager, formatter)
	app.helpSystem.SetupDefaultCommands()

	// Apply settings from config
	settings := configManager.GetSettings()
	if settings != nil {
		app.formatter.SetUseColors(settings.UseColors)
		if settings.Verbose {
			app.verbose = true
			app.logger = NewLogger(LogLevelDebug)
		}
	}

	return app
}

// Run executes the CLI application
func (app *App) Run(args []string) error {
	if len(args) < 2 {
		app.helpSystem.ShowHelp("")
		return nil
	}

	// Parse global flags
	app.parseGlobalFlags(args)

	command := args[1]
	commandArgs := args[2:]

	// Check for aliases first
	if resolvedCommand, exists := app.configManager.GetAlias(command); exists {
		// Parse the alias command and prepend to args
		aliasArgs := strings.Fields(resolvedCommand)
		newArgs := append(aliasArgs, commandArgs...)
		return app.Run(append([]string{args[0]}, newArgs...))
	}

	switch command {
	case "run", "execute", "eval":
		return app.runEvaluation(commandArgs)
	case "template", "init", "scaffold":
		return app.generateTemplate(commandArgs)
	case "list", "ls":
		return app.listComponents(commandArgs)
	case "validate", "check":
		return app.validateConfig(commandArgs)
	case "config":
		return app.configCommands.HandleConfigCommand(commandArgs)
	case "results":
		return app.handleResults(commandArgs)
	case "serve", "dashboard", "web":
		return app.serveDashboard(commandArgs)
	case "help":
		if len(commandArgs) > 0 {
			app.helpSystem.ShowHelp(commandArgs[0])
		} else {
			app.helpSystem.ShowHelp("")
		}
		return nil
	case "quickstart":
		app.helpSystem.ShowQuickStart()
		return nil
	case "troubleshoot":
		app.helpSystem.ShowTroubleshooting()
		return nil
	case "version", "-version", "--version":
		app.showVersion()
		return nil
	default:
		app.formatter.Error(fmt.Sprintf("Unknown command: %s", command))
		app.formatter.Println("Run 'gopherevals help' to see available commands.")
		return fmt.Errorf("unknown command: %s", command)
	}
}

// parseGlobalFlags parses global command-line flags
func (app *App) parseGlobalFlags(args []string) {
	for _, arg := range args {
		switch arg {
		case "-v", "--verbose":
			app.verbose = true
			app.logger = NewLogger(LogLevelDebug)
		case "--no-color":
			app.formatter.SetUseColors(false)
		}
	}
}

// runEvaluation handles the run command with enhanced progress tracking
func (app *App) runEvaluation(args []string) error {
	configPath, outputPath, outputFormat, parallel, dryRun := app.parseRunFlags(args)

	if configPath == "" {
		app.formatter.Error("Configuration file required. Use -c or --config flag.")
		return fmt.Errorf("configuration file required")
	}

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

	// Create progress callback for evaluation (would be used if RunConfig supported it)
	_ = func(current, total int, message string) {
		app.progressTracker.UpdateProgress("exec", current, message)
	}

	run, err := evaluation.Execute(ctx, model, dataset, evaluators, runConfig)
	if err != nil {
		app.progressTracker.FailProgress("exec", fmt.Sprintf("Evaluation failed: %v", err))
		return err
	}

	app.progressTracker.CompleteProgress("exec", "Evaluation completed successfully")

	// Phase 4: Display results
	app.displayResults(run, config)
	app.progressTracker.Summary()

	return nil
}

// parseRunFlags parses flags for the run command
func (app *App) parseRunFlags(args []string) (configPath, outputPath, outputFormat string, parallel, dryRun bool) {
	for i, arg := range args {
		switch arg {
		case "-c", "--config":
			if i+1 < len(args) {
				configPath = args[i+1]
			}
		case "-o", "--output":
			if i+1 < len(args) {
				outputPath = args[i+1]
			}
		case "-f", "--format":
			if i+1 < len(args) {
				outputFormat = args[i+1]
			}
		case "-p", "--parallel":
			parallel = true
		case "--dry-run":
			dryRun = true
		}
	}
	return
}

// loadConfig loads and parses configuration with enhanced error reporting
func (app *App) loadConfig(path string) (*evaluation.Config, error) {
	if app.verbose {
		app.logger.Debug("Loading configuration file", map[string]interface{}{
			"path": path,
		})
	}

	// Resolve config path (could be profile, recent config, etc.)
	resolvedPath, err := app.configManager.ResolveConfigPath(path)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve config path '%s': %w", path, err)
	}

	data, err := os.ReadFile(resolvedPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file '%s': %w", resolvedPath, err)
	}

	var config evaluation.Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file '%s': %w", resolvedPath, err)
	}

	// Add to recent configs
	app.configManager.AddRecentConfig(resolvedPath)

	// Apply profile defaults if no explicit config is set
	currentProfile, _ := app.configManager.GetProfile("")
	if currentProfile != nil {
		app.applyProfileDefaults(&config, currentProfile)
	}

	// Set defaults
	if config.Output.Format == "" {
		config.Output.Format = "json"
	}
	if config.Tracing.ServiceName == "" {
		config.Tracing.ServiceName = "gopherevals"
	}
	if config.Tracing.ExporterType == "" {
		config.Tracing.ExporterType = "otlp"
	}

	return &config, nil
}

// validateConfiguration performs detailed configuration validation
func (app *App) validateConfiguration(config *evaluation.Config) error {
	var errors []string

	// Validate model configuration
	if config.Model.Provider == "" {
		errors = append(errors, "model.provider is required")
	}

	// Validate dataset configuration
	if config.Dataset.Path == "" {
		errors = append(errors, "dataset.path is required")
	} else if _, err := os.Stat(config.Dataset.Path); os.IsNotExist(err) {
		errors = append(errors, fmt.Sprintf("dataset file not found: %s", config.Dataset.Path))
	}

	// Validate evaluators
	if len(config.Evaluators) == 0 {
		errors = append(errors, "at least one evaluator is required")
	}

	// Validate output configuration
	validFormats := []string{"json", "yaml", "table"}
	if config.Output.Format != "" {
		found := false
		for _, format := range validFormats {
			if config.Output.Format == format {
				found = true
				break
			}
		}
		if !found {
			errors = append(errors, fmt.Sprintf("invalid output format: %s (valid: %s)", config.Output.Format, strings.Join(validFormats, ", ")))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("configuration validation failed:\n  - %s", strings.Join(errors, "\n  - "))
	}

	return nil
}

// generateTemplate generates configuration templates
func (app *App) generateTemplate(args []string) error {
	templateType := "basic"
	if len(args) > 0 {
		templateType = args[0]
	}

	// Output template directly without headers for piping to files
	template := app.getTemplate(templateType)
	fmt.Print(template)

	return nil
}

// getTemplate returns configuration templates
func (app *App) getTemplate(templateType string) string {
	switch strings.ToLower(templateType) {
	case "openai":
		return `# OpenAI Configuration Template
model:
  provider: openai
  name: gpt-4
  config:
    api_key: ${OPENAI_API_KEY}
    temperature: 0.7
    max_tokens: 2000

dataset:
  path: dataset.jsonl

evaluators:
  - name: faithfulness
  - name: answer_relevancy
  - name: toxicity

output:
  format: json
  file: results.json
  console: true

tracing:
  enabled: false
  service_name: gopherevals
  endpoint: http://localhost:4317
  exporter_type: otlp`

	case "bedrock":
		return `# AWS Bedrock Configuration Template
model:
  provider: bedrock
  name: amazon.titan-text-express-v1
  config:
    region: us-east-1

dataset:
  path: dataset.jsonl

evaluators:
  - name: faithfulness
  - name: answer_relevancy
  - name: coherence

output:
  format: json
  file: results.json
  console: true

tracing:
  enabled: false`

	case "full", "complete":
		return `# Complete Configuration Template
model:
  provider: openai  # openai, anthropic, bedrock, etc.
  name: gpt-4
  config:
    api_key: ${OPENAI_API_KEY}
    temperature: 0.7
    max_tokens: 2000
    timeout: 30s

dataset:
  path: dataset.jsonl
  format: jsonl  # jsonl, json, csv

evaluators:
  # Basic evaluators
  - name: json_validity
  - name: exact_match
    config:
      ignore_case: true
      trim_space: true
  
  # LLM-as-judge evaluators
  - name: faithfulness
  - name: answer_relevancy
  - name: toxicity
  - name: coherence
  - name: bias
  
  # Custom evaluator
  - name: regex_match
    config:
      pattern: "^[A-Z][a-z]+$"

output:
  format: json  # json, yaml, table
  file: results.json
  console: true

tracing:
  enabled: true
  service_name: gopherevals
  endpoint: http://localhost:4317
  exporter_type: otlp  # otlp, otlp-http

analytics:
  enabled: true
  dashboard_port: 8080
  export_metrics: true`

	default:
		return `# Basic Configuration Template
model:
  provider: openai
  name: gpt-3.5-turbo
  config:
    api_key: your-api-key-here

dataset:
  path: examples/shared-data/general-qa.jsonl

evaluators:
  - name: faithfulness
  - name: answer_relevancy

output:
  format: json
  file: results.json
  console: true`
	}
}

// listComponents lists available framework components
func (app *App) listComponents(args []string) error {
	componentType := "all"
	if len(args) > 0 {
		componentType = args[0]
	}

	app.formatter.Header("Available Components")

	switch strings.ToLower(componentType) {
	case "evaluators", "evaluator":
		app.listEvaluators()
	case "providers", "provider":
		app.listProviders()
	case "formats", "format":
		app.listFormats()
	case "all":
		app.listEvaluators()
		app.listProviders()
		app.listFormats()
	default:
		app.formatter.Error(fmt.Sprintf("Unknown component type: %s", componentType))
		app.formatter.Println("Available types: evaluators, providers, formats")
	}

	return nil
}

// listEvaluators lists available evaluators
func (app *App) listEvaluators() {
	app.formatter.Subheader("Available Evaluators")

	evaluators := [][]string{
		{"faithfulness", "LLM-as-judge", "Measures factual consistency with context"},
		{"answer_relevancy", "LLM-as-judge", "Evaluates relevance of response to question"},
		{"toxicity", "LLM-as-judge", "Detects toxic or harmful content"},
		{"coherence", "LLM-as-judge", "Assesses logical flow and coherence"},
		{"bias", "LLM-as-judge", "Identifies potential bias in responses"},
		{"json_validity", "Rule-based", "Validates JSON format"},
		{"exact_match", "Rule-based", "Exact string matching with options"},
		{"regex_match", "Rule-based", "Regular expression pattern matching"},
		{"contains", "Rule-based", "Checks for required/banned content"},
		{"length", "Rule-based", "Validates response length constraints"},
	}

	app.formatter.Table(
		[]string{"Name", "Type", "Description"},
		evaluators,
	)
}

// listProviders lists supported model providers
func (app *App) listProviders() {
	app.formatter.Subheader("Supported Model Providers")

	providers := [][]string{
		{"openai", "OpenAI API", "GPT models (GPT-4, GPT-3.5, etc.)"},
		{"gemini", "Google Gemini API", "Gemini models"},
		{"bedrock", "AWS Bedrock", "Various models via AWS"},
		{"cohere", "Cohere API", "Command and Generate models"},
		{"huggingface", "Hugging Face", "Open source models"},
	}

	app.formatter.Table(
		[]string{"Provider", "Service", "Description"},
		providers,
	)
}

// listFormats lists supported output formats
func (app *App) listFormats() {
	app.formatter.Subheader("Supported Output Formats")

	formats := [][]string{
		{"json", "JSON format", "Structured data, machine readable"},
		{"yaml", "YAML format", "Human readable, good for configs"},
		{"table", "Table format", "Console-friendly tabular output"},
	}

	app.formatter.Table(
		[]string{"Format", "Name", "Description"},
		formats,
	)
}

// validateConfig validates a configuration file
func (app *App) validateConfig(args []string) error {
	configPath := ""
	strict := false

	for i, arg := range args {
		switch arg {
		case "-c", "--config":
			if i+1 < len(args) {
				configPath = args[i+1]
			}
		case "--strict":
			strict = true
		}
	}

	if configPath == "" {
		app.formatter.Error("Configuration file required. Use -c or --config flag.")
		return fmt.Errorf("configuration file required")
	}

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

// Helper methods for cleaner code organization

func (app *App) initTracing(config evaluation.TracingConfig) error {
	return observability.InitTracerWithExporter(
		config.ServiceName,
		config.Endpoint,
		config.ExporterType,
	)
}

func (app *App) createModel(config evaluation.ModelConfig) (evaluation.Model, error) {
	// Handle mock provider
	if strings.EqualFold(config.Provider, "mock") {
		return &MockModel{name: config.Name}, nil
	}

	factory := models.NewModelFactory()
	clientConfig := make(map[string]any)
	for k, v := range config.Config {
		clientConfig[k] = v
	}

	if config.Name != "" && clientConfig["model"] == nil {
		clientConfig["model"] = config.Name
	}

	// Set environment variable defaults
	provider := strings.ToLower(config.Provider)
	switch provider {
	case "openai":
		if clientConfig["api_key"] == nil {
			if envKey := os.Getenv("OPENAI_API_KEY"); envKey != "" {
				clientConfig["api_key"] = envKey
			}
		}
	case "anthropic":
		if clientConfig["api_key"] == nil {
			if envKey := os.Getenv("ANTHROPIC_API_KEY"); envKey != "" {
				clientConfig["api_key"] = envKey
			}
		}
	}

	return factory.CreateClient(provider, clientConfig)
}

func (app *App) createEvaluators(configs []evaluation.EvaluatorConfig, model evaluation.Model) ([]evaluation.Evaluator, error) {
	evaluators := make([]evaluation.Evaluator, 0, len(configs))

	for _, cfg := range configs {
		evaluator, err := app.createEvaluator(cfg, model)
		if err != nil {
			return nil, fmt.Errorf("failed to create evaluator %s: %w", cfg.Name, err)
		}
		evaluators = append(evaluators, evaluator)
	}

	return evaluators, nil
}

func (app *App) createEvaluator(config evaluation.EvaluatorConfig, model evaluation.Model) (evaluation.Evaluator, error) {
	switch strings.ToLower(config.Name) {
	case "jsonvalidity", "json_validity":
		return metrics.NewJSONValidityEvaluator(), nil
	case "exactmatch", "exact_match":
		ignoreCase, _ := config.Config["ignore_case"].(bool)
		trimSpace, _ := config.Config["trim_space"].(bool)
		return metrics.NewExactMatchEvaluator(ignoreCase, trimSpace), nil
	case "faithfulness":
		return metrics.NewFaithfulnessEvaluator(model), nil
	case "answerrelevancy", "answer_relevancy":
		return metrics.NewAnswerRelevancyEvaluator(model), nil
	case "toxicity":
		return metrics.NewToxicityEvaluator(model), nil
	case "coherence":
		return metrics.NewCoherenceEvaluator(model), nil
	case "bias":
		return metrics.NewBiasEvaluator(model), nil
	default:
		return nil, fmt.Errorf("unknown evaluator: %s", config.Name)
	}
}

func (app *App) determineOutputFile(outputPath string, config *evaluation.Config) string {
	if outputPath != "" {
		return outputPath
	}
	return config.Output.File
}

func (app *App) determineOutputFormat(outputFormat string, config *evaluation.Config) string {
	if outputFormat != "" {
		return outputFormat
	}
	return config.Output.Format
}

func (app *App) displayResults(run *evaluation.Run, config *evaluation.Config) {
	app.formatter.Header("Evaluation Results")

	// Summary information
	duration := run.EndTime.Sub(run.StartTime)
	app.formatter.KeyValue("Run ID", run.ID)
	app.formatter.KeyValue("Dataset", run.DatasetName)
	app.formatter.KeyValue("Model", run.ModelName)
	app.formatter.KeyValue("Duration", app.formatter.Duration(duration))
	app.formatter.KeyValue("Test Cases", strconv.Itoa(run.Summary.TotalTestCases))

	app.formatter.Println("")

	// Results summary
	passRate := float64(run.Summary.PassedTestCases) / float64(run.Summary.TotalTestCases) * 100
	app.formatter.Subheader("Summary")
	app.formatter.Success(fmt.Sprintf("Passed: %d", run.Summary.PassedTestCases))
	app.formatter.Error(fmt.Sprintf("Failed: %d", run.Summary.FailedTestCases))
	app.formatter.Info(fmt.Sprintf("Pass Rate: %.2f%%", passRate))

	// Average scores
	if len(run.Summary.AverageScores) > 0 {
		app.formatter.Subheader("Average Scores")
		for evaluator, score := range run.Summary.AverageScores {
			app.formatter.KeyValue(evaluator, fmt.Sprintf("%.3f", score))
		}
	}

	// Show detailed results if verbose
	if app.verbose && len(run.Results) > 0 {
		app.formatter.Subheader("Detailed Results (first 5)")
		maxShow := 5
		if len(run.Results) < maxShow {
			maxShow = len(run.Results)
		}

		for i := 0; i < maxShow; i++ {
			result := run.Results[i]
			app.formatter.Println("")
			app.formatter.Printf("Test Case %d (%s):\n", i+1, result.TestCaseID)
			app.formatter.Indent()
			app.formatter.Printf("Input: %s\n", app.truncate(result.Input, 100))
			app.formatter.Printf("Output: %s\n", app.truncate(result.Output, 100))

			for evaluator, score := range result.EvaluatorScores {
				status := "PASS"
				if !score.Passed {
					status = "FAIL"
				}
				app.formatter.Printf("%s: %.3f [%s]\n", evaluator, score.Score, status)
			}
			app.formatter.Outdent()
		}

		if len(run.Results) > maxShow {
			app.formatter.Info(fmt.Sprintf("... and %d more results", len(run.Results)-maxShow))
		}
	}

	// Output file information
	if config.Output.File != "" {
		app.formatter.Println("")
		app.formatter.Info(fmt.Sprintf("Full results saved to: %s", config.Output.File))
	}
}

func (app *App) truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

func (app *App) showVersion() {
	app.formatter.Title(fmt.Sprintf("GopherEvals v%s", app.version))
	app.formatter.Println("Advanced LLM/Agent Evaluation Framework")

	info := []string{
		fmt.Sprintf("Version: %s", app.version),
		fmt.Sprintf("Go Version: %s", "1.24+"),
		fmt.Sprintf("Platform: %s", "cross-platform"),
		"License: MIT",
		"Repository: https://github.com/swartisan/gopherevals",
	}

	for _, line := range info {
		app.formatter.Println(line)
	}
}

// handleResults handles the results subcommand
func (app *App) handleResults(args []string) error {
	if len(args) == 0 {
		app.formatter.Error("Results subcommand required")
		app.formatter.Println("Available: show, compare, list")
		return fmt.Errorf("subcommand required")
	}

	subcommand := args[0]
	subArgs := args[1:]

	switch subcommand {
	case "show":
		return app.showResults(subArgs)
	case "compare":
		return app.compareResults(subArgs)
	case "list":
		return app.listResults(subArgs)
	default:
		app.formatter.Error(fmt.Sprintf("Unknown results subcommand: %s", subcommand))
		return fmt.Errorf("unknown subcommand: %s", subcommand)
	}
}

func (app *App) showResults(args []string) error {
	app.formatter.Info("Results display functionality coming soon!")
	return nil
}

func (app *App) compareResults(args []string) error {
	app.formatter.Info("Results comparison functionality coming soon!")
	return nil
}

func (app *App) listResults(args []string) error {
	app.formatter.Info("Results listing functionality coming soon!")
	return nil
}

func (app *App) serveDashboard(args []string) error {
	app.formatter.Info("Analytics dashboard functionality coming soon!")
	return nil
}

// applyProfileDefaults applies profile defaults to configuration
func (app *App) applyProfileDefaults(config *evaluation.Config, profile *Profile) {
	// Apply model defaults if not set
	if config.Model.Provider == "" && profile.ModelDefaults != nil {
		if profile.ModelDefaults.Provider != "" {
			config.Model.Provider = profile.ModelDefaults.Provider
		}
		if profile.ModelDefaults.Name != "" {
			config.Model.Name = profile.ModelDefaults.Name
		}
		if config.Model.Config == nil && profile.ModelDefaults.Config != nil {
			config.Model.Config = profile.ModelDefaults.Config
		}
	}

	// Apply output defaults if not set
	if config.Output.Format == "" && profile.OutputDefaults != nil {
		if profile.OutputDefaults.Format != "" {
			config.Output.Format = profile.OutputDefaults.Format
		}
		if profile.OutputDefaults.FilePath != "" && config.Output.File == "" {
			config.Output.File = profile.OutputDefaults.FilePath
		}
	}

	// Apply tracing defaults if not set
	if !config.Tracing.Enabled && profile.TracingDefaults != nil {
		config.Tracing.Enabled = profile.TracingDefaults.Enabled
		if profile.TracingDefaults.ServiceName != "" {
			config.Tracing.ServiceName = profile.TracingDefaults.ServiceName
		}
		if profile.TracingDefaults.Endpoint != "" {
			config.Tracing.Endpoint = profile.TracingDefaults.Endpoint
		}
		if profile.TracingDefaults.ExporterType != "" {
			config.Tracing.ExporterType = profile.TracingDefaults.ExporterType
		}
	}

	// Apply profile variables
	if config.Variables == nil {
		config.Variables = make(map[string]string)
	}
	for key, value := range profile.Variables {
		if _, exists := config.Variables[key]; !exists {
			config.Variables[key] = value
		}
	}
}

// MockModel for testing and examples
type MockModel struct {
	name string
}

func (m *MockModel) Generate(ctx context.Context, prompt string) (string, error) {
	return fmt.Sprintf("Mock response for: %s", prompt), nil
}

func (m *MockModel) GenerateWithMessages(ctx context.Context, messages []evaluation.Message) (string, error) {
	response, err := m.Generate(ctx, "message conversation")
	return response, err
}

func (m *MockModel) GetModelName() string {
	return m.name
}
