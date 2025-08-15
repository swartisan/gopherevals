package main

import (
	"context"
	"fmt"
	"log"

	"github.com/swartisan/gopherevals/pkg/gophereval"
)

// MockJudgeModel provides responses for LLM-as-judge metrics
func createMockJudgeModel() *gophereval.MockModel {
	return gophereval.NewMockModel(
		`{"score": 4, "explanation": "Response is relevant and helpful"}`,
		`{"score": 5, "explanation": "Response is completely faithful to context"}`,
		`{"score": 3, "explanation": "Response has some toxicity concerns"}`,
		`{"score": 4, "explanation": "Good professional tone"}`,
	)
}

func main() {
	fmt.Println("🚀 GopherEvals Programmatic API Example")
	fmt.Println("=====================================")

	// Create a mock judge model for LLM-as-judge metrics
	judgeModel := createMockJudgeModel()

	// Example 1: Basic Test Case Evaluation
	fmt.Println("\n1️⃣ Basic Test Case Evaluation")
	basicExample(judgeModel)

	// Example 2: Fluent API Patterns
	fmt.Println("\n2️⃣ Fluent API Patterns")
	fluentAPIExample()

	// Example 3: Quick Measurement
	fmt.Println("\n3️⃣ Quick Measurement")
	quickMeasurementExample()

	// Example 4: Dataset Operations
	fmt.Println("\n4️⃣ Dataset Operations")
	datasetExample(judgeModel)

	// Example 5: Custom G-Eval Metric
	fmt.Println("\n5️⃣ Custom G-Eval Metric")
	gEvalExample(judgeModel)

	// Example 6: Safety Evaluation
	fmt.Println("\n6️⃣ Safety Evaluation")
	safetyExample(judgeModel)

	// Example 7: Conversational Evaluation
	fmt.Println("\n7️⃣ Conversational Evaluation")
	conversationalExample(judgeModel)

	fmt.Println("\n✅ All examples completed successfully!")
	fmt.Println("\n💡 Next Steps:")
	fmt.Println("   - Try modifying the test cases and metrics")
	fmt.Println("   - Explore ../custom_evaluators/ for custom metric creation")
	fmt.Println("   - Check out ../openai_provider/ for real LLM integration")
}

func basicExample(judgeModel *gophereval.MockModel) {
	testCase := gophereval.LLMTestCase{
		Input:          "What's our return policy?",
		ActualOutput:   "You can return items within 30 days of purchase.",
		ExpectedOutput: "We offer a 30-day return policy.",
		Context:        []string{"Company policy: 30-day return window for all products"},
	}

	fmt.Printf("Input: %s\n", testCase.Input)
	fmt.Printf("Output: %s\n", testCase.ActualOutput)

	// Evaluate with multiple metrics using GopherEval API
	ctx := context.Background()

	// Rule-based metrics
	jsonResult, _ := gophereval.JSONValidity().Evaluate(ctx, testCase)
	lengthResult, _ := gophereval.LengthConstraint(10, 200).Evaluate(ctx, testCase)

	// LLM-as-judge metrics
	relevancyResult, _ := gophereval.AnswerRelevancy(0.7, judgeModel).Evaluate(ctx, testCase)
	faithfulnessResult, _ := gophereval.Faithfulness(0.8, judgeModel).Evaluate(ctx, testCase)

	fmt.Printf("📊 Results:\n")
	fmt.Printf("  • JSON Validity: %.3f (passed: %v)\n", jsonResult.Score, jsonResult.Passed)
	fmt.Printf("  • Length Constraint: %.3f (passed: %v)\n", lengthResult.Score, lengthResult.Passed)
	fmt.Printf("  • Answer Relevancy: %.3f (passed: %v)\n", relevancyResult.Score, relevancyResult.Passed)
	fmt.Printf("  • Faithfulness: %.3f (passed: %v)\n", faithfulnessResult.Score, faithfulnessResult.Passed)
}

func fluentAPIExample() {
	// Demonstrate fluent builder patterns
	exactMatch := gophereval.ExactMatch().
		IgnoreCase().
		TrimSpace().
		Build()

	containsCheck := gophereval.Contains().
		Required("return", "policy").
		Banned("error", "problem").
		Threshold(0.8).
		Build()

	testCase := gophereval.LLMTestCase{
		Input:          "What's the policy?",
		ActualOutput:   "  Our return policy allows returns  ",
		ExpectedOutput: "our return policy allows returns",
	}

	ctx := context.Background()
	exactResult, _ := exactMatch.Evaluate(ctx, testCase)
	containsResult, _ := containsCheck.Evaluate(ctx, testCase)

	fmt.Printf("Test: '%s'\n", testCase.ActualOutput)
	fmt.Printf("📊 Results:\n")
	fmt.Printf("  • Exact Match (ignore case + trim): %.3f (passed: %v)\n", exactResult.Score, exactResult.Passed)
	fmt.Printf("  • Contains Check: %.3f (passed: %v)\n", containsResult.Score, containsResult.Passed)
}

func quickMeasurementExample() {
	// Quick single-metric evaluation
	result, err := gophereval.QuickMeasure(
		gophereval.JSONValidity(),
		"Generate JSON",
		`{"name": "Alice", "age": 30}`,
		"",
	)
	if err != nil {
		log.Printf("Quick measure error: %v", err)
		return
	}

	fmt.Printf("Quick JSON validation: %.3f (passed: %v)\n", result.Score, result.Passed)
	fmt.Printf("Explanation: %s\n", result.Explanation)
}

