package loadtest

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/swartisan/gopherevals/pkg/core"
	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/logging"
)

// LoadTester performs load testing on evaluation systems
type LoadTester struct {
	config          *LoadTestConfig
	generators      []LoadGenerator
	metrics         *LoadTestMetrics
	scenarios       []*LoadTestScenario
	logger          logging.Logger
	shutdown        chan struct{}
	wg              sync.WaitGroup
	progressTracker *ProgressTracker
	reporter        *LoadTestReporter
	mu              sync.RWMutex
}

// LoadTestConfig configures load testing
type LoadTestConfig struct {
	Duration              time.Duration `json:"duration"`
	MaxConcurrentUsers    int           `json:"max_concurrent_users"`
	RampUpDuration        time.Duration `json:"ramp_up_duration"`
	RampDownDuration      time.Duration `json:"ramp_down_duration"`
	RequestRate           float64       `json:"request_rate_per_second"`
	EnableRateLimit       bool          `json:"enable_rate_limit"`
	MaxRequestsPerSecond  int           `json:"max_requests_per_second"`
	TestScenarios         []string      `json:"test_scenarios"`
	DatasetSizes          []int         `json:"dataset_sizes"`
	EvaluatorCombinations [][]string    `json:"evaluator_combinations"`
	StressTestEnabled     bool          `json:"stress_test_enabled"`
	SpikeTestEnabled      bool          `json:"spike_test_enabled"`
	EnduranceTestEnabled  bool          `json:"endurance_test_enabled"`
	CapacityTestEnabled   bool          `json:"capacity_test_enabled"`
	ReportingInterval     time.Duration `json:"reporting_interval"`
	FailureThreshold      float64       `json:"failure_threshold"`
	ResponseTimeThreshold time.Duration `json:"response_time_threshold"`
	EnableDetailedMetrics bool          `json:"enable_detailed_metrics"`
	OutputDirectory       string        `json:"output_directory"`
}

// DefaultLoadTestConfig returns default load test configuration
func DefaultLoadTestConfig() *LoadTestConfig {
	return &LoadTestConfig{
		Duration:              10 * time.Minute,
		MaxConcurrentUsers:    100,
		RampUpDuration:        2 * time.Minute,
		RampDownDuration:      1 * time.Minute,
		RequestRate:           10.0,
		EnableRateLimit:       true,
		MaxRequestsPerSecond:  100,
		TestScenarios:         []string{"basic", "stress", "spike"},
		DatasetSizes:          []int{10, 100, 1000},
		EvaluatorCombinations: [][]string{{"json_validity"}, {"json_validity", "exact_match"}},
		StressTestEnabled:     true,
		SpikeTestEnabled:      true,
		EnduranceTestEnabled:  false,
		CapacityTestEnabled:   true,
		ReportingInterval:     30 * time.Second,
		FailureThreshold:      0.05,
		ResponseTimeThreshold: 5 * time.Second,
		EnableDetailedMetrics: true,
		OutputDirectory:       "./load_test_results",
	}
}

// LoadTestMetrics tracks load test metrics
type LoadTestMetrics struct {
	TotalRequests       uint64                      `json:"total_requests"`
	SuccessfulRequests  uint64                      `json:"successful_requests"`
	FailedRequests      uint64                      `json:"failed_requests"`
	TimeoutRequests     uint64                      `json:"timeout_requests"`
	TotalResponseTime   int64                       `json:"total_response_time_ns"`
	MinResponseTime     time.Duration               `json:"min_response_time"`
	MaxResponseTime     time.Duration               `json:"max_response_time"`
	AvgResponseTime     time.Duration               `json:"avg_response_time"`
	P50ResponseTime     time.Duration               `json:"p50_response_time"`
	P95ResponseTime     time.Duration               `json:"p95_response_time"`
	P99ResponseTime     time.Duration               `json:"p99_response_time"`
	RequestsPerSecond   float64                     `json:"requests_per_second"`
	ErrorRate           float64                     `json:"error_rate"`
	ConcurrentUsers     int                         `json:"concurrent_users"`
	TestStartTime       time.Time                   `json:"test_start_time"`
	TestEndTime         time.Time                   `json:"test_end_time"`
	TestDuration        time.Duration               `json:"test_duration"`
	ScenarioMetrics     map[string]*ScenarioMetrics `json:"scenario_metrics"`
	ResponseTimeSamples []time.Duration             `json:"-"` // Not serialized due to size
	ErrorTypes          map[string]uint64           `json:"error_types"`
	Throughput          float64                     `json:"throughput"`
	ResourceUtilization *ResourceMetrics            `json:"resource_utilization"`
	mu                  sync.RWMutex
}

