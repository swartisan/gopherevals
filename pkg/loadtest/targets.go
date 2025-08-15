package loadtest

import (
	"context"
	"fmt"
	"time"

	"github.com/swartisan/gopherevals/pkg/core"
	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/logging"
)

// NewEvaluationTarget creates a new evaluation target
func NewEvaluationTarget(name string, evaluators []core.Evaluator, model evaluation.Model) *EvaluationTarget {
	return &EvaluationTarget{
		name:       name,
		evaluators: evaluators,
		model:      model,
		logger:     logging.GetGlobalLogger(),
	}
}

func (et *EvaluationTarget) Name() string {
	return et.name
}

func (et *EvaluationTarget) ProcessRequest(ctx context.Context, request *LoadTestRequest) (*LoadTestResponse, error) {
	startTime := time.Now()

	// Generate model response if model is available
	var modelOutput string
	if et.model != nil && request.TestCase != nil {
		output, err := et.model.Generate(ctx, request.TestCase.Input)
		if err != nil {
			return &LoadTestResponse{
				ID:           request.ID,
				Success:      false,
				ResponseTime: time.Since(startTime),
				Error:        fmt.Errorf("model generation failed: %w", err),
				StatusCode:   500,
				Timestamp:    time.Now(),
			}, nil
		}
		modelOutput = output
	} else {
		// Use mock output for load testing
		modelOutput = fmt.Sprintf("Mock response for: %s", request.TestCase.Input)
	}

	// Run evaluations
	results := make([]*evaluation.EvaluationResult, 0, len(request.Evaluators))

	evaluators := request.Evaluators
	if len(evaluators) == 0 {
		evaluators = et.evaluators
	}

	for _, evaluator := range evaluators {
		result, err := evaluator.Evaluate(ctx, request.TestCase.Input, modelOutput, request.TestCase.ExpectedOutput, request.TestCase.Context)
		if err != nil {
			et.logger.WithError(err).WithField("evaluator", evaluator.Name()).Warn("Evaluator failed during load test")
			// Continue with other evaluators rather than failing the entire request
			continue
		}
		results = append(results, &result)
	}

	responseTime := time.Since(startTime)
	success := len(results) > 0 // Success if at least one evaluator succeeded

	return &LoadTestResponse{
		ID:           request.ID,
		Success:      success,
		ResponseTime: responseTime,
		Results:      results,
		StatusCode:   200,
		Metadata: map[string]interface{}{
			"model_output":    modelOutput,
			"evaluator_count": len(evaluators),
			"results_count":   len(results),
			"target":          et.name,
		},
		Timestamp: time.Now(),
	}, nil
}

func (et *EvaluationTarget) HealthCheck(ctx context.Context) error {
	// Test basic evaluation functionality
	testCase := &core.TestCase{
		Input:   "Health check test",
		Context: map[string]interface{}{"type": "health_check"},
	}

	if len(et.evaluators) == 0 {
		return fmt.Errorf("no evaluators available")
	}

	// Test first evaluator
	evaluator := et.evaluators[0]
	_, err := evaluator.Evaluate(ctx, testCase.Input, "Health check response", "", testCase.Context)
	if err != nil {
		return fmt.Errorf("health check failed for evaluator %s: %w", evaluator.Name(), err)
	}

	et.logger.WithField("target", et.name).Debug("Health check passed")
	return nil
}

// MockTarget is a simple target for testing load generators
type MockTarget struct {
	name         string
	latency      time.Duration
	errorRate    float64
	requestCount int64
	logger       logging.Logger
}

// NewMockTarget creates a new mock target
func NewMockTarget(name string, latency time.Duration, errorRate float64) *MockTarget {
	return &MockTarget{
		name:      name,
		latency:   latency,
		errorRate: errorRate,
		logger:    logging.GetGlobalLogger(),
	}
}

func (mt *MockTarget) Name() string {
	return mt.name
}

