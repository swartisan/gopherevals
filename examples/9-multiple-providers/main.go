package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/metrics"
	"github.com/swartisan/gopherevals/pkg/models/bedrock"
	"github.com/swartisan/gopherevals/pkg/models/openai"
)

func main() {
	fmt.Println("🌐 Multiple Providers Integration Example")
	fmt.Println("========================================")

	// Initialize test dataset
	dataset := createTestDataset()

	// Initialize models from different providers
	models := initializeModels()

	// Create evaluators for comparison
	evaluatorList := []evaluation.Evaluator{
		metrics.NewLengthEvaluator(20, 500),
		metrics.NewContainsEvaluator([]string{"provide", "answer", "information"}, []string{"error", "fail"}),
	}

	// If we have judge models, add LLM-based evaluators
	if judgeModel := getJudgeModel(models); judgeModel != nil {
		evaluatorList = append(evaluatorList,
			metrics.NewAnswerRelevancyEvaluator(judgeModel),
			metrics.NewCoherenceEvaluator(judgeModel),
		)
	}

	// Compare models across providers
	fmt.Println("\n📊 Model Comparison Across Providers")
	fmt.Println("====================================")

	results := make(map[string]*evaluation.Run)

	for providerName, model := range models {
		fmt.Printf("\n🔍 Testing %s...\n", providerName)

		config := &evaluation.RunConfig{Verbose: false, Parallel: false, MaxWorkers: 2} // Be gentle with API limits

		result, err := evaluation.NewRunner().Run(context.Background(), model, dataset, evaluatorList, config)
		if err != nil {
			log.Printf("❌ %s evaluation failed: %v", providerName, err)
			continue
		}

		results[providerName] = result
		displayResults(providerName, result)
	}

	// Generate comparison report
	fmt.Println("\n📈 Provider Comparison Report")
	fmt.Println("============================")
	generateComparisonReport(results)

	fmt.Println("\n✨ Multiple provider evaluation completed!")
}

func initializeModels() map[string]evaluation.Model {
	models := make(map[string]evaluation.Model)

	// OpenAI Models
	if apiKey := os.Getenv("OPENAI_API_KEY"); apiKey != "" {
		models["OpenAI GPT-3.5"] = openai.NewClient("", apiKey, "gpt-3.5-turbo")

		// Uncomment if you have access to GPT-4
		// models["OpenAI GPT-4"] = openai.NewClient("", apiKey, "gpt-4")

		fmt.Println("✅ OpenAI models initialized")
	} else {
		fmt.Println("⚠️  OPENAI_API_KEY not found - skipping OpenAI models")
	}

	// AWS Bedrock Models
	if region := os.Getenv("AWS_REGION"); region != "" {
		// Check if we have AWS credentials
		if client, err := bedrock.NewClient(region, "anthropic.claude-3-haiku-20240307-v1:0"); err == nil {
			models["AWS Anthropic Haiku"] = client

			if client2, err2 := bedrock.NewClient(region, "anthropic.claude-3-sonnet-20240229-v1:0"); err2 == nil {
				models["AWS Anthropic Sonnet"] = client2
			}

			fmt.Println("✅ AWS Bedrock models initialized")
		} else {
			fmt.Printf("⚠️  AWS credentials not configured - skipping Bedrock models: %v\n", err)
		}
	} else {
		fmt.Println("⚠️  AWS_REGION not found - skipping Bedrock models")
	}

	// OpenAI-Compatible APIs (Local or Custom)
	if baseURL := os.Getenv("OPENAI_COMPATIBLE_URL"); baseURL != "" {
		if apiKey := os.Getenv("OPENAI_COMPATIBLE_KEY"); apiKey != "" {
			models["Compatible API"] = openai.NewClient(baseURL, apiKey, "gpt-3.5-turbo")
			fmt.Println("✅ OpenAI-compatible API initialized")
		}
	}

	if len(models) == 0 {
		fmt.Println("❌ No models configured. Please set environment variables:")
		fmt.Println("   - OPENAI_API_KEY for OpenAI")
		fmt.Println("   - AWS_REGION + AWS credentials for Bedrock")
		fmt.Println("   - OPENAI_COMPATIBLE_URL + OPENAI_COMPATIBLE_KEY for custom APIs")
		os.Exit(1)
	}

	return models
}

func getJudgeModel(models map[string]evaluation.Model) evaluation.Model {
	// Use the first available model as judge
	for _, model := range models {
		return model
	}
	return nil
}

