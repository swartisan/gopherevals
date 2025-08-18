package results

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

func TestNewManager(t *testing.T) {
	manager, err := NewManager()
	require.NoError(t, err)
	assert.NotNil(t, manager)
	assert.NotEmpty(t, manager.resultsDir)
}

func TestManager_SaveRunResult(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "gopherevals-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	manager := &Manager{
		resultsDir: tmpDir,
	}

	// Create a test run
	run := &evaluation.Run{
		ID:          "test-run-123",
		ModelName:   "test-model",
		DatasetName: "test-dataset",
		StartTime:   time.Now().Add(-time.Hour),
		EndTime:     time.Now(),
		Summary: evaluation.Summary{
			TotalTestCases:  10,
			PassedTestCases: 8,
			FailedTestCases: 2,
			AverageScores:   map[string]float64{"accuracy": 0.8},
		},
		Results: []evaluation.TestResult{
			{
				TestCaseID:      "test-1",
				Input:          "What is 2+2?",
				Output:         "4",
				ExpectedOutput: "4",
				EvaluatorScores: map[string]evaluation.EvaluationResult{
					"exact_match": {Score: 1.0, Passed: true},
				},
			},
		},
	}

	// Test JSON format
	savedPath, err := manager.SaveRunResult(run, "json")
	require.NoError(t, err)
	assert.NotEmpty(t, savedPath)
	assert.Contains(t, savedPath, ".json")

	// Verify file was created and contains valid JSON
	data, err := os.ReadFile(savedPath)
	require.NoError(t, err)

	var loadedRun evaluation.Run
	err = json.Unmarshal(data, &loadedRun)
	require.NoError(t, err)
	assert.Equal(t, run.ID, loadedRun.ID)
	assert.Equal(t, run.ModelName, loadedRun.ModelName)

	// Test YAML format
	savedPath, err = manager.SaveRunResult(run, "yaml")
	require.NoError(t, err)
	assert.Contains(t, savedPath, ".yaml")

	// Test invalid format
	_, err = manager.SaveRunResult(run, "invalid")
	assert.Error(t, err)
}

func TestManager_LoadRunResult(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "gopherevals-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	manager := &Manager{
		resultsDir: tmpDir,
	}

	// Create and save a test run
	run := &evaluation.Run{
		ID:          "test-run-456",
		ModelName:   "test-model",
		DatasetName: "test-dataset",
		StartTime:   time.Now().Add(-time.Hour),
		EndTime:     time.Now(),
		Summary: evaluation.Summary{
			TotalTestCases:  5,
			PassedTestCases: 4,
			FailedTestCases: 1,
			AverageScores:   map[string]float64{"accuracy": 0.8},
		},
	}

	savedPath, err := manager.SaveRunResult(run, "json")
	require.NoError(t, err)

	// Test loading the run
	loadedRun, err := manager.LoadRunResult(savedPath)
	require.NoError(t, err)
	assert.Equal(t, run.ID, loadedRun.ID)
	assert.Equal(t, run.ModelName, loadedRun.ModelName)
	assert.Equal(t, run.DatasetName, loadedRun.DatasetName)
	assert.Equal(t, run.Summary.TotalTestCases, loadedRun.Summary.TotalTestCases)

	// Test loading non-existent file
	_, err = manager.LoadRunResult("non-existent.json")
	assert.Error(t, err)

	// Test loading invalid JSON
	invalidPath := filepath.Join(tmpDir, "invalid.json")
	err = os.WriteFile(invalidPath, []byte("invalid json"), 0644)
	require.NoError(t, err)

	_, err = manager.LoadRunResult(invalidPath)
	assert.Error(t, err)
}

func TestManager_ListResults(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "gopherevals-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	manager := &Manager{
		resultsDir: tmpDir,
	}

	// Initially no results
	results, err := manager.ListResults()
	require.NoError(t, err)
	assert.Empty(t, results)

	// Create and save multiple test runs
	for i := 0; i < 3; i++ {
		run := &evaluation.Run{
			ID:          fmt.Sprintf("test-run-%d", i),
			ModelName:   "test-model",
			DatasetName: "test-dataset",
			StartTime:   time.Now().Add(-time.Hour),
			EndTime:     time.Now(),
			Summary: evaluation.Summary{
				TotalTestCases:  10,
				PassedTestCases: 8,
				FailedTestCases: 2,
				AverageScores:   map[string]float64{"accuracy": 0.8},
			},
		}
		_, err := manager.SaveRunResult(run, "json")
		require.NoError(t, err)
	}

	// Test listing results
	results, err = manager.ListResults()
	require.NoError(t, err)
	assert.Len(t, results, 3)

	// Verify result metadata
	for _, result := range results {
		assert.NotEmpty(t, result.RunID)
		assert.NotEmpty(t, result.ModelName)
		assert.NotEmpty(t, result.Dataset)
		assert.NotEmpty(t, result.Filename)
		assert.Equal(t, 10, result.TestCases)
		assert.Equal(t, 0.8, result.PassRate)
	}
}