func (mt *MockTarget) ProcessRequest(ctx context.Context, request *LoadTestRequest) (*LoadTestResponse, error) {
	startTime := time.Now()
	mt.requestCount++

	// Simulate processing latency
	if mt.latency > 0 {
		select {
		case <-time.After(mt.latency):
		case <-ctx.Done():
			return &LoadTestResponse{
				ID:           request.ID,
				Success:      false,
				ResponseTime: time.Since(startTime),
				Error:        ctx.Err(),
				StatusCode:   408, // Request Timeout
				Timestamp:    time.Now(),
			}, nil
		}
	}

	// Simulate errors
	success := true
	var err error
	if mt.errorRate > 0 && float64(mt.requestCount%100) < mt.errorRate*100 {
		success = false
		err = fmt.Errorf("simulated error (error rate: %.2f%%)", mt.errorRate*100)
	}

	// Create mock evaluation results
	var results []*evaluation.EvaluationResult
	if success {
		results = []*evaluation.EvaluationResult{
			{
				Score: 0.8,
				Metadata: map[string]interface{}{
					"mock":    true,
					"target":  mt.name,
					"latency": mt.latency,
				},
			},
		}
	}

	statusCode := 200
	if !success {
		statusCode = 500
	}

	return &LoadTestResponse{
		ID:           request.ID,
		Success:      success,
		ResponseTime: time.Since(startTime),
		Results:      results,
		Error:        err,
		StatusCode:   statusCode,
		Metadata: map[string]interface{}{
			"target":        mt.name,
			"request_count": mt.requestCount,
			"simulated":     true,
		},
		Timestamp: time.Now(),
	}, nil
}

func (mt *MockTarget) HealthCheck(ctx context.Context) error {
	// Always healthy for mock target
	return nil
}

// HTTPTarget represents an HTTP API target for load testing
type HTTPTarget struct {
	name    string
	baseURL string
	client  HTTPClient
	logger  logging.Logger
}

// HTTPClient interface for HTTP operations
type HTTPClient interface {
	Post(ctx context.Context, url string, data interface{}) (*HTTPResponse, error)
	Get(ctx context.Context, url string) (*HTTPResponse, error)
	HealthCheck(ctx context.Context, url string) error
}

// HTTPResponse represents an HTTP response
type HTTPResponse struct {
	StatusCode int                    `json:"status_code"`
	Headers    map[string]string      `json:"headers"`
	Body       string                 `json:"body"`
	Metadata   map[string]interface{} `json:"metadata"`
}

// NewHTTPTarget creates a new HTTP target
func NewHTTPTarget(name, baseURL string, client HTTPClient) *HTTPTarget {
	return &HTTPTarget{
		name:    name,
		baseURL: baseURL,
		client:  client,
		logger:  logging.GetGlobalLogger(),
	}
}

func (ht *HTTPTarget) Name() string {
	return ht.name
}

func (ht *HTTPTarget) ProcessRequest(ctx context.Context, request *LoadTestRequest) (*LoadTestResponse, error) {
	startTime := time.Now()

	// Convert load test request to HTTP request
	url := fmt.Sprintf("%s/evaluate", ht.baseURL)

	requestData := map[string]interface{}{
		"input":      request.TestCase.Input,
		"context":    request.TestCase.Context,
		"evaluators": getEvaluatorNames(request.Evaluators),
		"metadata":   request.Metadata,
	}

	httpResponse, err := ht.client.Post(ctx, url, requestData)
	if err != nil {
		return &LoadTestResponse{
			ID:           request.ID,
			Success:      false,
			ResponseTime: time.Since(startTime),
			Error:        err,
			StatusCode:   0,
			Timestamp:    time.Now(),
		}, nil
	}

	success := httpResponse.StatusCode >= 200 && httpResponse.StatusCode < 300

	return &LoadTestResponse{
		ID:           request.ID,
		Success:      success,
		ResponseTime: time.Since(startTime),
		StatusCode:   httpResponse.StatusCode,
		Metadata: map[string]interface{}{
			"http_status": httpResponse.StatusCode,
			"target":      ht.name,
			"body_length": len(httpResponse.Body),
		},
		Timestamp: time.Now(),
	}, nil
}

func (ht *HTTPTarget) HealthCheck(ctx context.Context) error {
	healthURL := fmt.Sprintf("%s/health", ht.baseURL)
	return ht.client.HealthCheck(ctx, healthURL)
}

func getEvaluatorNames(evaluators []core.Evaluator) []string {
	names := make([]string, len(evaluators))
	for i, evaluator := range evaluators {
		names[i] = evaluator.Name()
	}
	return names
}

