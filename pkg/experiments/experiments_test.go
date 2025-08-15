package experiments

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

func TestExperimentTracker(t *testing.T) {
	storage := NewMemoryStorage()
	defer storage.Close()

	config := TrackerConfig{
		ProjectName:    "test-project",
		StorageBackend: "memory",
		EnableMetrics:  true,
		EnableAlerts:   true,
	}

	tracker := NewExperimentTracker(storage, config)
	ctx := context.Background()

	// Test creating an experiment
	experimentConfig := ExperimentConfig{
		ModelConfigs: []ModelConfig{
			{
				Name:     "gpt-4",
				Provider: "openai",
				Config:   map[string]interface{}{"temperature": 0.7},
			},
		},
		DatasetConfig: DatasetConfig{
			Name: "test-dataset",
			Path: "/path/to/dataset.jsonl",
		},
		EvaluatorConfigs: []EvaluatorConfig{
			{
				Name:   "faithfulness",
				Type:   "llm-judge",
				Config: map[string]interface{}{"threshold": 0.8},
			},
		},
		Hyperparameters: map[string]interface{}{
			"temperature": 0.7,
			"max_tokens":  150,
		},
	}

	experiment, err := tracker.CreateExperiment(ctx, "Test Experiment", "A test experiment", experimentConfig)
	if err != nil {
		t.Fatalf("Failed to create experiment: %v", err)
	}

	if experiment.Name != "Test Experiment" {
		t.Errorf("Expected experiment name 'Test Experiment', got '%s'", experiment.Name)
	}

	if experiment.Status != ExperimentStatusActive {
		t.Errorf("Expected experiment status 'active', got '%s'", experiment.Status)
	}

	// Test starting a run
	runConfig := map[string]interface{}{
		"temperature": 0.7,
		"max_tokens":  150,
	}

	run, err := tracker.StartRun(ctx, experiment.ID, "gpt-4", "test-dataset", runConfig)
	if err != nil {
		t.Fatalf("Failed to start run: %v", err)
	}

	if run.Status != RunStatusRunning {
		t.Errorf("Expected run status 'running', got '%s'", run.Status)
	}

	if run.ExperimentID != experiment.ID {
		t.Errorf("Expected run experiment ID '%s', got '%s'", experiment.ID, run.ExperimentID)
	}

	// Test finishing a run
	evaluationRun := &evaluation.Run{
		ID:          "eval-run-1",
		DatasetName: "test-dataset",
		ModelName:   "gpt-4",
		StartTime:   time.Now().Add(-5 * time.Minute),
		EndTime:     time.Now(),
		Results: []evaluation.TestResult{
			{
				TestCaseID:     "test-1",
				Input:          "What is 2+2?",
				Output:         "4",
				ExpectedOutput: "4",
				EvaluatorScores: map[string]evaluation.EvaluationResult{
					"faithfulness": {
						Score:       0.95,
						Passed:      true,
						Explanation: "Highly faithful response",
					},
				},
				ExecutionTime: 2 * time.Second,
			},
		},
		Summary: evaluation.Summary{
			TotalTestCases:     1,
			PassedTestCases:    1,
			FailedTestCases:    0,
			AverageScores:      map[string]float64{"faithfulness": 0.95},
			TotalExecutionTime: 2 * time.Second,
		},
	}

	err = tracker.FinishRun(ctx, experiment.ID, run.ID, evaluationRun)
	if err != nil {
		t.Fatalf("Failed to finish run: %v", err)
	}

	// Test retrieving the run
	finishedRun, err := tracker.GetRun(ctx, experiment.ID, run.ID)
	if err != nil {
		t.Fatalf("Failed to get run: %v", err)
	}

	if finishedRun.Status != RunStatusCompleted {
		t.Errorf("Expected run status 'completed', got '%s'", finishedRun.Status)
	}

	if len(finishedRun.Metrics) == 0 {
		t.Errorf("Expected run metrics to be populated")
	}

	if finishedRun.Metrics["faithfulness"] != 0.95 {
		t.Errorf("Expected faithfulness metric 0.95, got %f", finishedRun.Metrics["faithfulness"])
	}
}

