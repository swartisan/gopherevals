package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/swartisan/gopherevals/pkg/datasets"
	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/metrics"
	"github.com/swartisan/gopherevals/pkg/models/openai"
)

func main() {
	fmt.Println("🚀 GopherEvals Programmatic API Example")
	fmt.Println("========================================")

	// Check prerequisites
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Fatal("❌ OPENAI_API_KEY environment variable required")
	}

	// Example 1: Basic evaluation
	fmt.Println("\n📊 Example 1: Basic Evaluation")
	basicEvaluation()

	// Example 2: Multiple evaluators
	fmt.Println("\n📊 Example 2: Multiple Evaluators")
	multipleEvaluators()

	// Example 3: Custom analysis
	fmt.Println("\n📊 Example 3: Custom Result Analysis")
	customAnalysis()

	// Example 4: Streaming results
	fmt.Println("\n📊 Example 4: Streaming Results")
	streamingEvaluation()

	fmt.Println("\n✨ All examples completed!")
}

// Example 1: Basic evaluation with minimal setup
func basicEvaluation() {
	ctx := context.Background()

	// Load dataset
	ds, err := datasets.LoadDataset("test-cases.jsonl")
	if err != nil {
		log.Printf("Warning: Could not load test-cases.jsonl: %v", err)
		// Create sample dataset instead
		ds = createSampleDataset()
	}

	// Create OpenAI client
	model := openai.NewClient("", os.Getenv("OPENAI_API_KEY"), "gpt-3.5-turbo")

	// Setup basic evaluators
	evaluatorList := []evaluation.Evaluator{
		metrics.NewJSONValidityEvaluator(),
		metrics.NewLengthEvaluator(10, 1000),
	}

	// Run evaluation
	runner := evaluation.NewRunner()
	runConfig := &evaluation.RunConfig{
		Verbose: true,
	}

	results, err := runner.Run(ctx, model, ds, evaluatorList, runConfig)
	if err != nil {
		log.Printf("❌ Evaluation failed: %v", err)
		return
	}

	// Display summary
	summary := results.Summary
	passRate := float64(summary.PassedTestCases) / float64(summary.TotalTestCases) * 100

	fmt.Printf("✅ Evaluation completed!\n")
	fmt.Printf("   Total test cases: %d\n", summary.TotalTestCases)
	fmt.Printf("   Passed: %d (%.1f%%)\n", summary.PassedTestCases, passRate)
	fmt.Printf("   Failed: %d\n", summary.FailedTestCases)
	fmt.Printf("   Execution time: %v\n", summary.TotalExecutionTime)
}

// Example 2: Using multiple evaluator types
func multipleEvaluators() {
	ctx := context.Background()
	ds := createSampleDataset()
	model := openai.NewClient("", os.Getenv("OPENAI_API_KEY"), "gpt-3.5-turbo")

	// Create various evaluator types
	evaluatorList := []evaluation.Evaluator{
		metrics.NewJSONValidityEvaluator(),
		metrics.NewExactMatchEvaluator(true, true), // case-insensitive, trim space
		metrics.NewLengthEvaluator(5, 200),
		metrics.NewContainsEvaluator([]string{"JSON", "object"}, []string{"error", "invalid"}),
		metrics.NewExecutionTimeEvaluator(10 * time.Second),
	}

	// Create regex evaluator for JSON pattern
	regexEval, err := metrics.NewRegexMatchEvaluator(`^\s*\{.*\}\s*$`)
	if err == nil {
		evaluatorList = append(evaluatorList, regexEval)
	}

	runner := evaluation.NewRunner()
	runConfig := &evaluation.RunConfig{}
	results, err := runner.Run(ctx, model, ds, evaluatorList, runConfig)
	if err != nil {
		log.Printf("❌ Evaluation failed: %v", err)
		return
	}

	// Display evaluator-specific results
	fmt.Printf("📈 Evaluator Performance:\n")
	for evalName, avgScore := range results.Summary.AverageScores {
		fmt.Printf("   %s: %.3f\n", evalName, avgScore)
	}
}

