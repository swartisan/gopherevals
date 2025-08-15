package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/swartisan/gopherevals/pkg/core"
	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/metrics"
	"github.com/swartisan/gopherevals/pkg/models/openai"
)

func main() {
	fmt.Println("🚀 OpenAI Provider Examples")
	fmt.Println("============================")

	// Check prerequisites
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Fatal("❌ OPENAI_API_KEY environment variable required")
	}

	// Example 1: Basic OpenAI client
	fmt.Println("\n📊 Example 1: Basic OpenAI Client")
	basicOpenAIClient()

	// Example 2: Different models comparison
	fmt.Println("\n📊 Example 2: Model Comparison")
	modelComparison()

	// Example 3: Temperature effects
	fmt.Println("\n📊 Example 3: Temperature Effects")
	temperatureEffects()

	// Example 4: Custom configuration
	fmt.Println("\n📊 Example 4: Custom Configuration")
	customConfiguration()

	fmt.Println("\n✨ All OpenAI provider examples completed!")
}

// Example 1: Basic OpenAI client usage
func basicOpenAIClient() {
	ctx := context.Background()

	// Create basic OpenAI client
	model := openai.NewClient("", os.Getenv("OPENAI_API_KEY"), "gpt-3.5-turbo")

	// Test direct generation
	response, err := model.Generate(ctx, "What is the capital of France?")
	if err != nil {
		log.Printf("❌ Generation failed: %v", err)
		return
	}

	fmt.Printf("✅ Model Response: %s\n", response)
	fmt.Printf("   Model Name: %s\n", model.GetModelName())
}

// Example 2: Compare different OpenAI models
func modelComparison() {
	ctx := context.Background()
	ds := createTestDataset()
	apiKey := os.Getenv("OPENAI_API_KEY")

	// Test different models
	models := []struct {
		name   string
		client evaluation.Model
	}{
		{"GPT-3.5-Turbo", openai.NewClient("", apiKey, "gpt-3.5-turbo")},
		// Note: GPT-4 requires appropriate API access
		// {"GPT-4", openai.NewClient("gpt-4", apiKey)},
	}

	evaluatorList := []evaluation.Evaluator{
		metrics.NewLengthEvaluator(20, 200),
		metrics.NewContainsEvaluator([]string{"answer"}, []string{"error"}),
	}

	for _, modelInfo := range models {
		fmt.Printf("🔍 Testing %s...\n", modelInfo.name)

		config := &evaluation.RunConfig{Verbose: false, Parallel: false, MaxWorkers: 1}
		results, err := evaluation.NewRunner().Run(ctx, modelInfo.client, ds, evaluatorList, config)
		if err != nil {
			log.Printf("❌ %s evaluation failed: %v", modelInfo.name, err)
			continue
		}

		summary := results.Summary
		passRate := float64(summary.PassedTestCases) / float64(summary.TotalTestCases) * 100
		fmt.Printf("   Pass rate: %.1f%%\n", passRate)
		fmt.Printf("   Avg execution time: %v\n", summary.TotalExecutionTime/time.Duration(summary.TotalTestCases))
	}
}

// Example 3: Temperature effects on response quality
func temperatureEffects() {
	ctx := context.Background()
	ds := createCreativeDataset()
	apiKey := os.Getenv("OPENAI_API_KEY")

	// Test different temperature settings
	temperatures := []float64{0.0, 0.5, 1.0, 1.5}

	evaluatorList := []evaluation.Evaluator{
		metrics.NewLengthEvaluator(30, 150),
		metrics.NewContainsEvaluator([]string{"creative", "unique", "interesting"}, []string{"error", "failed"}),
	}

	for _, temp := range temperatures {
		fmt.Printf("🌡️  Testing temperature %.1f...\n", temp)

		// Note: Temperature configuration would require extended client implementation
		// For this example, we'll use the basic client
		client := openai.NewClient("", apiKey, "gpt-3.5-turbo")

		config := &evaluation.RunConfig{Verbose: false, Parallel: false, MaxWorkers: 1}
		results, err := evaluation.NewRunner().Run(ctx, client, ds, evaluatorList, config)
		if err != nil {
			log.Printf("❌ Temperature %.1f evaluation failed: %v", temp, err)
			continue
		}

		// Display evaluation scores
		for evalName, avgScore := range results.Summary.AverageScores {
			fmt.Printf("   %s: %.3f\n", evalName, avgScore)
		}
	}
}

