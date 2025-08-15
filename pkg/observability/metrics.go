// Package observability provides comprehensive metrics collection and monitoring
// capabilities for the GopherEvals framework, including custom metrics,
// performance monitoring, and real-time analytics.
package observability

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// MetricsCollector manages OpenTelemetry metrics for the evaluation framework
type MetricsCollector struct {
	meter              metric.Meter
	evaluationCounter  metric.Int64Counter
	evaluationDuration metric.Float64Histogram
	tokenUsageCounter  metric.Int64Counter
	costCounter        metric.Float64Counter
	errorCounter       metric.Int64Counter
	evaluatorScore     metric.Float64Histogram
	throughputGauge    metric.Float64ObservableGauge
	activeEvaluations  metric.Int64ObservableGauge

	// Internal state for tracking
	mu                    sync.RWMutex
	activeEvalCount       int64
	lastThroughputMeasure time.Time
	evaluationsInPeriod   int64
}

// NewMetricsCollector creates a new metrics collector
func NewMetricsCollector(meterProvider metric.MeterProvider) (*MetricsCollector, error) {
	meter := meterProvider.Meter("gopherevals")

	mc := &MetricsCollector{
		meter:                 meter,
		lastThroughputMeasure: time.Now(),
	}

	var err error

	// Evaluation metrics
	mc.evaluationCounter, err = meter.Int64Counter(
		"gopherevals_evaluations_total",
		metric.WithDescription("Total number of evaluations performed"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create evaluation counter: %w", err)
	}

	mc.evaluationDuration, err = meter.Float64Histogram(
		"gopherevals_evaluation_duration_seconds",
		metric.WithDescription("Duration of evaluation operations"),
		metric.WithUnit("s"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create evaluation duration histogram: %w", err)
	}

	// Token and cost metrics
	mc.tokenUsageCounter, err = meter.Int64Counter(
		"gopherevals_tokens_total",
		metric.WithDescription("Total tokens consumed"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create token usage counter: %w", err)
	}

	mc.costCounter, err = meter.Float64Counter(
		"gopherevals_cost_total",
		metric.WithDescription("Total cost of evaluations"),
		metric.WithUnit("USD"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create cost counter: %w", err)
	}

	// Error metrics
	mc.errorCounter, err = meter.Int64Counter(
		"gopherevals_errors_total",
		metric.WithDescription("Total number of errors"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create error counter: %w", err)
	}

	// Quality metrics
	mc.evaluatorScore, err = meter.Float64Histogram(
		"gopherevals_evaluator_score",
		metric.WithDescription("Distribution of evaluator scores"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create evaluator score histogram: %w", err)
	}

	// Observable gauges
	mc.throughputGauge, err = meter.Float64ObservableGauge(
		"gopherevals_throughput_evaluations_per_second",
		metric.WithDescription("Current evaluation throughput"),
		metric.WithUnit("evaluations/s"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create throughput gauge: %w", err)
	}

	mc.activeEvaluations, err = meter.Int64ObservableGauge(
		"gopherevals_active_evaluations",
		metric.WithDescription("Number of currently active evaluations"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create active evaluations gauge: %w", err)
	}

	// Register callbacks for observable metrics
	_, err = meter.RegisterCallback(
		mc.updateObservableMetrics,
		mc.throughputGauge,
		mc.activeEvaluations,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to register observable metrics callback: %w", err)
	}

	return mc, nil
}

// RecordEvaluation records metrics for a completed evaluation
func (mc *MetricsCollector) RecordEvaluation(ctx context.Context, evaluatorName, modelName, dataset string, duration time.Duration, success bool) {
	labels := []attribute.KeyValue{
		attribute.String("evaluator", evaluatorName),
		attribute.String("model", modelName),
		attribute.String("dataset", dataset),
		attribute.Bool("success", success),
	}

	mc.evaluationCounter.Add(ctx, 1, metric.WithAttributes(labels...))
	mc.evaluationDuration.Record(ctx, duration.Seconds(), metric.WithAttributes(labels...))

	mc.mu.Lock()
	mc.evaluationsInPeriod++
	mc.mu.Unlock()
}

// RecordTokenUsage records token consumption metrics
func (mc *MetricsCollector) RecordTokenUsage(ctx context.Context, modelName string, promptTokens, completionTokens int) {
	labels := []attribute.KeyValue{
		attribute.String("model", modelName),
		attribute.String("token_type", "prompt"),
	}
	mc.tokenUsageCounter.Add(ctx, int64(promptTokens), metric.WithAttributes(labels...))

	labels[1] = attribute.String("token_type", "completion")
	mc.tokenUsageCounter.Add(ctx, int64(completionTokens), metric.WithAttributes(labels...))
}

// RecordCost records cost metrics
func (mc *MetricsCollector) RecordCost(ctx context.Context, modelName string, cost float64) {
	labels := []attribute.KeyValue{
		attribute.String("model", modelName),
	}
	mc.costCounter.Add(ctx, cost, metric.WithAttributes(labels...))
}

// RecordError records error metrics
func (mc *MetricsCollector) RecordError(ctx context.Context, errorType, component string) {
	labels := []attribute.KeyValue{
		attribute.String("error_type", errorType),
		attribute.String("component", component),
	}
	mc.errorCounter.Add(ctx, 1, metric.WithAttributes(labels...))
}

// RecordEvaluatorScore records evaluator score distribution
func (mc *MetricsCollector) RecordEvaluatorScore(ctx context.Context, evaluatorName string, score float64) {
	labels := []attribute.KeyValue{
		attribute.String("evaluator", evaluatorName),
	}
	mc.evaluatorScore.Record(ctx, score, metric.WithAttributes(labels...))
}

// StartEvaluation increments the active evaluation counter
func (mc *MetricsCollector) StartEvaluation() {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	mc.activeEvalCount++
}

// EndEvaluation decrements the active evaluation counter
func (mc *MetricsCollector) EndEvaluation() {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	if mc.activeEvalCount > 0 {
		mc.activeEvalCount--
	}
}

// updateObservableMetrics updates the observable gauges
func (mc *MetricsCollector) updateObservableMetrics(ctx context.Context, observer metric.Observer) error {
	mc.mu.RLock()
	activeCount := mc.activeEvalCount

	// Calculate throughput
	now := time.Now()
	timeDelta := now.Sub(mc.lastThroughputMeasure)
	evaluationsCount := mc.evaluationsInPeriod

	var throughput float64
	if timeDelta > 0 {
		throughput = float64(evaluationsCount) / timeDelta.Seconds()
	}

	// Reset for next period
	mc.evaluationsInPeriod = 0
	mc.lastThroughputMeasure = now
	mc.mu.RUnlock()

	observer.ObserveInt64(mc.activeEvaluations, activeCount)
	observer.ObserveFloat64(mc.throughputGauge, throughput)

	return nil
}

// PerformanceMonitor tracks system performance metrics
type PerformanceMonitor struct {
	metricsCollector *MetricsCollector
	startTime        time.Time
	mu               sync.RWMutex
	snapshots        []PerformanceSnapshot
	maxSnapshots     int
}

// PerformanceSnapshot represents a point-in-time performance measurement
type PerformanceSnapshot struct {
	Timestamp           time.Time `json:"timestamp"`
	ActiveEvaluations   int64     `json:"active_evaluations"`
	TotalEvaluations    int64     `json:"total_evaluations"`
	AverageLatency      float64   `json:"average_latency_ms"`
	ThroughputPerSecond float64   `json:"throughput_per_second"`
	ErrorRate           float64   `json:"error_rate"`
	TotalTokensConsumed int64     `json:"total_tokens_consumed"`
	TotalCost           float64   `json:"total_cost_usd"`
	UptimeSeconds       float64   `json:"uptime_seconds"`
}

// NewPerformanceMonitor creates a new performance monitor
func NewPerformanceMonitor(metricsCollector *MetricsCollector) *PerformanceMonitor {
	return &PerformanceMonitor{
		metricsCollector: metricsCollector,
		startTime:        time.Now(),
		snapshots:        make([]PerformanceSnapshot, 0),
		maxSnapshots:     1000, // Keep last 1000 snapshots
	}
}

// TakeSnapshot captures current performance metrics
func (pm *PerformanceMonitor) TakeSnapshot() PerformanceSnapshot {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	snapshot := PerformanceSnapshot{
		Timestamp:     time.Now(),
		UptimeSeconds: time.Since(pm.startTime).Seconds(),
	}

	// Add to snapshots ring buffer
	pm.snapshots = append(pm.snapshots, snapshot)
	if len(pm.snapshots) > pm.maxSnapshots {
		pm.snapshots = pm.snapshots[1:]
	}

	return snapshot
}

// GetRecentSnapshots returns the most recent performance snapshots
func (pm *PerformanceMonitor) GetRecentSnapshots(count int) []PerformanceSnapshot {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	if count <= 0 || count > len(pm.snapshots) {
		count = len(pm.snapshots)
	}

	start := len(pm.snapshots) - count
	result := make([]PerformanceSnapshot, count)
	copy(result, pm.snapshots[start:])

	return result
}

// GetPerformanceSummary returns aggregated performance statistics
func (pm *PerformanceMonitor) GetPerformanceSummary() PerformanceSummary {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	if len(pm.snapshots) == 0 {
		return PerformanceSummary{}
	}

	var totalLatency, totalThroughput, totalErrorRate float64
	var totalEvaluations, totalTokens int64
	var totalCost float64

	recent := pm.snapshots
	if len(recent) > 100 { // Use last 100 snapshots for summary
		recent = recent[len(recent)-100:]
	}

	for _, snapshot := range recent {
		totalLatency += snapshot.AverageLatency
		totalThroughput += snapshot.ThroughputPerSecond
		totalErrorRate += snapshot.ErrorRate
		totalEvaluations += snapshot.TotalEvaluations
		totalTokens += snapshot.TotalTokensConsumed
		totalCost += snapshot.TotalCost
	}

	count := float64(len(recent))

	return PerformanceSummary{
		UptimeSeconds:       time.Since(pm.startTime).Seconds(),
		AverageLatencyMs:    totalLatency / count,
		AverageThroughput:   totalThroughput / count,
		AverageErrorRate:    totalErrorRate / count,
		TotalEvaluations:    totalEvaluations,
		TotalTokensConsumed: totalTokens,
		TotalCostUSD:        totalCost,
		SnapshotCount:       len(pm.snapshots),
		RecentSnapshotCount: len(recent),
	}
}

// PerformanceSummary provides aggregated performance statistics
type PerformanceSummary struct {
	UptimeSeconds       float64 `json:"uptime_seconds"`
	AverageLatencyMs    float64 `json:"average_latency_ms"`
	AverageThroughput   float64 `json:"average_throughput_per_second"`
	AverageErrorRate    float64 `json:"average_error_rate"`
	TotalEvaluations    int64   `json:"total_evaluations"`
	TotalTokensConsumed int64   `json:"total_tokens_consumed"`
	TotalCostUSD        float64 `json:"total_cost_usd"`
	SnapshotCount       int     `json:"snapshot_count"`
	RecentSnapshotCount int     `json:"recent_snapshot_count"`
}

// AlertManager handles monitoring alerts and notifications
type AlertManager struct {
	rules     []AlertRule
	callbacks []AlertCallback
	mu        sync.RWMutex
}

// AlertRule defines a condition that triggers an alert
type AlertRule struct {
	Name        string
	Description string
	Condition   AlertCondition
	Threshold   float64
	Enabled     bool
}

// AlertCondition represents different alert conditions
type AlertCondition string

const (
	AlertHighLatency     AlertCondition = "high_latency"
	AlertHighErrorRate   AlertCondition = "high_error_rate"
	AlertLowThroughput   AlertCondition = "low_throughput"
	AlertHighCost        AlertCondition = "high_cost"
	AlertLowQualityScore AlertCondition = "low_quality_score"
	AlertSystemOverload  AlertCondition = "system_overload"
)

// Alert represents a triggered alert
type Alert struct {
	RuleName    string    `json:"rule_name"`
	Condition   string    `json:"condition"`
	Value       float64   `json:"value"`
	Threshold   float64   `json:"threshold"`
	Timestamp   time.Time `json:"timestamp"`
	Description string    `json:"description"`
	Severity    string    `json:"severity"`
}

// AlertCallback is called when an alert is triggered
type AlertCallback func(alert Alert)

// NewAlertManager creates a new alert manager
func NewAlertManager() *AlertManager {
	return &AlertManager{
		rules:     make([]AlertRule, 0),
		callbacks: make([]AlertCallback, 0),
	}
}

// AddRule adds a new alert rule
func (am *AlertManager) AddRule(rule AlertRule) {
	am.mu.Lock()
	defer am.mu.Unlock()
	am.rules = append(am.rules, rule)
}

// AddCallback adds an alert callback
func (am *AlertManager) AddCallback(callback AlertCallback) {
	am.mu.Lock()
	defer am.mu.Unlock()
	am.callbacks = append(am.callbacks, callback)
}

// CheckAlerts evaluates all alert rules against performance data
func (am *AlertManager) CheckAlerts(snapshot PerformanceSnapshot) {
	am.mu.RLock()
	rules := make([]AlertRule, len(am.rules))
	copy(rules, am.rules)
	callbacks := make([]AlertCallback, len(am.callbacks))
	copy(callbacks, am.callbacks)
	am.mu.RUnlock()

	for _, rule := range rules {
		if !rule.Enabled {
			continue
		}

		var value float64
		var triggered bool

		switch rule.Condition {
		case AlertHighLatency:
			value = snapshot.AverageLatency
			triggered = value > rule.Threshold
		case AlertHighErrorRate:
			value = snapshot.ErrorRate
			triggered = value > rule.Threshold
		case AlertLowThroughput:
			value = snapshot.ThroughputPerSecond
			triggered = value < rule.Threshold
		case AlertHighCost:
			value = snapshot.TotalCost
			triggered = value > rule.Threshold
		case AlertSystemOverload:
			value = float64(snapshot.ActiveEvaluations)
			triggered = value > rule.Threshold
		case AlertLowQualityScore:
			// For quality score, we'd need it in the snapshot - for now, skip
			continue
		}

		if triggered {
			alert := Alert{
				RuleName:    rule.Name,
				Condition:   string(rule.Condition),
				Value:       value,
				Threshold:   rule.Threshold,
				Timestamp:   time.Now(),
				Description: rule.Description,
				Severity:    am.getSeverity(rule.Condition),
			}

			// Notify all callbacks
			for _, callback := range callbacks {
				go callback(alert) // Run callbacks in goroutines
			}
		}
	}
}

// getSeverity determines alert severity based on condition type
func (am *AlertManager) getSeverity(condition AlertCondition) string {
	switch condition {
	case AlertHighLatency, AlertLowThroughput:
		return "warning"
	case AlertHighErrorRate, AlertSystemOverload:
		return "critical"
	case AlertHighCost, AlertLowQualityScore:
		return "info"
	default:
		return "warning"
	}
}

// GetRules returns all current alert rules
func (am *AlertManager) GetRules() []AlertRule {
	am.mu.RLock()
	defer am.mu.RUnlock()

	rules := make([]AlertRule, len(am.rules))
	copy(rules, am.rules)
	return rules
}

// RemoveRule removes an alert rule by name
func (am *AlertManager) RemoveRule(name string) bool {
	am.mu.Lock()
	defer am.mu.Unlock()

	for i, rule := range am.rules {
		if rule.Name == name {
			am.rules = append(am.rules[:i], am.rules[i+1:]...)
			return true
		}
	}
	return false
}

// EnableRule enables or disables an alert rule
func (am *AlertManager) EnableRule(name string, enabled bool) bool {
	am.mu.Lock()
	defer am.mu.Unlock()

	for i, rule := range am.rules {
		if rule.Name == name {
			am.rules[i].Enabled = enabled
			return true
		}
	}
	return false
}

// DefaultAlertRules returns a set of sensible default alert rules
func DefaultAlertRules() []AlertRule {
	return []AlertRule{
		{
			Name:        "High Latency Alert",
			Description: "Triggers when evaluation latency exceeds 5 seconds",
			Condition:   AlertHighLatency,
			Threshold:   5000, // 5 seconds in milliseconds
			Enabled:     true,
		},
		{
			Name:        "High Error Rate Alert",
			Description: "Triggers when error rate exceeds 5%",
			Condition:   AlertHighErrorRate,
			Threshold:   0.05,
			Enabled:     true,
		},
		{
			Name:        "Low Throughput Alert",
			Description: "Triggers when throughput drops below 1 evaluation per second",
			Condition:   AlertLowThroughput,
			Threshold:   1.0,
			Enabled:     false, // Disabled by default
		},
		{
			Name:        "System Overload Alert",
			Description: "Triggers when active evaluations exceed 100",
			Condition:   AlertSystemOverload,
			Threshold:   100,
			Enabled:     true,
		},
		{
			Name:        "High Cost Alert",
			Description: "Triggers when total cost exceeds $10",
			Condition:   AlertHighCost,
			Threshold:   10.0,
			Enabled:     false, // Disabled by default
		},
	}
}
