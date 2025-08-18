package results

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/experiments"
)

// Manager handles result persistence and retrieval
type Manager struct {
	resultsDir string
	tracker    *experiments.ExperimentTracker
}

// NewManager creates a new results manager
func NewManager() (*Manager, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get user home directory: %w", err)
	}

	resultsDir := filepath.Join(homeDir, ".gopherevals", "results")
	if err := os.MkdirAll(resultsDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create results directory: %w", err)
	}

	// Initialize experiment tracker with memory storage
	storage := experiments.NewMemoryStorage()
	tracker := experiments.NewExperimentTracker(storage, experiments.TrackerConfig{
		ProjectName:    "default",
		StorageBackend: "memory",
		EnableMetrics:  true,
	})

	return &Manager{
		resultsDir: resultsDir,
		tracker:    tracker,
	}, nil
}

// SaveRunResult saves evaluation run results to file
func (m *Manager) SaveRunResult(run *evaluation.Run, format string) (string, error) {
	if run == nil {
		return "", fmt.Errorf("run cannot be nil")
	}

	// Generate filename with timestamp
	timestamp := time.Now().Format("20060102_150405")
	runIDShort := run.ID
	if len(runIDShort) > 8 {
		runIDShort = runIDShort[:8]
	}
	filename := fmt.Sprintf("run_%s_%s.%s", runIDShort, timestamp, format)
	filepath := filepath.Join(m.resultsDir, filename)

	// Marshal based on format
	var data []byte
	var err error
	switch format {
	case "json":
		data, err = json.MarshalIndent(run, "", "  ")
	case "yaml":
		data, err = yaml.Marshal(run)
	default:
		return "", fmt.Errorf("unsupported format: %s", format)
	}

	if err != nil {
		return "", fmt.Errorf("failed to marshal run: %w", err)
	}

	// Write to file
	if err := os.WriteFile(filepath, data, 0644); err != nil {
		return "", fmt.Errorf("failed to write results file: %w", err)
	}

	// Also save metadata for quick listing
	if err := m.saveMetadata(run, filename); err != nil {
		// Non-fatal, just log
		fmt.Fprintf(os.Stderr, "Warning: failed to save metadata: %v\n", err)
	}

	return filepath, nil
}

// LoadRunResult loads a run result from file
func (m *Manager) LoadRunResult(path string) (*evaluation.Run, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read results file: %w", err)
	}

	var run evaluation.Run
	
	// Detect format by extension
	if strings.HasSuffix(path, ".json") {
		if err := json.Unmarshal(data, &run); err != nil {
			return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
		}
	} else if strings.HasSuffix(path, ".yaml") || strings.HasSuffix(path, ".yml") {
		if err := yaml.Unmarshal(data, &run); err != nil {
			return nil, fmt.Errorf("failed to unmarshal YAML: %w", err)
		}
	} else {
		// Try JSON first, then YAML
		if err := json.Unmarshal(data, &run); err != nil {
			if err := yaml.Unmarshal(data, &run); err != nil {
				return nil, fmt.Errorf("failed to detect format: %w", err)
			}
		}
	}

	return &run, nil
}

// ListResults lists all saved results
func (m *Manager) ListResults() ([]*ResultMetadata, error) {
	metadataFile := filepath.Join(m.resultsDir, ".metadata.json")
	
	// Load metadata if exists
	var metadata []*ResultMetadata
	if data, err := os.ReadFile(metadataFile); err == nil {
		json.Unmarshal(data, &metadata)
	}

	// Also scan directory for files without metadata
	files, err := os.ReadDir(m.resultsDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read results directory: %w", err)
	}

	// Build map of known files
	knownFiles := make(map[string]bool)
	for _, m := range metadata {
		knownFiles[m.Filename] = true
	}

	// Add any missing files
	for _, file := range files {
		if file.IsDir() || strings.HasPrefix(file.Name(), ".") {
			continue
		}

		if !knownFiles[file.Name()] {
			// Try to load and extract basic metadata
			fullPath := filepath.Join(m.resultsDir, file.Name())
			if run, err := m.LoadRunResult(fullPath); err == nil {
				info, _ := file.Info()
				metadata = append(metadata, &ResultMetadata{
					RunID:      run.ID,
					Filename:   file.Name(),
					Path:       fullPath,
					ModelName:  run.ModelName,
					Dataset:    run.DatasetName,
					Timestamp:  info.ModTime(),
					TestCases:  run.Summary.TotalTestCases,
					PassRate:   float64(run.Summary.PassedTestCases) / float64(run.Summary.TotalTestCases),
				})
			}
		}
	}

	// Sort by timestamp (newest first)
	sort.Slice(metadata, func(i, j int) bool {
		return metadata[i].Timestamp.After(metadata[j].Timestamp)
	})

	return metadata, nil
}

