package metrics

import (
	"context"
	"testing"
	"time"
)

func TestJSONValidityEvaluator(t *testing.T) {
	evaluator := NewJSONValidityEvaluator()
	ctx := context.Background()

	tests := []struct {
		name     string
		output   string
		expected bool
	}{
		{
			name:     "Valid JSON object",
			output:   `{"name": "test", "value": 123}`,
			expected: true,
		},
		{
			name:     "Valid JSON array",
			output:   `[1, 2, 3]`,
			expected: true,
		},
		{
			name:     "Invalid JSON",
			output:   `{invalid json}`,
			expected: false,
		},
		{
			name:     "Empty string",
			output:   ``,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := evaluator.Evaluate(ctx, "", tt.output, "", nil)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result.Passed != tt.expected {
				t.Errorf("Expected passed=%v, got %v", tt.expected, result.Passed)
			}

			expectedScore := 0.0
			if tt.expected {
				expectedScore = 1.0
			}
			if result.Score != expectedScore {
				t.Errorf("Expected score=%f, got %f", expectedScore, result.Score)
			}
		})
	}
}

func TestExactMatchEvaluator(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name       string
		evaluator  *ExactMatchEvaluator
		output     string
		expected   string
		shouldPass bool
	}{
		{
			name:       "Exact match",
			evaluator:  NewExactMatchEvaluator(false, false),
			output:     "hello world",
			expected:   "hello world",
			shouldPass: true,
		},
		{
			name:       "Case insensitive match",
			evaluator:  NewExactMatchEvaluator(true, false),
			output:     "Hello World",
			expected:   "hello world",
			shouldPass: true,
		},
		{
			name:       "Trim space match",
			evaluator:  NewExactMatchEvaluator(false, true),
			output:     "  hello world  ",
			expected:   "hello world",
			shouldPass: true,
		},
		{
			name:       "No match",
			evaluator:  NewExactMatchEvaluator(false, false),
			output:     "hello",
			expected:   "world",
			shouldPass: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.evaluator.Evaluate(ctx, "", tt.output, tt.expected, nil)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result.Passed != tt.shouldPass {
				t.Errorf("Expected passed=%v, got %v", tt.shouldPass, result.Passed)
			}
		})
	}
}

func TestExecutionTimeEvaluator(t *testing.T) {
	evaluator := NewExecutionTimeEvaluator(100 * time.Millisecond)
	ctx := context.Background()

	tests := []struct {
		name          string
		execTime      time.Duration
		shouldPass    bool
		expectedScore float64
	}{
		{
			name:          "Within limit",
			execTime:      50 * time.Millisecond,
			shouldPass:    true,
			expectedScore: 1.0,
		},
		{
			name:          "Exceeds limit",
			execTime:      200 * time.Millisecond,
			shouldPass:    false,
			expectedScore: 0.5, // 100ms / 200ms
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			context := map[string]interface{}{
				"execution_time": tt.execTime,
			}

			result, err := evaluator.Evaluate(ctx, "", "", "", context)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result.Passed != tt.shouldPass {
				t.Errorf("Expected passed=%v, got %v", tt.shouldPass, result.Passed)
			}

			if result.Score != tt.expectedScore {
				t.Errorf("Expected score=%f, got %f", tt.expectedScore, result.Score)
			}
		})
	}
}

func TestRegexMatchEvaluator(t *testing.T) {
	evaluator, err := NewRegexMatchEvaluator(`^\d{3}-\d{2}-\d{4}$`)
	if err != nil {
		t.Fatalf("Failed to create regex evaluator: %v", err)
	}

	ctx := context.Background()

	tests := []struct {
		name       string
		output     string
		shouldPass bool
	}{
		{
			name:       "Valid SSN format",
			output:     "123-45-6789",
			shouldPass: true,
		},
		{
			name:       "Invalid format",
			output:     "123456789",
			shouldPass: false,
		},
		{
			name:       "Partial match",
			output:     "SSN: 123-45-6789",
			shouldPass: false, // Pattern requires full match
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := evaluator.Evaluate(ctx, "", tt.output, "", nil)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result.Passed != tt.shouldPass {
				t.Errorf("Expected passed=%v, got %v", tt.shouldPass, result.Passed)
			}
		})
	}
}

func TestContainsEvaluator(t *testing.T) {
	evaluator := NewContainsEvaluator(
		[]string{"hello", "world"},
		[]string{"error", "fail"},
	)

	ctx := context.Background()

	tests := []struct {
		name       string
		output     string
		shouldPass bool
		score      float64
	}{
		{
			name:       "Contains all required",
			output:     "hello beautiful world",
			shouldPass: true,
			score:      1.0,
		},
		{
			name:       "Missing required",
			output:     "hello there",
			shouldPass: false,
			score:      0.75, // Missing 1 of 2 required: 1.0 - (1/2 * 0.5) = 0.75
		},
		{
			name:       "Contains banned",
			output:     "hello world error",
			shouldPass: false,
			score:      0.75, // Has all required but contains 1 of 2 banned: 1.0 - (1/2 * 0.5) = 0.75
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := evaluator.Evaluate(ctx, "", tt.output, "", nil)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result.Passed != tt.shouldPass {
				t.Errorf("Expected passed=%v, got %v", tt.shouldPass, result.Passed)
			}

			if result.Score != tt.score {
				t.Errorf("Expected score=%f, got %f", tt.score, result.Score)
			}
		})
	}
}

func TestLengthEvaluator(t *testing.T) {
	evaluator := NewLengthEvaluator(10, 100)
	ctx := context.Background()

	tests := []struct {
		name       string
		output     string
		shouldPass bool
	}{
		{
			name:       "Within bounds",
			output:     "This is a test string",
			shouldPass: true,
		},
		{
			name:       "Too short",
			output:     "Short",
			shouldPass: false,
		},
		{
			name:       "Too long",
			output:     string(make([]byte, 150)),
			shouldPass: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := evaluator.Evaluate(ctx, "", tt.output, "", nil)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result.Passed != tt.shouldPass {
				t.Errorf("Expected passed=%v, got %v", tt.shouldPass, result.Passed)
			}
		})
	}
}
