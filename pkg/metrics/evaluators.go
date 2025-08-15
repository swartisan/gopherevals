// Package evaluators provides built-in evaluation metrics for the GopherEvals
// framework. It includes both simple rule-based evaluators and sophisticated
// LLM-based evaluators for comprehensive assessment of model outputs.
//
// Built-in evaluators include:
//   - JSONValidityEvaluator: Validates JSON format correctness
//   - ExactMatchEvaluator: Checks exact string matching with options
//   - ExecutionTimeEvaluator: Measures response generation time
//   - RegexMatchEvaluator: Pattern matching against regular expressions
//   - ContainsEvaluator: Checks for required/banned substrings
//   - LengthEvaluator: Validates output length constraints
//
// All evaluators implement the evaluation.Evaluator interface and can be easily
// extended or combined for comprehensive evaluation workflows.
//
// Example usage:
//
//	// Create a JSON validity evaluator
//	jsonEval := evaluators.NewJSONValidityEvaluator()
//	result, err := jsonEval.Evaluate(ctx, input, output, expected, context)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("JSON Valid: %v (Score: %.2f)\n", result.Passed, result.Score)
package metrics

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// BaseEvaluator provides common functionality for all evaluators
type BaseEvaluator struct {
	name      string
	threshold float64
}

// NewBaseEvaluator creates a new base evaluator
func NewBaseEvaluator(name string, threshold float64) *BaseEvaluator {
	return &BaseEvaluator{
		name:      name,
		threshold: threshold,
	}
}

// Name returns the evaluator name
func (e *BaseEvaluator) Name() string {
	return e.name
}

// JSONValidityEvaluator checks if output is valid JSON
type JSONValidityEvaluator struct {
	BaseEvaluator
}

// NewJSONValidityEvaluator creates a new JSON validity evaluator
func NewJSONValidityEvaluator() *JSONValidityEvaluator {
	return &JSONValidityEvaluator{
		BaseEvaluator: BaseEvaluator{
			name:      "JSONValidity",
			threshold: 1.0,
		},
	}
}

// Evaluate checks if the output is valid JSON
func (e *JSONValidityEvaluator) Evaluate(ctx context.Context, input, output, expected string, context map[string]interface{}) (evaluation.EvaluationResult, error) {
	var jsonData interface{}
	err := json.Unmarshal([]byte(output), &jsonData)
	if err != nil {
		return evaluation.EvaluationResult{
			Score:       0.0,
			Passed:      false,
			Explanation: fmt.Sprintf("Invalid JSON: %v", err),
			Metadata: map[string]interface{}{
				"error": err.Error(),
			},
		}, nil
	}

	return evaluation.EvaluationResult{
		Score:       1.0,
		Passed:      true,
		Explanation: "Valid JSON",
		Metadata: map[string]interface{}{
			"valid": true,
		},
	}, nil
}

// ExecutionTimeEvaluator measures execution time
type ExecutionTimeEvaluator struct {
	BaseEvaluator
	maxDuration time.Duration
}

// NewExecutionTimeEvaluator creates a new execution time evaluator
func NewExecutionTimeEvaluator(maxDuration time.Duration) *ExecutionTimeEvaluator {
	return &ExecutionTimeEvaluator{
		BaseEvaluator: BaseEvaluator{
			name:      "ExecutionTime",
			threshold: 1.0,
		},
		maxDuration: maxDuration,
	}
}

// Evaluate checks if execution time is within limits
func (e *ExecutionTimeEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	// Get execution time from context
	execTime, ok := contextData["execution_time"].(time.Duration)
	if !ok {
		return evaluation.EvaluationResult{
			Score:       0.0,
			Passed:      false,
			Explanation: "Execution time not found in context",
			Metadata:    map[string]interface{}{},
		}, nil
	}

	score := 1.0
	if execTime > e.maxDuration {
		score = float64(e.maxDuration) / float64(execTime)
	}

	passed := execTime <= e.maxDuration

	return evaluation.EvaluationResult{
		Score:       score,
		Passed:      passed,
		Explanation: fmt.Sprintf("Execution time: %v (max: %v)", execTime, e.maxDuration),
		Metadata: map[string]interface{}{
			"execution_time": execTime.Seconds(),
			"max_duration":   e.maxDuration.Seconds(),
		},
	}, nil
}

// ExactMatchEvaluator checks for exact string match
type ExactMatchEvaluator struct {
	BaseEvaluator
	ignoreCase bool
	trimSpace  bool
}

// NewExactMatchEvaluator creates a new exact match evaluator
func NewExactMatchEvaluator(ignoreCase, trimSpace bool) *ExactMatchEvaluator {
	return &ExactMatchEvaluator{
		BaseEvaluator: BaseEvaluator{
			name:      "ExactMatch",
			threshold: 1.0,
		},
		ignoreCase: ignoreCase,
		trimSpace:  trimSpace,
	}
}