// ScenarioMetrics tracks metrics for a specific test scenario
type ScenarioMetrics struct {
	ScenarioName    string        `json:"scenario_name"`
	RequestCount    uint64        `json:"request_count"`
	SuccessCount    uint64        `json:"success_count"`
	FailureCount    uint64        `json:"failure_count"`
	AvgResponseTime time.Duration `json:"avg_response_time"`
	MinResponseTime time.Duration `json:"min_response_time"`
	MaxResponseTime time.Duration `json:"max_response_time"`
	ErrorRate       float64       `json:"error_rate"`
	mu              sync.RWMutex
}

// ResourceMetrics tracks system resource utilization during load test
type ResourceMetrics struct {
	CPUUsage           float64   `json:"cpu_usage"`
	MemoryUsage        uint64    `json:"memory_usage_bytes"`
	MemoryPercentage   float64   `json:"memory_percentage"`
	GoroutineCount     int       `json:"goroutine_count"`
	OpenFiles          int       `json:"open_files"`
	NetworkConnections int       `json:"network_connections"`
	GCCycles           uint32    `json:"gc_cycles"`
	HeapSize           uint64    `json:"heap_size"`
	Timestamp          time.Time `json:"timestamp"`
}

// LoadGenerator generates load for testing
type LoadGenerator interface {
	Generate(ctx context.Context, target LoadTarget) (*LoadTestResult, error)
	Name() string
	Configure(config map[string]interface{}) error
}

// LoadTarget represents the target system being tested
type LoadTarget interface {
	ProcessRequest(ctx context.Context, request *LoadTestRequest) (*LoadTestResponse, error)
	Name() string
	HealthCheck(ctx context.Context) error
}

// LoadTestRequest represents a request in the load test
type LoadTestRequest struct {
	ID         string                 `json:"id"`
	Type       string                 `json:"type"`
	TestCase   *core.TestCase         `json:"test_case"`
	Evaluators []core.Evaluator       `json:"-"`
	Metadata   map[string]interface{} `json:"metadata"`
	Timestamp  time.Time              `json:"timestamp"`
	UserID     string                 `json:"user_id"`
	SessionID  string                 `json:"session_id"`
}

// LoadTestResponse represents a response from the load test
type LoadTestResponse struct {
	ID           string                         `json:"id"`
	Success      bool                           `json:"success"`
	ResponseTime time.Duration                  `json:"response_time"`
	Results      []*evaluation.EvaluationResult `json:"results"`
	Error        error                          `json:"error,omitempty"`
	StatusCode   int                            `json:"status_code"`
	Metadata     map[string]interface{}         `json:"metadata"`
	Timestamp    time.Time                      `json:"timestamp"`
}

// LoadTestResult represents the result of a load generation
type LoadTestResult struct {
	GeneratorName string                 `json:"generator_name"`
	RequestCount  int                    `json:"request_count"`
	SuccessCount  int                    `json:"success_count"`
	FailureCount  int                    `json:"failure_count"`
	Duration      time.Duration          `json:"duration"`
	AvgLatency    time.Duration          `json:"avg_latency"`
	MinLatency    time.Duration          `json:"min_latency"`
	MaxLatency    time.Duration          `json:"max_latency"`
	ErrorRate     float64                `json:"error_rate"`
	Throughput    float64                `json:"throughput"`
	Metadata      map[string]interface{} `json:"metadata"`
}

// LoadTestScenario defines a specific load test scenario
type LoadTestScenario struct {
	Name            string                 `json:"name"`
	Description     string                 `json:"description"`
	Duration        time.Duration          `json:"duration"`
	UserCount       int                    `json:"user_count"`
	RampUpTime      time.Duration          `json:"ramp_up_time"`
	RequestRate     float64                `json:"request_rate"`
	TestData        []*core.TestCase       `json:"test_data"`
	Evaluators      []core.Evaluator       `json:"-"`
	ExpectedResults map[string]interface{} `json:"expected_results"`
	Metadata        map[string]interface{} `json:"metadata"`
}