func TestManager_CompareRuns(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "gopherevals-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	manager := &Manager{
		resultsDir: tmpDir,
	}

	// Create test runs with different performance
	runs := []*evaluation.Run{
		{
			ID:          "run-1",
			ModelName:   "model-a",
			DatasetName: "test-dataset",
			StartTime:   time.Now().Add(-2 * time.Hour),
			EndTime:     time.Now().Add(-time.Hour),
			Summary: evaluation.Summary{
				TotalTestCases:  10,
				PassedTestCases: 8,
				FailedTestCases: 2,
				AverageScores:   map[string]float64{"accuracy": 0.8, "precision": 0.85},
			},
		},
		{
			ID:          "run-2", 
			ModelName:   "model-b",
			DatasetName: "test-dataset",
			StartTime:   time.Now().Add(-time.Hour),
			EndTime:     time.Now(),
			Summary: evaluation.Summary{
				TotalTestCases:  10,
				PassedTestCases: 9,
				FailedTestCases: 1,
				AverageScores:   map[string]float64{"accuracy": 0.9, "precision": 0.88},
			},
		},
	}

	// Save the runs
	var paths []string
	for _, run := range runs {
		path, err := manager.SaveRunResult(run, "json")
		require.NoError(t, err)
		paths = append(paths, path)
	}

	// Compare the runs
	comparison, err := manager.CompareRuns(context.Background(), paths)
	require.NoError(t, err)

	assert.Len(t, comparison.RunIDs, 2)
	assert.Contains(t, comparison.RunIDs, "run-1")
	assert.Contains(t, comparison.RunIDs, "run-2")
	assert.Contains(t, comparison.Models, "model-a")
	assert.Contains(t, comparison.Models, "model-b")
	assert.Contains(t, comparison.Datasets, "test-dataset")

	// Check metric comparisons
	assert.Contains(t, comparison.Metrics, "accuracy")
	assert.Contains(t, comparison.Metrics, "precision")

	accuracyMetric := comparison.Metrics["accuracy"]
	assert.Len(t, accuracyMetric.Values, 2)
	assert.Equal(t, 0.8, accuracyMetric.Values[0])
	assert.Equal(t, 0.9, accuracyMetric.Values[1])
	assert.InDelta(t, 0.85, accuracyMetric.Mean, 0.001)
	assert.Equal(t, 0.8, accuracyMetric.Min)
	assert.Equal(t, 0.9, accuracyMetric.Max)

	// Verify best run identification
	assert.Equal(t, "run-2", comparison.BestRun)
	assert.NotEmpty(t, comparison.Summary)

	// Test with non-existent files
	_, err = manager.CompareRuns(context.Background(), []string{"non-existent.json"})
	assert.Error(t, err)

	// Test with only one file
	_, err = manager.CompareRuns(context.Background(), paths[:1])
	assert.Error(t, err)
}

func TestManager_resultsPath(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "gopherevals-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	manager := &Manager{
		resultsDir: tmpDir,
	}

	run := &evaluation.Run{
		ID:        "test-run-123",
		StartTime: time.Date(2024, 1, 15, 14, 30, 0, 0, time.UTC),
	}

	path := manager.resultsPath(run, "json")
	expected := filepath.Join(tmpDir, "run_test-run-123_20240115_143000.json")
	assert.Equal(t, expected, path)

	path = manager.resultsPath(run, "yaml")
	expected = filepath.Join(tmpDir, "run_test-run-123_20240115_143000.yaml")
	assert.Equal(t, expected, path)
}

func TestManager_generateRunFileName(t *testing.T) {
	manager := &Manager{}

	run := &evaluation.Run{
		ID:        "test-run-456",
		StartTime: time.Date(2024, 3, 20, 9, 15, 30, 0, time.UTC),
	}

	filename := manager.generateRunFileName(run)
	expected := "run_test-run-456_20240320_091530"
	assert.Equal(t, expected, filename)
}

func TestResultSummary(t *testing.T) {
	summary := ResultMetadata{
		RunID:     "test-run",
		ModelName: "test-model",
		Dataset:   "test-dataset",
		TestCases: 10,
		PassRate:  0.85,
		Timestamp: time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC),
		Filename:  "test.json",
	}

	assert.Equal(t, "test-run", summary.RunID)
	assert.Equal(t, "test-model", summary.ModelName)
	assert.Equal(t, "test-dataset", summary.Dataset)
	assert.Equal(t, 10, summary.TestCases)
	assert.Equal(t, 0.85, summary.PassRate)
	assert.Equal(t, "test.json", summary.Filename)
}

func TestComparisonResult(t *testing.T) {
	comparison := Comparison{
		RunIDs:   []string{"run-1", "run-2"},
		Models:   []string{"model-a", "model-b"},
		Datasets: []string{"dataset-1"},
		Metrics: map[string]*MetricComparison{
			"accuracy": {
				Values: []float64{0.8, 0.9},
				Mean:   0.85,
				StdDev: 0.07,
				Min:    0.8,
				Max:    0.9,
			},
		},
		BestRun: "run-2",
		Summary: "model-b outperformed model-a",
	}

	assert.Len(t, comparison.RunIDs, 2)
	assert.Len(t, comparison.Models, 2)
	assert.Len(t, comparison.Datasets, 1)
	assert.Contains(t, comparison.Metrics, "accuracy")
	assert.Equal(t, "run-2", comparison.BestRun)
	assert.NotEmpty(t, comparison.Summary)
}