package monitoring

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.4.0"
)

// MetricsProvider manages application metrics
type MetricsProvider struct {
	meter metric.Meter

	// Counters
	evaluationCounter metric.Int64Counter
	errorCounter      metric.Int64Counter
	requestCounter    metric.Int64Counter

	// Histograms
	evaluationDuration metric.Float64Histogram
	tokenUsage         metric.Int64Histogram
	requestDuration    metric.Float64Histogram

	// Gauges
	activeEvaluations metric.Int64UpDownCounter
	memoryUsage       metric.Int64ObservableGauge

	mu sync.RWMutex
}

// Config holds metrics configuration
type Config struct {
	ServiceName    string        `yaml:"service_name" json:"service_name"`
	ServiceVersion string        `yaml:"service_version" json:"service_version"`
	Environment    string        `yaml:"environment" json:"environment"`
	Enabled        bool          `yaml:"enabled" json:"enabled"`
	Endpoint       string        `yaml:"endpoint" json:"endpoint"`
	Interval       time.Duration `yaml:"interval" json:"interval"`
	Timeout        time.Duration `yaml:"timeout" json:"timeout"`
}

// DefaultConfig returns default metrics configuration
func DefaultConfig() *Config {
	return &Config{
		ServiceName:    "gopherevals",
		ServiceVersion: "dev",
		Environment:    "development",
		Enabled:        true,
		Endpoint:       "http://localhost:4317",
		Interval:       10 * time.Second,
		Timeout:        5 * time.Second,
	}
}

// NewMetricsProvider creates a new metrics provider
func NewMetricsProvider(ctx context.Context, config *Config) (*MetricsProvider, error) {
	if config == nil {
		config = DefaultConfig()
	}

	if !config.Enabled {
		return &MetricsProvider{}, nil
	}

	// Create resource
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String(config.ServiceName),
			semconv.ServiceVersionKey.String(config.ServiceVersion),
			semconv.DeploymentEnvironmentKey.String(config.Environment),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create resource: %w", err)
	}

	// Create metric provider (simplified for testing)
	meterProvider := sdkmetric.NewMeterProvider(
		sdkmetric.WithResource(res),
	)

	otel.SetMeterProvider(meterProvider)
	meter := meterProvider.Meter("gopherevals")

	// Create metrics instruments
	mp := &MetricsProvider{
		meter: meter,
	}

	if err := mp.createInstruments(); err != nil {
		return nil, fmt.Errorf("failed to create metrics instruments: %w", err)
	}

	return mp, nil
}

// createInstruments creates all metric instruments
func (mp *MetricsProvider) createInstruments() error {
	var err error

	// Counters
	mp.evaluationCounter, err = mp.meter.Int64Counter(
		"gopherevals.evaluations.total",
		metric.WithDescription("Total number of evaluations performed"),
		metric.WithUnit("1"),
	)
	if err != nil {
		return fmt.Errorf("failed to create evaluation counter: %w", err)
	}

	mp.errorCounter, err = mp.meter.Int64Counter(
		"gopherevals.errors.total",
		metric.WithDescription("Total number of errors"),
		metric.WithUnit("1"),
	)
	if err != nil {
		return fmt.Errorf("failed to create error counter: %w", err)
	}

	mp.requestCounter, err = mp.meter.Int64Counter(
		"gopherevals.requests.total",
		metric.WithDescription("Total number of LLM requests"),
		metric.WithUnit("1"),
	)
	if err != nil {
		return fmt.Errorf("failed to create request counter: %w", err)
	}

	// Histograms
	mp.evaluationDuration, err = mp.meter.Float64Histogram(
		"gopherevals.evaluation.duration",
		metric.WithDescription("Duration of evaluations"),
		metric.WithUnit("s"),
	)
	if err != nil {
		return fmt.Errorf("failed to create evaluation duration histogram: %w", err)
	}

	mp.tokenUsage, err = mp.meter.Int64Histogram(
		"gopherevals.tokens.usage",
		metric.WithDescription("Token usage per request"),
		metric.WithUnit("1"),
	)
	if err != nil {
		return fmt.Errorf("failed to create token usage histogram: %w", err)
	}

	mp.requestDuration, err = mp.meter.Float64Histogram(
		"gopherevals.request.duration",
		metric.WithDescription("Duration of LLM requests"),
		metric.WithUnit("s"),
	)
	if err != nil {
		return fmt.Errorf("failed to create request duration histogram: %w", err)
	}

	// Up/Down Counters (Gauges)
	mp.activeEvaluations, err = mp.meter.Int64UpDownCounter(
		"gopherevals.evaluations.active",
		metric.WithDescription("Number of active evaluations"),
		metric.WithUnit("1"),
	)
	if err != nil {
		return fmt.Errorf("failed to create active evaluations counter: %w", err)
	}

	// Observable Gauges
	mp.memoryUsage, err = mp.meter.Int64ObservableGauge(
		"gopherevals.memory.usage",
		metric.WithDescription("Memory usage in bytes"),
		metric.WithUnit("By"),
	)
	if err != nil {
		return fmt.Errorf("failed to create memory usage gauge: %w", err)
	}

	return nil
}

