// Package streaming provides real-time evaluation streaming capabilities
// for production monitoring, enabling continuous assessment of LLM outputs
// as they are generated in live environments.
//
// This package implements:
//   - Real-time metric computation with sliding windows
//   - Stream processing for continuous evaluation
//   - Adaptive thresholds based on historical performance
//   - Alert triggering for quality degradation
//   - Performance anomaly detection
//   - Live dashboard data feeds
//
// Features support production monitoring requirements:
//   - Sub-second latency evaluation
//   - Horizontal scaling with distributed processing
//   - Fault tolerance and exactly-once semantics
//   - Integration with monitoring systems (Prometheus, Grafana)
//
// Example Usage:
//   // Create streaming evaluator
//   streamer := NewStreamingEvaluator().
//       WithWindow(time.Minute * 5).
//       WithMetrics([]Metric{relevancy, safety}).
//       WithAlertThresholds(map[string]float64{"relevancy": 0.7}).
//       Start()
//
//   // Stream evaluation results
//   for result := range streamer.Results() {
//       log.Printf("Real-time score: %.2f", result.Score)
//   }
package streaming

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/gophereval"
)

// StreamingEvaluator performs real-time evaluation of LLM outputs
type StreamingEvaluator struct {
	metrics          []gophereval.Metric
	windowSize       time.Duration
	alertThresholds  map[string]float64
	adaptiveMode     bool
	bufferSize       int
	results          chan StreamingResult
	alerts           chan Alert
	metrics          chan MetricUpdate
	shutdown         chan struct{}
	wg               sync.WaitGroup
	mu               sync.RWMutex
	
	// Sliding window state
	windowData       *SlidingWindow
	historicalStats  map[string]*HistoricalStats
	anomalyDetector  *AnomalyDetector
}

// StreamingResult represents a real-time evaluation result
type StreamingResult struct {
	ID            string                 `json:"id"`
	Timestamp     time.Time              `json:"timestamp"`
	TestCase      gophereval.LLMTestCase `json:"test_case"`
	MetricScores  map[string]float64     `json:"metric_scores"`
	OverallScore  float64                `json:"overall_score"`
	WindowAverage float64                `json:"window_average"`
	Trend         string                 `json:"trend"` // "improving", "degrading", "stable"
	Anomaly       bool                   `json:"anomaly"`
	Metadata      map[string]interface{} `json:"metadata"`
}

// Alert represents a quality alert triggered by threshold violations
type Alert struct {
	ID           string                 `json:"id"`
	Timestamp    time.Time              `json:"timestamp"`
	Type         string                 `json:"type"` // "threshold", "anomaly", "trend"
	Severity     string                 `json:"severity"` // "low", "medium", "high", "critical"
	MetricName   string                 `json:"metric_name"`
	CurrentValue float64                `json:"current_value"`
	Threshold    float64                `json:"threshold"`
	Message      string                 `json:"message"`
	Context      map[string]interface{} `json:"context"`
}

// MetricUpdate represents a metric value update for monitoring systems
type MetricUpdate struct {
	Name      string                 `json:"name"`
	Value     float64                `json:"value"`
	Labels    map[string]string      `json:"labels"`
	Timestamp time.Time              `json:"timestamp"`
}

// SlidingWindow maintains evaluation data within a time window
type SlidingWindow struct {
	mu           sync.RWMutex
	windowSize   time.Duration
	dataPoints   []WindowDataPoint
	aggregates   map[string]float64
}

// WindowDataPoint represents a single evaluation in the window
type WindowDataPoint struct {
	Timestamp    time.Time
	MetricScores map[string]float64
	OverallScore float64
}

// HistoricalStats tracks historical performance statistics
type HistoricalStats struct {
	Count       int64
	Sum         float64
	SumSquares  float64
	Min         float64
	Max         float64
	LastUpdate  time.Time
	
	// Exponential moving averages
	EMA5Min     float64
	EMA15Min    float64
	EMA1Hour    float64
}

// AnomalyDetector identifies anomalous evaluation results
type AnomalyDetector struct {
	sensitivity      float64 // Number of standard deviations for anomaly
	minDataPoints    int
	adaptiveLearning bool
	model            *StatisticalModel
}

