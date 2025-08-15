package loadtest

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/swartisan/gopherevals/pkg/core"
	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/logging"
)

// ConstantLoadGenerator generates constant load
type ConstantLoadGenerator struct {
	name               string
	maxConcurrentUsers int
	requestRate        float64
	rateLimitEnabled   bool
	logger             logging.Logger
	metrics            *GeneratorMetrics
}

// RampLoadGenerator generates ramping load
type RampLoadGenerator struct {
	name               string
	maxConcurrentUsers int
	requestRate        float64
	rampUpDuration     time.Duration
	rampDownDuration   time.Duration
	rateLimitEnabled   bool
	logger             logging.Logger
	metrics            *GeneratorMetrics
}

// SpikeLoadGenerator generates spike load
type SpikeLoadGenerator struct {
	name               string
	maxConcurrentUsers int
	baseRequestRate    float64
	spikeRequestRate   float64
	spikeDuration      time.Duration
	spikeInterval      time.Duration
	rateLimitEnabled   bool
	logger             logging.Logger
	metrics            *GeneratorMetrics
}

// GeneratorMetrics tracks metrics for a load generator
type GeneratorMetrics struct {
	RequestsGenerated uint64        `json:"requests_generated"`
	RequestsCompleted uint64        `json:"requests_completed"`
	RequestsFailed    uint64        `json:"requests_failed"`
	AvgLatency        time.Duration `json:"avg_latency"`
	MaxLatency        time.Duration `json:"max_latency"`
	MinLatency        time.Duration `json:"min_latency"`
	StartTime         time.Time     `json:"start_time"`
	EndTime           time.Time     `json:"end_time"`
	mu                sync.RWMutex
}

// RateLimiter controls request rate
type RateLimiter struct {
	rate     float64
	interval time.Duration
	tokens   chan struct{}
	ticker   *time.Ticker
	shutdown chan struct{}
	mu       sync.Mutex
}

// ScenarioTarget wraps a LoadTarget with scenario-specific behavior
type ScenarioTarget struct {
	target   LoadTarget
	scenario *LoadTestScenario
	metrics  *LoadTestMetrics
	logger   logging.Logger
}

// EvaluationTarget implements LoadTarget for evaluation systems
type EvaluationTarget struct {
	name       string
	evaluators []core.Evaluator
	model      evaluation.Model
	logger     logging.Logger
}

// NewConstantLoadGenerator creates a new constant load generator
func NewConstantLoadGenerator() *ConstantLoadGenerator {
	return &ConstantLoadGenerator{
		name:               "constant_load_generator",
		maxConcurrentUsers: 10,
		requestRate:        1.0,
		rateLimitEnabled:   true,
		logger:             logging.GetGlobalLogger(),
		metrics:            &GeneratorMetrics{},
	}
}

func (clg *ConstantLoadGenerator) Name() string {
	return clg.name
}

func (clg *ConstantLoadGenerator) Configure(config map[string]interface{}) error {
	if val, ok := config["max_concurrent_users"].(int); ok {
		clg.maxConcurrentUsers = val
	}
	if val, ok := config["request_rate"].(float64); ok {
		clg.requestRate = val
	}
	if val, ok := config["rate_limit_enabled"].(bool); ok {
		clg.rateLimitEnabled = val
	}

	clg.logger.WithFields(logging.Fields{
		"max_users":    clg.maxConcurrentUsers,
		"request_rate": clg.requestRate,
		"rate_limited": clg.rateLimitEnabled,
	}).Info("Configured constant load generator")

	return nil
}

