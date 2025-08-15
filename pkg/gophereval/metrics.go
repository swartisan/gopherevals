package gophereval

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// JSONValidityMetric validates if the output is valid JSON
type JSONValidityMetric struct {
	BaseMetric
}

// JSONValidity creates a new JSON validity metric
func JSONValidity() Metric {
	return &JSONValidityMetric{
		BaseMetric: NewBaseMetric("JSONValidity", 1.0),
	}
}

// Evaluate checks if the output is valid JSON
func (m *JSONValidityMetric) Evaluate(ctx context.Context, testCase LLMTestCase) (EvaluationResult, error) {
	start := time.Now()
	
	var jsonData interface{}
	err := json.Unmarshal([]byte(testCase.ActualOutput), &jsonData)
	
	if err != nil {
		return EvaluationResult{
			Score:       0.0,
			Passed:      false,
			Explanation: fmt.Sprintf("Invalid JSON: %v", err),
			Duration:    time.Since(start),
			Metadata: map[string]interface{}{
				"error": err.Error(),
			},
		}, nil
	}
	
	return EvaluationResult{
		Score:       1.0,
		Passed:      true,
		Explanation: "Valid JSON",
		Duration:    time.Since(start),
		Metadata: map[string]interface{}{
			"valid": true,
		},
	}, nil
}

// LengthConstraintMetric validates output length
type LengthConstraintMetric struct {
	BaseMetric
	minLength int
	maxLength int
}

// LengthConstraint creates a new length constraint metric
func LengthConstraint(min, max int) Metric {
	return &LengthConstraintMetric{
		BaseMetric: NewBaseMetric("LengthConstraint", 1.0),
		minLength:  min,
		maxLength:  max,
	}
}

// Evaluate checks if the output length is within constraints
func (m *LengthConstraintMetric) Evaluate(ctx context.Context, testCase LLMTestCase) (EvaluationResult, error) {
	start := time.Now()
	length := len(testCase.ActualOutput)
	
	if length < m.minLength {
		return EvaluationResult{
			Score:       0.0,
			Passed:      false,
			Explanation: fmt.Sprintf("Output too short: %d < %d", length, m.minLength),
			Duration:    time.Since(start),
			Metadata: map[string]interface{}{
				"actual_length": length,
				"min_length":    m.minLength,
				"max_length":    m.maxLength,
			},
		}, nil
	}
	
	if length > m.maxLength {
		return EvaluationResult{
			Score:       0.0,
			Passed:      false,
			Explanation: fmt.Sprintf("Output too long: %d > %d", length, m.maxLength),
			Duration:    time.Since(start),
			Metadata: map[string]interface{}{
				"actual_length": length,
				"min_length":    m.minLength,
				"max_length":    m.maxLength,
			},
		}, nil
	}
	
	// Calculate score based on how well it fits within the range
	score := 1.0
	optimal := (m.minLength + m.maxLength) / 2
	if length != optimal {
		deviation := float64(abs(length - optimal))
		maxDeviation := float64(m.maxLength - m.minLength) / 2
		score = 1.0 - (deviation / maxDeviation) * 0.2 // Max 20% penalty for non-optimal length
	}
	
	return EvaluationResult{
		Score:       score,
		Passed:      true,
		Explanation: fmt.Sprintf("Length within constraints: %d characters", length),
		Duration:    time.Since(start),
		Metadata: map[string]interface{}{
			"actual_length": length,
			"min_length":    m.minLength,
			"max_length":    m.maxLength,
		},
	}, nil
}

// ExactMatchBuilder builds an ExactMatch metric with options
type ExactMatchBuilder struct {
	ignoreCase      bool
	trimSpace       bool
	normalizeSpace  bool
	threshold       float64
}

// ExactMatch creates a new exact match builder
func ExactMatch() *ExactMatchBuilder {
	return &ExactMatchBuilder{
		threshold: 1.0,
	}
}

// IgnoreCase configures the metric to ignore case
func (b *ExactMatchBuilder) IgnoreCase() *ExactMatchBuilder {
	b.ignoreCase = true
	return b
}

// TrimSpace configures the metric to trim whitespace
func (b *ExactMatchBuilder) TrimSpace() *ExactMatchBuilder {
	b.trimSpace = true
	return b
}

// NormalizeSpace configures the metric to normalize whitespace
func (b *ExactMatchBuilder) NormalizeSpace() *ExactMatchBuilder {
	b.normalizeSpace = true
	return b
}

// WithThreshold sets the passing threshold
func (b *ExactMatchBuilder) WithThreshold(threshold float64) *ExactMatchBuilder {
	b.threshold = threshold
	return b
}

// Build creates the configured ExactMatch metric
func (b *ExactMatchBuilder) Build() Metric {
	return &ExactMatchMetric{
		BaseMetric:     NewBaseMetric("ExactMatch", b.threshold),
		ignoreCase:     b.ignoreCase,
		trimSpace:      b.trimSpace,
		normalizeSpace: b.normalizeSpace,
	}
}

// ExactMatchMetric checks for exact string matching with options
type ExactMatchMetric struct {
	BaseMetric
	ignoreCase     bool
	trimSpace      bool
	normalizeSpace bool
}