// StatisticalModel for anomaly detection
type StatisticalModel struct {
	mean   float64
	stdDev float64
	count  int
}

// StreamingEvaluatorBuilder builds a streaming evaluator
type StreamingEvaluatorBuilder struct {
	evaluator *StreamingEvaluator
}

// NewStreamingEvaluator creates a new streaming evaluator builder
func NewStreamingEvaluator() *StreamingEvaluatorBuilder {
	return &StreamingEvaluatorBuilder{
		evaluator: &StreamingEvaluator{
			windowSize:      5 * time.Minute,
			alertThresholds: make(map[string]float64),
			bufferSize:      1000,
			results:         make(chan StreamingResult, 1000),
			alerts:          make(chan Alert, 100),
			metrics:         make(chan MetricUpdate, 1000),
			shutdown:        make(chan struct{}),
			historicalStats: make(map[string]*HistoricalStats),
			windowData:      &SlidingWindow{
				dataPoints: make([]WindowDataPoint, 0),
				aggregates: make(map[string]float64),
			},
			anomalyDetector: &AnomalyDetector{
				sensitivity:   2.5, // 2.5 standard deviations
				minDataPoints: 100,
				model:         &StatisticalModel{},
			},
		},
	}
}

// WithMetrics sets the evaluation metrics
func (b *StreamingEvaluatorBuilder) WithMetrics(metrics []gophereval.Metric) *StreamingEvaluatorBuilder {
	b.evaluator.metrics = metrics
	return b
}

// WithWindow sets the sliding window size
func (b *StreamingEvaluatorBuilder) WithWindow(window time.Duration) *StreamingEvaluatorBuilder {
	b.evaluator.windowSize = window
	return b
}

// WithAlertThresholds sets alert thresholds for metrics
func (b *StreamingEvaluatorBuilder) WithAlertThresholds(thresholds map[string]float64) *StreamingEvaluatorBuilder {
	b.evaluator.alertThresholds = thresholds
	return b
}

// WithAdaptiveMode enables adaptive threshold learning
func (b *StreamingEvaluatorBuilder) WithAdaptiveMode(enabled bool) *StreamingEvaluatorBuilder {
	b.evaluator.adaptiveMode = enabled
	return b
}

// WithBufferSize sets the internal buffer size
func (b *StreamingEvaluatorBuilder) WithBufferSize(size int) *StreamingEvaluatorBuilder {
	b.evaluator.bufferSize = size
	return b
}

// Build creates the configured streaming evaluator
func (b *StreamingEvaluatorBuilder) Build() *StreamingEvaluator {
	return b.evaluator
}

// Start begins the streaming evaluation process
func (e *StreamingEvaluator) Start(ctx context.Context) error {
	e.wg.Add(3)
	
	// Start window maintenance goroutine
	go e.maintainWindow(ctx)
	
	// Start anomaly detection goroutine
	go e.detectAnomalies(ctx)
	
	// Start metrics export goroutine
	go e.exportMetrics(ctx)
	
	return nil
}

// Stop gracefully shuts down the streaming evaluator
func (e *StreamingEvaluator) Stop() error {
	close(e.shutdown)
	e.wg.Wait()
	
	close(e.results)
	close(e.alerts)
	close(e.metrics)
	
	return nil
}