// CompareRuns compares multiple evaluation runs
func (m *Manager) CompareRuns(ctx context.Context, runPaths []string) (*Comparison, error) {
	if len(runPaths) < 2 {
		return nil, fmt.Errorf("at least 2 runs required for comparison")
	}

	runs := make([]*evaluation.Run, 0, len(runPaths))
	for _, path := range runPaths {
		run, err := m.LoadRunResult(path)
		if err != nil {
			return nil, fmt.Errorf("failed to load run %s: %w", path, err)
		}
		runs = append(runs, run)
	}

	// Create comparison
	comparison := &Comparison{
		RunIDs:    make([]string, len(runs)),
		Models:    make([]string, len(runs)),
		Datasets:  make([]string, len(runs)),
		Metrics:   make(map[string]*MetricComparison),
		Timestamp: time.Now(),
	}

	for i, run := range runs {
		comparison.RunIDs[i] = run.ID
		comparison.Models[i] = run.ModelName
		comparison.Datasets[i] = run.DatasetName
	}

	// Compare each metric
	allMetrics := make(map[string]bool)
	for _, run := range runs {
		for metric := range run.Summary.AverageScores {
			allMetrics[metric] = true
		}
	}

	for metric := range allMetrics {
		mc := &MetricComparison{
			Name:   metric,
			Values: make([]float64, len(runs)),
		}

		for i, run := range runs {
			if score, ok := run.Summary.AverageScores[metric]; ok {
				mc.Values[i] = score
			}
		}

		// Calculate statistics
		mc.Mean = calculateMean(mc.Values)
		mc.StdDev = calculateStdDev(mc.Values, mc.Mean)
		mc.Min = calculateMin(mc.Values)
		mc.Max = calculateMax(mc.Values)

		comparison.Metrics[metric] = mc
	}

	// Overall comparison
	comparison.BestRun = findBestRun(runs)
	comparison.Summary = generateComparisonSummary(comparison)

	return comparison, nil
}

// GetExperimentTracker returns the underlying experiment tracker
func (m *Manager) GetExperimentTracker() *experiments.ExperimentTracker {
	return m.tracker
}

// saveMetadata saves run metadata for quick listing
func (m *Manager) saveMetadata(run *evaluation.Run, filename string) error {
	metadataFile := filepath.Join(m.resultsDir, ".metadata.json")
	
	// Load existing metadata
	var metadata []*ResultMetadata
	if data, err := os.ReadFile(metadataFile); err == nil {
		json.Unmarshal(data, &metadata)
	}

	// Add new entry
	metadata = append(metadata, &ResultMetadata{
		RunID:      run.ID,
		Filename:   filename,
		Path:       filepath.Join(m.resultsDir, filename),
		ModelName:  run.ModelName,
		Dataset:    run.DatasetName,
		Timestamp:  run.StartTime,
		TestCases:  run.Summary.TotalTestCases,
		PassRate:   float64(run.Summary.PassedTestCases) / float64(run.Summary.TotalTestCases),
	})

	// Keep only last 100 entries
	if len(metadata) > 100 {
		metadata = metadata[len(metadata)-100:]
	}

	// Save updated metadata
	data, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(metadataFile, data, 0644)
}

// ResultMetadata contains metadata about saved results
type ResultMetadata struct {
	RunID      string    `json:"run_id"`
	Filename   string    `json:"filename"`
	Path       string    `json:"path"`
	ModelName  string    `json:"model_name"`
	Dataset    string    `json:"dataset"`
	Timestamp  time.Time `json:"timestamp"`
	TestCases  int       `json:"test_cases"`
	PassRate   float64   `json:"pass_rate"`
}