func (clg *ConstantLoadGenerator) Generate(ctx context.Context, target LoadTarget) (*LoadTestResult, error) {
	clg.metrics.StartTime = time.Now()
	defer func() {
		clg.metrics.EndTime = time.Now()
	}()

	var duration time.Duration
	var testData []*core.TestCase
	var evaluators []core.Evaluator

	// Extract configuration from context or use defaults
	if val := ctx.Value("duration"); val != nil {
		if d, ok := val.(time.Duration); ok {
			duration = d
		}
	} else {
		duration = 5 * time.Minute
	}

	if val := ctx.Value("test_data"); val != nil {
		if td, ok := val.([]*core.TestCase); ok {
			testData = td
		}
	}

	if val := ctx.Value("evaluators"); val != nil {
		if ev, ok := val.([]core.Evaluator); ok {
			evaluators = ev
		}
	}

	// Create rate limiter
	var rateLimiter *RateLimiter
	if clg.rateLimitEnabled {
		rateLimiter = NewRateLimiter(clg.requestRate)
		defer rateLimiter.Stop()
	}

	// Start load generation
	var wg sync.WaitGroup
	results := make(chan *LoadTestResponse, 100)
	errors := make([]error, 0)
	var errorMu sync.Mutex

	// Worker goroutines
	semaphore := make(chan struct{}, clg.maxConcurrentUsers)

	loadCtx, cancel := context.WithTimeout(ctx, duration)
	defer cancel()

	// Generator loop
	requestID := int64(0)
	startTime := time.Now()

	go func() {
		defer close(results)
		ticker := time.NewTicker(time.Duration(float64(time.Second) / clg.requestRate))
		defer ticker.Stop()

		for {
			select {
			case <-loadCtx.Done():
				return
			case <-ticker.C:
				if rateLimiter != nil && !rateLimiter.Allow() {
					continue
				}

				reqID := atomic.AddInt64(&requestID, 1)

				wg.Add(1)
				go func(id int64) {
					defer wg.Done()

					semaphore <- struct{}{}        // Acquire
					defer func() { <-semaphore }() // Release

					request := clg.createRequest(id, testData, evaluators)
					response := clg.sendRequest(loadCtx, target, request)

					atomic.AddUint64(&clg.metrics.RequestsGenerated, 1)
					if response.Success {
						atomic.AddUint64(&clg.metrics.RequestsCompleted, 1)
					} else {
						atomic.AddUint64(&clg.metrics.RequestsFailed, 1)
						if response.Error != nil {
							errorMu.Lock()
							errors = append(errors, response.Error)
							errorMu.Unlock()
						}
					}

					clg.updateLatencyMetrics(response.ResponseTime)

					select {
					case results <- response:
					case <-loadCtx.Done():
					}
				}(reqID)
			}
		}
	}()

	// Wait for completion
	wg.Wait()

	// Collect results
	var allResponses []*LoadTestResponse
	for response := range results {
		allResponses = append(allResponses, response)
	}

	duration = time.Since(startTime)
	return clg.calculateResults(allResponses, duration, errors), nil
}

func (clg *ConstantLoadGenerator) createRequest(id int64, testData []*core.TestCase, evaluators []core.Evaluator) *LoadTestRequest {
	var testCase *core.TestCase
	if len(testData) > 0 {
		testCase = testData[id%int64(len(testData))]
	} else {
		// Default test case
		testCase = &core.TestCase{
			Input:          fmt.Sprintf("Test request %d", id),
			ExpectedOutput: "Expected response",
			Context:        map[string]interface{}{"type": "load_test"},
		}
	}

	return &LoadTestRequest{
		ID:         fmt.Sprintf("req_%d", id),
		Type:       "evaluation",
		TestCase:   testCase,
		Evaluators: evaluators,
		Metadata: map[string]interface{}{
			"generator": clg.name,
			"user_id":   fmt.Sprintf("user_%d", id%int64(clg.maxConcurrentUsers)),
		},
		Timestamp: time.Now(),
	}
}

func (clg *ConstantLoadGenerator) sendRequest(ctx context.Context, target LoadTarget, request *LoadTestRequest) *LoadTestResponse {
	startTime := time.Now()

	response, err := target.ProcessRequest(ctx, request)
	if err != nil {
		return &LoadTestResponse{
			ID:           request.ID,
			Success:      false,
			ResponseTime: time.Since(startTime),
			Error:        err,
			Timestamp:    time.Now(),
		}
	}

	return response
}

func (clg *ConstantLoadGenerator) updateLatencyMetrics(latency time.Duration) {
	clg.metrics.mu.Lock()
	defer clg.metrics.mu.Unlock()

	if clg.metrics.MinLatency == 0 || latency < clg.metrics.MinLatency {
		clg.metrics.MinLatency = latency
	}
	if latency > clg.metrics.MaxLatency {
		clg.metrics.MaxLatency = latency
	}

	// Update average (simplified)
	if clg.metrics.AvgLatency == 0 {
		clg.metrics.AvgLatency = latency
	} else {
		alpha := 0.1
		clg.metrics.AvgLatency = time.Duration(
			float64(clg.metrics.AvgLatency)*(1-alpha) + float64(latency)*alpha,
		)
	}
}