// RecordEvaluation records an evaluation metric
func (mp *MetricsProvider) RecordEvaluation(ctx context.Context, evaluator, status string, duration time.Duration) {
	if mp.evaluationCounter == nil {
		return
	}

	attributes := []attribute.KeyValue{
		attribute.String("evaluator", evaluator),
		attribute.String("status", status),
	}

	mp.evaluationCounter.Add(ctx, 1, metric.WithAttributes(attributes...))
	mp.evaluationDuration.Record(ctx, duration.Seconds(), metric.WithAttributes(attributes...))
}

// RecordError records an error metric
func (mp *MetricsProvider) RecordError(ctx context.Context, errorType, component string) {
	if mp.errorCounter == nil {
		return
	}

	attributes := []attribute.KeyValue{
		attribute.String("error_type", errorType),
		attribute.String("component", component),
	}

	mp.errorCounter.Add(ctx, 1, metric.WithAttributes(attributes...))
}

// RecordRequest records an LLM request metric
func (mp *MetricsProvider) RecordRequest(ctx context.Context, provider, model string, duration time.Duration, tokens int64) {
	if mp.requestCounter == nil {
		return
	}

	attributes := []attribute.KeyValue{
		attribute.String("provider", provider),
		attribute.String("model", model),
	}

	mp.requestCounter.Add(ctx, 1, metric.WithAttributes(attributes...))
	mp.requestDuration.Record(ctx, duration.Seconds(), metric.WithAttributes(attributes...))
	mp.tokenUsage.Record(ctx, tokens, metric.WithAttributes(attributes...))
}

// IncrementActiveEvaluations increments the active evaluations counter
func (mp *MetricsProvider) IncrementActiveEvaluations(ctx context.Context) {
	if mp.activeEvaluations == nil {
		return
	}
	mp.activeEvaluations.Add(ctx, 1)
}

// DecrementActiveEvaluations decrements the active evaluations counter
func (mp *MetricsProvider) DecrementActiveEvaluations(ctx context.Context) {
	if mp.activeEvaluations == nil {
		return
	}
	mp.activeEvaluations.Add(ctx, -1)
}

// Timer provides a way to time operations
type Timer struct {
	startTime time.Time
	mp        *MetricsProvider
	ctx       context.Context
	recorder  func(ctx context.Context, duration time.Duration)
}

// NewTimer creates a new timer
func (mp *MetricsProvider) NewTimer(ctx context.Context, recorder func(ctx context.Context, duration time.Duration)) *Timer {
	return &Timer{
		startTime: time.Now(),
		mp:        mp,
		ctx:       ctx,
		recorder:  recorder,
	}
}

// Stop stops the timer and records the duration
func (t *Timer) Stop() {
	duration := time.Since(t.startTime)
	if t.recorder != nil {
		t.recorder(t.ctx, duration)
	}
}

// EvaluationTimer creates a timer for evaluations
func (mp *MetricsProvider) EvaluationTimer(ctx context.Context, evaluator string) *Timer {
	return mp.NewTimer(ctx, func(ctx context.Context, duration time.Duration) {
		mp.RecordEvaluation(ctx, evaluator, "completed", duration)
	})
}

// RequestTimer creates a timer for LLM requests
func (mp *MetricsProvider) RequestTimer(ctx context.Context, provider, model string, tokens int64) *Timer {
	return mp.NewTimer(ctx, func(ctx context.Context, duration time.Duration) {
		mp.RecordRequest(ctx, provider, model, duration, tokens)
	})
}

// Health represents service health status
type Health struct {
	Status    string            `json:"status"`
	Timestamp time.Time         `json:"timestamp"`
	Details   map[string]string `json:"details"`
	Duration  time.Duration     `json:"duration"`
}

// HealthChecker interface for health checks
type HealthChecker interface {
	Name() string
	Check(ctx context.Context) error
}

// HealthMonitor manages health checks
type HealthMonitor struct {
	checkers []HealthChecker
	mu       sync.RWMutex
}

// NewHealthMonitor creates a new health monitor
func NewHealthMonitor() *HealthMonitor {
	return &HealthMonitor{
		checkers: make([]HealthChecker, 0),
	}
}