// Comparison represents a comparison between multiple runs
type Comparison struct {
	RunIDs    []string                   `json:"run_ids"`
	Models    []string                   `json:"models"`
	Datasets  []string                   `json:"datasets"`
	Metrics   map[string]*MetricComparison `json:"metrics"`
	BestRun   string                     `json:"best_run"`
	Summary   string                     `json:"summary"`
	Timestamp time.Time                  `json:"timestamp"`
}

// MetricComparison contains comparison data for a single metric
type MetricComparison struct {
	Name   string    `json:"name"`
	Values []float64 `json:"values"`
	Mean   float64   `json:"mean"`
	StdDev float64   `json:"std_dev"`
	Min    float64   `json:"min"`
	Max    float64   `json:"max"`
}

// FormatComparison formats a comparison for display
func FormatComparison(comparison *Comparison, w io.Writer) {
	fmt.Fprintf(w, "Run Comparison Report\n")
	fmt.Fprintf(w, "=====================\n\n")
	
	fmt.Fprintf(w, "Runs Compared: %d\n", len(comparison.RunIDs))
	fmt.Fprintf(w, "Models: %s\n", strings.Join(comparison.Models, ", "))
	fmt.Fprintf(w, "Datasets: %s\n\n", strings.Join(comparison.Datasets, ", "))
	
	fmt.Fprintf(w, "Metric Comparison:\n")
	fmt.Fprintf(w, "-----------------\n")
	
	for metric, mc := range comparison.Metrics {
		fmt.Fprintf(w, "\n%s:\n", metric)
		for i, runID := range comparison.RunIDs {
			fmt.Fprintf(w, "  %s: %.3f\n", runID[:8], mc.Values[i])
		}
		fmt.Fprintf(w, "  Mean: %.3f, StdDev: %.3f\n", mc.Mean, mc.StdDev)
		fmt.Fprintf(w, "  Range: [%.3f, %.3f]\n", mc.Min, mc.Max)
	}
	
	fmt.Fprintf(w, "\nBest Run: %s\n", comparison.BestRun)
	fmt.Fprintf(w, "Summary: %s\n", comparison.Summary)
}

// Helper functions
func calculateMean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

func calculateStdDev(values []float64, mean float64) float64 {
	if len(values) <= 1 {
		return 0
	}
	sumSquares := 0.0
	for _, v := range values {
		diff := v - mean
		sumSquares += diff * diff
	}
	return math.Sqrt(sumSquares / float64(len(values)-1))
}

func calculateMin(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	min := values[0]
	for _, v := range values[1:] {
		if v < min {
			min = v
		}
	}
	return min
}

func calculateMax(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	max := values[0]
	for _, v := range values[1:] {
		if v > max {
			max = v
		}
	}
	return max
}

func findBestRun(runs []*evaluation.Run) string {
	if len(runs) == 0 {
		return ""
	}
	
	bestRun := runs[0]
	bestScore := float64(runs[0].Summary.PassedTestCases) / float64(runs[0].Summary.TotalTestCases)
	
	for _, run := range runs[1:] {
		score := float64(run.Summary.PassedTestCases) / float64(run.Summary.TotalTestCases)
		if score > bestScore {
			bestScore = score
			bestRun = run
		}
	}
	
	return bestRun.ID
}

func generateComparisonSummary(comparison *Comparison) string {
	var summary strings.Builder
	
	// Find metrics with significant differences
	for metric, mc := range comparison.Metrics {
		if mc.StdDev > 0.1 { // Significant variation
			summary.WriteString(fmt.Sprintf("%s shows significant variation (σ=%.3f). ", metric, mc.StdDev))
		}
	}
	
	if summary.Len() == 0 {
		summary.WriteString("All runs show consistent performance across metrics.")
	}
	
	return summary.String()
}

// resultsPath generates the file path for a run result
func (m *Manager) resultsPath(run *evaluation.Run, format string) string {
	filename := m.generateRunFileName(run)
	return filepath.Join(m.resultsDir, filename+"."+format)
}

// generateRunFileName generates a filename for a run
func (m *Manager) generateRunFileName(run *evaluation.Run) string {
	timestamp := run.StartTime.Format("20060102_150405")
	return fmt.Sprintf("run_%s_%s", run.ID, timestamp)
}