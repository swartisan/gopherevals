package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println("🔍 GopherEvals - RAG System Evaluation Example")
	fmt.Println(strings.Repeat("=", 50))

	fmt.Println("\n📖 RAG Evaluation Overview:")
	fmt.Println("This example demonstrates how to evaluate Retrieval-Augmented Generation (RAG) systems")
	fmt.Println("using GopherEvals framework.")

	// Demonstrate RAG evaluation concepts
	showRAGMetrics()
	showRAGTestCase()
	showRAGBestPractices()

	fmt.Println("\n✅ RAG evaluation example completed!")
	fmt.Println("💡 See README.md for detailed implementation examples")
}

func showRAGMetrics() {
	fmt.Println("\n📊 Key RAG Evaluation Metrics:")
	fmt.Println(strings.Repeat("-", 35))
	
	metrics := []struct {
		name        string
		description string
		range_info  string
	}{
		{"Context Precision", "Measures relevance of retrieved documents", "0.0 - 1.0"},
		{"Context Recall", "Measures coverage of relevant information", "0.0 - 1.0"},
		{"Answer Relevancy", "Evaluates answer quality vs question", "0.0 - 1.0"},
		{"Faithfulness", "Checks if answer is grounded in context", "0.0 - 1.0"},
		{"Groundedness", "Verifies factual consistency with sources", "0.0 - 1.0"},
	}

	for _, metric := range metrics {
		fmt.Printf("✓ %s\n", metric.name)
		fmt.Printf("  %s\n", metric.description)
		fmt.Printf("  Range: %s\n\n", metric.range_info)
	}
}

func showRAGTestCase() {
	fmt.Println("📝 Sample RAG Test Case Structure:")
	fmt.Println(strings.Repeat("-", 35))
	
	fmt.Println(`{
  "input": "What are the main benefits of renewable energy?",
  "expected_output": "Renewable energy sources like solar, wind, and hydro offer environmental benefits by reducing greenhouse gas emissions, economic advantages through job creation and energy independence, and sustainability for future generations.",
  "retrieved_docs": [
    "Solar energy reduces carbon emissions and creates green jobs in manufacturing and installation.",
    "Wind power provides clean electricity and supports rural economies through land lease payments.",
    "Hydroelectric power offers reliable renewable energy and flood control benefits.",
    "Renewable energy reduces dependence on fossil fuel imports and enhances energy security."
  ],
  "relevance_scores": [0.95, 0.89, 0.82, 0.78]
}`)
}

func showRAGBestPractices() {
	fmt.Println("\n🎯 RAG Evaluation Best Practices:")
	fmt.Println(strings.Repeat("-", 35))
	
	practices := []string{
		"Use diverse query types (factual, analytical, comparative)",
		"Include both positive and negative test cases",
		"Evaluate across different document types and domains",
		"Test with varying context window sizes",
		"Monitor retrieval quality vs generation quality separately",
		"Use human evaluation for ground truth establishment",
		"Track performance across different embedding models",
		"Measure both accuracy and efficiency metrics",
	}

	for i, practice := range practices {
		fmt.Printf("%d. %s\n", i+1, practice)
	}

	fmt.Println("\n🔧 RAG System Components to Evaluate:")
	fmt.Println("• Document Retrieval: Precision, recall, ranking quality")
	fmt.Println("• Context Selection: Relevance, diversity, completeness")
	fmt.Println("• Answer Generation: Accuracy, coherence, groundedness")
	fmt.Println("• End-to-End: User satisfaction, task completion")
}