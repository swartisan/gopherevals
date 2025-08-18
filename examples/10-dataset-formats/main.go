package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	fmt.Println("📊 GopherEvals - Dataset Formats Example")
	fmt.Println(strings.Repeat("=", 45))

	// Create sample datasets in different formats
	createSampleDatasets()

	fmt.Println("\n📈 Dataset Analysis Features:")
	fmt.Println(strings.Repeat("=", 35))
	
	// Basic file statistics
	formats := []string{"jsonl", "json", "csv"}
	
	for _, format := range formats {
		filename := fmt.Sprintf("sample_dataset.%s", format)
		
		if _, err := os.Stat(filename); err == nil {
			fmt.Printf("✅ %s dataset created successfully\n", strings.ToUpper(format))
			
			// Show file size
			fileInfo, _ := os.Stat(filename)
			fmt.Printf("   File size: %d bytes\n", fileInfo.Size())
		} else {
			fmt.Printf("❌ Failed to create %s dataset\n", format)
		}
	}

	fmt.Println("\n✅ Dataset format demonstration completed!")
	fmt.Println("\n💡 Supported Formats:")
	fmt.Println("   • JSONL - One JSON object per line (recommended)")
	fmt.Println("   • JSON - Array of test case objects")
	fmt.Println("   • CSV - Comma-separated values with headers")
	fmt.Println("\n📝 Format Selection Guidelines:")
	fmt.Println("   • Use JSONL for large datasets (streaming support)")
	fmt.Println("   • Use JSON for small to medium datasets")
	fmt.Println("   • Use CSV for simple tabular data exchange")
}

func createSampleDatasets() {
	fmt.Println("📝 Creating sample datasets in different formats...")

	// Create JSONL file
	createJSONLDataset()
	
	// Create JSON file
	createJSONDataset()
	
	// Create CSV file
	createCSVDataset()

	fmt.Println("✅ Sample datasets created successfully")
}

func createJSONLDataset() {
	file, err := os.Create("sample_dataset.jsonl")
	if err != nil {
		log.Printf("Failed to create JSONL file: %v", err)
		return
	}
	defer file.Close()

	// Sample data
	samples := []string{
		`{"input":"What is machine learning?","expected_output":"Machine learning is a subset of artificial intelligence that enables computers to learn and improve from experience without being explicitly programmed.","topic":"artificial_intelligence","difficulty":"beginner"}`,
		`{"input":"Explain neural networks","expected_output":"Neural networks are computing systems inspired by biological neural networks. They consist of interconnected nodes (neurons) that process information through weighted connections.","topic":"neural_networks","difficulty":"intermediate"}`,
		`{"input":"How does deep learning differ from machine learning?","expected_output":"Deep learning is a subset of machine learning that uses neural networks with multiple layers (deep networks) to automatically learn hierarchical representations of data.","topic":"deep_learning","difficulty":"advanced"}`,
	}

	for _, sample := range samples {
		file.WriteString(sample + "\n")
	}
}

func createJSONDataset() {
	file, err := os.Create("sample_dataset.json")
	if err != nil {
		log.Printf("Failed to create JSON file: %v", err)
		return
	}
	defer file.Close()

	jsonData := `[
  {"input":"What is machine learning?","expected_output":"Machine learning is a subset of artificial intelligence that enables computers to learn and improve from experience without being explicitly programmed.","topic":"artificial_intelligence","difficulty":"beginner"},
  {"input":"Explain neural networks","expected_output":"Neural networks are computing systems inspired by biological neural networks. They consist of interconnected nodes (neurons) that process information through weighted connections.","topic":"neural_networks","difficulty":"intermediate"},
  {"input":"How does deep learning differ from machine learning?","expected_output":"Deep learning is a subset of machine learning that uses neural networks with multiple layers (deep networks) to automatically learn hierarchical representations of data.","topic":"deep_learning","difficulty":"advanced"}
]`

	file.WriteString(jsonData)
}

func createCSVDataset() {
	file, err := os.Create("sample_dataset.csv")
	if err != nil {
		log.Printf("Failed to create CSV file: %v", err)
		return
	}
	defer file.Close()

	// Write header
	file.WriteString("input,expected_output,topic,difficulty\n")
	
	// Write data rows
	csvData := `"What is machine learning?","Machine learning is a subset of artificial intelligence that enables computers to learn and improve from experience without being explicitly programmed.","artificial_intelligence","beginner"
"Explain neural networks","Neural networks are computing systems inspired by biological neural networks. They consist of interconnected nodes (neurons) that process information through weighted connections.","neural_networks","intermediate"
"How does deep learning differ from machine learning?","Deep learning is a subset of machine learning that uses neural networks with multiple layers (deep networks) to automatically learn hierarchical representations of data.","deep_learning","advanced"`

	file.WriteString(csvData)
}