// ProgressTracker tracks load test progress
type ProgressTracker struct {
	totalRequests     uint64
	completedRequests uint64
	startTime         time.Time
	estimatedEnd      time.Time
	currentPhase      string
	mu                sync.RWMutex
}

// LoadTestReporter generates load test reports
type LoadTestReporter struct {
	config    *LoadTestConfig
	metrics   *LoadTestMetrics
	scenarios []*LoadTestScenario
	logger    logging.Logger
	outputDir string
}

// NewLoadTester creates a new load tester
func NewLoadTester(config *LoadTestConfig) *LoadTester {
	if config == nil {
		config = DefaultLoadTestConfig()
	}

	tester := &LoadTester{
		config: config,
		metrics: &LoadTestMetrics{
			ScenarioMetrics:     make(map[string]*ScenarioMetrics),
			ErrorTypes:          make(map[string]uint64),
			ResourceUtilization: &ResourceMetrics{},
			ResponseTimeSamples: make([]time.Duration, 0, 10000),
		},
		logger:   logging.GetGlobalLogger(),
		shutdown: make(chan struct{}),
		progressTracker: &ProgressTracker{
			currentPhase: "initializing",
		},
		reporter: &LoadTestReporter{
			config:    config,
			outputDir: config.OutputDirectory,
			logger:    logging.GetGlobalLogger(),
		},
	}

	// Initialize scenarios
	tester.initializeScenarios()

	// Initialize generators
	tester.initializeGenerators()

	return tester
}

// RunLoadTest executes the complete load test
func (lt *LoadTester) RunLoadTest(ctx context.Context, target LoadTarget) (*LoadTestReport, error) {
	lt.logger.Info("Starting load test")
	lt.metrics.TestStartTime = time.Now()
	lt.progressTracker.startTime = time.Now()

	// Health check target before starting
	if err := target.HealthCheck(ctx); err != nil {
		return nil, fmt.Errorf("target health check failed: %w", err)
	}

	// Start resource monitoring
	lt.startResourceMonitoring()

	// Start progress reporting
	lt.startProgressReporting()

	// Execute test scenarios
	results := make([]*ScenarioResult, len(lt.scenarios))
	for i, scenario := range lt.scenarios {
		lt.progressTracker.mu.Lock()
		lt.progressTracker.currentPhase = fmt.Sprintf("Running scenario: %s", scenario.Name)
		lt.progressTracker.mu.Unlock()

		lt.logger.WithField("scenario", scenario.Name).Info("Starting scenario")

		result, err := lt.runScenario(ctx, scenario, target)
		if err != nil {
			lt.logger.WithError(err).WithField("scenario", scenario.Name).Error("Scenario failed")
			return nil, fmt.Errorf("scenario %s failed: %w", scenario.Name, err)
		}

		results[i] = result
		lt.updateMetricsFromScenario(scenario, result)
	}

	// Finalize metrics
	lt.metrics.TestEndTime = time.Now()
	lt.metrics.TestDuration = lt.metrics.TestEndTime.Sub(lt.metrics.TestStartTime)
	lt.calculateFinalMetrics()

	// Generate report
	report := lt.generateReport(results)

	lt.logger.WithFields(logging.Fields{
		"duration":          lt.metrics.TestDuration,
		"total_requests":    lt.metrics.TotalRequests,
		"success_rate":      (float64(lt.metrics.SuccessfulRequests) / float64(lt.metrics.TotalRequests)) * 100,
		"avg_response_time": lt.metrics.AvgResponseTime,
	}).Info("Load test completed")

	return report, nil
}

