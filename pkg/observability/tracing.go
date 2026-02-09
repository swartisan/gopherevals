// Package tracing provides OpenTelemetry integration for the GopherEvals
// framework, implementing Arize OpenInference semantic conventions for
// comprehensive observability of LLM evaluation workflows.
//
// The package handles trace setup, span management, and attribute decoration
// following industry standards for AI/ML observability. It provides utilities
// for tracking evaluation runs, test cases, LLM calls, and evaluator executions.
//
// Key features:
//   - OpenTelemetry tracer initialization with multiple exporters
//   - Arize OpenInference semantic convention compliance
//   - Automatic span hierarchy for evaluation workflows
//   - Token usage tracking and performance metrics
//   - Error recording and context propagation
package observability

import (
	"context"
	"encoding/json"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
	"go.opentelemetry.io/otel/trace"
)

const (
	// DefaultTruncationLimit is the default maximum length for truncated strings in traces
	DefaultTruncationLimit = 1000
	// ServiceVersion is the version of the tracing service
	ServiceVersion = "1.0.0"
)

var tracer trace.Tracer

// InitTracer initializes the global OpenTelemetry tracer
func InitTracer(serviceName, endpoint string) error {
	return InitTracerWithExporter(serviceName, endpoint, "otlp")
}

// InitTracerWithExporter initializes the tracer with a specific exporter type
func InitTracerWithExporter(serviceName, endpoint, exporterType string) error {
	ctx := context.Background()

	// Create resource with service name and attributes
	res, err := resource.Merge(
		resource.Default(),
		resource.NewWithAttributes(
			"", // Allow merging with default resource by using empty schema URL
			semconv.ServiceName(serviceName),
			semconv.ServiceVersion(ServiceVersion),
			attribute.String("service.type", "evaluation"),
		),
	)
	if err != nil {
		return fmt.Errorf("failed to create resource: %w", err)
	}

	// Create exporter based on type
	var exporter sdktrace.SpanExporter
	switch exporterType {
	case "otlp", "otlp-grpc":
		client := otlptracegrpc.NewClient(
			otlptracegrpc.WithEndpoint(endpoint),
			otlptracegrpc.WithInsecure(),
		)
		exp, err := otlptrace.New(ctx, client)
		if err != nil {
			return fmt.Errorf("failed to create OTLP gRPC exporter: %w", err)
		}
		exporter = exp

	case "otlp-http":
		client := otlptracehttp.NewClient(
			otlptracehttp.WithEndpoint(endpoint),
			otlptracehttp.WithInsecure(),
		)
		exp, err := otlptrace.New(ctx, client)
		if err != nil {
			return fmt.Errorf("failed to create OTLP HTTP exporter: %w", err)
		}
		exporter = exp

	default:
		return fmt.Errorf("unsupported exporter type: %s", exporterType)
	}

	// Create tracer provider
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)

	// Set global tracer provider
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.TraceContext{})

	// Initialize the tracer
	tracer = otel.Tracer("gopherevals")

	return nil
}

// GetTracer returns the global tracer instance
func GetTracer() trace.Tracer {
	if tracer == nil {
		tracer = otel.Tracer("gopherevals")
	}
	return tracer
}

// StartEvaluationRun starts a span for an evaluation run
func StartEvaluationRun(ctx context.Context, datasetName, modelName string) (context.Context, trace.Span) {
	return GetTracer().Start(ctx, "evaluation.run",
		trace.WithAttributes(
			attribute.String("evaluation.dataset_name", datasetName),
			attribute.String("evaluation.model_name", modelName),
		),
	)
}

// StartTestCase starts a span for a test case
func StartTestCase(ctx context.Context, testCaseID string, input string) (context.Context, trace.Span) {
	return GetTracer().Start(ctx, "evaluation.test_case",
		trace.WithAttributes(
			attribute.String("evaluation.test_case_id", testCaseID),
			attribute.String("evaluation.input", truncateString(input, DefaultTruncationLimit)),
		),
	)
}

// StartLLMCall starts a span for an LLM call with OpenInference attributes
func StartLLMCall(ctx context.Context, modelName string, messages interface{}) (context.Context, trace.Span) {
	messagesJSON, _ := json.Marshal(messages)

	return GetTracer().Start(ctx, "llm.call",
		trace.WithAttributes(
			attribute.String("llm.model_name", modelName),
			attribute.String("llm.input_messages", string(messagesJSON)),
		),
	)
}

