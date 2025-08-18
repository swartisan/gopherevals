package streaming

import (
	"testing"
	"time"
)

func TestRealtimeEvaluatorBasics(t *testing.T) {
	evaluator := NewRealtimeEvaluator().
		WithWindow(1 * time.Minute).
		WithAdaptiveMode(true).
		Build()
	
	if evaluator.windowSize != 1*time.Minute {
		t.Errorf("Expected window size 1 minute, got %v", evaluator.windowSize)
	}
	
	if !evaluator.adaptiveMode {
		t.Error("Expected adaptive mode to be enabled")
	}
}

func TestStreamingResultBasics(t *testing.T) {
	result := StreamingResult{
		ID:           "test-1",
		OverallScore: 0.85,
		Trend:        "improving",
		Anomaly:      false,
	}
	
	if result.ID == "" {
		t.Error("Result ID should not be empty")
	}
	
	if result.OverallScore <= 0 {
		t.Errorf("Expected positive overall score, got %f", result.OverallScore)
	}
	
	if result.Trend == "" {
		t.Error("Trend should not be empty")
	}
}