func (clg *ConstantLoadGenerator) calculateResults(responses []*LoadTestResponse, duration time.Duration, errors []error) *LoadTestResult {
	successCount := 0
	failureCount := 0
	totalLatency := time.Duration(0)

	for _, response := range responses {
		if response.Success {
			successCount++
		} else {
			failureCount++
		}
		totalLatency += response.ResponseTime
	}

	avgLatency := time.Duration(0)
	if len(responses) > 0 {
		avgLatency = totalLatency / time.Duration(len(responses))
	}

	errorRate := 0.0
	if len(responses) > 0 {
		errorRate = float64(failureCount) / float64(len(responses))
	}

	throughput := 0.0
	if duration > 0 {
		throughput = float64(successCount) / duration.Seconds()
	}

	return &LoadTestResult{
		GeneratorName: clg.name,
		RequestCount:  len(responses),
		SuccessCount:  successCount,
		FailureCount:  failureCount,
		Duration:      duration,
		AvgLatency:    avgLatency,
		MinLatency:    clg.metrics.MinLatency,
		MaxLatency:    clg.metrics.MaxLatency,
		ErrorRate:     errorRate,
		Throughput:    throughput,
		Metadata: map[string]interface{}{
			"error_count":  len(errors),
			"max_users":    clg.maxConcurrentUsers,
			"request_rate": clg.requestRate,
		},
	}
}

// NewRampLoadGenerator creates a new ramp load generator
func NewRampLoadGenerator() *RampLoadGenerator {
	return &RampLoadGenerator{
		name:               "ramp_load_generator",
		maxConcurrentUsers: 50,
		requestRate:        2.0,
		rampUpDuration:     2 * time.Minute,
		rampDownDuration:   1 * time.Minute,
		rateLimitEnabled:   true,
		logger:             logging.GetGlobalLogger(),
		metrics:            &GeneratorMetrics{},
	}
}

func (rlg *RampLoadGenerator) Name() string {
	return rlg.name
}

func (rlg *RampLoadGenerator) Configure(config map[string]interface{}) error {
	if val, ok := config["max_concurrent_users"].(int); ok {
		rlg.maxConcurrentUsers = val
	}
	if val, ok := config["request_rate"].(float64); ok {
		rlg.requestRate = val
	}
	if val, ok := config["ramp_up_time"].(time.Duration); ok {
		rlg.rampUpDuration = val
	}
	if val, ok := config["rate_limit_enabled"].(bool); ok {
		rlg.rateLimitEnabled = val
	}

	return nil
}

func (rlg *RampLoadGenerator) Generate(ctx context.Context, target LoadTarget) (*LoadTestResult, error) {
	rlg.metrics.StartTime = time.Now()
	defer func() {
		rlg.metrics.EndTime = time.Now()
	}()

	duration := 10 * time.Minute
	if val := ctx.Value("duration"); val != nil {
		if d, ok := val.(time.Duration); ok {
			duration = d
		}
	}

	var testData []*core.TestCase
	if val := ctx.Value("test_data"); val != nil {
		if td, ok := val.([]*core.TestCase); ok {
			testData = td
		}
	}

	var evaluators []core.Evaluator
	if val := ctx.Value("evaluators"); val != nil {
		if ev, ok := val.([]core.Evaluator); ok {
			evaluators = ev
		}
	}

	// Ramp up phase
	rampResults, err := rlg.rampUpPhase(ctx, target, testData, evaluators)
	if err != nil {
		return nil, fmt.Errorf("ramp up phase failed: %w", err)
	}

	// Steady phase
	steadyDuration := duration - rlg.rampUpDuration - rlg.rampDownDuration
	if steadyDuration > 0 {
		steadyResults, err := rlg.steadyPhase(ctx, target, steadyDuration, testData, evaluators)
		if err != nil {
			return nil, fmt.Errorf("steady phase failed: %w", err)
		}
		rampResults = rlg.combineResults(rampResults, steadyResults)
	}

	// Ramp down phase
	rampDownResults, err := rlg.rampDownPhase(ctx, target, testData, evaluators)
	if err != nil {
		rlg.logger.WithError(err).Warn("Ramp down phase failed")
	} else {
		rampResults = rlg.combineResults(rampResults, rampDownResults)
	}

	return rampResults, nil
}

