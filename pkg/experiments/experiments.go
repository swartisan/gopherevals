// Package analytics provides experiment tracking and result analytics capabilities
// for the GopherEvals framework. This package enables researchers and engineers
// to track evaluation runs, compare model performance, and analyze results
// with statistical rigor inspired by modern ML experiment tracking platforms.
//
// Key features include:
//   - Experiment versioning and metadata tracking
//   - Statistical analysis and significance testing
//   - Performance regression detection
//   - Result comparison and visualization data
//   - Hyperparameter tracking and optimization
//   - Export capabilities for external analysis tools
//
// The analytics system is designed to provide insights comparable to
// platforms like Weights & Biases, MLflow, and Comet ML.
package experiments

import (
	"context"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// ExperimentTracker manages experiment lifecycle and results storage
type ExperimentTracker struct {
	storage Storage
	config  TrackerConfig
}

// TrackerConfig defines configuration for the experiment tracker
type TrackerConfig struct {
	ProjectName     string `json:"project_name"`
	StorageBackend  string `json:"storage_backend"` // "sqlite", "postgres", "memory"
	RetentionPeriod string `json:"retention_period"`
	EnableMetrics   bool   `json:"enable_metrics"`
	EnableAlerts    bool   `json:"enable_alerts"`
}

// Storage interface for persisting experiment data
type Storage interface {
	SaveExperiment(ctx context.Context, experiment *Experiment) error
	GetExperiment(ctx context.Context, id string) (*Experiment, error)
	ListExperiments(ctx context.Context, filters ExperimentFilters) ([]*Experiment, error)
	SaveRun(ctx context.Context, run *ExperimentRun) error
	GetRun(ctx context.Context, experimentID, runID string) (*ExperimentRun, error)
	ListRuns(ctx context.Context, experimentID string, filters RunFilters) ([]*ExperimentRun, error)
	UpdateRunStatus(ctx context.Context, experimentID, runID string, status RunStatus) error
	Close() error
}

// Experiment represents a collection of related evaluation runs
type Experiment struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	ProjectName string                 `json:"project_name"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	CreatedBy   string                 `json:"created_by"`
	Tags        []string               `json:"tags"`
	Metadata    map[string]interface{} `json:"metadata"`
	Config      ExperimentConfig       `json:"config"`
	Status      ExperimentStatus       `json:"status"`
	RunCount    int                    `json:"run_count"`
}

// ExperimentConfig defines the experiment parameters
type ExperimentConfig struct {
	ModelConfigs     []ModelConfig          `json:"model_configs"`
	DatasetConfig    DatasetConfig          `json:"dataset_config"`
	EvaluatorConfigs []EvaluatorConfig      `json:"evaluator_configs"`
	Hyperparameters  map[string]interface{} `json:"hyperparameters"`
	Environment      map[string]string      `json:"environment"`
}

// ModelConfig represents model configuration for experiments
type ModelConfig struct {
	Name     string                 `json:"name"`
	Provider string                 `json:"provider"`
	Version  string                 `json:"version,omitempty"`
	Config   map[string]interface{} `json:"config"`
}

// DatasetConfig represents dataset configuration
type DatasetConfig struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Version string `json:"version,omitempty"`
	Split   string `json:"split,omitempty"` // "train", "test", "validation"
}

// EvaluatorConfig represents evaluator configuration
type EvaluatorConfig struct {
	Name   string                 `json:"name"`
	Type   string                 `json:"type"` // "rule-based", "llm-judge", "custom"
	Config map[string]interface{} `json:"config"`
}

// ExperimentStatus represents the current state of an experiment
type ExperimentStatus string

const (
	ExperimentStatusActive    ExperimentStatus = "active"
	ExperimentStatusCompleted ExperimentStatus = "completed"
	ExperimentStatusFailed    ExperimentStatus = "failed"
	ExperimentStatusArchived  ExperimentStatus = "archived"
)

// ExperimentRun represents a single execution within an experiment
type ExperimentRun struct {
	ID           string                 `json:"id"`
	ExperimentID string                 `json:"experiment_id"`
	Name         string                 `json:"name,omitempty"`
	StartTime    time.Time              `json:"start_time"`
	EndTime      time.Time              `json:"end_time,omitempty"`
	Duration     time.Duration          `json:"duration"`
	Status       RunStatus              `json:"status"`
	ModelName    string                 `json:"model_name"`
	DatasetName  string                 `json:"dataset_name"`
	RunConfig    map[string]interface{} `json:"run_config"`
	Results      RunResults             `json:"results"`
	Metrics      map[string]float64     `json:"metrics"`
	Metadata     map[string]interface{} `json:"metadata"`
	ErrorMessage string                 `json:"error_message,omitempty"`
}

// RunStatus represents the status of an experiment run
type RunStatus string

const (
	RunStatusRunning   RunStatus = "running"
	RunStatusCompleted RunStatus = "completed"
	RunStatusFailed    RunStatus = "failed"
	RunStatusCancelled RunStatus = "cancelled"
)

// RunResults contains the detailed evaluation results
type RunResults struct {
	Summary            evaluation.Summary `json:"summary"`
	TestCaseResults    []TestCaseResult   `json:"test_case_results"`
	EvaluatorScores    map[string]float64 `json:"evaluator_scores"`
	PerformanceMetrics PerformanceMetrics `json:"performance_metrics"`
}

// TestCaseResult contains results for individual test cases
type TestCaseResult struct {
	TestCaseID      string                                 `json:"test_case_id"`
	Input           string                                 `json:"input"`
	Output          string                                 `json:"output"`
	ExpectedOutput  string                                 `json:"expected_output,omitempty"`
	EvaluatorScores map[string]evaluation.EvaluationResult `json:"evaluator_scores"`
	ExecutionTime   time.Duration                          `json:"execution_time"`
	Passed          bool                                   `json:"passed"`
}

// PerformanceMetrics tracks system performance during evaluation
type PerformanceMetrics struct {
	TotalTokensUsed     int64         `json:"total_tokens_used"`
	AverageLatency      time.Duration `json:"average_latency"`
	ThroughputPerSecond float64       `json:"throughput_per_second"`
	ErrorRate           float64       `json:"error_rate"`
	CostEstimate        float64       `json:"cost_estimate,omitempty"`
}

// ExperimentFilters for filtering experiment listings
type ExperimentFilters struct {
	ProjectName string             `json:"project_name,omitempty"`
	Status      []ExperimentStatus `json:"status,omitempty"`
	Tags        []string           `json:"tags,omitempty"`
	CreatedBy   string             `json:"created_by,omitempty"`
	DateRange   *DateRange         `json:"date_range,omitempty"`
}

// RunFilters for filtering run listings
type RunFilters struct {
	Status    []RunStatus `json:"status,omitempty"`
	ModelName string      `json:"model_name,omitempty"`
	DateRange *DateRange  `json:"date_range,omitempty"`
	MinScore  *float64    `json:"min_score,omitempty"`
	MaxScore  *float64    `json:"max_score,omitempty"`
}

// DateRange represents a time range filter
type DateRange struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// NewExperimentTracker creates a new experiment tracker
func NewExperimentTracker(storage Storage, config TrackerConfig) *ExperimentTracker {
	return &ExperimentTracker{
		storage: storage,
		config:  config,
	}
}

// CreateExperiment creates a new experiment
func (et *ExperimentTracker) CreateExperiment(ctx context.Context, name, description string, config ExperimentConfig) (*Experiment, error) {
	experiment := &Experiment{
		ID:          generateExperimentID(),
		Name:        name,
		Description: description,
		ProjectName: et.config.ProjectName,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Config:      config,
		Status:      ExperimentStatusActive,
		Metadata:    make(map[string]interface{}),
	}

	if err := et.storage.SaveExperiment(ctx, experiment); err != nil {
		return nil, fmt.Errorf("failed to save experiment: %w", err)
	}

	return experiment, nil
}

// StartRun begins a new run within an experiment
func (et *ExperimentTracker) StartRun(ctx context.Context, experimentID, modelName, datasetName string, runConfig map[string]interface{}) (*ExperimentRun, error) {
	run := &ExperimentRun{
		ID:           generateRunID(),
		ExperimentID: experimentID,
		StartTime:    time.Now(),
		Status:       RunStatusRunning,
		ModelName:    modelName,
		DatasetName:  datasetName,
		RunConfig:    runConfig,
		Metrics:      make(map[string]float64),
		Metadata:     make(map[string]interface{}),
	}

	if err := et.storage.SaveRun(ctx, run); err != nil {
		return nil, fmt.Errorf("failed to save run: %w", err)
	}

	return run, nil
}

// FinishRun completes a run with results
func (et *ExperimentTracker) FinishRun(ctx context.Context, experimentID, runID string, evaluationRun *evaluation.Run) error {
	run, err := et.storage.GetRun(ctx, experimentID, runID)
	if err != nil {
		return fmt.Errorf("failed to get run: %w", err)
	}

	// Convert evaluation.Run to our format
	run.EndTime = evaluationRun.EndTime
	run.Duration = evaluationRun.EndTime.Sub(run.StartTime)
	run.Status = RunStatusCompleted

	// Convert results
	run.Results = RunResults{
		Summary:            evaluationRun.Summary,
		EvaluatorScores:    evaluationRun.Summary.AverageScores,
		TestCaseResults:    convertTestCaseResults(evaluationRun.Results),
		PerformanceMetrics: calculatePerformanceMetrics(evaluationRun),
	}

	// Extract metrics
	run.Metrics = evaluationRun.Summary.AverageScores
	run.Metrics["total_test_cases"] = float64(evaluationRun.Summary.TotalTestCases)
	run.Metrics["passed_test_cases"] = float64(evaluationRun.Summary.PassedTestCases)
	run.Metrics["failed_test_cases"] = float64(evaluationRun.Summary.FailedTestCases)
	run.Metrics["execution_time_seconds"] = evaluationRun.Summary.TotalExecutionTime.Seconds()

	return et.storage.SaveRun(ctx, run)
}

// FailRun marks a run as failed
func (et *ExperimentTracker) FailRun(ctx context.Context, experimentID, runID string, errorMessage string) error {
	run, err := et.storage.GetRun(ctx, experimentID, runID)
	if err != nil {
		return fmt.Errorf("failed to get run: %w", err)
	}

	run.EndTime = time.Now()
	run.Duration = run.EndTime.Sub(run.StartTime)
	run.Status = RunStatusFailed
	run.ErrorMessage = errorMessage

	return et.storage.SaveRun(ctx, run)
}

// GetExperiment retrieves an experiment by ID
func (et *ExperimentTracker) GetExperiment(ctx context.Context, id string) (*Experiment, error) {
	return et.storage.GetExperiment(ctx, id)
}

// ListExperiments lists experiments with optional filters
func (et *ExperimentTracker) ListExperiments(ctx context.Context, filters ExperimentFilters) ([]*Experiment, error) {
	return et.storage.ListExperiments(ctx, filters)
}

// GetRun retrieves a run by experiment and run ID
func (et *ExperimentTracker) GetRun(ctx context.Context, experimentID, runID string) (*ExperimentRun, error) {
	return et.storage.GetRun(ctx, experimentID, runID)
}

// ListRuns lists runs for an experiment with optional filters
func (et *ExperimentTracker) ListRuns(ctx context.Context, experimentID string, filters RunFilters) ([]*ExperimentRun, error) {
	return et.storage.ListRuns(ctx, experimentID, filters)
}

func convertTestCaseResults(coreResults []evaluation.TestResult) []TestCaseResult {
	results := make([]TestCaseResult, len(coreResults))
	for i, cr := range coreResults {
		passed := true
		for _, evalResult := range cr.EvaluatorScores {
			if !evalResult.Passed {
				passed = false
				break
			}
		}

		results[i] = TestCaseResult{
			TestCaseID:      cr.TestCaseID,
			Input:           cr.Input,
			Output:          cr.Output,
			ExpectedOutput:  cr.ExpectedOutput,
			EvaluatorScores: cr.EvaluatorScores,
			ExecutionTime:   cr.ExecutionTime,
			Passed:          passed,
		}
	}
	return results
}

func calculatePerformanceMetrics(evaluationRun *evaluation.Run) PerformanceMetrics {
	totalCases := len(evaluationRun.Results)
	if totalCases == 0 {
		return PerformanceMetrics{}
	}

	var totalLatency time.Duration
	errorCount := 0

	for _, result := range evaluationRun.Results {
		totalLatency += result.ExecutionTime
		if _, hasError := result.Metadata["error"]; hasError {
			errorCount++
		}
	}

	avgLatency := totalLatency / time.Duration(totalCases)
	throughput := float64(totalCases) / evaluationRun.Summary.TotalExecutionTime.Seconds()
	errorRate := float64(errorCount) / float64(totalCases)

	return PerformanceMetrics{
		AverageLatency:      avgLatency,
		ThroughputPerSecond: throughput,
		ErrorRate:           errorRate,
	}
}

func generateExperimentID() string {
	return fmt.Sprintf("exp_%d", time.Now().UnixNano())
}

func generateRunID() string {
	return fmt.Sprintf("run_%d", time.Now().UnixNano())
}

// ResultAnalyzer provides statistical analysis of experiment results
type ResultAnalyzer struct {
	confidenceLevel float64 // Default 0.95 for 95% confidence
}

// NewResultAnalyzer creates a new result analyzer
func NewResultAnalyzer(confidenceLevel float64) *ResultAnalyzer {
	if confidenceLevel <= 0 || confidenceLevel >= 1 {
		confidenceLevel = 0.95
	}
	return &ResultAnalyzer{
		confidenceLevel: confidenceLevel,
	}
}

// ComparisonResult contains the results of comparing two experiment runs
type ComparisonResult struct {
	BaselineRun         *ExperimentRun     `json:"baseline_run"`
	ComparisonRun       *ExperimentRun     `json:"comparison_run"`
	MetricComparisons   []MetricComparison `json:"metric_comparisons"`
	OverallSignificance bool               `json:"overall_significance"`
	Recommendation      string             `json:"recommendation"`
	ConfidenceLevel     float64            `json:"confidence_level"`
}

// MetricComparison represents comparison between two metric values
type MetricComparison struct {
	MetricName         string     `json:"metric_name"`
	BaselineValue      float64    `json:"baseline_value"`
	ComparisonValue    float64    `json:"comparison_value"`
	AbsoluteDifference float64    `json:"absolute_difference"`
	RelativeDifference float64    `json:"relative_difference"` // Percentage
	IsSignificant      bool       `json:"is_significant"`
	PValue             float64    `json:"p_value,omitempty"`
	ConfidenceInterval [2]float64 `json:"confidence_interval,omitempty"`
	Interpretation     string     `json:"interpretation"`
}

// CompareRuns performs statistical comparison between two experiment runs
func (ra *ResultAnalyzer) CompareRuns(baseline, comparison *ExperimentRun) *ComparisonResult {
	result := &ComparisonResult{
		BaselineRun:       baseline,
		ComparisonRun:     comparison,
		ConfidenceLevel:   ra.confidenceLevel,
		MetricComparisons: make([]MetricComparison, 0),
	}

	// Find common metrics
	for metricName, baselineValue := range baseline.Metrics {
		if comparisonValue, exists := comparison.Metrics[metricName]; exists {
			comparison := ra.compareMetric(metricName, baselineValue, comparisonValue, baseline, comparison)
			result.MetricComparisons = append(result.MetricComparisons, comparison)
		}
	}

	// Sort comparisons by significance
	sort.Slice(result.MetricComparisons, func(i, j int) bool {
		if result.MetricComparisons[i].IsSignificant != result.MetricComparisons[j].IsSignificant {
			return result.MetricComparisons[i].IsSignificant
		}
		return math.Abs(result.MetricComparisons[i].RelativeDifference) >
			math.Abs(result.MetricComparisons[j].RelativeDifference)
	})

	// Determine overall significance
	significantCount := 0
	for _, comp := range result.MetricComparisons {
		if comp.IsSignificant {
			significantCount++
		}
	}
	result.OverallSignificance = significantCount > 0

	// Generate recommendation
	result.Recommendation = ra.generateRecommendation(result)

	return result
}

func (ra *ResultAnalyzer) compareMetric(metricName string, baseline, comparison float64, baselineRun, comparisonRun *ExperimentRun) MetricComparison {
	absoDiff := comparison - baseline
	relativeDiff := 0.0
	if baseline != 0 {
		relativeDiff = (absoDiff / baseline) * 100
	}

	// For simplicity, we'll use a threshold-based significance test
	// In a full implementation, you'd use proper statistical tests
	threshold := 0.05 // 5% change threshold
	isSignificant := math.Abs(relativeDiff) > threshold*100

	interpretation := ra.interpretChange(metricName, relativeDiff, isSignificant)

	return MetricComparison{
		MetricName:         metricName,
		BaselineValue:      baseline,
		ComparisonValue:    comparison,
		AbsoluteDifference: absoDiff,
		RelativeDifference: relativeDiff,
		IsSignificant:      isSignificant,
		Interpretation:     interpretation,
	}
}

func (ra *ResultAnalyzer) interpretChange(metricName string, relativeDiff float64, isSignificant bool) string {
	if !isSignificant {
		return "No significant change"
	}

	direction := "improved"
	if relativeDiff < 0 {
		direction = "declined"
	}

	magnitude := "slightly"
	absChange := math.Abs(relativeDiff)
	if absChange > 20 {
		magnitude = "significantly"
	} else if absChange > 10 {
		magnitude = "moderately"
	}

	return fmt.Sprintf("%s %s by %.1f%%", magnitude, direction, math.Abs(relativeDiff))
}

func (ra *ResultAnalyzer) generateRecommendation(result *ComparisonResult) string {
	if !result.OverallSignificance {
		return "No significant performance differences detected. Consider running additional experiments with larger datasets."
	}

	positiveChanges := 0
	negativeChanges := 0

	for _, comp := range result.MetricComparisons {
		if comp.IsSignificant {
			if comp.RelativeDifference > 0 {
				positiveChanges++
			} else {
				negativeChanges++
			}
		}
	}

	if positiveChanges > negativeChanges {
		return "The comparison run shows overall improvement. Consider deploying this configuration."
	} else if negativeChanges > positiveChanges {
		return "The comparison run shows performance degradation. Investigate the changes and consider reverting."
	} else {
		return "Mixed results detected. Analyze individual metrics to determine the best path forward."
	}
}

// RegressionDetector identifies performance regressions across runs
type RegressionDetector struct {
	thresholds map[string]float64 // Metric name -> regression threshold
	lookback   int                // Number of previous runs to consider
}

// NewRegressionDetector creates a new regression detector
func NewRegressionDetector(thresholds map[string]float64, lookback int) *RegressionDetector {
	if thresholds == nil {
		thresholds = map[string]float64{
			"default": 0.05, // 5% regression threshold
		}
	}
	if lookback <= 0 {
		lookback = 5
	}

	return &RegressionDetector{
		thresholds: thresholds,
		lookback:   lookback,
	}
}

// RegressionAlert represents a detected performance regression
type RegressionAlert struct {
	ExperimentID         string        `json:"experiment_id"`
	RunID                string        `json:"run_id"`
	MetricName           string        `json:"metric_name"`
	CurrentValue         float64       `json:"current_value"`
	BaselineValue        float64       `json:"baseline_value"`
	RegressionPercentage float64       `json:"regression_percentage"`
	Severity             AlertSeverity `json:"severity"`
	DetectedAt           time.Time     `json:"detected_at"`
	Message              string        `json:"message"`
}

// AlertSeverity levels for regressions
type AlertSeverity string

const (
	AlertSeverityLow      AlertSeverity = "low"
	AlertSeverityMedium   AlertSeverity = "medium"
	AlertSeverityHigh     AlertSeverity = "high"
	AlertSeverityCritical AlertSeverity = "critical"
)

// CheckForRegressions analyzes a run for performance regressions
func (rd *RegressionDetector) CheckForRegressions(ctx context.Context, tracker *ExperimentTracker, experimentID, runID string) ([]*RegressionAlert, error) {
	currentRun, err := tracker.GetRun(ctx, experimentID, runID)
	if err != nil {
		return nil, fmt.Errorf("failed to get current run: %w", err)
	}

	// Get recent runs for baseline
	recentRuns, err := tracker.ListRuns(ctx, experimentID, RunFilters{
		Status: []RunStatus{RunStatusCompleted},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get recent runs: %w", err)
	}

	// Sort by start time (most recent first) and get baseline
	sort.Slice(recentRuns, func(i, j int) bool {
		return recentRuns[i].StartTime.After(recentRuns[j].StartTime)
	})

	// Remove current run and get baseline runs
	baselineRuns := make([]*ExperimentRun, 0, rd.lookback)
	for _, run := range recentRuns {
		if run.ID != runID && len(baselineRuns) < rd.lookback {
			baselineRuns = append(baselineRuns, run)
		}
	}

	if len(baselineRuns) == 0 {
		return nil, nil // No baseline available
	}

	alerts := make([]*RegressionAlert, 0)

	// Check each metric for regressions
	for metricName, currentValue := range currentRun.Metrics {
		baselineValue := rd.calculateBaselineValue(metricName, baselineRuns)
		if baselineValue == 0 {
			continue // Skip if no baseline available
		}

		regressionPercentage := (baselineValue - currentValue) / baselineValue * 100
		threshold := rd.getThreshold(metricName)

		if regressionPercentage > threshold*100 { // Regression detected
			alert := &RegressionAlert{
				ExperimentID:         experimentID,
				RunID:                runID,
				MetricName:           metricName,
				CurrentValue:         currentValue,
				BaselineValue:        baselineValue,
				RegressionPercentage: regressionPercentage,
				DetectedAt:           time.Now(),
				Severity:             rd.calculateSeverity(regressionPercentage),
				Message:              rd.buildAlertMessage(metricName, regressionPercentage),
			}
			alerts = append(alerts, alert)
		}
	}

	return alerts, nil
}

func (rd *RegressionDetector) calculateBaselineValue(metricName string, baselineRuns []*ExperimentRun) float64 {
	values := make([]float64, 0, len(baselineRuns))

	for _, run := range baselineRuns {
		if value, exists := run.Metrics[metricName]; exists {
			values = append(values, value)
		}
	}

	if len(values) == 0 {
		return 0
	}

	// Calculate mean as baseline
	sum := 0.0
	for _, value := range values {
		sum += value
	}
	return sum / float64(len(values))
}

func (rd *RegressionDetector) getThreshold(metricName string) float64 {
	if threshold, exists := rd.thresholds[metricName]; exists {
		return threshold
	}
	return rd.thresholds["default"]
}

func (rd *RegressionDetector) calculateSeverity(regressionPercentage float64) AlertSeverity {
	abs := math.Abs(regressionPercentage)

	switch {
	case abs >= 50:
		return AlertSeverityCritical
	case abs >= 25:
		return AlertSeverityHigh
	case abs >= 10:
		return AlertSeverityMedium
	default:
		return AlertSeverityLow
	}
}

func (rd *RegressionDetector) buildAlertMessage(metricName string, regressionPercentage float64) string {
	return fmt.Sprintf("Performance regression detected in %s: %.1f%% decrease from baseline",
		metricName, regressionPercentage)
}