// AddChecker adds a health checker
func (hm *HealthMonitor) AddChecker(checker HealthChecker) {
	hm.mu.Lock()
	defer hm.mu.Unlock()
	hm.checkers = append(hm.checkers, checker)
}

// Check performs all health checks
func (hm *HealthMonitor) Check(ctx context.Context) *Health {
	start := time.Now()

	hm.mu.RLock()
	checkers := make([]HealthChecker, len(hm.checkers))
	copy(checkers, hm.checkers)
	hm.mu.RUnlock()

	health := &Health{
		Status:    "healthy",
		Timestamp: start,
		Details:   make(map[string]string),
	}

	for _, checker := range checkers {
		if err := checker.Check(ctx); err != nil {
			health.Status = "unhealthy"
			health.Details[checker.Name()] = err.Error()
		} else {
			health.Details[checker.Name()] = "ok"
		}
	}

	health.Duration = time.Since(start)
	return health
}

// Basic health checkers

// DatabaseHealthChecker checks database connectivity
type DatabaseHealthChecker struct {
	name    string
	checkFn func(ctx context.Context) error
}

// NewDatabaseHealthChecker creates a database health checker
func NewDatabaseHealthChecker(name string, checkFn func(ctx context.Context) error) *DatabaseHealthChecker {
	return &DatabaseHealthChecker{
		name:    name,
		checkFn: checkFn,
	}
}

func (dhc *DatabaseHealthChecker) Name() string {
	return dhc.name
}

func (dhc *DatabaseHealthChecker) Check(ctx context.Context) error {
	return dhc.checkFn(ctx)
}

// DiskSpaceHealthChecker checks available disk space
type DiskSpaceHealthChecker struct {
	path      string
	threshold int64 // minimum bytes required
}

// NewDiskSpaceHealthChecker creates a disk space health checker
func NewDiskSpaceHealthChecker(path string, threshold int64) *DiskSpaceHealthChecker {
	return &DiskSpaceHealthChecker{
		path:      path,
		threshold: threshold,
	}
}

func (dsc *DiskSpaceHealthChecker) Name() string {
	return fmt.Sprintf("disk_space_%s", dsc.path)
}

func (dsc *DiskSpaceHealthChecker) Check(ctx context.Context) error {
	// This is a simplified implementation
	// In a real implementation, you would check actual disk space
	return nil
}

// MemoryHealthChecker checks available memory
type MemoryHealthChecker struct {
	threshold int64 // maximum memory usage in bytes
}

// NewMemoryHealthChecker creates a memory health checker
func NewMemoryHealthChecker(threshold int64) *MemoryHealthChecker {
	return &MemoryHealthChecker{
		threshold: threshold,
	}
}

func (mhc *MemoryHealthChecker) Name() string {
	return "memory"
}

func (mhc *MemoryHealthChecker) Check(ctx context.Context) error {
	// This is a simplified implementation
	// In a real implementation, you would check actual memory usage
	return nil
}

// Global metrics provider
var (
	globalMetrics *MetricsProvider
	globalMutex   sync.RWMutex
)

// SetGlobalMetricsProvider sets the global metrics provider
func SetGlobalMetricsProvider(mp *MetricsProvider) {
	globalMutex.Lock()
	defer globalMutex.Unlock()
	globalMetrics = mp
}

// GetGlobalMetricsProvider returns the global metrics provider
func GetGlobalMetricsProvider() *MetricsProvider {
	globalMutex.RLock()
	defer globalMutex.RUnlock()
	return globalMetrics
}

// Convenience functions for global metrics

func RecordEvaluation(ctx context.Context, evaluator, status string, duration time.Duration) {
	if mp := GetGlobalMetricsProvider(); mp != nil {
		mp.RecordEvaluation(ctx, evaluator, status, duration)
	}
}

func RecordError(ctx context.Context, errorType, component string) {
	if mp := GetGlobalMetricsProvider(); mp != nil {
		mp.RecordError(ctx, errorType, component)
	}
}

func RecordRequest(ctx context.Context, provider, model string, duration time.Duration, tokens int64) {
	if mp := GetGlobalMetricsProvider(); mp != nil {
		mp.RecordRequest(ctx, provider, model, duration, tokens)
	}
}

func IncrementActiveEvaluations(ctx context.Context) {
	if mp := GetGlobalMetricsProvider(); mp != nil {
		mp.IncrementActiveEvaluations(ctx)
	}
}

func DecrementActiveEvaluations(ctx context.Context) {
	if mp := GetGlobalMetricsProvider(); mp != nil {
		mp.DecrementActiveEvaluations(ctx)
	}
}