func (rlg *RampLoadGenerator) rampUpPhase(ctx context.Context, target LoadTarget, testData []*core.TestCase, evaluators []core.Evaluator) (*LoadTestResult, error) {
	rlg.logger.Info("Starting ramp up phase")

	startTime := time.Now()
	responses := make([]*LoadTestResponse, 0)

	// Gradually increase load
	steps := 10
	stepDuration := rlg.rampUpDuration / time.Duration(steps)

	for step := 1; step <= steps; step++ {
		currentUsers := int(float64(rlg.maxConcurrentUsers) * float64(step) / float64(steps))
		currentRate := rlg.requestRate * float64(step) / float64(steps)

		rlg.logger.WithFields(logging.Fields{
			"step":  step,
			"users": currentUsers,
			"rate":  currentRate,
		}).Debug("Ramp up step")

		stepResponses := rlg.generateLoadForDuration(ctx, target, stepDuration, currentUsers, currentRate, testData, evaluators)
		responses = append(responses, stepResponses...)
	}

	duration := time.Since(startTime)
	return rlg.calculateResultsFromResponses(responses, duration), nil
}

func (rlg *RampLoadGenerator) steadyPhase(ctx context.Context, target LoadTarget, duration time.Duration, testData []*core.TestCase, evaluators []core.Evaluator) (*LoadTestResult, error) {
	rlg.logger.Info("Starting steady phase")

	responses := rlg.generateLoadForDuration(ctx, target, duration, rlg.maxConcurrentUsers, rlg.requestRate, testData, evaluators)
	return rlg.calculateResultsFromResponses(responses, duration), nil
}

func (rlg *RampLoadGenerator) rampDownPhase(ctx context.Context, target LoadTarget, testData []*core.TestCase, evaluators []core.Evaluator) (*LoadTestResult, error) {
	rlg.logger.Info("Starting ramp down phase")

	startTime := time.Now()
	responses := make([]*LoadTestResponse, 0)

	// Gradually decrease load
	steps := 5
	stepDuration := rlg.rampDownDuration / time.Duration(steps)

	for step := steps; step >= 1; step-- {
		currentUsers := int(float64(rlg.maxConcurrentUsers) * float64(step) / float64(steps))
		currentRate := rlg.requestRate * float64(step) / float64(steps)

		stepResponses := rlg.generateLoadForDuration(ctx, target, stepDuration, currentUsers, currentRate, testData, evaluators)
		responses = append(responses, stepResponses...)
	}

	duration := time.Since(startTime)
	return rlg.calculateResultsFromResponses(responses, duration), nil
}

func (rlg *RampLoadGenerator) generateLoadForDuration(ctx context.Context, target LoadTarget, duration time.Duration, users int, rate float64, testData []*core.TestCase, evaluators []core.Evaluator) []*LoadTestResponse {
	responses := make(chan *LoadTestResponse, 100)
	var wg sync.WaitGroup

	phaseCtx, cancel := context.WithTimeout(ctx, duration)
	defer cancel()

	semaphore := make(chan struct{}, users)
	requestID := int64(0)

	go func() {
		defer close(responses)
		interval := time.Duration(float64(time.Second) / rate)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-phaseCtx.Done():
				return
			case <-ticker.C:
				reqID := atomic.AddInt64(&requestID, 1)

				wg.Add(1)
				go func(id int64) {
					defer wg.Done()

					semaphore <- struct{}{}
					defer func() { <-semaphore }()

					request := rlg.createRequest(id, testData, evaluators)
					response := rlg.sendRequest(phaseCtx, target, request)

					select {
					case responses <- response:
					case <-phaseCtx.Done():
					}
				}(reqID)
			}
		}
	}()

	wg.Wait()

	var allResponses []*LoadTestResponse
	for response := range responses {
		allResponses = append(allResponses, response)
	}

	return allResponses
}

func (rlg *RampLoadGenerator) createRequest(id int64, testData []*core.TestCase, evaluators []core.Evaluator) *LoadTestRequest {
	var testCase *core.TestCase
	if len(testData) > 0 {
		testCase = testData[id%int64(len(testData))]
	} else {
		testCase = &core.TestCase{
			Input:   fmt.Sprintf("Ramp test request %d", id),
			Context: map[string]interface{}{"type": "load_test_ramp"},
		}
	}

	return &LoadTestRequest{
		ID:         fmt.Sprintf("ramp_req_%d", id),
		Type:       "evaluation",
		TestCase:   testCase,
		Evaluators: evaluators,
		Metadata: map[string]interface{}{
			"generator": rlg.name,
			"phase":     "ramp",
		},
		Timestamp: time.Now(),
	}
}