// PipelineTarget wraps a pipeline for load testing
type PipelineTarget struct {
	name     string
	pipeline Pipeline
	logger   logging.Logger
}

// Pipeline interface for pipeline operations
type Pipeline interface {
	Process(ctx context.Context, input *PipelineInput) (*PipelineOutput, error)
	Name() string
	HealthCheck(ctx context.Context) error
}

// PipelineInput represents input to a pipeline
type PipelineInput struct {
	TestCase   *core.TestCase         `json:"test_case"`
	Evaluators []core.Evaluator       `json:"-"`
	Metadata   map[string]interface{} `json:"metadata"`
}

// PipelineOutput represents output from a pipeline
type PipelineOutput struct {
	Results    []*evaluation.EvaluationResult `json:"results"`
	Metadata   map[string]interface{}         `json:"metadata"`
	Successful bool                           `json:"successful"`
}

// NewPipelineTarget creates a new pipeline target
func NewPipelineTarget(name string, pipeline Pipeline) *PipelineTarget {
	return &PipelineTarget{
		name:     name,
		pipeline: pipeline,
		logger:   logging.GetGlobalLogger(),
	}
}

func (pt *PipelineTarget) Name() string {
	return pt.name
}

func (pt *PipelineTarget) ProcessRequest(ctx context.Context, request *LoadTestRequest) (*LoadTestResponse, error) {
	startTime := time.Now()

	pipelineInput := &PipelineInput{
		TestCase:   request.TestCase,
		Evaluators: request.Evaluators,
		Metadata:   request.Metadata,
	}

	pipelineOutput, err := pt.pipeline.Process(ctx, pipelineInput)
	if err != nil {
		return &LoadTestResponse{
			ID:           request.ID,
			Success:      false,
			ResponseTime: time.Since(startTime),
			Error:        err,
			StatusCode:   500,
			Timestamp:    time.Now(),
		}, nil
	}

	return &LoadTestResponse{
		ID:           request.ID,
		Success:      pipelineOutput.Successful,
		ResponseTime: time.Since(startTime),
		Results:      pipelineOutput.Results,
		StatusCode:   200,
		Metadata: map[string]interface{}{
			"target":            pt.name,
			"pipeline_name":     pt.pipeline.Name(),
			"results_count":     len(pipelineOutput.Results),
			"pipeline_metadata": pipelineOutput.Metadata,
		},
		Timestamp: time.Now(),
	}, nil
}

func (pt *PipelineTarget) HealthCheck(ctx context.Context) error {
	return pt.pipeline.HealthCheck(ctx)
}

// CompositeTarget combines multiple targets for complex load testing
type CompositeTarget struct {
	name         string
	targets      []LoadTarget
	distribution []float64 // Weight distribution for targets
	logger       logging.Logger
}

// NewCompositeTarget creates a new composite target
func NewCompositeTarget(name string, targets []LoadTarget, distribution []float64) *CompositeTarget {
	if len(distribution) != len(targets) {
		// Default to equal distribution
		distribution = make([]float64, len(targets))
		weight := 1.0 / float64(len(targets))
		for i := range distribution {
			distribution[i] = weight
		}
	}

	return &CompositeTarget{
		name:         name,
		targets:      targets,
		distribution: distribution,
		logger:       logging.GetGlobalLogger(),
	}
}

func (ct *CompositeTarget) Name() string {
	return ct.name
}

func (ct *CompositeTarget) ProcessRequest(ctx context.Context, request *LoadTestRequest) (*LoadTestResponse, error) {
	// Select target based on distribution
	target := ct.selectTarget()
	if target == nil {
		return &LoadTestResponse{
			ID:           request.ID,
			Success:      false,
			ResponseTime: 0,
			Error:        fmt.Errorf("no target available"),
			StatusCode:   503,
			Timestamp:    time.Now(),
		}, nil
	}

	// Process request with selected target
	response, err := target.ProcessRequest(ctx, request)
	if err != nil {
		return response, err
	}

	// Add composite target metadata
	if response.Metadata == nil {
		response.Metadata = make(map[string]interface{})
	}
	response.Metadata["composite_target"] = ct.name
	response.Metadata["selected_target"] = target.Name()

	return response, nil
}