func createTestDataset() *evaluation.Dataset {
	return &evaluation.Dataset{
		Name: "multi-provider-test",
		TestCases: []evaluation.TestCase{
			{
				ID:             "1",
				Input:          "Explain artificial intelligence in simple terms.",
				ExpectedOutput: "AI is technology that enables machines to simulate human intelligence and decision-making.",
			},
			{
				ID:             "2",
				Input:          "What are the benefits of cloud computing?",
				ExpectedOutput: "Cloud computing offers scalability, cost-efficiency, accessibility, and reduced maintenance overhead.",
			},
			{
				ID:             "3",
				Input:          "How does machine learning work?",
				ExpectedOutput: "Machine learning uses algorithms to find patterns in data and make predictions or decisions automatically.",
			},
			{
				ID:             "4",
				Input:          "What is the difference between supervised and unsupervised learning?",
				ExpectedOutput: "Supervised learning uses labeled data to train models, while unsupervised learning finds patterns in unlabeled data.",
			},
			{
				ID:             "5",
				Input:          "Describe the importance of data privacy.",
				ExpectedOutput: "Data privacy protects personal information, maintains trust, and ensures compliance with regulations.",
			},
		},
	}
}

func displayResults(providerName string, result *evaluation.Run) {
	summary := result.Summary

	fmt.Printf("   📊 Results for %s:\n", providerName)
	fmt.Printf("      Test Cases: %d passed, %d failed out of %d total\n",
		summary.PassedTestCases, summary.FailedTestCases, summary.TotalTestCases)

	fmt.Printf("      Pass Rate: %.1f%%\n",
		float64(summary.PassedTestCases)/float64(summary.TotalTestCases)*100)

	fmt.Printf("      Execution Time: %v\n", summary.TotalExecutionTime)

	fmt.Printf("      Average Response Time: %v\n",
		summary.TotalExecutionTime/time.Duration(summary.TotalTestCases))

	// Show evaluator scores
	if len(summary.AverageScores) > 0 {
		fmt.Printf("      Evaluator Scores:\n")
		for evalName, avgScore := range summary.AverageScores {
			fmt.Printf("        - %s: %.3f\n", evalName, avgScore)
		}
	}
}

func generateComparisonReport(results map[string]*evaluation.Run) {
	if len(results) < 2 {
		fmt.Println("Need at least 2 models to compare")
		return
	}

	// Find best performing model overall
	bestModel := ""
	bestPassRate := 0.0

	fmt.Printf("%-20s | %-10s | %-12s | %-15s | %-10s\n",
		"Provider", "Pass Rate", "Avg Time", "Total Time", "Test Cases")
	fmt.Println(strings.Repeat("-", 80))

	for providerName, result := range results {
		summary := result.Summary
		passRate := float64(summary.PassedTestCases) / float64(summary.TotalTestCases) * 100
		avgTime := summary.TotalExecutionTime / time.Duration(summary.TotalTestCases)

		fmt.Printf("%-20s | %8.1f%% | %10v | %13v | %8d\n",
			providerName, passRate, avgTime, summary.TotalExecutionTime, summary.TotalTestCases)

		if passRate > bestPassRate {
			bestPassRate = passRate
			bestModel = providerName
		}
	}

	fmt.Printf("\n🏆 Best performing model: %s (%.1f%% pass rate)\n", bestModel, bestPassRate)

	// Compare evaluator scores across models
	fmt.Println("\n📈 Evaluator Score Comparison")
	fmt.Println("============================")

	// Get all unique evaluator names
	evaluatorNames := make(map[string]bool)
	for _, result := range results {
		for evalName := range result.Summary.AverageScores {
			evaluatorNames[evalName] = true
		}
	}

	for evalName := range evaluatorNames {
		fmt.Printf("\n%s:\n", evalName)
		for providerName, result := range results {
			if score, exists := result.Summary.AverageScores[evalName]; exists {
				fmt.Printf("  %-20s: %.3f\n", providerName, score)
			}
		}
	}

	// Recommendations
	fmt.Println("\n💡 Recommendations")
	fmt.Println("==================")

	if bestPassRate >= 80 {
		fmt.Printf("✅ %s shows excellent performance (%.1f%% pass rate) and is recommended for production use.\n", bestModel, bestPassRate)
	} else if bestPassRate >= 60 {
		fmt.Printf("⚠️  %s shows good performance (%.1f%% pass rate) but may need evaluation tuning.\n", bestModel, bestPassRate)
	} else {
		fmt.Printf("❌ All models show suboptimal performance (<60%% pass rate). Consider:\n")
		fmt.Println("   - Adjusting evaluation criteria")
		fmt.Println("   - Improving prompts or model selection")
		fmt.Println("   - Adding more specific evaluators")
	}

	fmt.Println("\n📋 Consider the following factors when choosing a provider:")
	fmt.Println("   - Pass rate and quality scores")
	fmt.Println("   - Response time and throughput requirements")
	fmt.Println("   - Cost per token and usage patterns")
	fmt.Println("   - Compliance and data privacy requirements")
	fmt.Println("   - Model availability and reliability")
}