func (lt *LoadTester) initializeScenarios() {
	scenarios := []*LoadTestScenario{}

	// Basic load scenario
	if contains(lt.config.TestScenarios, "basic") {
		scenarios = append(scenarios, &LoadTestScenario{
			Name:        "basic_load",
			Description: "Basic load test with moderate user count",
			Duration:    lt.config.Duration / 3,
			UserCount:   lt.config.MaxConcurrentUsers / 4,
			RampUpTime:  lt.config.RampUpDuration / 3,
			RequestRate: lt.config.RequestRate,
			TestData:    lt.generateTestData(lt.config.DatasetSizes[0]),
		})
	}

	// Stress test scenario
	if contains(lt.config.TestScenarios, "stress") && lt.config.StressTestEnabled {
		scenarios = append(scenarios, &LoadTestScenario{
			Name:        "stress_test",
			Description: "Stress test with high user count to find breaking point",
			Duration:    lt.config.Duration / 2,
			UserCount:   lt.config.MaxConcurrentUsers,
			RampUpTime:  lt.config.RampUpDuration,
			RequestRate: lt.config.RequestRate * 2,
			TestData:    lt.generateTestData(lt.config.DatasetSizes[1]),
		})
	}

	// Spike test scenario
	if contains(lt.config.TestScenarios, "spike") && lt.config.SpikeTestEnabled {
		scenarios = append(scenarios, &LoadTestScenario{
			Name:        "spike_test",
			Description: "Spike test with sudden load increase",
			Duration:    lt.config.Duration / 4,
			UserCount:   lt.config.MaxConcurrentUsers * 2,
			RampUpTime:  30 * time.Second, // Rapid ramp-up
			RequestRate: lt.config.RequestRate * 3,
			TestData:    lt.generateTestData(lt.config.DatasetSizes[0]),
		})
	}

	// Capacity test scenario
	if lt.config.CapacityTestEnabled {
		scenarios = append(scenarios, &LoadTestScenario{
			Name:        "capacity_test",
			Description: "Capacity test to determine maximum sustainable load",
			Duration:    lt.config.Duration,
			UserCount:   lt.config.MaxConcurrentUsers / 2,
			RampUpTime:  lt.config.RampUpDuration,
			RequestRate: lt.config.RequestRate,
			TestData:    lt.generateTestData(lt.config.DatasetSizes[2]),
		})
	}

	lt.scenarios = scenarios
	lt.logger.WithField("scenario_count", len(scenarios)).Info("Initialized load test scenarios")
}

func (lt *LoadTester) initializeGenerators() {
	lt.generators = []LoadGenerator{
		NewConstantLoadGenerator(),
		NewRampLoadGenerator(),
		NewSpikeLoadGenerator(),
	}

	for _, generator := range lt.generators {
		config := map[string]interface{}{
			"max_concurrent_users": lt.config.MaxConcurrentUsers,
			"request_rate":         lt.config.RequestRate,
			"rate_limit_enabled":   lt.config.EnableRateLimit,
		}

		if err := generator.Configure(config); err != nil {
			lt.logger.WithError(err).WithField("generator", generator.Name()).Warn("Failed to configure generator")
		}
	}

	lt.logger.WithField("generator_count", len(lt.generators)).Info("Initialized load generators")
}

func (lt *LoadTester) runScenario(ctx context.Context, scenario *LoadTestScenario, target LoadTarget) (*ScenarioResult, error) {
	scenarioCtx, cancel := context.WithTimeout(ctx, scenario.Duration+scenario.RampUpTime)
	defer cancel()

	generator := lt.selectGeneratorForScenario(scenario)
	if generator == nil {
		return nil, fmt.Errorf("no suitable generator found for scenario %s", scenario.Name)
	}

	// Configure generator for this scenario
	generatorConfig := map[string]interface{}{
		"user_count":   scenario.UserCount,
		"duration":     scenario.Duration,
		"ramp_up_time": scenario.RampUpTime,
		"request_rate": scenario.RequestRate,
		"test_data":    scenario.TestData,
		"evaluators":   scenario.Evaluators,
	}

	if err := generator.Configure(generatorConfig); err != nil {
		return nil, fmt.Errorf("failed to configure generator: %w", err)
	}

	// Run the scenario
	startTime := time.Now()

	// Create scenario target wrapper
	scenarioTarget := &ScenarioTarget{
		target:   target,
		scenario: scenario,
		metrics:  lt.metrics,
		logger:   lt.logger,
	}

	loadResult, err := generator.Generate(scenarioCtx, scenarioTarget)
	if err != nil {
		return nil, fmt.Errorf("generator failed: %w", err)
	}

	duration := time.Since(startTime)

	result := &ScenarioResult{
		ScenarioName:   scenario.Name,
		GeneratorName:  generator.Name(),
		Duration:       duration,
		UserCount:      scenario.UserCount,
		RequestCount:   uint64(loadResult.RequestCount),
		SuccessCount:   uint64(loadResult.SuccessCount),
		FailureCount:   uint64(loadResult.FailureCount),
		AvgLatency:     loadResult.AvgLatency,
		MinLatency:     loadResult.MinLatency,
		MaxLatency:     loadResult.MaxLatency,
		Throughput:     loadResult.Throughput,
		ErrorRate:      loadResult.ErrorRate,
		LoadTestResult: loadResult,
	}

	return result, nil
}

