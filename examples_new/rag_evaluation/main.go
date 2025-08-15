package main

import (
	"context"
	"fmt"
	"log"

	"github.com/swartisan/gopherevals/pkg/gophereval"
)

func createRAGJudgeModel() *gophereval.MockModel {
	return gophereval.NewMockModel(
		// Context precision responses
		`{"relevance_scores": [0.9, 0.8, 0.7], "precision_at_k": [1.0, 0.9, 0.85], "average_precision": 0.88}`,
		// Context recall responses
		`{"recall_score": 0.85, "missing_information": ["technical details"], "covered_aspects": ["definition", "applications", "examples"]}`,
		// Groundedness responses
		`{"groundedness_score": 0.9, "explanation": "Response is well-grounded in provided context"}`,
		// Answer relevancy responses
		`{"score": 4, "explanation": "Response directly addresses the question"}`,
		// Faithfulness responses
		`{"score": 5, "explanation": "Response is completely faithful to context"}`,
		// RAGAS composite responses
		`{"context_precision": 0.88, "context_recall": 0.85, "groundedness": 0.9, "answer_relevancy": 0.8}`,
	)
}

func main() {
	fmt.Println("🎯 RAG Evaluation Example")
	fmt.Println("========================")

	judgeModel := createRAGJudgeModel()

	// Example 1: Context Quality Evaluation
	fmt.Println("\n1️⃣ Context Quality Evaluation")
	contextQualityExample(judgeModel)

	// Example 2: Response Groundedness
	fmt.Println("\n2️⃣ Response Groundedness")
	groundednessExample(judgeModel)

	// Example 3: RAGAS Comprehensive
	fmt.Println("\n3️⃣ RAGAS Comprehensive Evaluation")
	ragasExample(judgeModel)

	// Example 4: RAG Dataset Evaluation
	fmt.Println("\n4️⃣ RAG Dataset Evaluation")
	datasetExample(judgeModel)

	fmt.Println("\n✅ RAG evaluation examples completed!")
	fmt.Println("\n💡 Next Steps:")
	fmt.Println("   - Adapt test cases to your document corpus")
	fmt.Println("   - Tune threshold values for your domain")
	fmt.Println("   - Explore context chunking strategies")
}

func contextQualityExample(judgeModel *gophereval.MockModel) {
	// RAG test case with retrieval context
	testCase := gophereval.LLMTestCase{
		Input:        "What is machine learning and how is it used in healthcare?",
		ActualOutput: "Machine learning is a subset of AI that enables computers to learn from data. In healthcare, it's used for diagnosis, drug discovery, and personalized treatment plans.",
		Context:      []string{"General AI and ML overview documents"},
		RetrievalContext: []string{
			"Machine learning is a method of data analysis that automates analytical model building",
			"Healthcare applications include medical imaging, drug discovery, and predictive analytics",
			"ML algorithms can identify patterns in patient data to improve diagnosis accuracy",
		},
	}

	ctx := context.Background()

	// Evaluate context quality
	precision := gophereval.NewContextualPrecision(0.7, judgeModel)
	recall := gophereval.NewContextualRecall(0.8, judgeModel)
	relevancy := gophereval.NewContextualRelevancy(0.7, judgeModel)

	precisionResult, _ := precision.Evaluate(ctx, testCase)
	recallResult, _ := recall.Evaluate(ctx, testCase)
	relevancyResult, _ := relevancy.Evaluate(ctx, testCase)

	fmt.Printf("Query: %s\n", testCase.Input)
	fmt.Printf("Retrieved %d context chunks\n", len(testCase.RetrievalContext))
	fmt.Printf("📊 Context Quality Results:\n")
	fmt.Printf("  • Context Precision: %.3f (passed: %v)\n", precisionResult.Score, precisionResult.Passed)
	fmt.Printf("  • Context Recall: %.3f (passed: %v)\n", recallResult.Score, recallResult.Passed)
	fmt.Printf("  • Context Relevancy: %.3f (passed: %v)\n", relevancyResult.Score, relevancyResult.Passed)
}