func TestResultAnalyzer(t *testing.T) {
	analyzer := NewResultAnalyzer(0.95)

	// Create baseline run
	baseline := &ExperimentRun{
		ID:           "run-1",
		ExperimentID: "exp-1",
		ModelName:    "gpt-3.5-turbo",
		Status:       RunStatusCompleted,
		Metrics: map[string]float64{
			"accuracy":     0.85,
			"faithfulness": 0.80,
			"speed":        1.2,
		},
	}

	// Create comparison run with improvements
	comparison := &ExperimentRun{
		ID:           "run-2",
		ExperimentID: "exp-1",
		ModelName:    "gpt-4",
		Status:       RunStatusCompleted,
		Metrics: map[string]float64{
			"accuracy":     0.92,
			"faithfulness": 0.88,
			"speed":        0.8,
		},
	}

	result := analyzer.CompareRuns(baseline, comparison)

	if result.BaselineRun.ID != baseline.ID {
		t.Errorf("Expected baseline run ID '%s', got '%s'", baseline.ID, result.BaselineRun.ID)
	}

	if result.ComparisonRun.ID != comparison.ID {
		t.Errorf("Expected comparison run ID '%s', got '%s'", comparison.ID, result.ComparisonRun.ID)
	}

	if len(result.MetricComparisons) != 3 {
		t.Errorf("Expected 3 metric comparisons, got %d", len(result.MetricComparisons))
	}

	// Check accuracy improvement
	var accuracyComparison *MetricComparison
	for i, comp := range result.MetricComparisons {
		if comp.MetricName == "accuracy" {
			accuracyComparison = &result.MetricComparisons[i]
			break
		}
	}

	if accuracyComparison == nil {
		t.Fatal("Accuracy comparison not found")
		return
	}

	if !accuracyComparison.IsSignificant {
		t.Error("Expected accuracy improvement to be significant")
	}

	expectedRelativeDiff := (0.92 - 0.85) / 0.85 * 100
	if math.Abs(accuracyComparison.RelativeDifference-expectedRelativeDiff) > 0.01 {
		t.Errorf("Expected relative difference %.2f%%, got %.2f%%",
			expectedRelativeDiff, accuracyComparison.RelativeDifference)
	}
}

func TestRegressionDetector(t *testing.T) {
	storage := NewMemoryStorage()
	defer storage.Close()

	config := TrackerConfig{
		ProjectName: "regression-test",
	}

	tracker := NewExperimentTracker(storage, config)
	ctx := context.Background()

	// Create experiment
	experiment, _ := tracker.CreateExperiment(ctx, "Regression Test", "Testing regression detection", ExperimentConfig{})

	// Create baseline runs
	baselineRuns := []*ExperimentRun{
		{
			ID:           "run-1",
			ExperimentID: experiment.ID,
			StartTime:    time.Now().Add(-3 * time.Hour),
			Status:       RunStatusCompleted,
			ModelName:    "test-model",
			Metrics: map[string]float64{
				"accuracy": 0.90,
				"latency":  100.0,
			},
		},
		{
			ID:           "run-2",
			ExperimentID: experiment.ID,
			StartTime:    time.Now().Add(-2 * time.Hour),
			Status:       RunStatusCompleted,
			ModelName:    "test-model",
			Metrics: map[string]float64{
				"accuracy": 0.92,
				"latency":  95.0,
			},
		},
	}

	// Save baseline runs
	for _, run := range baselineRuns {
		if err := storage.SaveRun(ctx, run); err != nil {
			t.Fatalf("Failed to save baseline run: %v", err)
		}
	}

	// Create current run with regression
	currentRun := &ExperimentRun{
		ID:           "run-3",
		ExperimentID: experiment.ID,
		StartTime:    time.Now(),
		Status:       RunStatusCompleted,
		ModelName:    "test-model",
		Metrics: map[string]float64{
			"accuracy": 0.78, // Significant regression
			"latency":  97.0, // No significant change
		},
	}

	if err := storage.SaveRun(ctx, currentRun); err != nil {
		t.Fatalf("Failed to save current run: %v", err)
	}

	// Test regression detection
	detector := NewRegressionDetector(map[string]float64{
		"accuracy": 0.05, // 5% threshold
		"latency":  0.10, // 10% threshold
	}, 5)

	alerts, err := detector.CheckForRegressions(ctx, tracker, experiment.ID, currentRun.ID)
	if err != nil {
		t.Fatalf("Failed to check for regressions: %v", err)
	}

	if len(alerts) != 1 {
		t.Errorf("Expected 1 regression alert, got %d", len(alerts))
	}

	if len(alerts) > 0 {
		alert := alerts[0]
		if alert.MetricName != "accuracy" {
			t.Errorf("Expected regression alert for 'accuracy', got '%s'", alert.MetricName)
		}

		if alert.Severity != AlertSeverityMedium {
			t.Errorf("Expected alert severity 'medium', got '%s'", alert.Severity)
		}

		expectedBaseline := (0.90 + 0.92) / 2 // Average of baseline runs
		if alert.BaselineValue != expectedBaseline {
			t.Errorf("Expected baseline value %.2f, got %.2f", expectedBaseline, alert.BaselineValue)
		}
	}
}

