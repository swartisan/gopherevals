package core

import (
	"testing"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// TestTypeAliases verifies that all type aliases are correctly defined
func TestTypeAliases(t *testing.T) {
	tests := []struct {
		name     string
		testFunc func() bool
	}{
		{
			name: "Model type alias",
			testFunc: func() bool {
				var coreModel Model
				var evalModel evaluation.Model
				// These should be the same type
				return coreModel == evalModel
			},
		},
		{
			name: "Evaluator type alias",
			testFunc: func() bool {
				var coreEvaluator Evaluator
				var evalEvaluator evaluation.Evaluator
				return coreEvaluator == evalEvaluator
			},
		},
		{
			name: "TestCase type alias",
			testFunc: func() bool {
				var coreTestCase TestCase
				var evalTestCase evaluation.TestCase
				return coreTestCase.ID == evalTestCase.ID
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.testFunc() {
				t.Errorf("Type alias verification failed for %s", tt.name)
			}
		})
	}
}

// TestStructInitialization verifies that aliased structs can be initialized
func TestStructInitialization(t *testing.T) {
	// Test TestCase initialization
	testCase := TestCase{
		ID:             "test-1",
		Input:          "What is the capital of France?",
		ExpectedOutput: "Paris",
	}

	if testCase.ID != "test-1" {
		t.Errorf("Expected ID 'test-1', got '%s'", testCase.ID)
	}

	// Test EvaluationResult initialization
	result := EvaluationResult{
		Score:       1.0,
		Passed:      true,
		Explanation: "Exact match found",
	}

	if result.Score != 1.0 {
		t.Errorf("Expected Score 1.0, got %f", result.Score)
	}

	// Test Dataset initialization
	dataset := Dataset{
		Name:      "test-dataset",
		TestCases: []TestCase{testCase},
	}

	if len(dataset.TestCases) != 1 {
		t.Errorf("Expected 1 test case, got %d", len(dataset.TestCases))
	}
}

// TestMessageInitialization verifies Message type can be used
func TestMessageInitialization(t *testing.T) {
	msg := Message{
		Role:    "user",
		Content: "Hello, world!",
	}

	if msg.Role != "user" {
		t.Errorf("Expected Role 'user', got '%s'", msg.Role)
	}

	if msg.Content != "Hello, world!" {
		t.Errorf("Expected Content 'Hello, world!', got '%s'", msg.Content)
	}
}

// TestConfigInitialization verifies Config type can be used
func TestConfigInitialization(t *testing.T) {
	config := Config{
		Model: ModelConfig{
			Provider: "openai",
			Name:     "gpt-4",
		},
		Dataset: DatasetConfig{
			Path: "test.jsonl",
		},
	}

	if config.Model.Provider != "openai" {
		t.Errorf("Expected Provider 'openai', got '%s'", config.Model.Provider)
	}
}