func groundednessExample(judgeModel *gophereval.MockModel) {
	testCases := []struct {
		name     string
		testCase gophereval.LLMTestCase
		expect   string
	}{
		{
			name: "Well-grounded response",
			testCase: gophereval.LLMTestCase{
				Input:        "What are the benefits of renewable energy?",
				ActualOutput: "Based on the provided context, renewable energy reduces carbon emissions and provides sustainable power generation.",
				Context:      []string{"Renewable energy sources like solar and wind reduce carbon footprint", "Sustainable energy is crucial for environmental protection"},
			},
			expect: "high groundedness",
		},
		{
			name: "Poorly-grounded response",
			testCase: gophereval.LLMTestCase{
				Input:        "What are the benefits of renewable energy?",
				ActualOutput: "Renewable energy is expensive and unreliable according to recent studies.",
				Context:      []string{"Renewable energy sources like solar and wind reduce carbon footprint", "Sustainable energy is crucial for environmental protection"},
			},
			expect: "low groundedness",
		},
	}

	ctx := context.Background()

	// Test different groundedness configurations
	basicGroundedness := gophereval.NewGroundedness(judgeModel).Build()
	strictGroundedness := gophereval.NewGroundedness(judgeModel).
		ClaimLevel().
		StrictMode().
		Build()

	for _, tc := range testCases {
		fmt.Printf("\n%s:\n", tc.name)
		fmt.Printf("Response: %s\n", tc.testCase.ActualOutput)

		basicResult, _ := basicGroundedness.Evaluate(ctx, tc.testCase)
		strictResult, _ := strictGroundedness.Evaluate(ctx, tc.testCase)

		fmt.Printf("📊 Groundedness Results:\n")
		fmt.Printf("  • Basic: %.3f (passed: %v)\n", basicResult.Score, basicResult.Passed)
		fmt.Printf("  • Strict: %.3f (passed: %v)\n", strictResult.Score, strictResult.Passed)
		fmt.Printf("Expected: %s\n", tc.expect)
	}
}

func ragasExample(judgeModel *gophereval.MockModel) {
	testCase := gophereval.LLMTestCase{
		Input:          "How does photosynthesis work in plants?",
		ActualOutput:   "Photosynthesis is the process by which plants convert sunlight, carbon dioxide, and water into glucose and oxygen using chlorophyll.",
		ExpectedOutput: "Plants use photosynthesis to convert light energy into chemical energy.",
		Context:        []string{"Biology textbook chapter on plant processes"},
		RetrievalContext: []string{
			"Photosynthesis occurs in chloroplasts using chlorophyll",
			"The process converts CO2 and H2O into glucose using sunlight",
			"Oxygen is released as a byproduct of photosynthesis",
		},
	}

	ctx := context.Background()

	// RAGAS comprehensive evaluation
	ragas := gophereval.NewRAGAS(judgeModel).
		Components(true, true, true). // contextScore, faithfulness, relevancy
		Build()

	result, err := ragas.Evaluate(ctx, testCase)
	if err != nil {
		log.Printf("RAGAS evaluation failed: %v", err)
		return
	}

	fmt.Printf("Query: %s\n", testCase.Input)
	fmt.Printf("Response: %s\n", testCase.ActualOutput[:50]+"...")
	fmt.Printf("📊 RAGAS Comprehensive Score: %.3f (passed: %v)\n", result.Score, result.Passed)

	// Display component scores if available in metadata
	if scores, ok := result.Metadata["component_scores"].([]float64); ok {
		components := []string{"Context Score", "Faithfulness", "Answer Relevancy"}
		fmt.Printf("Component Breakdown:\n")
		for i, score := range scores {
			if i < len(components) {
				fmt.Printf("  • %s: %.3f\n", components[i], score)
			}
		}
	}

	fmt.Printf("Explanation: %s\n", result.Explanation)
}

