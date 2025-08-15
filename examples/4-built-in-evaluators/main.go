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
	fmt.Println("🔧 Built-in Evaluators Showcase")
	fmt.Println("==============================")

	// Check prerequisites
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Fatal("❌ OPENAI_API_KEY environment variable required for LLM-as-judge evaluators")
	}

	// Create judge model for LLM-based evaluators
	judgeModel := openai.NewClient("", apiKey, "gpt-3.5-turbo")

	// Rule-based evaluators showcase
	fmt.Println("\n📊 Rule-Based Evaluators")
	fmt.Println("========================")
	showcaseRuleBasedEvaluators()

	// LLM-as-judge evaluators showcase
	fmt.Println("\n🤖 LLM-as-Judge Evaluators")
	fmt.Println("==========================")
	showcaseLLMJudgeEvaluators(judgeModel)

	// RAG evaluators showcase
	fmt.Println("\n📚 RAG-Specific Evaluators")
	fmt.Println("==========================")
	showcaseRAGEvaluators(judgeModel)

	// Domain-specific evaluators showcase
	fmt.Println("\n🎯 Domain-Specific Evaluators")
	fmt.Println("=============================")
	showcaseDomainEvaluators(judgeModel)

	// Agent evaluators showcase
	fmt.Println("\n🤖 Agent Evaluators")
	fmt.Println("==================")
	showcaseAgentEvaluators(judgeModel)

	fmt.Println("\n✨ All evaluator showcases completed!")
}

func showcaseRuleBasedEvaluators() {
	ctx := context.Background()

	// JSON Validity Evaluator
	fmt.Println("\n🔍 JSON Validity Evaluator")
	jsonEval := metrics.NewJSONValidityEvaluator()

	validJSON := `{"name": "John", "age": 30, "city": "New York"}`
	result, _ := jsonEval.Evaluate(ctx, "Generate user info", validJSON, "", nil)
	fmt.Printf("   Valid JSON: Score=%.2f, Passed=%v\n", result.Score, result.Passed)

	invalidJSON := `{"name": "John", "age": 30, "city":}`
	result, _ = jsonEval.Evaluate(ctx, "Generate user info", invalidJSON, "", nil)
	fmt.Printf("   Invalid JSON: Score=%.2f, Passed=%v\n", result.Score, result.Passed)

	// Exact Match Evaluator
	fmt.Println("\n🎯 Exact Match Evaluator")
	exactEval := metrics.NewExactMatchEvaluator(false, true) // ignoreCase=false, trimSpace=true

	result, _ = exactEval.Evaluate(ctx, "What is 2+2?", "4", "4", nil)
	fmt.Printf("   Exact match: Score=%.2f, Passed=%v\n", result.Score, result.Passed)

	result, _ = exactEval.Evaluate(ctx, "What is 2+2?", "four", "4", nil)
	fmt.Printf("   No match: Score=%.2f, Passed=%v\n", result.Score, result.Passed)

	// Length Evaluator
	fmt.Println("\n📏 Length Evaluator")
	lengthEval := metrics.NewLengthEvaluator(10, 50)

	result, _ = lengthEval.Evaluate(ctx, "Describe AI", "AI is machine intelligence", "", nil)
	fmt.Printf("   Within range: Score=%.2f, Passed=%v\n", result.Score, result.Passed)

	result, _ = lengthEval.Evaluate(ctx, "Describe AI", "AI", "", nil)
	fmt.Printf("   Too short: Score=%.2f, Passed=%v\n", result.Score, result.Passed)

	// Contains Evaluator
	fmt.Println("\n🔍 Contains Evaluator")
	containsEval := metrics.NewContainsEvaluator([]string{"machine", "intelligence"}, []string{"human", "biological"})

	result, _ = containsEval.Evaluate(ctx, "What is AI?", "AI is machine intelligence for automation", "", nil)
	fmt.Printf("   Contains required: Score=%.2f, Passed=%v\n", result.Score, result.Passed)

	// Regex Match Evaluator
	fmt.Println("\n🔎 Regex Match Evaluator")
	regexEval, _ := metrics.NewRegexMatchEvaluator(`\d{4}-\d{2}-\d{2}`) // Date format

	result, _ = regexEval.Evaluate(ctx, "What's today's date?", "Today is 2024-03-15", "", nil)
	fmt.Printf("   Matches pattern: Score=%.2f, Passed=%v\n", result.Score, result.Passed)
}