func (rlg *RampLoadGenerator) sendRequest(ctx context.Context, target LoadTarget, request *LoadTestRequest) *LoadTestResponse {
	startTime := time.Now()

	response, err := target.ProcessRequest(ctx, request)
	if err != nil {
		return &LoadTestResponse{
			ID:           request.ID,
			Success:      false,
			ResponseTime: time.Since(startTime),
			Error:        err,
			Timestamp:    time.Now(),
		}
	}

	return response
}

func (rlg *RampLoadGenerator) calculateResultsFromResponses(responses []*LoadTestResponse, duration time.Duration) *LoadTestResult {
	successCount := 0
	failureCount := 0
	totalLatency := time.Duration(0)
	var minLatency, maxLatency time.Duration

	for _, response := range responses {
		if response.Success {
			successCount++
		} else {
			failureCount++
		}

		totalLatency += response.ResponseTime

		if minLatency == 0 || response.ResponseTime < minLatency {
			minLatency = response.ResponseTime
		}
		if response.ResponseTime > maxLatency {
			maxLatency = response.ResponseTime
		}
	}

	avgLatency := time.Duration(0)
	if len(responses) > 0 {
		avgLatency = totalLatency / time.Duration(len(responses))
	}

	errorRate := 0.0
	if len(responses) > 0 {
		errorRate = float64(failureCount) / float64(len(responses))
	}

	throughput := 0.0
	if duration > 0 {
		throughput = float64(successCount) / duration.Seconds()
	}

	return &LoadTestResult{
		GeneratorName: rlg.name,
		RequestCount:  len(responses),
		SuccessCount:  successCount,
		FailureCount:  failureCount,
		Duration:      duration,
		AvgLatency:    avgLatency,
		MinLatency:    minLatency,
		MaxLatency:    maxLatency,
		ErrorRate:     errorRate,
		Throughput:    throughput,
	}
}

func (rlg *RampLoadGenerator) combineResults(result1, result2 *LoadTestResult) *LoadTestResult {
	combined := &LoadTestResult{
		GeneratorName: rlg.name,
		RequestCount:  result1.RequestCount + result2.RequestCount,
		SuccessCount:  result1.SuccessCount + result2.SuccessCount,
		FailureCount:  result1.FailureCount + result2.FailureCount,
		Duration:      result1.Duration + result2.Duration,
	}

	// Calculate combined averages
	if combined.RequestCount > 0 {
		totalLatency := time.Duration(result1.RequestCount)*result1.AvgLatency +
			time.Duration(result2.RequestCount)*result2.AvgLatency
		combined.AvgLatency = totalLatency / time.Duration(combined.RequestCount)
		combined.ErrorRate = float64(combined.FailureCount) / float64(combined.RequestCount)
	}

	if combined.Duration > 0 {
		combined.Throughput = float64(combined.SuccessCount) / combined.Duration.Seconds()
	}

	// Min/max latencies
	combined.MinLatency = result1.MinLatency
	if result2.MinLatency != 0 && (combined.MinLatency == 0 || result2.MinLatency < combined.MinLatency) {
		combined.MinLatency = result2.MinLatency
	}

	if result1.MaxLatency > combined.MaxLatency {
		combined.MaxLatency = result1.MaxLatency
	}
	if result2.MaxLatency > combined.MaxLatency {
		combined.MaxLatency = result2.MaxLatency
	}

	return combined
}

// NewSpikeLoadGenerator creates a new spike load generator
func NewSpikeLoadGenerator() *SpikeLoadGenerator {
	return &SpikeLoadGenerator{
		name:               "spike_load_generator",
		maxConcurrentUsers: 100,
		baseRequestRate:    1.0,
		spikeRequestRate:   10.0,
		spikeDuration:      30 * time.Second,
		spikeInterval:      2 * time.Minute,
		rateLimitEnabled:   true,
		logger:             logging.GetGlobalLogger(),
		metrics:            &GeneratorMetrics{},
	}
}

func (slg *SpikeLoadGenerator) Name() string {
	return slg.name
}