// Evaluate checks if output exactly matches expected
func (e *ExactMatchEvaluator) Evaluate(ctx context.Context, input, output, expected string, context map[string]interface{}) (evaluation.EvaluationResult, error) {
	if expected == "" {
		return evaluation.EvaluationResult{
			Score:       0.0,
			Passed:      false,
			Explanation: "No expected output provided",
			Metadata:    map[string]interface{}{},
		}, nil
	}

	actualOutput := output
	expectedOutput := expected

	if e.trimSpace {
		actualOutput = strings.TrimSpace(actualOutput)
		expectedOutput = strings.TrimSpace(expectedOutput)
	}

	if e.ignoreCase {
		actualOutput = strings.ToLower(actualOutput)
		expectedOutput = strings.ToLower(expectedOutput)
	}

	matches := actualOutput == expectedOutput
	score := 0.0
	if matches {
		score = 1.0
	}

	return evaluation.EvaluationResult{
		Score:       score,
		Passed:      matches,
		Explanation: fmt.Sprintf("Output %s expected", map[bool]string{true: "matches", false: "does not match"}[matches]),
		Metadata: map[string]interface{}{
			"actual_length":   len(output),
			"expected_length": len(expected),
		},
	}, nil
}

// RegexMatchEvaluator checks if output matches a regex pattern
type RegexMatchEvaluator struct {
	BaseEvaluator
	pattern *regexp.Regexp
}

// NewRegexMatchEvaluator creates a new regex match evaluator
func NewRegexMatchEvaluator(pattern string) (*RegexMatchEvaluator, error) {
	compiled, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid regex pattern: %w", err)
	}

	return &RegexMatchEvaluator{
		BaseEvaluator: BaseEvaluator{
			name:      "RegexMatch",
			threshold: 1.0,
		},
		pattern: compiled,
	}, nil
}

// Evaluate checks if output matches the regex pattern
func (e *RegexMatchEvaluator) Evaluate(ctx context.Context, input, output, expected string, context map[string]interface{}) (evaluation.EvaluationResult, error) {
	matches := e.pattern.MatchString(output)
	score := 0.0
	if matches {
		score = 1.0
	}

	return evaluation.EvaluationResult{
		Score:       score,
		Passed:      matches,
		Explanation: fmt.Sprintf("Output %s pattern '%s'", map[bool]string{true: "matches", false: "does not match"}[matches], e.pattern.String()),
		Metadata: map[string]interface{}{
			"pattern": e.pattern.String(),
		},
	}, nil
}

// ContainsEvaluator checks if output contains specific substrings
type ContainsEvaluator struct {
	BaseEvaluator
	required []string
	banned   []string
}

// NewContainsEvaluator creates a new contains evaluator
func NewContainsEvaluator(required, banned []string) *ContainsEvaluator {
	return &ContainsEvaluator{
		BaseEvaluator: BaseEvaluator{
			name:      "Contains",
			threshold: 1.0,
		},
		required: required,
		banned:   banned,
	}
}

// Evaluate checks if output contains required strings and doesn't contain banned strings
func (e *ContainsEvaluator) Evaluate(ctx context.Context, input, output, expected string, context map[string]interface{}) (evaluation.EvaluationResult, error) {
	missingRequired := []string{}
	for _, req := range e.required {
		if !strings.Contains(output, req) {
			missingRequired = append(missingRequired, req)
		}
	}

	foundBanned := []string{}
	for _, ban := range e.banned {
		if strings.Contains(output, ban) {
			foundBanned = append(foundBanned, ban)
		}
	}

	passed := len(missingRequired) == 0 && len(foundBanned) == 0

	score := 1.0
	if len(missingRequired) > 0 && len(e.required) > 0 {
		score -= float64(len(missingRequired)) / float64(len(e.required)) * 0.5
	}
	if len(foundBanned) > 0 && len(e.banned) > 0 {
		score -= float64(len(foundBanned)) / float64(len(e.banned)) * 0.5
	}
	if score < 0 {
		score = 0
	}

	explanation := "All requirements met"
	if !passed {
		parts := []string{}
		if len(missingRequired) > 0 {
			parts = append(parts, fmt.Sprintf("missing: %v", missingRequired))
		}
		if len(foundBanned) > 0 {
			parts = append(parts, fmt.Sprintf("contains banned: %v", foundBanned))
		}
		explanation = strings.Join(parts, "; ")
	}

	return evaluation.EvaluationResult{
		Score:       score,
		Passed:      passed,
		Explanation: explanation,
		Metadata: map[string]interface{}{
			"missing_required": missingRequired,
			"found_banned":     foundBanned,
		},
	}, nil
}

// LengthEvaluator checks if output length is within bounds
type LengthEvaluator struct {
	BaseEvaluator
	minLength int
	maxLength int
}

// NewLengthEvaluator creates a new length evaluator
func NewLengthEvaluator(minLength, maxLength int) *LengthEvaluator {
	return &LengthEvaluator{
		BaseEvaluator: BaseEvaluator{
			name:      "Length",
			threshold: 1.0,
		},
		minLength: minLength,
		maxLength: maxLength,
	}
}

// Evaluate checks if output length is within specified bounds
func (e *LengthEvaluator) Evaluate(ctx context.Context, input, output, expected string, context map[string]interface{}) (evaluation.EvaluationResult, error) {
	length := len(output)
	passed := length >= e.minLength && length <= e.maxLength

	score := 1.0
	if length < e.minLength {
		score = float64(length) / float64(e.minLength)
	} else if length > e.maxLength {
		score = float64(e.maxLength) / float64(length)
	}

	explanation := fmt.Sprintf("Output length: %d (expected: %d-%d)", length, e.minLength, e.maxLength)

	return evaluation.EvaluationResult{
		Score:       score,
		Passed:      passed,
		Explanation: explanation,
		Metadata: map[string]interface{}{
			"length":     length,
			"min_length": e.minLength,
			"max_length": e.maxLength,
		},
	}, nil
}