// EndLLMCall adds output and usage information to an LLM span
func EndLLMCall(span trace.Span, output string, promptTokens, completionTokens int) {
	if span == nil {
		return
	}

	outputJSON, _ := json.Marshal(map[string]string{"content": output})

	span.SetAttributes(
		attribute.String("llm.output_messages", string(outputJSON)),
		attribute.Int("llm.usage.prompt_tokens", promptTokens),
		attribute.Int("llm.usage.completion_tokens", completionTokens),
		attribute.Int("llm.usage.total_tokens", promptTokens+completionTokens),
	)
}

// StartEvaluatorRun starts a span for an evaluator execution
func StartEvaluatorRun(ctx context.Context, evaluatorName string) (context.Context, trace.Span) {
	return GetTracer().Start(ctx, "evaluator.run",
		trace.WithAttributes(
			attribute.String("evaluation.metric.name", evaluatorName),
		),
	)
}

// EndEvaluatorRun adds evaluation results to an evaluator span
func EndEvaluatorRun(span trace.Span, score float64, explanation string, passed bool) {
	if span == nil {
		return
	}

	span.SetAttributes(
		attribute.Float64("evaluation.metric.value", score),
		attribute.String("evaluation.metric.explanation", explanation),
		attribute.Bool("evaluation.metric.passed", passed),
	)
}

// RecordError records an error on a span
func RecordError(span trace.Span, err error) {
	if span == nil {
		return
	}

	span.RecordError(err)
	span.SetAttributes(
		attribute.String("error.message", err.Error()),
	)
}

// truncateString truncates a string to a maximum length using the default limit
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// TruncateStringDefault truncates a string using the default truncation limit
func TruncateStringDefault(s string) string {
	return truncateString(s, DefaultTruncationLimit)
}

// OpenInference attribute keys (following Arize OpenInference spec)
const (
	// LLM span attributes
	LLMModelName             = "llm.model_name"
	LLMInputMessages         = "llm.input_messages"
	LLMOutputMessages        = "llm.output_messages"
	LLMUsagePromptTokens     = "llm.usage.prompt_tokens"
	LLMUsageCompletionTokens = "llm.usage.completion_tokens"
	LLMUsageTotalTokens      = "llm.usage.total_tokens"

	// Evaluation span attributes
	EvaluationDatasetName = "evaluation.dataset_name"
	EvaluationModelName   = "evaluation.model_name"
	EvaluationTestCaseID  = "evaluation.test_case_id"
	EvaluationInput       = "evaluation.input"
	EvaluationOutput      = "evaluation.output"

	// Evaluator span attributes
	EvaluationMetricName        = "evaluation.metric.name"
	EvaluationMetricValue       = "evaluation.metric.value"
	EvaluationMetricExplanation = "evaluation.metric.explanation"
	EvaluationMetricPassed      = "evaluation.metric.passed"
)

// CreateLLMAttributes creates OpenInference-compliant attributes for LLM spans
func CreateLLMAttributes(modelName string, input, output interface{}, promptTokens, completionTokens int) []attribute.KeyValue {
	inputJSON, _ := json.Marshal(input)
	outputJSON, _ := json.Marshal(output)

	return []attribute.KeyValue{
		attribute.String(LLMModelName, modelName),
		attribute.String(LLMInputMessages, string(inputJSON)),
		attribute.String(LLMOutputMessages, string(outputJSON)),
		attribute.Int(LLMUsagePromptTokens, promptTokens),
		attribute.Int(LLMUsageCompletionTokens, completionTokens),
		attribute.Int(LLMUsageTotalTokens, promptTokens+completionTokens),
	}
}

// CreateEvaluationAttributes creates attributes for evaluation spans
func CreateEvaluationAttributes(datasetName, modelName, testCaseID, input, output string) []attribute.KeyValue {
	return []attribute.KeyValue{
		attribute.String(EvaluationDatasetName, datasetName),
		attribute.String(EvaluationModelName, modelName),
		attribute.String(EvaluationTestCaseID, testCaseID),
		attribute.String(EvaluationInput, truncateString(input, DefaultTruncationLimit)),
		attribute.String(EvaluationOutput, truncateString(output, DefaultTruncationLimit)),
	}
}

// CreateEvaluatorAttributes creates attributes for evaluator spans
func CreateEvaluatorAttributes(metricName string, value float64, explanation string, passed bool) []attribute.KeyValue {
	return []attribute.KeyValue{
		attribute.String(EvaluationMetricName, metricName),
		attribute.Float64(EvaluationMetricValue, value),
		attribute.String(EvaluationMetricExplanation, explanation),
		attribute.Bool(EvaluationMetricPassed, passed),
	}
}