func (slg *SpikeLoadGenerator) Configure(config map[string]interface{}) error {
	if val, ok := config["max_concurrent_users"].(int); ok {
		slg.maxConcurrentUsers = val
	}
	if val, ok := config["request_rate"].(float64); ok {
		slg.baseRequestRate = val
		slg.spikeRequestRate = val * 5 // Spike is 5x base rate
	}

	return nil
}

func (slg *SpikeLoadGenerator) Generate(ctx context.Context, target LoadTarget) (*LoadTestResult, error) {
	slg.metrics.StartTime = time.Now()
	defer func() {
		slg.metrics.EndTime = time.Now()
	}()

	duration := 10 * time.Minute
	if val := ctx.Value("duration"); val != nil {
		if d, ok := val.(time.Duration); ok {
			duration = d
		}
	}

	var testData []*core.TestCase
	if val := ctx.Value("test_data"); val != nil {
		if td, ok := val.([]*core.TestCase); ok {
			testData = td
		}
	}

	var evaluators []core.Evaluator
	if val := ctx.Value("evaluators"); val != nil {
		if ev, ok := val.([]core.Evaluator); ok {
			evaluators = ev
		}
	}

	responses := make([]*LoadTestResponse, 0)
	startTime := time.Now()

	testCtx, cancel := context.WithTimeout(ctx, duration)
	defer cancel()

	// Alternate between base load and spike load
	for time.Since(startTime) < duration {
		select {
		case <-testCtx.Done():
			break
		default:
		}

		// Base load period
		baseResponses := slg.generateLoadForDuration(testCtx, target, slg.spikeInterval-slg.spikeDuration,
			slg.maxConcurrentUsers/4, slg.baseRequestRate, testData, evaluators)
		responses = append(responses, baseResponses...)

		if time.Since(startTime) >= duration {
			break
		}

		// Spike period
		slg.logger.Info("Starting spike load")
		spikeResponses := slg.generateLoadForDuration(testCtx, target, slg.spikeDuration,
			slg.maxConcurrentUsers, slg.spikeRequestRate, testData, evaluators)
		responses = append(responses, spikeResponses...)
	}

	totalDuration := time.Since(startTime)
	return slg.calculateResultsFromResponses(responses, totalDuration), nil
}

func (slg *SpikeLoadGenerator) generateLoadForDuration(ctx context.Context, target LoadTarget, duration time.Duration, users int, rate float64, testData []*core.TestCase, evaluators []core.Evaluator) []*LoadTestResponse {
	// Similar implementation to RampLoadGenerator.generateLoadForDuration
	responses := make(chan *LoadTestResponse, 100)
	var wg sync.WaitGroup

	phaseCtx, cancel := context.WithTimeout(ctx, duration)
	defer cancel()

	semaphore := make(chan struct{}, users)
	requestID := int64(0)

	go func() {
		defer close(responses)
		interval := time.Duration(float64(time.Second) / rate)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-phaseCtx.Done():
				return
			case <-ticker.C:
				reqID := atomic.AddInt64(&requestID, 1)

				wg.Add(1)
				go func(id int64) {
					defer wg.Done()

					semaphore <- struct{}{}
					defer func() { <-semaphore }()

					request := slg.createRequest(id, testData, evaluators)
					response := slg.sendRequest(phaseCtx, target, request)

					select {
					case responses <- response:
					case <-phaseCtx.Done():
					}
				}(reqID)
			}
		}
	}()

	wg.Wait()

	var allResponses []*LoadTestResponse
	for response := range responses {
		allResponses = append(allResponses, response)
	}

	return allResponses
}

func (slg *SpikeLoadGenerator) createRequest(id int64, testData []*core.TestCase, evaluators []core.Evaluator) *LoadTestRequest {
	var testCase *core.TestCase
	if len(testData) > 0 {
		testCase = testData[id%int64(len(testData))]
	} else {
		testCase = &core.TestCase{
			Input:   fmt.Sprintf("Spike test request %d", id),
			Context: map[string]interface{}{"type": "load_test_spike"},
		}
	}

	return &LoadTestRequest{
		ID:         fmt.Sprintf("spike_req_%d", id),
		Type:       "evaluation",
		TestCase:   testCase,
		Evaluators: evaluators,
		Metadata: map[string]interface{}{
			"generator": slg.name,
			"phase":     "spike",
		},
		Timestamp: time.Now(),
	}
}