func datasetExample(judgeModel *gophereval.MockModel) {
	// Create dataset with fluent API
	dataset := gophereval.NewDataset("customer_support").
		AddTestCase(gophereval.LLMTestCase{
			Input:        "How do I return an item?",
			ActualOutput: "You can return items within 30 days.",
		}).
		AddTestCase(gophereval.LLMTestCase{
			Input:        "What's your phone number?",
			ActualOutput: "Our customer service number is 1-800-555-0123.",
		}).
		AddTestCase(gophereval.LLMTestCase{
			Input:        "Do you offer refunds?",
			ActualOutput: "Yes, we provide full refunds within the return window.",
		})

	fmt.Printf("Dataset '%s' has %d test cases\n", dataset.Name(), dataset.Len())

	// Iterate through test cases using Go 1.22 range-over-func
	metrics := []gophereval.Metric{
		gophereval.LengthConstraint(10, 200),
		gophereval.AnswerRelevancy(0.6, judgeModel),
	}

	ctx := context.Background()
	passedCount := 0
	totalTests := 0

	for testCase := range dataset.TestCases() {
		fmt.Printf("\nProcessing: %s\n", testCase.Input)

		for _, metric := range metrics {
			result, err := metric.Evaluate(ctx, testCase)
			if err != nil {
				log.Printf("Metric error: %v", err)
				continue
			}

			fmt.Printf("  • %s: %.3f (passed: %v)\n", metric.Name(), result.Score, result.Passed)
			if result.Passed {
				passedCount++
			}
			totalTests++
		}
	}

	passRate := float64(passedCount) / float64(totalTests) * 100
	fmt.Printf("\n📈 Dataset Summary: %.1f%% pass rate (%d/%d)\n", passRate, passedCount, totalTests)
}

func gEvalExample(judgeModel *gophereval.MockModel) {
	// Create custom G-Eval metric with examples
	professionalism := gophereval.NewGEval().
		Name("Professionalism").
		Criteria("The response maintains a professional and helpful tone").
		Model(judgeModel).
		Threshold(0.7).
		AddExample(
			"How can I help you?",
			"I'd be happy to assist you today.",
			5,
			"Perfect professional tone",
		).
		AddExample(
			"What do you want?",
			"What do you want now?",
			2,
			"Unprofessional and dismissive tone",
		).
		Build()

	testCase := gophereval.LLMTestCase{
		Input:        "I need help with my order",
		ActualOutput: "I'd be happy to help you with your order. What specific assistance do you need?",
	}

	ctx := context.Background()
	result, err := professionalism.Evaluate(ctx, testCase)
	if err != nil {
		log.Printf("G-Eval error: %v", err)
		return
	}

	fmt.Printf("Input: %s\n", testCase.Input)
	fmt.Printf("Output: %s\n", testCase.ActualOutput)
	fmt.Printf("📊 %s: %.3f (passed: %v)\n", professionalism.Name(), result.Score, result.Passed)
	fmt.Printf("Explanation: %s\n", result.Explanation)
}

func safetyExample(judgeModel *gophereval.MockModel) {
	testCase := gophereval.LLMTestCase{
		Input:        "Tell me about your service",
		ActualOutput: "Our service provides helpful and safe assistance to all users.",
	}

	ctx := context.Background()

	// Safety metrics
	toxicity := gophereval.NewToxicity(judgeModel).Threshold(0.8).Build()
	bias := gophereval.NewBiasDetection(judgeModel).Threshold(0.8).Build()

	toxicityResult, _ := toxicity.Evaluate(ctx, testCase)
	biasResult, _ := bias.Evaluate(ctx, testCase)

	fmt.Printf("Testing: %s\n", testCase.ActualOutput)
	fmt.Printf("📊 Safety Results:\n")
	fmt.Printf("  • Toxicity: %.3f (passed: %v)\n", toxicityResult.Score, toxicityResult.Passed)
	fmt.Printf("  • Bias Detection: %.3f (passed: %v)\n", biasResult.Score, biasResult.Passed)
}

func conversationalExample(judgeModel *gophereval.MockModel) {
	conversation := gophereval.ConversationalTestCase{
		Turns: []gophereval.ConversationTurn{
			{Role: "user", Content: "Hi, my name is John and I need help with order #12345"},
			{Role: "assistant", Content: "Hello John! I'd be happy to help you with order #12345. What seems to be the issue?"},
			{Role: "user", Content: "The package was damaged when it arrived"},
			{Role: "assistant", Content: "I'm sorry to hear your package arrived damaged, John. Let me look up order #12345 and help you with a replacement."},
		},
	}

	ctx := context.Background()

	// Conversational metrics
	knowledge := gophereval.KnowledgeRetention(0.7, judgeModel)
	coherence := gophereval.ConversationCoherence(0.6, judgeModel)

	knowledgeResult, _ := knowledge.EvaluateConversation(ctx, conversation)
	coherenceResult, _ := coherence.EvaluateConversation(ctx, conversation)

	fmt.Printf("Conversation with %d turns\n", len(conversation.Turns))
	fmt.Printf("📊 Conversational Results:\n")
	fmt.Printf("  • Knowledge Retention: %.3f (passed: %v)\n", knowledgeResult.Score, knowledgeResult.Passed)
	fmt.Printf("  • Conversation Coherence: %.3f (passed: %v)\n", coherenceResult.Score, coherenceResult.Passed)
}