func TestMemoryStorage(t *testing.T) {
	storage := NewMemoryStorage()
	defer storage.Close()

	ctx := context.Background()

	// Test experiment operations
	experiment := &Experiment{
		ID:          "exp-1",
		Name:        "Test Experiment",
		Description: "A test experiment",
		ProjectName: "test-project",
		Status:      ExperimentStatusActive,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Tags:        []string{"test", "demo"},
		Metadata:    map[string]interface{}{"version": "1.0"},
	}

	// Save experiment
	err := storage.SaveExperiment(ctx, experiment)
	if err != nil {
		t.Fatalf("Failed to save experiment: %v", err)
	}

	// Get experiment
	retrieved, err := storage.GetExperiment(ctx, experiment.ID)
	if err != nil {
		t.Fatalf("Failed to get experiment: %v", err)
	}

	if retrieved.Name != experiment.Name {
		t.Errorf("Expected experiment name '%s', got '%s'", experiment.Name, retrieved.Name)
	}

	// List experiments
	experiments, err := storage.ListExperiments(ctx, ExperimentFilters{})
	if err != nil {
		t.Fatalf("Failed to list experiments: %v", err)
	}

	if len(experiments) != 1 {
		t.Errorf("Expected 1 experiment, got %d", len(experiments))
	}

	// Test with filters
	filteredExps, err := storage.ListExperiments(ctx, ExperimentFilters{
		Tags: []string{"test"},
	})
	if err != nil {
		t.Fatalf("Failed to list filtered experiments: %v", err)
	}

	if len(filteredExps) != 1 {
		t.Errorf("Expected 1 filtered experiment, got %d", len(filteredExps))
	}

	// Test run operations
	run := &ExperimentRun{
		ID:           "run-1",
		ExperimentID: experiment.ID,
		Status:       RunStatusCompleted,
		ModelName:    "test-model",
		StartTime:    time.Now(),
		Metrics: map[string]float64{
			"accuracy": 0.85,
		},
	}

	// Save run
	err = storage.SaveRun(ctx, run)
	if err != nil {
		t.Fatalf("Failed to save run: %v", err)
	}

	// Get run
	retrievedRun, err := storage.GetRun(ctx, experiment.ID, run.ID)
	if err != nil {
		t.Fatalf("Failed to get run: %v", err)
	}

	if retrievedRun.ModelName != run.ModelName {
		t.Errorf("Expected run model name '%s', got '%s'", run.ModelName, retrievedRun.ModelName)
	}

	// List runs
	runs, err := storage.ListRuns(ctx, experiment.ID, RunFilters{})
	if err != nil {
		t.Fatalf("Failed to list runs: %v", err)
	}

	if len(runs) != 1 {
		t.Errorf("Expected 1 run, got %d", len(runs))
	}

	// Test stats
	stats := storage.GetExperimentStats()
	if stats["total_experiments"].(int) != 1 {
		t.Errorf("Expected 1 total experiment in stats, got %v", stats["total_experiments"])
	}

	if stats["total_runs"].(int) != 1 {
		t.Errorf("Expected 1 total run in stats, got %v", stats["total_runs"])
	}
}