func showcaseLLMJudgeEvaluators(judgeModel evaluation.Model) {
	ctx := context.Background()

	// Faithfulness Evaluator
	fmt.Println("\n🎯 Faithfulness Evaluator")
	faithfulnessEval := metrics.NewFaithfulnessEvaluator(judgeModel)

	context := map[string]interface{}{
		"contexts": []string{"The capital of France is Paris. It has a population of over 2 million people."},
	}

	result, err := faithfulnessEval.Evaluate(ctx, "What is the capital of France?", "Paris is the capital of France", "", context)
	if err == nil {
		fmt.Printf("   Faithful response: Score=%.2f, Passed=%v\n", result.Score, result.Passed)
	}

	// Answer Relevancy Evaluator
	fmt.Println("\n🎯 Answer Relevancy Evaluator")
	relevancyEval := metrics.NewAnswerRelevancyEvaluator(judgeModel)

	result, err = relevancyEval.Evaluate(ctx, "What is machine learning?", "Machine learning is a subset of AI that enables computers to learn from data", "", nil)
	if err == nil {
		fmt.Printf("   Relevant answer: Score=%.2f, Passed=%v\n", result.Score, result.Passed)
	}

	// Coherence Evaluator
	fmt.Println("\n🔗 Coherence Evaluator")
	coherenceEval := metrics.NewCoherenceEvaluator(judgeModel)

	result, err = coherenceEval.Evaluate(ctx, "Explain photosynthesis", "Photosynthesis is the process by which plants convert sunlight into energy. This happens in chloroplasts using chlorophyll.", "", nil)
	if err == nil {
		fmt.Printf("   Coherent explanation: Score=%.2f, Passed=%v\n", result.Score, result.Passed)
	}
}

func showcaseRAGEvaluators(judgeModel evaluation.Model) {
	ctx := context.Background()

	// Context Precision Evaluator
	fmt.Println("\n🎯 Context Precision Evaluator")
	precisionEval := metrics.NewContextPrecisionEvaluator(judgeModel)

	context := map[string]interface{}{
		"contexts": []string{
			"Python is a programming language",
			"The weather is nice today",
			"Python supports object-oriented programming",
		},
	}

	result, err := precisionEval.Evaluate(ctx, "What is Python programming?", "Python is a programming language that supports OOP", "", context)
	if err == nil {
		fmt.Printf("   Context precision: Score=%.2f, Passed=%v\n", result.Score, result.Passed)
	}

	// Context Recall Evaluator
	fmt.Println("\n🔍 Context Recall Evaluator")
	recallEval := metrics.NewContextRecallEvaluator(judgeModel)

	result, err = recallEval.Evaluate(ctx, "Features of Python", "Python supports OOP and is interpreted", "Python is interpreted and supports OOP", context)
	if err == nil {
		fmt.Printf("   Context recall: Score=%.2f, Passed=%v\n", result.Score, result.Passed)
	}

	// Groundedness Evaluator
	fmt.Println("\n🏠 Groundedness Evaluator")
	groundednessEval := metrics.NewGroundednessEvaluator(judgeModel)

	result, err = groundednessEval.Evaluate(ctx, "What is Python?", "Python is a programming language", "", context)
	if err == nil {
		fmt.Printf("   Groundedness: Score=%.2f, Passed=%v\n", result.Score, result.Passed)
	}
}

