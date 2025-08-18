package cli

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

func TestNewApp(t *testing.T) {
	app := NewApp("test-version")
	assert.NotNil(t, app)
	assert.Equal(t, "test-version", app.version)
	assert.NotNil(t, app.formatter)
	assert.NotNil(t, app.helpSystem)
	assert.NotNil(t, app.progressTracker)
	assert.NotNil(t, app.logger)
	assert.NotNil(t, app.configManager)
	assert.NotNil(t, app.configCommands)
	// resultsManager might be nil if initialization fails (non-fatal)
}

func TestApp_Run_LegacyCompatibility(t *testing.T) {
	app := NewApp("test-version")
	
	// The legacy Run method should just show help now
	err := app.Run([]string{"gopherevals"})
	assert.NoError(t, err) // Should not error, just show help
}

func TestApp_loadConfig(t *testing.T) {
	app := NewApp("test-version")
	
	// Create a temporary config file
	tmpDir, err := os.MkdirTemp("", "gopherevals-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	configPath := filepath.Join(tmpDir, "test-config.yaml")
	configContent := `
model:
  provider: openai
  name: gpt-3.5-turbo
  config:
    api_key: test-key

dataset:
  path: test-dataset.jsonl

evaluators:
  - name: json_validity
  - name: exact_match

output:
  format: json
  console: true
`
	err = os.WriteFile(configPath, []byte(configContent), 0644)
	require.NoError(t, err)

	// Test loading valid config
	config, err := app.loadConfig(configPath)
	require.NoError(t, err)
	assert.NotNil(t, config)
	assert.Equal(t, "openai", config.Model.Provider)
	assert.Equal(t, "gpt-3.5-turbo", config.Model.Name)
	assert.Equal(t, "test-dataset.jsonl", config.Dataset.Path)
	assert.Len(t, config.Evaluators, 2)
	assert.Equal(t, "json", config.Output.Format)

	// Test loading non-existent config
	_, err = app.loadConfig("non-existent.yaml")
	assert.Error(t, err)

	// Test loading invalid YAML
	invalidConfigPath := filepath.Join(tmpDir, "invalid-config.yaml")
	err = os.WriteFile(invalidConfigPath, []byte("invalid: yaml: content: ["), 0644)
	require.NoError(t, err)

	_, err = app.loadConfig(invalidConfigPath)
	assert.Error(t, err)
}

func TestApp_validateConfiguration(t *testing.T) {
	app := NewApp("test-version")

	// Test valid configuration
	validConfig := &evaluation.Config{
		Model: evaluation.ModelConfig{
			Provider: "openai",
			Name:     "gpt-3.5-turbo",
		},
		Dataset: evaluation.DatasetConfig{
			Path: "test-dataset.jsonl",
		},
		Evaluators: []evaluation.EvaluatorConfig{
			{Name: "json_validity"},
		},
		Output: evaluation.OutputConfig{
			Format: "json",
		},
	}

	// Create a temporary dataset file
	tmpDir, err := os.MkdirTemp("", "gopherevals-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	datasetPath := filepath.Join(tmpDir, "test-dataset.jsonl")
	err = os.WriteFile(datasetPath, []byte(`{"input": "test", "output": "test"}`), 0644)
	require.NoError(t, err)
	validConfig.Dataset.Path = datasetPath

	err = app.validateConfiguration(validConfig)
	assert.NoError(t, err)

	// Test missing provider
	invalidConfig := *validConfig
	invalidConfig.Model.Provider = ""
	err = app.validateConfiguration(&invalidConfig)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "model.provider is required")

	// Test missing dataset path
	invalidConfig = *validConfig
	invalidConfig.Dataset.Path = ""
	err = app.validateConfiguration(&invalidConfig)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "dataset.path is required")

	// Test non-existent dataset file
	invalidConfig = *validConfig
	invalidConfig.Dataset.Path = "non-existent.jsonl"
	err = app.validateConfiguration(&invalidConfig)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "dataset file not found")

	// Test no evaluators
	invalidConfig = *validConfig
	invalidConfig.Evaluators = []evaluation.EvaluatorConfig{}
	err = app.validateConfiguration(&invalidConfig)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "at least one evaluator is required")

	// Test invalid output format
	invalidConfig = *validConfig
	invalidConfig.Output.Format = "invalid"
	err = app.validateConfiguration(&invalidConfig)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid output format")
}

func TestApp_getTemplate(t *testing.T) {
	app := NewApp("test-version")

	// Test basic template
	template := app.getTemplate("basic")
	assert.Contains(t, template, "provider: openai")
	assert.Contains(t, template, "gpt-3.5-turbo")
	assert.Contains(t, template, "faithfulness")
	assert.Contains(t, template, "answer_relevancy")

	// Test OpenAI template
	template = app.getTemplate("openai")
	assert.Contains(t, template, "provider: openai")
	assert.Contains(t, template, "gpt-4")
	assert.Contains(t, template, "${OPENAI_API_KEY}")
	assert.Contains(t, template, "toxicity")

	// Test Bedrock template
	template = app.getTemplate("bedrock")
	assert.Contains(t, template, "provider: bedrock")
	assert.Contains(t, template, "amazon.titan-text-express-v1")
	assert.Contains(t, template, "region: us-east-1")

	// Test full template
	template = app.getTemplate("full")
	assert.Contains(t, template, "json_validity")
	assert.Contains(t, template, "exact_match")
	assert.Contains(t, template, "analytics:")
	assert.Contains(t, template, "enabled: true")

	// Test unknown template (should return basic)
	template = app.getTemplate("unknown")
	assert.Contains(t, template, "provider: openai")
	assert.Contains(t, template, "gpt-3.5-turbo")
}