// Example 3: Custom result analysis
func customAnalysis() {
	ctx := context.Background()
	ds := createSampleDataset()
	model := openai.NewClient("", os.Getenv("OPENAI_API_KEY"), "gpt-3.5-turbo")

	evaluatorList := []evaluation.Evaluator{
		metrics.NewJSONValidityEvaluator(),
		metrics.NewLengthEvaluator(20, 100),
	}

	runner := evaluation.NewRunner()
	runConfig := &evaluation.RunConfig{}
	results, err := runner.Run(ctx, model, ds, evaluatorList, runConfig)
	if err != nil {
		log.Printf("❌ Evaluation failed: %v", err)
		return
	}

	// Custom analysis: Find patterns in failures
	failures := make(map[string]int)
	for _, result := range results.Results {
		for evaluatorName, evalResult := range result.EvaluatorScores {
			if !evalResult.Passed {
				failures[evaluatorName]++
			}
		}
	}

	fmt.Printf("🔍 Failure Analysis:\n")
	for evaluator, count := range failures {
		fmt.Printf("   %s: %d failures\n", evaluator, count)
	}

	// Export detailed results to JSON
	jsonData, err := json.MarshalIndent(results, "", "  ")
	if err == nil {
		err = os.WriteFile("detailed-results.json", jsonData, 0o644)
		if err == nil {
			fmt.Printf("💾 Detailed results saved to detailed-results.json\n")
		}
	}
}

// Example 4: Streaming evaluation results
func streamingEvaluation() {
	ctx := context.Background()
	ds := createSampleDataset()
	model := openai.NewClient("", os.Getenv("OPENAI_API_KEY"), "gpt-3.5-turbo")

	evaluatorList := []evaluation.Evaluator{
		metrics.NewJSONValidityEvaluator(),
		metrics.NewLengthEvaluator(10, 200),
	}

	fmt.Printf("🔄 Processing test cases:\n")

	// Process each test case individually for streaming output
	totalPassed := 0
	for i, testCase := range ds.TestCases {
		// Create single-case dataset
		singleDS := &evaluation.Dataset{
			Name:      fmt.Sprintf("test-case-%d", i+1),
			TestCases: []evaluation.TestCase{testCase},
		}

		runner := evaluation.NewRunner()
		runConfig := &evaluation.RunConfig{}
		results, err := runner.Run(ctx, model, singleDS, evaluatorList, runConfig)
		if err != nil {
			fmt.Printf("   ❌ Test %d: ERROR - %v\n", i+1, err)
			continue
		}

		// Check if all evaluators passed
		allPassed := true
		for _, result := range results.Results {
			for _, evalResult := range result.EvaluatorScores {
				if !evalResult.Passed {
					allPassed = false
					break
				}
			}
		}

		if allPassed {
			totalPassed++
			fmt.Printf("   ✅ Test %d: PASSED\n", i+1)
		} else {
			fmt.Printf("   ❌ Test %d: FAILED\n", i+1)
		}
	}

	passRate := float64(totalPassed) / float64(len(ds.TestCases)) * 100
	fmt.Printf("📊 Streaming Summary: %d/%d passed (%.1f%%)\n",
		totalPassed, len(ds.TestCases), passRate)
}

// Helper function to create sample dataset
func createSampleDataset() *evaluation.Dataset {
	return &evaluation.Dataset{
		Name: "sample-dataset",
		TestCases: []evaluation.TestCase{
			{
				ID:             "1",
				Input:          "Create a JSON object with a name field",
				ExpectedOutput: `{"name": "example"}`,
			},
			{
				ID:             "2",
				Input:          "Generate a simple JSON array",
				ExpectedOutput: `["item1", "item2", "item3"]`,
			},
			{
				ID:             "3",
				Input:          "Create a JSON object with nested data",
				ExpectedOutput: `{"user": {"name": "Alice", "age": 30}}`,
			},
			{
				ID:             "4",
				Input:          "Write a plain text response",
				ExpectedOutput: "This is a simple text response without JSON formatting.",
			},
		},
	}
}