func (lt *LoadTester) selectGeneratorForScenario(scenario *LoadTestScenario) LoadGenerator {
	switch scenario.Name {
	case "basic_load", "capacity_test":
		return lt.findGeneratorByName("constant")
	case "stress_test":
		return lt.findGeneratorByName("ramp")
	case "spike_test":
		return lt.findGeneratorByName("spike")
	default:
		if len(lt.generators) > 0 {
			return lt.generators[0]
		}
		return nil
	}
}

func (lt *LoadTester) findGeneratorByName(name string) LoadGenerator {
	for _, generator := range lt.generators {
		if generator.Name() == name {
			return generator
		}
	}
	return nil
}

func (lt *LoadTester) generateTestData(size int) []*core.TestCase {
	testCases := make([]*core.TestCase, size)

	templates := []struct {
		input    string
		expected string
		context  string
	}{
		{"What is AI?", "Artificial Intelligence", "technology"},
		{"Calculate 2+2", "4", "mathematics"},
		{"Explain gravity", "Force of attraction", "physics"},
		{"What is JSON?", `{"format": "data"}`, "programming"},
		{"Define recursion", "Function calling itself", "computer science"},
	}

	for i := 0; i < size; i++ {
		template := templates[i%len(templates)]
		testCases[i] = &core.TestCase{
			Input:          fmt.Sprintf("%s (test %d)", template.input, i),
			ExpectedOutput: template.expected,
			Context:        map[string]interface{}{"domain": template.context},
			Metadata: map[string]interface{}{
				"test_id":   i,
				"load_test": true,
				"template":  template.input,
			},
		}
	}

	return testCases
}

func (lt *LoadTester) startResourceMonitoring() {
	go func() {
		ticker := time.NewTicker(lt.config.ReportingInterval)
		defer ticker.Stop()

		for {
			select {
			case <-lt.shutdown:
				return
			case <-ticker.C:
				lt.collectResourceMetrics()
			}
		}
	}()
}

func (lt *LoadTester) collectResourceMetrics() {
	// This would collect actual system metrics
	// For now, we'll use placeholder values
	lt.metrics.mu.Lock()
	lt.metrics.ResourceUtilization = &ResourceMetrics{
		CPUUsage:           rand.Float64() * 100,
		MemoryUsage:        uint64(rand.Int63n(1024 * 1024 * 1024)), // Random up to 1GB
		MemoryPercentage:   rand.Float64() * 100,
		GoroutineCount:     rand.Intn(1000) + 100,
		OpenFiles:          rand.Intn(1000) + 50,
		NetworkConnections: rand.Intn(500) + 10,
		GCCycles:           uint32(rand.Intn(100)),
		HeapSize:           uint64(rand.Int63n(512 * 1024 * 1024)),
		Timestamp:          time.Now(),
	}
	lt.metrics.mu.Unlock()
}

func (lt *LoadTester) startProgressReporting() {
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-lt.shutdown:
				return
			case <-ticker.C:
				lt.logProgress()
			}
		}
	}()
}

func (lt *LoadTester) logProgress() {
	lt.progressTracker.mu.RLock()
	lt.metrics.mu.RLock()

	elapsed := time.Since(lt.progressTracker.startTime)
	totalRequests := lt.metrics.TotalRequests
	completedRequests := lt.metrics.SuccessfulRequests + lt.metrics.FailedRequests

	var progressPct float64
	if totalRequests > 0 {
		progressPct = float64(completedRequests) / float64(totalRequests) * 100
	}

	lt.logger.WithFields(logging.Fields{
		"phase":               lt.progressTracker.currentPhase,
		"elapsed":             elapsed,
		"progress_percent":    fmt.Sprintf("%.1f%%", progressPct),
		"total_requests":      totalRequests,
		"completed_requests":  completedRequests,
		"successful_requests": lt.metrics.SuccessfulRequests,
		"failed_requests":     lt.metrics.FailedRequests,
		"current_rps":         lt.metrics.RequestsPerSecond,
		"error_rate":          fmt.Sprintf("%.2f%%", lt.metrics.ErrorRate*100),
	}).Info("Load test progress")

	lt.metrics.mu.RUnlock()
	lt.progressTracker.mu.RUnlock()
}