func TestApp_normalizeEvaluatorName(t *testing.T) {
	app := NewApp("test-version")

	// Test PascalCase to snake_case conversion
	assert.Equal(t, "json_validity", app.normalizeEvaluatorName("JSONValidity"))
	assert.Equal(t, "exact_match", app.normalizeEvaluatorName("ExactMatch"))
	assert.Equal(t, "answer_relevancy", app.normalizeEvaluatorName("AnswerRelevancy"))
	assert.Equal(t, "context_precision", app.normalizeEvaluatorName("ContextPrecision"))

	// Test already normalized names
	assert.Equal(t, "json_validity", app.normalizeEvaluatorName("json_validity"))
	assert.Equal(t, "exact_match", app.normalizeEvaluatorName("exact_match"))

	// Test case insensitive matching
	assert.Equal(t, "json_validity", app.normalizeEvaluatorName("jsonvalidity"))
	assert.Equal(t, "exact_match", app.normalizeEvaluatorName("exactmatch"))

	// Test unknown evaluator name (should return lowercase)
	assert.Equal(t, "unknown_evaluator", app.normalizeEvaluatorName("unknown_evaluator"))
	assert.Equal(t, "newevaluator", app.normalizeEvaluatorName("NewEvaluator"))
}

func TestApp_createModel(t *testing.T) {
	app := NewApp("test-version")

	// Test mock provider
	config := evaluation.ModelConfig{
		Provider: "mock",
		Name:     "test-model",
	}

	model, err := app.createModel(config)
	require.NoError(t, err)
	assert.NotNil(t, model)
	assert.Equal(t, "test-model", model.GetModelName())

	// Test mock model functionality
	ctx := context.Background()
	response, err := model.Generate(ctx, "test prompt")
	require.NoError(t, err)
	assert.Contains(t, response, "Mock response for: test prompt")

	// Test with environment variable defaults
	os.Setenv("OPENAI_API_KEY", "test-key")
	defer os.Unsetenv("OPENAI_API_KEY")

	config = evaluation.ModelConfig{
		Provider: "openai",
		Name:     "gpt-3.5-turbo",
		Config:   map[string]interface{}{},
	}

	// This might fail if openai factory isn't available, which is ok for testing
	_, err = app.createModel(config)
	// Don't assert on error since we might not have all providers available in test
}

func TestApp_determineOutputFile(t *testing.T) {
	app := NewApp("test-version")

	config := &evaluation.Config{
		Output: evaluation.OutputConfig{
			File: "config-output.json",
		},
	}

	// Test with explicit output path (should override config)
	result := app.determineOutputFile("explicit-output.json", config)
	assert.Equal(t, "explicit-output.json", result)

	// Test with empty output path (should use config)
	result = app.determineOutputFile("", config)
	assert.Equal(t, "config-output.json", result)
}

func TestApp_determineOutputFormat(t *testing.T) {
	app := NewApp("test-version")

	config := &evaluation.Config{
		Output: evaluation.OutputConfig{
			Format: "yaml",
		},
	}

	// Test with explicit format (should override config)
	result := app.determineOutputFormat("json", config)
	assert.Equal(t, "json", result)

	// Test with empty format (should use config)
	result = app.determineOutputFormat("", config)
	assert.Equal(t, "yaml", result)
}

func TestApp_showVersion(t *testing.T) {
	app := NewApp("1.2.3")

	// This should not panic or error
	app.showVersion()
}

func TestApp_truncate(t *testing.T) {
	app := NewApp("test-version")

	// Test string shorter than max length
	result := app.truncate("short", 10)
	assert.Equal(t, "short", result)

	// Test string longer than max length
	result = app.truncate("this is a very long string", 10)
	assert.Equal(t, "this is a ...", result)

	// Test string exactly max length
	result = app.truncate("exactly10c", 10)
	assert.Equal(t, "exactly10c", result)
}

func TestMockModel(t *testing.T) {
	model := &MockModel{name: "test-mock"}

	assert.Equal(t, "test-mock", model.GetModelName())

	ctx := context.Background()
	response, err := model.Generate(ctx, "test prompt")
	require.NoError(t, err)
	assert.Equal(t, "Mock response for: test prompt", response)

	messages := []evaluation.Message{
		{Role: "user", Content: "Hello"},
	}
	response, err = model.GenerateWithMessages(ctx, messages)
	require.NoError(t, err)
	assert.Equal(t, "Mock response for: message conversation", response)
}

func TestApp_displayResults(t *testing.T) {
	app := NewApp("test-version")

	// Create a test run with results
	run := &evaluation.Run{
		ID:          "test-run-123",
		ModelName:   "test-model",
		DatasetName: "test-dataset",
		StartTime:   time.Now().Add(-time.Hour),
		EndTime:     time.Now(),
		Summary: evaluation.Summary{
			TotalTestCases:  10,
			PassedTestCases: 8,
			FailedTestCases: 2,
			AverageScores: map[string]float64{
				"accuracy":  0.8,
				"precision": 0.85,
			},
		},
		Results: []evaluation.TestResult{
			{
				TestCaseID:      "test-1",
				Input:          "What is 2+2?",
				Output:         "4",
				ExpectedOutput: "4",
				EvaluatorScores: map[string]evaluation.EvaluationResult{
					"exact_match": {Score: 1.0, Passed: true},
				},
			},
		},
	}

	config := &evaluation.Config{
		Output: evaluation.OutputConfig{
			File: "test-results.json",
		},
	}

	// This should not panic
	app.displayResults(run, config)

	// Test with verbose mode
	app.verbose = true
	app.displayResults(run, config)
}