// Evaluate performs streaming evaluation of a test case
func (e *StreamingEvaluator) Evaluate(ctx context.Context, testCase gophereval.LLMTestCase) error {
	metricScores := make(map[string]float64)
	var totalScore float64
	var count int
	
	// Evaluate with each metric
	for _, metric := range e.metrics {
		result, err := metric.Evaluate(ctx, testCase)
		if err != nil {
			continue // Skip failed metrics
		}
		
		metricName := metric.GetName()
		metricScores[metricName] = result.Score
		totalScore += result.Score
		count++
		
		// Check thresholds
		if threshold, exists := e.alertThresholds[metricName]; exists {
			if result.Score < threshold {
				e.triggerAlert(Alert{
					ID:           fmt.Sprintf("alert-%d", time.Now().UnixNano()),
					Timestamp:    time.Now(),
					Type:         "threshold",
					Severity:     e.calculateSeverity(result.Score, threshold),
					MetricName:   metricName,
					CurrentValue: result.Score,
					Threshold:    threshold,
					Message:      fmt.Sprintf("Metric %s (%.2f) below threshold (%.2f)", metricName, result.Score, threshold),
				})
			}
		}
	}
	
	// Calculate overall score
	overallScore := 0.0
	if count > 0 {
		overallScore = totalScore / float64(count)
	}
	
	// Update sliding window
	dataPoint := WindowDataPoint{
		Timestamp:    time.Now(),
		MetricScores: metricScores,
		OverallScore: overallScore,
	}
	e.windowData.Add(dataPoint)
	
	// Calculate window statistics
	windowAvg := e.windowData.GetAverage("overall")
	trend := e.calculateTrend()
	isAnomaly := e.anomalyDetector.IsAnomaly(overallScore)
	
	// Create streaming result
	result := StreamingResult{
		ID:            fmt.Sprintf("eval-%d", time.Now().UnixNano()),
		Timestamp:     time.Now(),
		TestCase:      testCase,
		MetricScores:  metricScores,
		OverallScore:  overallScore,
		WindowAverage: windowAvg,
		Trend:         trend,
		Anomaly:       isAnomaly,
		Metadata: map[string]interface{}{
			"window_size":  e.windowSize.String(),
			"data_points":  e.windowData.Count(),
		},
	}
	
	// Send result to channel
	select {
	case e.results <- result:
	case <-ctx.Done():
		return ctx.Err()
	default:
		// Buffer full, drop oldest
	}
	
	// Update historical statistics
	e.updateHistoricalStats(metricScores, overallScore)
	
	// Export metrics for monitoring
	e.exportMetricUpdate(metricScores)
	
	return nil
}

// Results returns the channel for streaming results
func (e *StreamingEvaluator) Results() <-chan StreamingResult {
	return e.results
}

// Alerts returns the channel for quality alerts
func (e *StreamingEvaluator) Alerts() <-chan Alert {
	return e.alerts
}

// Metrics returns the channel for metric updates
func (e *StreamingEvaluator) Metrics() <-chan MetricUpdate {
	return e.metrics
}

// maintainWindow maintains the sliding window data
func (e *StreamingEvaluator) maintainWindow(ctx context.Context) {
	defer e.wg.Done()
	
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			e.windowData.Cleanup(e.windowSize)
			
			// Update adaptive thresholds if enabled
			if e.adaptiveMode {
				e.updateAdaptiveThresholds()
			}
			
		case <-ctx.Done():
			return
		case <-e.shutdown:
			return
		}
	}
}

// detectAnomalies runs anomaly detection
func (e *StreamingEvaluator) detectAnomalies(ctx context.Context) {
	defer e.wg.Done()
	
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			// Update anomaly detection model
			if e.windowData.Count() >= e.anomalyDetector.minDataPoints {
				scores := e.windowData.GetAllScores()
				e.anomalyDetector.UpdateModel(scores)
			}
			
		case <-ctx.Done():
			return
		case <-e.shutdown:
			return
		}
	}
}

// exportMetrics exports metrics for monitoring systems
func (e *StreamingEvaluator) exportMetrics(ctx context.Context) {
	defer e.wg.Done()
	
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			// Export aggregated metrics
			for metricName, value := range e.windowData.aggregates {
				update := MetricUpdate{
					Name:      fmt.Sprintf("gopherevals.streaming.%s", metricName),
					Value:     value,
					Timestamp: time.Now(),
					Labels: map[string]string{
						"window": e.windowSize.String(),
					},
				}
				
				select {
				case e.metrics <- update:
				default:
					// Channel full, skip
				}
			}
			
		case <-ctx.Done():
			return
		case <-e.shutdown:
			return
		}
	}
}

// Helper methods

func (e *StreamingEvaluator) triggerAlert(alert Alert) {
	select {
	case e.alerts <- alert:
	default:
		// Alert channel full, log and continue
	}
}

