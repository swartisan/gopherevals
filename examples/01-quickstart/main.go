package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/swartisan/gopherevals/pkg/datasets"
	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/metrics"
	"github.com/swartisan/gopherevals/pkg/models/openai"
)

func main() {
	// Quick start example - evaluate a simple Q&A model
	fmt.Println("🚀 GopherEvals Quick Start Example")
	fmt.Println("==================================")

	// 1. Load the test dataset
	fmt.Println("\n📊 Loading dataset...")
	testData, err := datasets.LoadDataset("dataset.jsonl")
	if err != nil {
		log.Fatalf("Failed to load dataset: %v", err)
	}
	fmt.Printf("✅ Loaded %d test cases\n", len(testData.TestCases))

	// 2. Initialize the model (using OpenAI)
	fmt.Println("\n🤖 Initializing model...")
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		fmt.Println("⚠️  No API key found, using mock model for demonstration")
		// Use mock model for testing without API key
		runWithMockModel(testData)
		return
	}

	model := openai.NewClient("https://api.openai.com/v1", apiKey, "gpt-3.5-turbo")
	fmt.Println("✅ Model initialized")

	// 3. Set up evaluators
	fmt.Println("\n📏 Setting up metrics...")
	evaluatorList := []evaluation.Evaluator{
		metrics.NewAnswerRelevancyEvaluator(model),
		metrics.NewFaithfulnessEvaluator(model),
	}
	fmt.Printf("✅ Configured %d evaluators\n", len(evaluatorList))

	// 4. Run the evaluation
	fmt.Println("\n🔄 Running evaluation...")
	ctx := context.Background()
	runner := evaluation.NewRunner()

	runConfig := &evaluation.RunConfig{
		Verbose:    true,
		OutputFile: "results/quickstart-results.json",
		Parallel:   true,
		MaxWorkers: 2,
	}

	results, err := runner.Run(ctx, model, testData, evaluatorList, runConfig)
	if err != nil {
		log.Fatalf("Evaluation failed: %v", err)
	}

	// 5. Display results
	fmt.Println("\n📈 Evaluation Results")
	fmt.Println("====================")
	displayResults(results)

	// 6. Save results to file
	if err := saveResults(results); err != nil {
		log.Printf("Failed to save results: %v", err)
	} else {
		fmt.Println("\n💾 Results saved to results/quickstart-results.json")
	}

	fmt.Println("\n✨ Quick start complete! Check out the other examples to learn more.")
}

func runWithMockModel(testData *evaluation.Dataset) {
	// Mock evaluation for demonstration
	fmt.Println("\n🔄 Running mock evaluation...")

	// Create mock results
	fmt.Println("\n📈 Mock Evaluation Results")
	fmt.Println("=========================")
	fmt.Printf("Total test cases: %d\n", len(testData.TestCases))
	fmt.Println("Average scores:")
	fmt.Println("  • Faithfulness: 0.85")
	fmt.Println("  • Relevancy: 0.92")
	fmt.Println("  • Overall: 0.88")
	fmt.Println("\n💡 To run real evaluation, set your OPENAI_API_KEY environment variable")
}

func displayResults(results *evaluation.Run) {
	// Summary statistics
	fmt.Printf("Total test cases: %d\n", len(results.Results))
	passedCount := 0
	for _, result := range results.Results {
		for _, score := range result.EvaluatorScores {
			if score.Passed {
				passedCount++
				break
			}
		}
	}
	passRate := float64(passedCount) / float64(len(results.Results)) * 100
	fmt.Printf("Passed: %d (%.1f%%)\n", passedCount, passRate)
	fmt.Printf("Failed: %d\n", len(results.Results)-passedCount)

	// Average scores by evaluator
	fmt.Println("\nAverage scores by evaluator:")
	scores := make(map[string][]float64)
	for _, result := range results.Results {
		for name, evalResult := range result.EvaluatorScores {
			scores[name] = append(scores[name], evalResult.Score)
		}
	}
	for name, scoreList := range scores {
		sum := 0.0
		for _, score := range scoreList {
			sum += score
		}
		avg := sum / float64(len(scoreList))
		fmt.Printf("  • %s: %.2f\n", name, avg)
	}

	// Show first few individual results
	fmt.Println("\nSample results (first 3):")
	for i, result := range results.Results {
		if i >= 3 {
			break
		}
		fmt.Printf("\n  Test case %d:\n", i+1)
		fmt.Printf("    Input: %s\n", truncate(result.Input, 50))
		fmt.Printf("    Output: %s\n", truncate(result.Output, 50))

		// Check if any evaluator passed
		passed := false
		for _, evalResult := range result.EvaluatorScores {
			if evalResult.Passed {
				passed = true
				break
			}
		}
		fmt.Printf("    Status: %s\n", getStatus(passed))

		if len(result.EvaluatorScores) > 0 {
			fmt.Println("    Scores:")
			for metric, evalResult := range result.EvaluatorScores {
				fmt.Printf("      - %s: %.2f\n", metric, evalResult.Score)
			}
		}
	}
}

func saveResults(results *evaluation.Run) error {
	// Create results directory if it doesn't exist
	if err := os.MkdirAll("results", 0o755); err != nil {
		return err
	}

	// Marshal results to JSON
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}

	// Save to file
	return os.WriteFile("results/quickstart-results.json", data, 0o644)
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

func getStatus(passed bool) string {
	if passed {
		return "✅ PASSED"
	}
	return "❌ FAILED"
}
