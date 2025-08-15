package main

import (
	"context"
	"fmt"
	"log"
	"net/mail"
	"os"
	"regexp"
	"strings"

	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/metrics"
	"github.com/swartisan/gopherevals/pkg/models/openai"
)

func main() {
	fmt.Println("🎯 Custom Evaluators Example")
	fmt.Println("============================")

	// Check prerequisites
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Fatal("❌ OPENAI_API_KEY environment variable required")
	}

	// Example 1: Simple custom evaluators
	fmt.Println("\n📊 Example 1: Simple Custom Evaluators")
	simpleCustomEvaluators()

	// Example 2: Business logic evaluator
	fmt.Println("\n📊 Example 2: Business Logic Evaluator")
	businessLogicEvaluator()

	// Example 3: Composite evaluator
	fmt.Println("\n📊 Example 3: Composite Evaluator")
	compositeEvaluator()

	// Example 4: Stateful evaluator
	fmt.Println("\n📊 Example 4: Stateful Evaluator")
	statefulEvaluator()

	fmt.Println("\n✨ All custom evaluator examples completed!")
}

// Example 1: Simple custom evaluators
func simpleCustomEvaluators() {
	ctx := context.Background()
	ds := createCustomDataset()
	model := openai.NewClient("", os.Getenv("OPENAI_API_KEY"), "gpt-3.5-turbo")

	// Custom evaluators
	evaluatorList := []evaluation.Evaluator{
		NewWordCountEvaluator(5, 50),
		NewEmailValidationEvaluator(),
	}

	config := &evaluation.RunConfig{Verbose: false, Parallel: false, MaxWorkers: 1}
	results, err := evaluation.NewRunner().Run(ctx, model, ds, evaluatorList, config)
	if err != nil {
		log.Printf("❌ Evaluation failed: %v", err)
		return
	}

	// Display results
	summary := results.Summary
	fmt.Printf("✅ Simple Custom Evaluators Results:\n")
	fmt.Printf("   Total test cases: %d\n", summary.TotalTestCases)
	fmt.Printf("   Pass rate: %.1f%%\n", float64(summary.PassedTestCases)/float64(summary.TotalTestCases)*100)

	for evalName, avgScore := range summary.AverageScores {
		fmt.Printf("   %s: %.3f\n", evalName, avgScore)
	}
}

// Example 2: Business logic evaluator
func businessLogicEvaluator() {
	ctx := context.Background()
	ds := createBusinessDataset()
	model := openai.NewClient("", os.Getenv("OPENAI_API_KEY"), "gpt-3.5-turbo")

	// Business-specific evaluator
	evaluatorList := []evaluation.Evaluator{
		NewWordCountEvaluator(10, 100),
		NewEmailValidationEvaluator(),
	}

	config := &evaluation.RunConfig{Verbose: false, Parallel: false, MaxWorkers: 1}
	results, err := evaluation.NewRunner().Run(ctx, model, ds, evaluatorList, config)
	if err != nil {
		log.Printf("❌ Evaluation failed: %v", err)
		return
	}

	fmt.Printf("✅ Business Logic Evaluator Results:\n")
	for _, result := range results.Results {
		fmt.Printf("   Test %s:\n", result.TestCaseID)
		for evalName, evalResult := range result.EvaluatorScores {
			status := "✅ PASS"
			if !evalResult.Passed {
				status = "❌ FAIL"
			}
			fmt.Printf("     %s %s: %.3f - %s\n", status, evalName, evalResult.Score, evalResult.Explanation)
		}
	}
}

// Example 3: Composite evaluator
func compositeEvaluator() {
	ctx := context.Background()
	ds := createSimpleDataset()
	model := openai.NewClient("", os.Getenv("OPENAI_API_KEY"), "gpt-3.5-turbo")

	// Simple combined evaluation
	evaluatorList := []evaluation.Evaluator{
		metrics.NewLengthEvaluator(10, 200),
		NewWordCountEvaluator(5, 30),
		metrics.NewContainsEvaluator([]string{"quality"}, []string{"bad", "terrible"}),
	}

	config := &evaluation.RunConfig{Verbose: false, Parallel: false, MaxWorkers: 1}
	results, err := evaluation.NewRunner().Run(ctx, model, ds, evaluatorList, config)
	if err != nil {
		log.Printf("❌ Evaluation failed: %v", err)
		return
	}

	fmt.Printf("✅ Composite Evaluator Results:\n")
	for _, result := range results.Results {
		for evalName, evalResult := range result.EvaluatorScores {
			fmt.Printf("   %s: %.3f - %s\n", evalName, evalResult.Score, evalResult.Explanation)
		}
	}
}

