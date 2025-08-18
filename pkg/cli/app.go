package cli

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/metrics"
	"github.com/swartisan/gopherevals/pkg/models"
	"github.com/swartisan/gopherevals/pkg/observability"
	"github.com/swartisan/gopherevals/pkg/results"
)

// App represents the main CLI application
type App struct {
	formatter       *Formatter
	helpSystem      *HelpSystem
	progressTracker *ProgressTracker
	logger          *Logger
	configManager   *ConfigManager
	configCommands  *ConfigCommands
	resultsManager  *results.Manager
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

	// Initialize results manager
	resultsManager, err := results.NewManager()
	if err != nil {
		// Non-fatal, just log warning
		fmt.Fprintf(os.Stderr, "Warning: failed to initialize results manager: %v\n", err)
	}
	app.resultsManager = resultsManager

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

// Legacy Run method - kept for backward compatibility if needed
// The CLI now uses Cobra commands instead of this manual parsing
func (app *App) Run(args []string) error {
	// This method is deprecated in favor of Cobra commands
	// If someone calls it directly, show help
	app.helpSystem.ShowHelp("")
	return nil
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

// listEvaluators lists available evaluators
func (app *App) listEvaluators() {
	app.formatter.Subheader("Available Evaluators")

	// Get evaluators from registry
	registry := metrics.GetGlobalRegistry()
	evaluatorInfos := registry.List()

	if len(evaluatorInfos) == 0 {
		app.formatter.Info("No evaluators registered")
		return
	}

	// Convert to table format
	tableData := make([][]string, 0, len(evaluatorInfos))
	for _, info := range evaluatorInfos {
		llmRequired := "No"
		if info.RequiresLLM {
			llmRequired = "Yes"
		}
		
		configStr := ""
		if len(info.ConfigKeys) > 0 {
			configStr = strings.Join(info.ConfigKeys, ", ")
		}
		
		tableData = append(tableData, []string{
			info.Name,
			info.Type,
			info.Category,
			llmRequired,
			configStr,
			info.Description,
		})
	}

	app.formatter.Table(
		[]string{"Name", "Type", "Category", "Requires LLM", "Config Keys", "Description"},
		tableData,
	)

	// Show category breakdown
	app.formatter.Printf("\nCategories: %s\n", strings.Join(registry.GetAvailableCategories(), ", "))
	app.formatter.Printf("Types: %s\n", strings.Join(registry.GetAvailableTypes(), ", "))
}

// listProviders lists supported model providers
func (app *App) listProviders() {
	app.formatter.Subheader("Supported Model Providers")

	// Get providers from factory
	factory := models.NewModelFactory()
	providerInfos := factory.GetProviderInfo()

	if len(providerInfos) == 0 {
		app.formatter.Info("No providers available")
		return
	}

	// Convert to table format
	tableData := make([][]string, 0, len(providerInfos))
	for _, info := range providerInfos {
		requiredStr := strings.Join(info.Required, ", ")
		modelsStr := ""
		if len(info.Models) > 0 {
			if len(info.Models) > 3 {
				modelsStr = strings.Join(info.Models[:3], ", ") + "..."
			} else {
				modelsStr = strings.Join(info.Models, ", ")
			}
		}
		
		tableData = append(tableData, []string{
			info.Name,
			info.Type,
			info.Description,
			requiredStr,
			modelsStr,
		})
	}

	app.formatter.Table(
		[]string{"Provider", "Type", "Description", "Required", "Example Models"},
		tableData,
	)

	// Show breakdown by type
	cloudCount := 0
	localCount := 0
	for _, info := range providerInfos {
		if info.Type == "cloud" {
			cloudCount++
		} else {
			localCount++
		}
	}
	
	app.formatter.Printf("\nProviders: %d cloud, %d local\n", cloudCount, localCount)
}

// listEvaluatorsFiltered lists evaluators filtered by type or category
func (app *App) listEvaluatorsFiltered(filter, filterType string) {
	registry := metrics.GetGlobalRegistry()
	var evaluatorInfos []metrics.EvaluatorInfo
	
	if filterType == "type" {
		app.formatter.Subheader(fmt.Sprintf("Evaluators (Type: %s)", filter))
		evaluatorInfos = registry.ListByType(filter)
	} else {
		app.formatter.Subheader(fmt.Sprintf("Evaluators (Category: %s)", filter))
		evaluatorInfos = registry.ListByCategory(filter)
	}

	if len(evaluatorInfos) == 0 {
		app.formatter.Info(fmt.Sprintf("No evaluators found with %s: %s", filterType, filter))
		return
	}

	// Convert to table format (same as listEvaluators)
	tableData := make([][]string, 0, len(evaluatorInfos))
	for _, info := range evaluatorInfos {
		llmRequired := "No"
		if info.RequiresLLM {
			llmRequired = "Yes"
		}
		
		configStr := ""
		if len(info.ConfigKeys) > 0 {
			configStr = strings.Join(info.ConfigKeys, ", ")
		}
		
		tableData = append(tableData, []string{
			info.Name,
			info.Type,
			info.Category,
			llmRequired,
			configStr,
			info.Description,
		})
	}

	app.formatter.Table(
		[]string{"Name", "Type", "Category", "Requires LLM", "Config Keys", "Description"},
		tableData,
	)

	app.formatter.Printf("\nShowing %d evaluators\n", len(evaluatorInfos))
}

// listProvidersFiltered lists providers filtered by type
func (app *App) listProvidersFiltered(filter string) {
	app.formatter.Subheader(fmt.Sprintf("Model Providers (Type: %s)", filter))

	factory := models.NewModelFactory()
	allProviders := factory.GetProviderInfo()
	
	var filteredProviders []models.ProviderInfo
	for _, info := range allProviders {
		if info.Type == filter {
			filteredProviders = append(filteredProviders, info)
		}
	}

	if len(filteredProviders) == 0 {
		app.formatter.Info(fmt.Sprintf("No providers found with type: %s", filter))
		return
	}

	// Convert to table format (same as listProviders)
	tableData := make([][]string, 0, len(filteredProviders))
	for _, info := range filteredProviders {
		requiredStr := strings.Join(info.Required, ", ")
		modelsStr := ""
		if len(info.Models) > 0 {
			if len(info.Models) > 3 {
				modelsStr = strings.Join(info.Models[:3], ", ") + "..."
			} else {
				modelsStr = strings.Join(info.Models, ", ")
			}
		}
		
		tableData = append(tableData, []string{
			info.Name,
			info.Type,
			info.Description,
			requiredStr,
			modelsStr,
		})
	}

	app.formatter.Table(
		[]string{"Provider", "Type", "Description", "Required", "Example Models"},
		tableData,
	)

	app.formatter.Printf("\nShowing %d providers\n", len(filteredProviders))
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

// Helper methods for core functionality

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
	// Use the global registry to create evaluators
	registry := metrics.GetGlobalRegistry()
	
	// Normalize evaluator name for backwards compatibility
	name := app.normalizeEvaluatorName(config.Name)
	
	return registry.Create(name, config.Config, model)
}

// normalizeEvaluatorName converts any legacy evaluator name to standardized snake_case
func (app *App) normalizeEvaluatorName(name string) string {
	// Convert to lowercase for case-insensitive matching
	normalized := strings.ToLower(strings.TrimSpace(name))
	
	// Comprehensive mapping of legacy names to standardized snake_case names
	nameMap := map[string]string{
		// Rule-based evaluators
		"jsonvalidity":   "json_validity",
		"json_validity":  "json_validity",
		"exactmatch":     "exact_match", 
		"exact_match":    "exact_match",
		"executiontime":  "execution_time",
		"execution_time": "execution_time",
		"regexmatch":     "regex_match",
		"regex_match":    "regex_match",
		"contains":       "contains",
		"length":         "length",
		
		// LLM-as-judge evaluators
		"faithfulness":     "faithfulness",
		"answerrelevancy":  "answer_relevancy",
		"answer_relevancy": "answer_relevancy",
		"toxicity":         "toxicity",
		"coherence":        "coherence", 
		"bias":             "bias",
		
		// RAG-specific evaluators
		"contextprecision":   "context_precision",
		"context_precision":  "context_precision",
		"contextrecall":      "context_recall",
		"context_recall":     "context_recall",
		"contextutilization": "context_utilization",
		"context_utilization": "context_utilization",
		"groundedness":       "groundedness",
		"retrievalrelevancy": "retrieval_relevancy",
		"retrieval_relevancy": "retrieval_relevancy",
		"semanticsimilarity": "semantic_similarity",
		"semantic_similarity": "semantic_similarity",
		
		// Agent evaluators
		"trajectorymatch":     "trajectory_match",
		"trajectory_match":    "trajectory_match",
		"toolusageaccuracy":   "tool_usage_accuracy",
		"tool_usage_accuracy": "tool_usage_accuracy",
		"taskcompletion":      "task_completion",
		"task_completion":     "task_completion",
		"reasoningquality":    "reasoning_quality",
		"reasoning_quality":   "reasoning_quality",
		"planexecution":       "plan_execution",
		"plan_execution":      "plan_execution",
		
		// Domain-specific evaluators
		"codegeneration":     "code_generation",
		"code_generation":    "code_generation",
		"summarization":      "summarization",
		"questionanswering":  "question_answering",
		"question_answering": "question_answering",
		"mathreasoning":      "math_reasoning",
		"math_reasoning":     "math_reasoning",
		"translation":        "translation",
		"creativewriting":    "creative_writing",
		"creative_writing":   "creative_writing",
	}
	
	// Check if we have a direct mapping
	if standardName, exists := nameMap[normalized]; exists {
		return standardName
	}
	
	// If no direct mapping found, return the lowercase name
	// This allows for new evaluators to work without explicit mapping
	return normalized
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