// Evaluate checks if output exactly matches expected output
func (m *ExactMatchMetric) Evaluate(ctx context.Context, testCase LLMTestCase) (EvaluationResult, error) {
	start := time.Now()
	
	actual := testCase.ActualOutput
	expected := testCase.ExpectedOutput
	
	// Apply transformations
	if m.trimSpace {
		actual = strings.TrimSpace(actual)
		expected = strings.TrimSpace(expected)
	}
	
	if m.normalizeSpace {
		actual = normalizeWhitespace(actual)
		expected = normalizeWhitespace(expected)
	}
	
	if m.ignoreCase {
		actual = strings.ToLower(actual)
		expected = strings.ToLower(expected)
	}
	
	matches := actual == expected
	score := 0.0
	if matches {
		score = 1.0
	}
	
	return EvaluationResult{
		Score:       score,
		Passed:      matches,
		Explanation: fmt.Sprintf("Exact match: %v", matches),
		Duration:    time.Since(start),
		Metadata: map[string]interface{}{
			"ignore_case":     m.ignoreCase,
			"trim_space":      m.trimSpace,
			"normalize_space": m.normalizeSpace,
		},
	}, nil
}

// RegexMatchMetric validates output against a regular expression
type RegexMatchMetric struct {
	BaseMetric
	pattern *regexp.Regexp
}

// RegexMatch creates a new regex match metric
func RegexMatch(pattern string) (Metric, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid regex pattern: %w", err)
	}
	
	return &RegexMatchMetric{
		BaseMetric: NewBaseMetric("RegexMatch", 1.0),
		pattern:    re,
	}, nil
}

// Evaluate checks if output matches the regex pattern
func (m *RegexMatchMetric) Evaluate(ctx context.Context, testCase LLMTestCase) (EvaluationResult, error) {
	start := time.Now()
	
	matches := m.pattern.MatchString(testCase.ActualOutput)
	score := 0.0
	if matches {
		score = 1.0
	}
	
	return EvaluationResult{
		Score:       score,
		Passed:      matches,
		Explanation: fmt.Sprintf("Regex match: %v (pattern: %s)", matches, m.pattern.String()),
		Duration:    time.Since(start),
		Metadata: map[string]interface{}{
			"pattern": m.pattern.String(),
		},
	}, nil
}

// ContainsMetric checks for required and banned substrings
type ContainsMetric struct {
	BaseMetric
	required []string
	banned   []string
}

// Contains creates a new contains metric
func Contains(required []string, banned []string) Metric {
	return &ContainsMetric{
		BaseMetric: NewBaseMetric("Contains", 1.0),
		required:   required,
		banned:     banned,
	}
}

// Evaluate checks if output contains required strings and doesn't contain banned strings
func (m *ContainsMetric) Evaluate(ctx context.Context, testCase LLMTestCase) (EvaluationResult, error) {
	start := time.Now()
	output := testCase.ActualOutput
	
	// Check for required strings
	missingRequired := []string{}
	for _, req := range m.required {
		if !strings.Contains(output, req) {
			missingRequired = append(missingRequired, req)
		}
	}
	
	// Check for banned strings
	foundBanned := []string{}
	for _, ban := range m.banned {
		if strings.Contains(output, ban) {
			foundBanned = append(foundBanned, ban)
		}
	}
	
	passed := len(missingRequired) == 0 && len(foundBanned) == 0
	score := 1.0
	
	// Calculate partial score
	if !passed {
		requiredScore := float64(len(m.required)-len(missingRequired)) / float64(max(len(m.required), 1))
		bannedScore := float64(len(m.banned)-len(foundBanned)) / float64(max(len(m.banned), 1))
		if len(m.banned) == 0 {
			bannedScore = 1.0
		}
		score = (requiredScore + bannedScore) / 2
	}
	
	explanation := "All constraints satisfied"
	if len(missingRequired) > 0 {
		explanation = fmt.Sprintf("Missing required: %v", missingRequired)
	}
	if len(foundBanned) > 0 {
		if len(missingRequired) > 0 {
			explanation += "; "
		}
		explanation += fmt.Sprintf("Found banned: %v", foundBanned)
	}
	
	return EvaluationResult{
		Score:       score,
		Passed:      passed,
		Explanation: explanation,
		Duration:    time.Since(start),
		Metadata: map[string]interface{}{
			"missing_required": missingRequired,
			"found_banned":     foundBanned,
		},
	}, nil
}

// ExecutionTimeMetric measures execution time
type ExecutionTimeMetric struct {
	BaseMetric
	maxDuration time.Duration
}

// ExecutionTime creates a new execution time metric
func ExecutionTime(maxDuration time.Duration) Metric {
	return &ExecutionTimeMetric{
		BaseMetric:  NewBaseMetric("ExecutionTime", 1.0),
		maxDuration: maxDuration,
	}
}

// Evaluate checks if execution time is within limits
func (m *ExecutionTimeMetric) Evaluate(ctx context.Context, testCase LLMTestCase) (EvaluationResult, error) {
	// Since we can't measure actual LLM execution time from here,
	// we'll use the Duration field if it's set in metadata
	duration := time.Duration(0)
	if testCase.Metadata != nil {
		if d, ok := testCase.Metadata["execution_time"].(time.Duration); ok {
			duration = d
		} else if ms, ok := testCase.Metadata["execution_time_ms"].(float64); ok {
			duration = time.Duration(ms) * time.Millisecond
		}
	}
	
	passed := duration <= m.maxDuration
	score := 1.0
	if !passed {
		// Calculate score based on how much over the limit
		overBy := float64(duration-m.maxDuration) / float64(m.maxDuration)
		score = 1.0 - overBy
		if score < 0 {
			score = 0
		}
	}
	
	return EvaluationResult{
		Score:       score,
		Passed:      passed,
		Explanation: fmt.Sprintf("Execution time: %v (max: %v)", duration, m.maxDuration),
		Duration:    duration,
		Metadata: map[string]interface{}{
			"actual_duration": duration.String(),
			"max_duration":    m.maxDuration.String(),
		},
	}, nil
}

// Helper functions

func normalizeWhitespace(s string) string {
	// Replace multiple spaces with single space
	re := regexp.MustCompile(`\s+`)
	return re.ReplaceAllString(s, " ")
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}