// Example 4: Stateful evaluator
func statefulEvaluator() {
	ctx := context.Background()
	ds := createSimpleDataset()
	model := openai.NewClient("", os.Getenv("OPENAI_API_KEY"), "gpt-3.5-turbo")

	// Simple custom evaluator
	evaluatorList := []evaluation.Evaluator{
		NewWordCountEvaluator(5, 50),
	}

	config := &evaluation.RunConfig{Verbose: false, Parallel: false, MaxWorkers: 1}
	results, err := evaluation.NewRunner().Run(ctx, model, ds, evaluatorList, config)
	if err != nil {
		log.Printf("❌ Evaluation failed: %v", err)
		return
	}

	fmt.Printf("✅ Stateful Evaluator Results:\n")
	for evalName, avgScore := range results.Summary.AverageScores {
		fmt.Printf("   %s: %.3f\n", evalName, avgScore)
	}
}

// WordCountEvaluator checks if output has appropriate word count
type WordCountEvaluator struct {
	metrics.BaseEvaluator
	minWords int
	maxWords int
}

func NewWordCountEvaluator(minWords, maxWords int) *WordCountEvaluator {
	return &WordCountEvaluator{
		BaseEvaluator: metrics.BaseEvaluator{},
		minWords:      minWords,
		maxWords:      maxWords,
	}
}

func (e *WordCountEvaluator) Name() string {
	return "WordCount"
}

func (e *WordCountEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	words := strings.Fields(output)
	wordCount := len(words)

	passed := wordCount >= e.minWords && wordCount <= e.maxWords

	var score float64 = 1.0
	if wordCount < e.minWords {
		score = float64(wordCount) / float64(e.minWords)
	} else if wordCount > e.maxWords {
		score = float64(e.maxWords) / float64(wordCount)
	}

	explanation := fmt.Sprintf("Word count: %d (expected: %d-%d)", wordCount, e.minWords, e.maxWords)

	return evaluation.EvaluationResult{
		Score:       score,
		Passed:      passed,
		Explanation: explanation,
		Metadata: map[string]interface{}{
			"word_count": wordCount,
			"min_words":  e.minWords,
			"max_words":  e.maxWords,
		},
	}, nil
}

// EmailValidationEvaluator checks if output contains valid email addresses
type EmailValidationEvaluator struct {
	metrics.BaseEvaluator
}

func NewEmailValidationEvaluator() *EmailValidationEvaluator {
	return &EmailValidationEvaluator{
		BaseEvaluator: metrics.BaseEvaluator{},
	}
}

func (e *EmailValidationEvaluator) Name() string {
	return "EmailValidation"
}

func (e *EmailValidationEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	// Find potential email addresses
	emailRegex := regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)
	potentialEmails := emailRegex.FindAllString(output, -1)

	validEmails := 0
	for _, email := range potentialEmails {
		if _, err := mail.ParseAddress(email); err == nil {
			validEmails++
		}
	}

	totalEmails := len(potentialEmails)
	var score float64 = 1.0
	passed := true

	if totalEmails == 0 {
		score = 0.5
		passed = false
	} else {
		score = float64(validEmails) / float64(totalEmails)
		passed = score >= 0.8
	}

	explanation := fmt.Sprintf("Found %d emails, %d valid (%.1f%% validity)",
		totalEmails, validEmails, score*100)

	return evaluation.EvaluationResult{
		Score:       score,
		Passed:      passed,
		Explanation: explanation,
		Metadata: map[string]interface{}{
			"total_emails": totalEmails,
			"valid_emails": validEmails,
		},
	}, nil
}

// Additional custom metrics...

// Helper functions to create test datasets
func createCustomDataset() *evaluation.Dataset {
	return &evaluation.Dataset{
		Name: "custom-evaluator-test",
		TestCases: []evaluation.TestCase{
			{
				ID:             "1",
				Input:          "Write a positive review about our service with contact information",
				ExpectedOutput: "Great service! Contact us at support@company.com for more info.",
			},
			{
				ID:             "2",
				Input:          "Create a brief product description",
				ExpectedOutput: "This is a high-quality product with excellent features.",
			},
		},
	}
}

func createBusinessDataset() *evaluation.Dataset {
	return &evaluation.Dataset{
		Name: "business-logic-test",
		TestCases: []evaluation.TestCase{
			{
				ID:             "1",
				Input:          "Generate a product description for a laptop priced at $999",
				ExpectedOutput: "Professional laptop with premium features. Price: $999.",
			},
		},
	}
}

func createSimpleDataset() *evaluation.Dataset {
	return &evaluation.Dataset{
		Name: "simple-test",
		TestCases: []evaluation.TestCase{
			{
				ID:             "1",
				Input:          "Write a quality response about customer service",
				ExpectedOutput: "Our customer service provides quality support to all clients.",
			},
			{
				ID:             "2",
				Input:          "Describe our quality assurance process",
				ExpectedOutput: "Quality is our top priority in all processes.",
			},
		},
	}
}

// Additional evaluator implementations would go here...
// (URLValidationEvaluator, SentimentEvaluator, ProductDescriptionEvaluator, etc.)