func (slg *SpikeLoadGenerator) sendRequest(ctx context.Context, target LoadTarget, request *LoadTestRequest) *LoadTestResponse {
	startTime := time.Now()

	response, err := target.ProcessRequest(ctx, request)
	if err != nil {
		return &LoadTestResponse{
			ID:           request.ID,
			Success:      false,
			ResponseTime: time.Since(startTime),
			Error:        err,
			Timestamp:    time.Now(),
		}
	}

	return response
}

func (slg *SpikeLoadGenerator) calculateResultsFromResponses(responses []*LoadTestResponse, duration time.Duration) *LoadTestResult {
	successCount := 0
	failureCount := 0
	totalLatency := time.Duration(0)
	var minLatency, maxLatency time.Duration

	for _, response := range responses {
		if response.Success {
			successCount++
		} else {
			failureCount++
		}

		totalLatency += response.ResponseTime

		if minLatency == 0 || response.ResponseTime < minLatency {
			minLatency = response.ResponseTime
		}
		if response.ResponseTime > maxLatency {
			maxLatency = response.ResponseTime
		}
	}

	avgLatency := time.Duration(0)
	if len(responses) > 0 {
		avgLatency = totalLatency / time.Duration(len(responses))
	}

	errorRate := 0.0
	if len(responses) > 0 {
		errorRate = float64(failureCount) / float64(len(responses))
	}

	throughput := 0.0
	if duration > 0 {
		throughput = float64(successCount) / duration.Seconds()
	}

	return &LoadTestResult{
		GeneratorName: slg.name,
		RequestCount:  len(responses),
		SuccessCount:  successCount,
		FailureCount:  failureCount,
		Duration:      duration,
		AvgLatency:    avgLatency,
		MinLatency:    minLatency,
		MaxLatency:    maxLatency,
		ErrorRate:     errorRate,
		Throughput:    throughput,
		Metadata: map[string]interface{}{
			"base_rate":  slg.baseRequestRate,
			"spike_rate": slg.spikeRequestRate,
		},
	}
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(rate float64) *RateLimiter {
	interval := time.Duration(float64(time.Second) / rate)
	limiter := &RateLimiter{
		rate:     rate,
		interval: interval,
		tokens:   make(chan struct{}, int(rate)+1),
		shutdown: make(chan struct{}),
	}

	limiter.ticker = time.NewTicker(interval)

	go func() {
		for {
			select {
			case <-limiter.shutdown:
				return
			case <-limiter.ticker.C:
				select {
				case limiter.tokens <- struct{}{}:
				default:
				}
			}
		}
	}()

	return limiter
}

func (rl *RateLimiter) Allow() bool {
	select {
	case <-rl.tokens:
		return true
	default:
		return false
	}
}

func (rl *RateLimiter) Stop() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	close(rl.shutdown)
	if rl.ticker != nil {
		rl.ticker.Stop()
	}
}

// ScenarioTarget methods
func (st *ScenarioTarget) ProcessRequest(ctx context.Context, request *LoadTestRequest) (*LoadTestResponse, error) {
	startTime := time.Now()

	response, err := st.target.ProcessRequest(ctx, request)
	if err != nil {
		return nil, err
	}

	// Update load test metrics
	atomic.AddUint64(&st.metrics.TotalRequests, 1)
	if response.Success {
		atomic.AddUint64(&st.metrics.SuccessfulRequests, 1)
	} else {
		atomic.AddUint64(&st.metrics.FailedRequests, 1)
	}

	// Record response time sample
	responseTime := time.Since(startTime)
	st.metrics.mu.Lock()
	if len(st.metrics.ResponseTimeSamples) < cap(st.metrics.ResponseTimeSamples) {
		st.metrics.ResponseTimeSamples = append(st.metrics.ResponseTimeSamples, responseTime)
	}
	atomic.AddInt64(&st.metrics.TotalResponseTime, int64(responseTime))
	st.metrics.mu.Unlock()

	response.ResponseTime = responseTime
	return response, nil
}

func (st *ScenarioTarget) Name() string {
	return fmt.Sprintf("scenario_%s_%s", st.scenario.Name, st.target.Name())
}

func (st *ScenarioTarget) HealthCheck(ctx context.Context) error {
	return st.target.HealthCheck(ctx)
}