func (lt *LoadTester) updateMetricsFromScenario(scenario *LoadTestScenario, result *ScenarioResult) {
	lt.metrics.mu.Lock()
	defer lt.metrics.mu.Unlock()

	lt.metrics.TotalRequests += result.RequestCount
	lt.metrics.SuccessfulRequests += result.SuccessCount
	lt.metrics.FailedRequests += result.FailureCount

	// Update scenario metrics
	lt.metrics.ScenarioMetrics[scenario.Name] = &ScenarioMetrics{
		ScenarioName:    scenario.Name,
		RequestCount:    result.RequestCount,
		SuccessCount:    result.SuccessCount,
		FailureCount:    result.FailureCount,
		AvgResponseTime: result.AvgLatency,
		MinResponseTime: result.MinLatency,
		MaxResponseTime: result.MaxLatency,
		ErrorRate:       result.ErrorRate,
	}

	// Update global min/max response times
	if lt.metrics.MinResponseTime == 0 || result.MinLatency < lt.metrics.MinResponseTime {
		lt.metrics.MinResponseTime = result.MinLatency
	}
	if result.MaxLatency > lt.metrics.MaxResponseTime {
		lt.metrics.MaxResponseTime = result.MaxLatency
	}
}

func (lt *LoadTester) calculateFinalMetrics() {
	lt.metrics.mu.Lock()
	defer lt.metrics.mu.Unlock()

	if lt.metrics.TotalRequests > 0 {
		lt.metrics.ErrorRate = float64(lt.metrics.FailedRequests) / float64(lt.metrics.TotalRequests)
		lt.metrics.RequestsPerSecond = float64(lt.metrics.TotalRequests) / lt.metrics.TestDuration.Seconds()
		lt.metrics.Throughput = float64(lt.metrics.SuccessfulRequests) / lt.metrics.TestDuration.Seconds()
	}

	if len(lt.metrics.ResponseTimeSamples) > 0 {
		lt.calculatePercentiles()
	}

	// Calculate average response time
	if lt.metrics.TotalRequests > 0 && lt.metrics.TotalResponseTime > 0 {
		lt.metrics.AvgResponseTime = time.Duration(lt.metrics.TotalResponseTime / int64(lt.metrics.TotalRequests))
	}
}

func (lt *LoadTester) calculatePercentiles() {
	samples := lt.metrics.ResponseTimeSamples
	if len(samples) == 0 {
		return
	}

	// Sort samples
	for i := 0; i < len(samples); i++ {
		for j := i + 1; j < len(samples); j++ {
			if samples[i] > samples[j] {
				samples[i], samples[j] = samples[j], samples[i]
			}
		}
	}

	// Calculate percentiles
	p50Index := len(samples) * 50 / 100
	p95Index := len(samples) * 95 / 100
	p99Index := len(samples) * 99 / 100

	if p50Index < len(samples) {
		lt.metrics.P50ResponseTime = samples[p50Index]
	}
	if p95Index < len(samples) {
		lt.metrics.P95ResponseTime = samples[p95Index]
	}
	if p99Index < len(samples) {
		lt.metrics.P99ResponseTime = samples[p99Index]
	}
}

// ScenarioResult represents the result of a scenario run
type ScenarioResult struct {
	ScenarioName   string          `json:"scenario_name"`
	GeneratorName  string          `json:"generator_name"`
	Duration       time.Duration   `json:"duration"`
	UserCount      int             `json:"user_count"`
	RequestCount   uint64          `json:"request_count"`
	SuccessCount   uint64          `json:"success_count"`
	FailureCount   uint64          `json:"failure_count"`
	AvgLatency     time.Duration   `json:"avg_latency"`
	MinLatency     time.Duration   `json:"min_latency"`
	MaxLatency     time.Duration   `json:"max_latency"`
	Throughput     float64         `json:"throughput"`
	ErrorRate      float64         `json:"error_rate"`
	LoadTestResult *LoadTestResult `json:"load_test_result"`
}

// LoadTestReport contains the complete load test results
type LoadTestReport struct {
	TestConfig      *LoadTestConfig   `json:"test_config"`
	Metrics         *LoadTestMetrics  `json:"metrics"`
	ScenarioResults []*ScenarioResult `json:"scenario_results"`
	Summary         *TestSummary      `json:"summary"`
	Recommendations []string          `json:"recommendations"`
	GeneratedAt     time.Time         `json:"generated_at"`
}

