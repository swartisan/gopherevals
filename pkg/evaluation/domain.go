// Package evaluation provides the core domain types and interfaces for the
// GopherEvals LLM evaluation framework.
//
// This package defines the fundamental abstractions:
//   - Model interface for LLM providers
//   - Evaluator interface for metrics
//   - Test case and result types
//   - Evaluation runner functionality
//
// Domain-driven design principles are followed to ensure clear separation
// of concerns and high cohesion within the evaluation domain.
package evaluation

import (
	"context"
	"time"
)

// Model defines the interface that all LLM providers must implement.
type Model interface {
	// Generate takes a context and a prompt, returns the model's response.
	Generate(ctx context.Context, prompt string) (string, error)

	// GenerateWithMessages supports message-based interactions for chat models.
	GenerateWithMessages(ctx context.Context, messages []Message) (string, error)

	// GetModelName returns the name/identifier of the model.
	GetModelName() string
}

// Message represents a single message in a conversation.
type Message struct {
	Role    string `json:"role"`    // "system", "user", "assistant"
	Content string `json:"content"` // Message content
}

// ModelInfo provides metadata about a model.
type ModelInfo struct {
	Provider     string   `json:"provider"`     // Provider name (e.g., "openai", "anthropic")
	Name         string   `json:"name"`         // Model name (e.g., "gpt-4", "gemini-pro")
	Type         string   `json:"type"`         // Model type (e.g., "chat", "completion")
	MaxTokens    int      `json:"max_tokens"`   // Maximum tokens supported
	Capabilities []string `json:"capabilities"` // Supported capabilities
}

// Evaluator defines the interface that all evaluation metrics must implement.
type Evaluator interface {
	// Name returns the name of the evaluator.
	Name() string

	// Evaluate performs evaluation and returns a result.
	Evaluate(ctx context.Context, input, output, expected string, context map[string]any) (EvaluationResult, error)
}

// EvaluationResult contains the outcome of a single evaluation.
type EvaluationResult struct {
	Score       float64        `json:"score"`       // Numeric score (typically 0-1)
	Passed      bool           `json:"passed"`      // Whether evaluation passed
	Explanation string         `json:"explanation"` // Human-readable explanation
	Metadata    map[string]any `json:"metadata"`    // Additional metadata
	Duration    time.Duration  `json:"duration"`    // Time taken for evaluation
}

// TestCase represents a single test case in an evaluation dataset.
type TestCase struct {
	ID             string         `json:"id"`
	Input          string         `json:"input"`
	ExpectedOutput string         `json:"expected_output,omitempty"`
	Context        map[string]any `json:"context,omitempty"`
	Metadata       map[string]any `json:"metadata,omitempty"`
}

// TestResult represents the results for a single test case.
type TestResult struct {
	TestCaseID      string                      `json:"test_case_id"`
	Input           string                      `json:"input"`
	Output          string                      `json:"output"`
	ExpectedOutput  string                      `json:"expected_output,omitempty"`
	EvaluatorScores map[string]EvaluationResult `json:"evaluator_scores"`
	Metadata        map[string]any              `json:"metadata,omitempty"`
	ExecutionTime   time.Duration               `json:"execution_time"`
	Error           string                      `json:"error,omitempty"`
}

// Run represents a complete evaluation run with all results and metadata.
type Run struct {
	ID          string         `json:"id"`
	DatasetName string         `json:"dataset_name"`
	ModelName   string         `json:"model_name"`
	StartTime   time.Time      `json:"start_time"`
	EndTime     time.Time      `json:"end_time"`
	Results     []TestResult   `json:"results"`
	Summary     Summary        `json:"summary"`
	Config      map[string]any `json:"config"`
}

// Summary provides aggregate statistics for an evaluation run.
type Summary struct {
	TotalTestCases     int                `json:"total_test_cases"`
	PassedTestCases    int                `json:"passed_test_cases"`
	FailedTestCases    int                `json:"failed_test_cases"`
	ErrorCount         int                `json:"error_count"`
	AverageScores      map[string]float64 `json:"average_scores"`
	TotalExecutionTime time.Duration      `json:"total_execution_time"`
	PassRate           float64            `json:"pass_rate"`
}

// Dataset represents a collection of test cases.
type Dataset struct {
	Name      string         `json:"name"`
	TestCases []TestCase     `json:"test_cases"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

// Config represents the configuration for an evaluation run.
type Config struct {
	Model      ModelConfig       `yaml:"model"`
	Dataset    DatasetConfig     `yaml:"dataset"`
	Evaluators []EvaluatorConfig `yaml:"evaluators"`
	Output     OutputConfig      `yaml:"output"`
	Tracing    TracingConfig     `yaml:"tracing"`
	Execution  ExecutionConfig   `yaml:"execution,omitempty"`
	Variables  map[string]string `yaml:"variables,omitempty"`
}

// ModelConfig specifies the model configuration.
type ModelConfig struct {
	Provider string         `yaml:"provider"` // "openai", "anthropic", "gemini", etc.
	Name     string         `yaml:"name"`     // Deprecated: use "model" in Config
	Config   map[string]any `yaml:"config"`
}

// DatasetConfig specifies the dataset configuration.
type DatasetConfig struct {
	Path   string `yaml:"path"`
	Format string `yaml:"format"` // "jsonl", "json", "csv"
}

// EvaluatorConfig specifies an evaluator configuration.
type EvaluatorConfig struct {
	Name   string         `yaml:"name"`
	Config map[string]any `yaml:"config"`
}

// OutputConfig specifies output options.
type OutputConfig struct {
	Console bool   `yaml:"console"`
	File    string `yaml:"file"`
	Format  string `yaml:"format"` // "json", "yaml", "table"
}

// TracingConfig specifies OpenTelemetry tracing configuration.
type TracingConfig struct {
	Enabled      bool   `yaml:"enabled"`
	ServiceName  string `yaml:"service_name"`
	Endpoint     string `yaml:"endpoint"`
	ExporterType string `yaml:"exporter_type"` // "otlp", "jaeger", "zipkin"
}

// ExecutionConfig specifies execution options.
type ExecutionConfig struct {
	Parallel   bool          `yaml:"parallel"`
	MaxWorkers int           `yaml:"max_workers"`
	Timeout    time.Duration `yaml:"timeout"`
	RetryCount int           `yaml:"retry_count"`
	FailFast   bool          `yaml:"fail_fast"`
}
