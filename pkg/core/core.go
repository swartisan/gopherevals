// Package core provides the core domain types and interfaces for the
// GopherEvals LLM evaluation framework. This package re-exports types
// from the evaluation package to maintain API compatibility.
package core

import (
	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// Re-export core types from evaluation package
type (
	// Model defines the interface that all LLM providers must implement.
	Model = evaluation.Model

	// Evaluator defines the interface that all evaluation metrics must implement.
	Evaluator = evaluation.Evaluator

	// TestCase represents a single test case in an evaluation dataset.
	TestCase = evaluation.TestCase

	// EvaluationResult contains the outcome of a single evaluation.
	EvaluationResult = evaluation.EvaluationResult

	// TestResult represents the results for a single test case.
	TestResult = evaluation.TestResult

	// Run represents a complete evaluation run with all results and metadata.
	Run = evaluation.Run

	// Summary provides aggregate statistics for an evaluation run.
	Summary = evaluation.Summary

	// Dataset represents a collection of test cases.
	Dataset = evaluation.Dataset

	// Config represents the configuration for an evaluation run.
	Config = evaluation.Config

	// ModelConfig specifies the model configuration.
	ModelConfig = evaluation.ModelConfig

	// DatasetConfig specifies the dataset configuration.
	DatasetConfig = evaluation.DatasetConfig

	// EvaluatorConfig specifies an evaluator configuration.
	EvaluatorConfig = evaluation.EvaluatorConfig

	// OutputConfig specifies output options.
	OutputConfig = evaluation.OutputConfig

	// TracingConfig specifies OpenTelemetry tracing configuration.
	TracingConfig = evaluation.TracingConfig

	// ExecutionConfig specifies execution options.
	ExecutionConfig = evaluation.ExecutionConfig

	// Message represents a single message in a conversation.
	Message = evaluation.Message

	// ModelInfo provides metadata about a model.
	ModelInfo = evaluation.ModelInfo
)