// TestSummary provides a high-level summary of test results
type TestSummary struct {
	OverallResult      string        `json:"overall_result"`
	TotalDuration      time.Duration `json:"total_duration"`
	TotalRequests      uint64        `json:"total_requests"`
	SuccessRate        float64       `json:"success_rate"`
	AvgResponseTime    time.Duration `json:"avg_response_time"`
	MaxThroughput      float64       `json:"max_throughput"`
	BottleneckDetected bool          `json:"bottleneck_detected"`
	PerformanceGrade   string        `json:"performance_grade"`
}

func (lt *LoadTester) generateReport(scenarioResults []*ScenarioResult) *LoadTestReport {
	summary := lt.generateSummary(scenarioResults)
	recommendations := lt.generateRecommendations(summary)

	return &LoadTestReport{
		TestConfig:      lt.config,
		Metrics:         lt.metrics,
		ScenarioResults: scenarioResults,
		Summary:         summary,
		Recommendations: recommendations,
		GeneratedAt:     time.Now(),
	}
}

func (lt *LoadTester) generateSummary(scenarioResults []*ScenarioResult) *TestSummary {
	successRate := float64(lt.metrics.SuccessfulRequests) / float64(lt.metrics.TotalRequests)

	var maxThroughput float64
	for _, result := range scenarioResults {
		if result.Throughput > maxThroughput {
			maxThroughput = result.Throughput
		}
	}

	overallResult := "PASS"
	if lt.metrics.ErrorRate > lt.config.FailureThreshold {
		overallResult = "FAIL"
	}
	if lt.metrics.AvgResponseTime > lt.config.ResponseTimeThreshold {
		overallResult = "FAIL"
	}

	performanceGrade := "A"
	if successRate < 0.99 {
		performanceGrade = "B"
	}
	if successRate < 0.95 {
		performanceGrade = "C"
	}
	if successRate < 0.90 {
		performanceGrade = "D"
	}
	if successRate < 0.80 {
		performanceGrade = "F"
	}

	return &TestSummary{
		OverallResult:      overallResult,
		TotalDuration:      lt.metrics.TestDuration,
		TotalRequests:      lt.metrics.TotalRequests,
		SuccessRate:        successRate,
		AvgResponseTime:    lt.metrics.AvgResponseTime,
		MaxThroughput:      maxThroughput,
		BottleneckDetected: lt.metrics.AvgResponseTime > lt.config.ResponseTimeThreshold,
		PerformanceGrade:   performanceGrade,
	}
}

func (lt *LoadTester) generateRecommendations(summary *TestSummary) []string {
	recommendations := make([]string, 0)

	if summary.SuccessRate < 0.95 {
		recommendations = append(recommendations, "Success rate is below 95%. Consider investigating error causes and improving error handling.")
	}

	if summary.AvgResponseTime > 2*time.Second {
		recommendations = append(recommendations, "Average response time is high. Consider optimizing processing logic or increasing resources.")
	}

	if summary.BottleneckDetected {
		recommendations = append(recommendations, "Performance bottleneck detected. Consider scaling infrastructure or optimizing code.")
	}

	if lt.metrics.ErrorRate > 0.01 {
		recommendations = append(recommendations, fmt.Sprintf("Error rate is %.2f%%. Review error types: %v",
			lt.metrics.ErrorRate*100, lt.metrics.ErrorTypes))
	}

	if summary.PerformanceGrade == "C" || summary.PerformanceGrade == "D" || summary.PerformanceGrade == "F" {
		recommendations = append(recommendations, "Performance grade is poor. Comprehensive system optimization is recommended.")
	}

	if len(recommendations) == 0 {
		recommendations = append(recommendations, "System performed well under load. Consider gradually increasing load to find limits.")
	}

	return recommendations
}

// Shutdown gracefully shuts down the load tester
func (lt *LoadTester) Shutdown(ctx context.Context) error {
	lt.logger.Info("Shutting down load tester")
	close(lt.shutdown)

	done := make(chan struct{})
	go func() {
		lt.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		lt.logger.Info("Load tester shutdown completed")
		return nil
	case <-ctx.Done():
		lt.logger.Warn("Load tester shutdown timed out")
		return ctx.Err()
	}
}

// Utility functions
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