func datasetExample(judgeModel *gophereval.MockModel) {
	// Create RAG dataset with multiple test cases
	dataset := gophereval.NewDataset("rag_knowledge_base").
		AddTestCase(gophereval.LLMTestCase{
			Input:            "What is climate change?",
			ActualOutput:     "Climate change refers to long-term shifts in global temperatures and weather patterns.",
			Context:          []string{"Environmental science documentation"},
			RetrievalContext: []string{"Global warming data", "Weather pattern studies", "IPCC reports"},
		}).
		AddTestCase(gophereval.LLMTestCase{
			Input:            "How do vaccines work?",
			ActualOutput:     "Vaccines work by training the immune system to recognize and fight specific pathogens.",
			Context:          []string{"Medical immunology textbooks"},
			RetrievalContext: []string{"Immune system mechanisms", "Vaccine development", "Immunological memory"},
		}).
		AddTestCase(gophereval.LLMTestCase{
			Input:            "What is quantum computing?",
			ActualOutput:     "Quantum computing uses quantum mechanical phenomena to perform computations.",
			Context:          []string{"Computer science and physics documentation"},
			RetrievalContext: []string{"Quantum mechanics principles", "Computing paradigms", "Quantum algorithms"},
		})

	fmt.Printf("Evaluating RAG dataset '%s' with %d test cases\n", dataset.Name(), dataset.Len())

	// RAG-specific evaluation metrics
	metrics := []gophereval.Metric{
		gophereval.NewContextualPrecision(0.7, judgeModel),
		gophereval.NewGroundedness(judgeModel).Build(),
		gophereval.AnswerRelevancy(0.8, judgeModel),
	}

	ctx := context.Background()
	totalScore := 0.0
	totalTests := 0

	for i, testCase := range []gophereval.LLMTestCase{
		{Input: "What is climate change?", ActualOutput: "Climate change refers to long-term shifts in global temperatures and weather patterns.", Context: []string{"Environmental science documentation"}, RetrievalContext: []string{"Global warming data", "Weather pattern studies", "IPCC reports"}},
		{Input: "How do vaccines work?", ActualOutput: "Vaccines work by training the immune system to recognize and fight specific pathogens.", Context: []string{"Medical immunology textbooks"}, RetrievalContext: []string{"Immune system mechanisms", "Vaccine development", "Immunological memory"}},
		{Input: "What is quantum computing?", ActualOutput: "Quantum computing uses quantum mechanical phenomena to perform computations.", Context: []string{"Computer science and physics documentation"}, RetrievalContext: []string{"Quantum mechanics principles", "Computing paradigms", "Quantum algorithms"}},
	} {
		fmt.Printf("\n📄 Test Case %d: %s\n", i+1, testCase.Input)

		caseScore := 0.0
		caseTests := 0

		for _, metric := range metrics {
			result, err := metric.Evaluate(ctx, testCase)
			if err != nil {
				log.Printf("Metric evaluation failed: %v", err)
				continue
			}

			fmt.Printf("  • %s: %.3f (passed: %v)\n", metric.Name(), result.Score, result.Passed)
			caseScore += result.Score
			caseTests++
		}

		if caseTests > 0 {
			avgCaseScore := caseScore / float64(caseTests)
			fmt.Printf("  Average: %.3f\n", avgCaseScore)
			totalScore += avgCaseScore
			totalTests++
		}
	}

	if totalTests > 0 {
		overallAverage := totalScore / float64(totalTests)
		fmt.Printf("\n🎯 Dataset Overall Average: %.3f\n", overallAverage)

		if overallAverage >= 0.8 {
			fmt.Printf("✅ RAG system performing well!")
		} else if overallAverage >= 0.6 {
			fmt.Printf("⚠️  RAG system needs improvement")
		} else {
			fmt.Printf("❌ RAG system requires significant work")
		}
	}
}
