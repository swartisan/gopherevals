package benchmarks

import (
	"testing"
	"time"
)

func TestBenchmarkResultBasics(t *testing.T) {
	result := BenchmarkResult{
		BenchmarkName: "MMLU Test",
		ModelName:    "gpt-4",
		Score:        0.87,
		NumQuestions: 100,
		NumCorrect:   87,
		Timestamp:    time.Now(),
	}
	
	if result.BenchmarkName == "" {
		t.Error("Benchmark name should not be empty")
	}
	
	if result.ModelName == "" {
		t.Error("Model name should not be empty")
	}
	
	if result.Score < 0 || result.Score > 1 {
		t.Errorf("Score should be between 0 and 1, got %f", result.Score)
	}
}