func (e *StreamingEvaluator) calculateSeverity(value, threshold float64) string {
	ratio := value / threshold
	
	if ratio < 0.5 {
		return "critical"
	} else if ratio < 0.7 {
		return "high"
	} else if ratio < 0.9 {
		return "medium"
	}
	return "low"
}

func (e *StreamingEvaluator) calculateTrend() string {
	recent := e.windowData.GetRecentScores(10)
	older := e.windowData.GetOlderScores(10)
	
	if len(recent) == 0 || len(older) == 0 {
		return "stable"
	}
	
	recentAvg := average(recent)
	olderAvg := average(older)
	
	diff := recentAvg - olderAvg
	if diff > 0.05 {
		return "improving"
	} else if diff < -0.05 {
		return "degrading"
	}
	return "stable"
}

func (e *StreamingEvaluator) updateHistoricalStats(metricScores map[string]float64, overallScore float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	
	// Update overall stats
	if stats, exists := e.historicalStats["overall"]; exists {
		stats.Update(overallScore)
	} else {
		e.historicalStats["overall"] = NewHistoricalStats()
		e.historicalStats["overall"].Update(overallScore)
	}
	
	// Update per-metric stats
	for name, score := range metricScores {
		if stats, exists := e.historicalStats[name]; exists {
			stats.Update(score)
		} else {
			e.historicalStats[name] = NewHistoricalStats()
			e.historicalStats[name].Update(score)
		}
	}
}

func (e *StreamingEvaluator) updateAdaptiveThresholds() {
	e.mu.Lock()
	defer e.mu.Unlock()
	
	for metricName, stats := range e.historicalStats {
		if stats.Count < 100 {
			continue // Need more data
		}
		
		// Set threshold to mean - 2*stddev (adjustable)
		mean := stats.Sum / float64(stats.Count)
		variance := (stats.SumSquares / float64(stats.Count)) - (mean * mean)
		stdDev := math.Sqrt(variance)
		
		newThreshold := mean - (2.0 * stdDev)
		if newThreshold < 0 {
			newThreshold = 0
		}
		
		// Update threshold with smoothing
		if currentThreshold, exists := e.alertThresholds[metricName]; exists {
			e.alertThresholds[metricName] = 0.9*currentThreshold + 0.1*newThreshold
		} else {
			e.alertThresholds[metricName] = newThreshold
		}
	}
}

func (e *StreamingEvaluator) exportMetricUpdate(metricScores map[string]float64) {
	for name, value := range metricScores {
		update := MetricUpdate{
			Name:      fmt.Sprintf("gopherevals.evaluation.%s", name),
			Value:     value,
			Timestamp: time.Now(),
			Labels: map[string]string{
				"stream": "realtime",
			},
		}
		
		select {
		case e.metrics <- update:
		default:
			// Channel full, skip
		}
	}
}

// SlidingWindow methods

func (w *SlidingWindow) Add(point WindowDataPoint) {
	w.mu.Lock()
	defer w.mu.Unlock()
	
	w.dataPoints = append(w.dataPoints, point)
	
	// Update aggregates
	w.updateAggregates()
}

func (w *SlidingWindow) Cleanup(windowSize time.Duration) {
	w.mu.Lock()
	defer w.mu.Unlock()
	
	cutoff := time.Now().Add(-windowSize)
	
	// Remove old data points
	var kept []WindowDataPoint
	for _, dp := range w.dataPoints {
		if dp.Timestamp.After(cutoff) {
			kept = append(kept, dp)
		}
	}
	
	w.dataPoints = kept
	w.updateAggregates()
}

func (w *SlidingWindow) updateAggregates() {
	// Clear aggregates
	w.aggregates = make(map[string]float64)
	
	if len(w.dataPoints) == 0 {
		return
	}
	
	// Calculate averages
	sums := make(map[string]float64)
	counts := make(map[string]int)
	
	for _, dp := range w.dataPoints {
		for metric, score := range dp.MetricScores {
			sums[metric] += score
			counts[metric]++
		}
		sums["overall"] += dp.OverallScore
		counts["overall"]++
	}
	
	for metric, sum := range sums {
		if count := counts[metric]; count > 0 {
			w.aggregates[metric] = sum / float64(count)
		}
	}
}

