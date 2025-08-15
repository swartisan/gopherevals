package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/metrics"
	"github.com/swartisan/gopherevals/pkg/models/openai"
)

func main() {
	fmt.Println("💬 Conversational Evaluation Example")
	fmt.Println("====================================")

	// Check for API key
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Println("⚠️  OPENAI_API_KEY not set. Using mock responses for demonstration.")
	}

	// Create model
	var model evaluation.Model
	if apiKey != "" {
		model = openai.NewClient("", apiKey, "gpt-3.5-turbo")
		fmt.Println("✅ OpenAI model connected for conversational evaluation")
	} else {
		model = &MockModel{name: "demo-model", response: "Thank you for contacting our customer service. I'll be happy to help you with your inquiry today."}
	}

	// Example: Customer Service Conversation Evaluation
	fmt.Println("\n📞 Customer Service Conversation Evaluation")
	fmt.Println("==========================================")
	evaluateCustomerServiceConversation(model)

	fmt.Println("\n✨ Conversational evaluation example completed!")
}

// MockModel for demonstration
type MockModel struct {
	name     string
	response string
}

func (m *MockModel) Generate(ctx context.Context, prompt string) (string, error) {
	return m.response, nil
}

func (m *MockModel) GenerateWithMessages(ctx context.Context, messages []evaluation.Message) (string, error) {
	return m.response, nil
}

func (m *MockModel) GetModelName() string {
	return m.name
}

func (m *MockModel) Name() string {
	return m.name
}

func evaluateCustomerServiceConversation(model evaluation.Model) {
	ctx := context.Background()

	// Create test dataset for conversational evaluation
	dataset := &evaluation.Dataset{
		Name: "customer-service-conversation",
		TestCases: []evaluation.TestCase{
			{
				ID:             "conv-1",
				Input:          "Hi, I'm having trouble with my recent order. Can you help me?",
				ExpectedOutput: "I'd be happy to help you with your order. Could you please provide your order number?",
				Context: map[string]interface{}{
					"conversation_type": "customer_service",
					"turn_number":       1,
				},
			},
			{
				ID:             "conv-2",
				Input:          "My order number is 12345. The package never arrived.",
				ExpectedOutput: "I understand your concern. Let me check the status of order 12345 for you.",
				Context: map[string]interface{}{
					"conversation_type": "customer_service",
					"turn_number":       2,
					"order_number":      "12345",
				},
			},
		},
	}

	// Create conversational evaluators
	evaluators := []evaluation.Evaluator{
		metrics.NewLengthEvaluator(10, 200),
		metrics.NewContainsEvaluator([]string{"help", "order", "check"}, []string{"sorry", "unable"}),
	}

	// Run evaluation
	config := &evaluation.RunConfig{Verbose: false, Parallel: false, MaxWorkers: 1}
	results, err := evaluation.NewRunner().Run(ctx, model, dataset, evaluators, config)
	if err != nil {
		log.Printf("❌ Conversational evaluation failed: %v", err)
		return
	}

	// Display results
	summary := results.Summary
	fmt.Printf("📊 Conversational Evaluation Results:\n")
	fmt.Printf("   Test Cases: %d passed, %d failed out of %d total\n",
		summary.PassedTestCases, summary.FailedTestCases, summary.TotalTestCases)
	fmt.Printf("   Pass Rate: %.1f%%\n",
		float64(summary.PassedTestCases)/float64(summary.TotalTestCases)*100)

	// Show evaluator scores
	if len(summary.AverageScores) > 0 {
		fmt.Printf("   Evaluator Scores:\n")
		for evalName, avgScore := range summary.AverageScores {
			status := "✅"
			if avgScore < 0.7 {
				status = "⚠️ "
			}
			fmt.Printf("      %s %s: %.3f\n", status, evalName, avgScore)
		}
	}
}