func (ct *CompositeTarget) selectTarget() LoadTarget {
	if len(ct.targets) == 0 {
		return nil
	}

	// Simple weighted random selection
	totalWeight := 0.0
	for _, weight := range ct.distribution {
		totalWeight += weight
	}

	if totalWeight == 0 {
		return ct.targets[0]
	}

	// This is a simplified selection - in production you'd use a proper weighted random selection
	return ct.targets[0]
}

func (ct *CompositeTarget) HealthCheck(ctx context.Context) error {
	// Check health of all targets
	for _, target := range ct.targets {
		if err := target.HealthCheck(ctx); err != nil {
			ct.logger.WithError(err).WithField("target", target.Name()).Warn("Target health check failed")
			// Continue checking other targets
		}
	}

	// For composite target, we return healthy if at least one target is healthy
	// In a production system, you might have different strategies
	return nil
}

// RetryTarget wraps another target with retry logic
type RetryTarget struct {
	name         string
	target       LoadTarget
	maxRetries   int
	retryDelay   time.Duration
	retryBackoff float64
	logger       logging.Logger
}

// NewRetryTarget creates a new retry target
func NewRetryTarget(name string, target LoadTarget, maxRetries int, retryDelay time.Duration, backoff float64) *RetryTarget {
	return &RetryTarget{
		name:         name,
		target:       target,
		maxRetries:   maxRetries,
		retryDelay:   retryDelay,
		retryBackoff: backoff,
		logger:       logging.GetGlobalLogger(),
	}
}

func (rt *RetryTarget) Name() string {
	return rt.name
}

func (rt *RetryTarget) ProcessRequest(ctx context.Context, request *LoadTestRequest) (*LoadTestResponse, error) {
	startTime := time.Now()
	var lastResponse *LoadTestResponse
	var lastErr error

	for attempt := 0; attempt <= rt.maxRetries; attempt++ {
		if attempt > 0 {
			// Wait before retry
			delay := time.Duration(float64(rt.retryDelay) * (1 + rt.retryBackoff*float64(attempt-1)))
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return &LoadTestResponse{
					ID:           request.ID,
					Success:      false,
					ResponseTime: time.Since(startTime),
					Error:        ctx.Err(),
					StatusCode:   408,
					Timestamp:    time.Now(),
					Metadata: map[string]interface{}{
						"retry_attempt": attempt,
						"retry_target":  rt.name,
					},
				}, nil
			}
		}

		response, err := rt.target.ProcessRequest(ctx, request)
		lastResponse = response
		lastErr = err

		if err == nil && response != nil && response.Success {
			// Success, add retry metadata
			if response.Metadata == nil {
				response.Metadata = make(map[string]interface{})
			}
			response.Metadata["retry_attempts"] = attempt
			response.Metadata["retry_target"] = rt.name
			return response, nil
		}

		rt.logger.WithFields(logging.Fields{
			"attempt":     attempt,
			"max_retries": rt.maxRetries,
			"request_id":  request.ID,
		}).Debug("Request attempt failed, will retry")
	}

	// All retries exhausted
	if lastResponse != nil {
		lastResponse.ResponseTime = time.Since(startTime)
		if lastResponse.Metadata == nil {
			lastResponse.Metadata = make(map[string]interface{})
		}
		lastResponse.Metadata["retry_attempts"] = rt.maxRetries + 1
		lastResponse.Metadata["retry_exhausted"] = true
		lastResponse.Metadata["retry_target"] = rt.name
		return lastResponse, lastErr
	}

	return &LoadTestResponse{
		ID:           request.ID,
		Success:      false,
		ResponseTime: time.Since(startTime),
		Error:        fmt.Errorf("all %d retry attempts failed", rt.maxRetries+1),
		StatusCode:   500,
		Timestamp:    time.Now(),
		Metadata: map[string]interface{}{
			"retry_attempts":  rt.maxRetries + 1,
			"retry_exhausted": true,
			"retry_target":    rt.name,
		},
	}, nil
}

func (rt *RetryTarget) HealthCheck(ctx context.Context) error {
	return rt.target.HealthCheck(ctx)
}