// Example 4: Custom configuration options
func customConfiguration() {
	ctx := context.Background()
	apiKey := os.Getenv("OPENAI_API_KEY")

	// Create client with custom base URL (e.g., for OpenAI-compatible APIs)
	client := openai.NewClient("https://api.openai.com/v1", apiKey, "gpt-3.5-turbo")

	// Test with message-based generation
	messages := []core.Message{
		{Role: "system", Content: "You are a helpful assistant that provides concise answers."},
		{Role: "user", Content: "Explain quantum computing in simple terms."},
	}

	response, err := client.GenerateWithMessages(ctx, messages)
	if err != nil {
		log.Printf("❌ Message generation failed: %v", err)
		return
	}

	fmt.Printf("✅ Custom Configuration Response:\n")
	fmt.Printf("   Length: %d characters\n", len(response))
	fmt.Printf("   Preview: %.100s...\n", response)
}

// CreativityEvaluator - Custom evaluator for creativity assessment
type CreativityEvaluator struct {
	metrics.BaseEvaluator
}

func NewCreativityEvaluator() *CreativityEvaluator {
	return &CreativityEvaluator{
		BaseEvaluator: metrics.BaseEvaluator{},
	}
}

func (e *CreativityEvaluator) Name() string {
	return "Creativity"
}

func (e *CreativityEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	// Simple creativity metrics based on variety of words and concepts
	words := len(strings.Fields(output))
	uniqueWords := len(getUniqueWords(output))

	// Creativity score based on vocabulary diversity
	var creativityScore float64
	if words > 0 {
		creativityScore = float64(uniqueWords) / float64(words)
	}

	// Bonus for certain creative indicators
	creativeWords := []string{"unique", "innovative", "creative", "imagine", "novel", "original"}
	bonusScore := 0.0
	for _, word := range creativeWords {
		if strings.Contains(strings.ToLower(output), word) {
			bonusScore += 0.1
		}
	}

	finalScore := creativityScore + bonusScore
	if finalScore > 1.0 {
		finalScore = 1.0
	}

	passed := finalScore >= 0.6
	explanation := fmt.Sprintf("Creativity score: %.3f (unique words: %d/%d)", finalScore, uniqueWords, words)

	return evaluation.EvaluationResult{
		Score:       finalScore,
		Passed:      passed,
		Explanation: explanation,
		Metadata: map[string]interface{}{
			"total_words":  words,
			"unique_words": uniqueWords,
			"diversity":    creativityScore,
			"bonus_score":  bonusScore,
		},
	}, nil
}

// Helper function to get unique words
func getUniqueWords(text string) map[string]bool {
	words := strings.Fields(strings.ToLower(text))
	unique := make(map[string]bool)
	for _, word := range words {
		unique[word] = true
	}
	return unique
}

// Helper functions to create test datasets
func createTestDataset() *evaluation.Dataset {
	return &evaluation.Dataset{
		Name: "openai-test",
		TestCases: []evaluation.TestCase{
			{
				ID:             "1",
				Input:          "What is artificial intelligence?",
				ExpectedOutput: "AI is a field of computer science focused on creating systems that can perform tasks that typically require human intelligence.",
			},
			{
				ID:             "2",
				Input:          "Explain the benefits of cloud computing",
				ExpectedOutput: "Cloud computing provides scalability, cost-effectiveness, and accessibility for modern applications.",
			},
		},
	}
}

func createCreativeDataset() *evaluation.Dataset {
	return &evaluation.Dataset{
		Name: "creativity-test",
		TestCases: []evaluation.TestCase{
			{
				ID:             "1",
				Input:          "Write a creative story about a robot learning to paint",
				ExpectedOutput: "A creative and engaging story about artistic discovery.",
			},
			{
				ID:             "2",
				Input:          "Imagine a unique solution to traffic congestion",
				ExpectedOutput: "An innovative and practical approach to urban transportation.",
			},
		},
	}
}