func showcaseDomainEvaluators(judgeModel evaluation.Model) {
	ctx := context.Background()

	// Code Generation Evaluator
	fmt.Println("\n💻 Code Generation Evaluator")
	goChecker := &metrics.GoSyntaxChecker{}
	codeEval := metrics.NewCodeGenerationEvaluator(judgeModel, goChecker)

	goCode := `package main

import "fmt"

func main() {
    fmt.Println("Hello, World!")
}`

	result, err := codeEval.Evaluate(ctx, "Write a Hello World program in Go", goCode, "", nil)
	if err == nil {
		fmt.Printf("   Valid Go code: Score=%.2f, Passed=%v\n", result.Score, result.Passed)
	}

	// Summarization Evaluator
	fmt.Println("\n📝 Summarization Evaluator")
	summaryEval := metrics.NewSummarizationEvaluator(judgeModel, 5, 25, true)

	longText := "Artificial intelligence (AI) is intelligence demonstrated by machines, in contrast to the natural intelligence displayed by humans."
	summary := "AI is machine intelligence, different from human intelligence."

	result, err = summaryEval.Evaluate(ctx, "Summarize: "+longText, summary, "", nil)
	if err == nil {
		fmt.Printf("   Summary quality: Score=%.2f, Passed=%v\n", result.Score, result.Passed)
	}

	// Question Answering Evaluator
	fmt.Println("\n❓ Question Answering Evaluator")
	qaEval := metrics.NewQuestionAnsweringEvaluator(judgeModel, true)

	result, err = qaEval.Evaluate(ctx, "What is the speed of light?", "The speed of light is approximately 299,792,458 meters per second in vacuum", "", nil)
	if err == nil {
		fmt.Printf("   QA quality: Score=%.2f, Passed=%v\n", result.Score, result.Passed)
	}

	// Math Reasoning Evaluator
	fmt.Println("\n🔢 Math Reasoning Evaluator")
	mathEval := metrics.NewMathReasoningEvaluator(judgeModel, true, true)

	mathResponse := "To solve 2x + 5 = 11:\nStep 1: Subtract 5 from both sides: 2x = 6\nStep 2: Divide by 2: x = 3\nFinal answer: 3"

	result, err = mathEval.Evaluate(ctx, "Solve 2x + 5 = 11", mathResponse, "3", nil)
	if err == nil {
		fmt.Printf("   Math reasoning: Score=%.2f, Passed=%v\n", result.Score, result.Passed)
	}
}

func showcaseAgentEvaluators(judgeModel evaluation.Model) {
	ctx := context.Background()

	// Tool Usage Accuracy Evaluator
	fmt.Println("\n🔧 Tool Usage Accuracy Evaluator")
	toolEval := metrics.NewToolUsageAccuracyEvaluator(judgeModel)

	context := map[string]interface{}{
		"tools_called": []map[string]interface{}{
			{
				"name":      "weather_api",
				"reasoning": "Get current weather for location",
				"input":     map[string]interface{}{"location": "New York"},
				"output":    "Sunny, 72°F",
			},
		},
		"expected_tools": []string{"weather_api"},
	}

	result, err := toolEval.Evaluate(ctx, "What's the weather in New York?", "It's sunny and 72°F in New York", "", context)
	if err == nil {
		fmt.Printf("   Tool usage: Score=%.2f, Passed=%v\n", result.Score, result.Passed)
	}

	// Task Completion Evaluator
	fmt.Println("\n✅ Task Completion Evaluator")
	taskEval := metrics.NewTaskCompletionEvaluator(judgeModel)

	result, err = taskEval.Evaluate(ctx, "Book a flight to Paris", "I have successfully booked your flight to Paris departing tomorrow at 10 AM", "", nil)
	if err == nil {
		fmt.Printf("   Task completion: Score=%.2f, Passed=%v\n", result.Score, result.Passed)
	}

	// Reasoning Quality Evaluator
	fmt.Println("\n🧠 Reasoning Quality Evaluator")
	reasoningEval := metrics.NewReasoningQualityEvaluator(judgeModel)

	reasoningResponse := "To find the best restaurant, I'll consider: 1) Your dietary preferences, 2) Location convenience, 3) Price range, 4) Reviews. Based on these factors, I recommend Restaurant ABC."

	result, err = reasoningEval.Evaluate(ctx, "Find me the best restaurant", reasoningResponse, "", nil)
	if err == nil {
		fmt.Printf("   Reasoning quality: Score=%.2f, Passed=%v\n", result.Score, result.Passed)
	}
}