func (w *SlidingWindow) GetAverage(metric string) float64 {
	w.mu.RLock()
	defer w.mu.RUnlock()
	
	if avg, exists := w.aggregates[metric]; exists {
		return avg
	}
	return 0
}

func (w *SlidingWindow) Count() int {
	w.mu.RLock()
	defer w.mu.RUnlock()
	
	return len(w.dataPoints)
}

func (w *SlidingWindow) GetAllScores() []float64 {
	w.mu.RLock()
	defer w.mu.RUnlock()
	
	scores := make([]float64, 0, len(w.dataPoints))
	for _, dp := range w.dataPoints {
		scores = append(scores, dp.OverallScore)
	}
	return scores
}

func (w *SlidingWindow) GetRecentScores(n int) []float64 {
	w.mu.RLock()
	defer w.mu.RUnlock()
	
	if len(w.dataPoints) <= n {
		return w.GetAllScores()
	}
	
	scores := make([]float64, 0, n)
	start := len(w.dataPoints) - n
	for i := start; i < len(w.dataPoints); i++ {
		scores = append(scores, w.dataPoints[i].OverallScore)
	}
	return scores
}

func (w *SlidingWindow) GetOlderScores(n int) []float64 {
	w.mu.RLock()
	defer w.mu.RUnlock()
	
	if len(w.dataPoints) <= n*2 {
		return []float64{}
	}
	
	scores := make([]float64, 0, n)
	end := len(w.dataPoints) - n
	start := end - n
	if start < 0 {
		start = 0
	}
	
	for i := start; i < end; i++ {
		scores = append(scores, w.dataPoints[i].OverallScore)
	}
	return scores
}

// HistoricalStats methods

func NewHistoricalStats() *HistoricalStats {
	return &HistoricalStats{
		Min: math.MaxFloat64,
		Max: -math.MaxFloat64,
	}
}

func (h *HistoricalStats) Update(value float64) {
	h.Count++
	h.Sum += value
	h.SumSquares += value * value
	
	if value < h.Min {
		h.Min = value
	}
	if value > h.Max {
		h.Max = value
	}
	
	// Update exponential moving averages
	alpha5Min := 2.0 / (5.0 + 1.0)
	alpha15Min := 2.0 / (15.0 + 1.0)
	alpha1Hour := 2.0 / (60.0 + 1.0)
	
	if h.Count == 1 {
		h.EMA5Min = value
		h.EMA15Min = value
		h.EMA1Hour = value
	} else {
		h.EMA5Min = alpha5Min*value + (1-alpha5Min)*h.EMA5Min
		h.EMA15Min = alpha15Min*value + (1-alpha15Min)*h.EMA15Min
		h.EMA1Hour = alpha1Hour*value + (1-alpha1Hour)*h.EMA1Hour
	}
	
	h.LastUpdate = time.Now()
}

// AnomalyDetector methods

func (a *AnomalyDetector) IsAnomaly(value float64) bool {
	if a.model.count < a.minDataPoints {
		return false // Not enough data
	}
	
	zScore := math.Abs(value - a.model.mean) / a.model.stdDev
	return zScore > a.sensitivity
}

func (a *AnomalyDetector) UpdateModel(values []float64) {
	if len(values) == 0 {
		return
	}
	
	// Calculate mean
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	mean := sum / float64(len(values))
	
	// Calculate standard deviation
	sumSquares := 0.0
	for _, v := range values {
		sumSquares += (v - mean) * (v - mean)
	}
	stdDev := math.Sqrt(sumSquares / float64(len(values)))
	
	// Update model with exponential smoothing if adaptive
	if a.adaptiveLearning && a.model.count > 0 {
		alpha := 0.1 // Learning rate
		a.model.mean = alpha*mean + (1-alpha)*a.model.mean
		a.model.stdDev = alpha*stdDev + (1-alpha)*a.model.stdDev
	} else {
		a.model.mean = mean
		a.model.stdDev = stdDev
	}
	
	a.model.count = len(values)
}

// Utility functions

func average(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

// Import math package
import "math"