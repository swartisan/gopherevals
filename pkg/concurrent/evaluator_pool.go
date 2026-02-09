package concurrent

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/swartisan/gopherevals/pkg/core"
	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/logging"
)

// EvaluatorPool manages a pool of evaluators for concurrent processing
type EvaluatorPool struct {
	evaluators     []core.Evaluator
	workers        []*EvaluatorWorker
	workQueue      chan *EvaluationTask
	resultQueue    chan *EvaluationResult
	config         *EvaluatorPoolConfig
	logger         logging.Logger
	metrics        *PoolMetrics
	shutdown       chan struct{}
	wg             sync.WaitGroup
	loadBalancer   *EvaluatorLoadBalancer
	rateLimiter    *RateLimiter
	circuitBreaker *CircuitBreaker
	mu             sync.RWMutex
}

// EvaluatorPoolConfig configures the evaluator pool
type EvaluatorPoolConfig struct {
	WorkerCount             int           `json:"worker_count"`
	QueueSize               int           `json:"queue_size"`
	MaxConcurrency          int           `json:"max_concurrency"`
	EnableLoadBalancing     bool          `json:"enable_load_balancing"`
	EnableRateLimiting      bool          `json:"enable_rate_limiting"`
	RateLimit               float64       `json:"rate_limit_per_second"`
	EnableCircuitBreaker    bool          `json:"enable_circuit_breaker"`
	CircuitBreakerThreshold float64       `json:"circuit_breaker_threshold"`
	WorkerTimeout           time.Duration `json:"worker_timeout"`
	EnableBatching          bool          `json:"enable_batching"`
	BatchSize               int           `json:"batch_size"`
	BatchTimeout            time.Duration `json:"batch_timeout"`
	EnableRetries           bool          `json:"enable_retries"`
	MaxRetries              int           `json:"max_retries"`
	RetryDelay              time.Duration `json:"retry_delay"`
	EnablePrioritization    bool          `json:"enable_prioritization"`
	MetricsInterval         time.Duration `json:"metrics_interval"`
}

// DefaultEvaluatorPoolConfig returns default configuration
func DefaultEvaluatorPoolConfig() *EvaluatorPoolConfig {
	return &EvaluatorPoolConfig{
		WorkerCount:             runtime.NumCPU(),
		QueueSize:               1000,
		MaxConcurrency:          runtime.NumCPU() * 2,
		EnableLoadBalancing:     true,
		EnableRateLimiting:      false,
		RateLimit:               100.0,
		EnableCircuitBreaker:    true,
		CircuitBreakerThreshold: 0.5,
		WorkerTimeout:           30 * time.Second,
		EnableBatching:          true,
		BatchSize:               10,
		BatchTimeout:            100 * time.Millisecond,
		EnableRetries:           true,
		MaxRetries:              3,
		RetryDelay:              time.Second,
		EnablePrioritization:    true,
		MetricsInterval:         10 * time.Second,
	}
}

// EvaluationTask represents a task for evaluation
type EvaluationTask struct {
	ID             string                 `json:"id"`
	Evaluator      core.Evaluator         `json:"-"`
	Input          string                 `json:"input"`
	Output         string                 `json:"output"`
	ExpectedOutput string                 `json:"expected_output"`
	Context        map[string]interface{} `json:"context"`
	Priority       int                    `json:"priority"`
	Deadline       time.Time              `json:"deadline"`
	Retries        int                    `json:"retries"`
	CreatedAt      time.Time              `json:"created_at"`
	StartedAt      time.Time              `json:"started_at"`
	Metadata       map[string]interface{} `json:"metadata"`
	ResultChan     chan *EvaluationResult `json:"-"`
}

// EvaluationResult represents the result of an evaluation
type EvaluationResult struct {
	TaskID      string                       `json:"task_id"`
	Result      *evaluation.EvaluationResult `json:"result"`
	Error       error                        `json:"error,omitempty"`
	Duration    time.Duration                `json:"duration"`
	WorkerID    int                          `json:"worker_id"`
	Retries     int                          `json:"retries"`
	CompletedAt time.Time                    `json:"completed_at"`
	Metadata    map[string]interface{}       `json:"metadata"`
}

// EvaluatorWorker processes evaluation tasks
type EvaluatorWorker struct {
	id          int
	pool        *EvaluatorPool
	workQueue   <-chan *EvaluationTask
	resultQueue chan<- *EvaluationResult
	metrics     *WorkerMetrics
	shutdown    chan struct{}
	logger      logging.Logger
}

// WorkerMetrics tracks metrics for a single worker
type WorkerMetrics struct {
	TasksProcessed uint64        `json:"tasks_processed"`
	TasksCompleted uint64        `json:"tasks_completed"`
	TasksFailed    uint64        `json:"tasks_failed"`
	AverageLatency time.Duration `json:"average_latency"`
	LastActivity   time.Time     `json:"last_activity"`
	Utilization    float64       `json:"utilization"`
	ErrorRate      float64       `json:"error_rate"`
	mu             sync.RWMutex
}

// PoolMetrics tracks metrics for the entire pool
type PoolMetrics struct {
	TotalTasks          uint64        `json:"total_tasks"`
	CompletedTasks      uint64        `json:"completed_tasks"`
	FailedTasks         uint64        `json:"failed_tasks"`
	QueuedTasks         uint64        `json:"queued_tasks"`
	ActiveTasks         uint64        `json:"active_tasks"`
	AverageThroughput   float64       `json:"average_throughput"`
	AverageLatency      time.Duration `json:"average_latency"`
	PoolUtilization     float64       `json:"pool_utilization"`
	LoadBalancerHits    uint64        `json:"load_balancer_hits"`
	CircuitBreakerTrips uint64        `json:"circuit_breaker_trips"`
	RateLimitExceeded   uint64        `json:"rate_limit_exceeded"`
	LastMetricsUpdate   time.Time     `json:"last_metrics_update"`
	mu                  sync.RWMutex
}

// EvaluatorLoadBalancer balances load across evaluators
type EvaluatorLoadBalancer struct {
	strategy   string
	evaluators []core.Evaluator
	weights    []float64
	lastUsed   map[string]time.Time
	mu         sync.RWMutex
}

// RateLimiter controls rate of task processing
type RateLimiter struct {
	rate     float64
	tokens   float64
	lastTime time.Time
	mu       sync.Mutex
}

// CircuitBreaker prevents cascading failures
type CircuitBreaker struct {
	threshold   float64
	windowSize  time.Duration
	failures    uint64
	requests    uint64
	state       string // "closed", "open", "half-open"
	lastFailure time.Time
	mu          sync.RWMutex
}

// NewEvaluatorPool creates a new evaluator pool
func NewEvaluatorPool(evaluators []core.Evaluator, config *EvaluatorPoolConfig) *EvaluatorPool {
	if config == nil {
		config = DefaultEvaluatorPoolConfig()
	}

	pool := &EvaluatorPool{
		evaluators:  evaluators,
		workQueue:   make(chan *EvaluationTask, config.QueueSize),
		resultQueue: make(chan *EvaluationResult, config.QueueSize),
		config:      config,
		logger:      logging.GetGlobalLogger(),
		metrics:     &PoolMetrics{},
		shutdown:    make(chan struct{}),
		loadBalancer: &EvaluatorLoadBalancer{
			strategy:   "round_robin",
			evaluators: evaluators,
			weights:    make([]float64, len(evaluators)),
			lastUsed:   make(map[string]time.Time),
		},
		rateLimiter: &RateLimiter{
			rate:     config.RateLimit,
			tokens:   config.RateLimit,
			lastTime: time.Now(),
		},
		circuitBreaker: &CircuitBreaker{
			threshold:  config.CircuitBreakerThreshold,
			windowSize: time.Minute,
			state:      "closed",
		},
	}

	// Initialize load balancer weights
	for i := range pool.loadBalancer.weights {
		pool.loadBalancer.weights[i] = 1.0
	}

	// Start workers
	pool.startWorkers()

	// Start metrics collection
	pool.startMetricsCollection()

	return pool
}

// SubmitEvaluation submits an evaluation task
func (ep *EvaluatorPool) SubmitEvaluation(ctx context.Context, evaluator core.Evaluator, input, output, expected string, contextData map[string]interface{}, options ...TaskOption) (*EvaluationResult, error) {
	// Check circuit breaker
	if ep.config.EnableCircuitBreaker && ep.circuitBreaker.IsOpen() {
		return nil, fmt.Errorf("circuit breaker is open")
	}

	// Check rate limiter
	if ep.config.EnableRateLimiting && !ep.rateLimiter.Allow() {
		atomic.AddUint64(&ep.metrics.RateLimitExceeded, 1)
		return nil, fmt.Errorf("rate limit exceeded")
	}

	// Create task
	task := &EvaluationTask{
		ID:             fmt.Sprintf("task_%d", time.Now().UnixNano()),
		Evaluator:      evaluator,
		Input:          input,
		Output:         output,
		ExpectedOutput: expected,
		Context:        contextData,
		Priority:       0,
		CreatedAt:      time.Now(),
		Metadata:       make(map[string]interface{}),
		ResultChan:     make(chan *EvaluationResult, 1),
	}

	// Apply options
	for _, option := range options {
		option(task)
	}

	// Load balance if enabled
	if ep.config.EnableLoadBalancing {
		task.Evaluator = ep.loadBalancer.SelectEvaluator(evaluator)
	}

	// Submit task
	select {
	case ep.workQueue <- task:
		atomic.AddUint64(&ep.metrics.TotalTasks, 1)
		atomic.AddUint64(&ep.metrics.QueuedTasks, 1)
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
		return nil, fmt.Errorf("work queue is full")
	}

	// Wait for result
	select {
	case result := <-task.ResultChan:
		return result, result.Error
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// BatchEvaluate performs batch evaluation
func (ep *EvaluatorPool) BatchEvaluate(ctx context.Context, tasks []*EvaluationTask) ([]*EvaluationResult, error) {
	if !ep.config.EnableBatching {
		return ep.sequentialEvaluate(ctx, tasks)
	}

	results := make([]*EvaluationResult, len(tasks))
	var wg sync.WaitGroup
	var mu sync.Mutex
	errors := make([]error, 0)

	// Process in batches
	batchSize := ep.config.BatchSize
	for i := 0; i < len(tasks); i += batchSize {
		end := i + batchSize
		if end > len(tasks) {
			end = len(tasks)
		}

		batch := tasks[i:end]
		wg.Add(1)

		go func(batchTasks []*EvaluationTask, startIdx int) {
			defer wg.Done()

			for j, task := range batchTasks {
				select {
				case ep.workQueue <- task:
					atomic.AddUint64(&ep.metrics.TotalTasks, 1)
					atomic.AddUint64(&ep.metrics.QueuedTasks, 1)

					// Wait for result
					select {
					case result := <-task.ResultChan:
						mu.Lock()
						results[startIdx+j] = result
						if result.Error != nil {
							errors = append(errors, result.Error)
						}
						mu.Unlock()
					case <-ctx.Done():
						mu.Lock()
						errors = append(errors, ctx.Err())
						mu.Unlock()
						return
					}

				case <-ctx.Done():
					mu.Lock()
					errors = append(errors, ctx.Err())
					mu.Unlock()
					return
				default:
					mu.Lock()
					errors = append(errors, fmt.Errorf("work queue is full"))
					mu.Unlock()
					return
				}
			}
		}(batch, i)
	}

	wg.Wait()

	if len(errors) > 0 {
		return results, fmt.Errorf("batch evaluation completed with %d errors: %v", len(errors), errors[0])
	}

	return results, nil
}

func (ep *EvaluatorPool) sequentialEvaluate(ctx context.Context, tasks []*EvaluationTask) ([]*EvaluationResult, error) {
	results := make([]*EvaluationResult, len(tasks))

	for i, task := range tasks {
		result, err := ep.SubmitEvaluation(ctx, task.Evaluator, task.Input, task.Output, task.ExpectedOutput, task.Context)
		if err != nil {
			return results, fmt.Errorf("sequential evaluation failed at task %d: %w", i, err)
		}
		results[i] = result
	}

	return results, nil
}

func (ep *EvaluatorPool) startWorkers() {
	ep.workers = make([]*EvaluatorWorker, ep.config.WorkerCount)

	for i := 0; i < ep.config.WorkerCount; i++ {
		worker := &EvaluatorWorker{
			id:          i,
			pool:        ep,
			workQueue:   ep.workQueue,
			resultQueue: ep.resultQueue,
			metrics:     &WorkerMetrics{},
			shutdown:    make(chan struct{}),
			logger:      ep.logger.WithField("worker_id", i),
		}

		ep.workers[i] = worker
		ep.wg.Add(1)
		go worker.run()
	}

	// Start result processor
	ep.wg.Add(1)
	go ep.processResults()

	ep.logger.WithField("worker_count", len(ep.workers)).Info("Started evaluator pool workers")
}

func (ew *EvaluatorWorker) run() {
	defer ew.pool.wg.Done()

	for {
		select {
		case <-ew.shutdown:
			return

		case task := <-ew.workQueue:
			ew.processTask(task)

		case <-ew.pool.shutdown:
			return
		}
	}
}

func (ew *EvaluatorWorker) processTask(task *EvaluationTask) {
	startTime := time.Now()
	task.StartedAt = startTime

	atomic.AddUint64(&ew.pool.metrics.QueuedTasks, ^uint64(0)) // Decrement
	atomic.AddUint64(&ew.pool.metrics.ActiveTasks, 1)

	// Update worker metrics
	ew.metrics.mu.Lock()
	ew.metrics.TasksProcessed++
	ew.metrics.LastActivity = startTime
	ew.metrics.mu.Unlock()

	// Process with timeout
	ctx, cancel := context.WithTimeout(context.Background(), ew.pool.config.WorkerTimeout)
	defer cancel()

	result := &EvaluationResult{
		TaskID:      task.ID,
		WorkerID:    ew.id,
		Retries:     task.Retries,
		Metadata:    make(map[string]interface{}),
		CompletedAt: time.Now(),
	}

	// Perform evaluation
	evalResult, err := task.Evaluator.Evaluate(ctx, task.Input, task.Output, task.ExpectedOutput, task.Context)
	if err != nil {
		result.Error = err
		retried := ew.handleTaskError(task, result, err)
		if retried {
			return // Don't send result if task was retried
		}
	} else {
		result.Result = &evalResult
		atomic.AddUint64(&ew.metrics.TasksCompleted, 1)
		atomic.AddUint64(&ew.pool.metrics.CompletedTasks, 1)
	}

	result.Duration = time.Since(startTime)
	atomic.AddUint64(&ew.pool.metrics.ActiveTasks, ^uint64(0)) // Decrement

	// Update latency metrics
	ew.updateLatencyMetrics(result.Duration)

	// Send result
	select {
	case task.ResultChan <- result:
	default:
		ew.logger.Warn("Result channel is full, dropping result")
	}
}

func (ew *EvaluatorWorker) handleTaskError(task *EvaluationTask, result *EvaluationResult, err error) bool {
	atomic.AddUint64(&ew.metrics.TasksFailed, 1)
	atomic.AddUint64(&ew.pool.metrics.FailedTasks, 1)

	// Update circuit breaker
	if ew.pool.config.EnableCircuitBreaker {
		ew.pool.circuitBreaker.RecordFailure()
	}

	// Retry logic
	if ew.pool.config.EnableRetries && task.Retries < ew.pool.config.MaxRetries {
		task.Retries++
		taskID := task.ID
		retries := task.Retries

		// Delay before retry
		time.Sleep(ew.pool.config.RetryDelay)

		select {
		case ew.pool.workQueue <- task:
			ew.logger.WithFields(logging.Fields{
				"task_id": taskID,
				"retries": retries,
				"error":   err,
			}).Debug("Retrying failed task")
			return true // Retry happened
		default:
			ew.logger.WithField("task_id", taskID).Warn("Failed to requeue task for retry")
		}
	}
	return false // No retry happened
}

func (ew *EvaluatorWorker) updateLatencyMetrics(duration time.Duration) {
	ew.metrics.mu.Lock()
	defer ew.metrics.mu.Unlock()

	if ew.metrics.AverageLatency == 0 {
		ew.metrics.AverageLatency = duration
	} else {
		// Exponential moving average
		alpha := 0.1
		ew.metrics.AverageLatency = time.Duration(
			float64(ew.metrics.AverageLatency)*(1-alpha) + float64(duration)*alpha,
		)
	}
}

func (ep *EvaluatorPool) processResults() {
	defer ep.wg.Done()

	// This goroutine could aggregate results, update metrics, etc.
	// For now, it's a placeholder for future result processing logic
	ticker := time.NewTicker(ep.config.MetricsInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ep.shutdown:
			return

		case <-ticker.C:
			ep.updatePoolMetrics()
		}
	}
}

func (ep *EvaluatorPool) updatePoolMetrics() {
	ep.metrics.mu.Lock()
	defer ep.metrics.mu.Unlock()

	// Calculate pool utilization
	activeWorkers := 0.0
	totalLatency := time.Duration(0)

	for _, worker := range ep.workers {
		worker.metrics.mu.RLock()
		if time.Since(worker.metrics.LastActivity) < ep.config.MetricsInterval*2 {
			activeWorkers++
			totalLatency += worker.metrics.AverageLatency
		}
		worker.metrics.mu.RUnlock()
	}

	if len(ep.workers) > 0 {
		ep.metrics.PoolUtilization = activeWorkers / float64(len(ep.workers))
	}

	if activeWorkers > 0 {
		ep.metrics.AverageLatency = time.Duration(float64(totalLatency) / activeWorkers)
	}

	// Calculate throughput
	if ep.metrics.LastMetricsUpdate.IsZero() {
		ep.metrics.LastMetricsUpdate = time.Now()
		return
	}

	elapsed := time.Since(ep.metrics.LastMetricsUpdate).Seconds()
	if elapsed > 0 {
		ep.metrics.AverageThroughput = float64(ep.metrics.CompletedTasks) / elapsed
	}

	ep.metrics.LastMetricsUpdate = time.Now()
}

// TaskOption configures evaluation tasks
type TaskOption func(*EvaluationTask)

// WithPriority sets task priority
func WithPriority(priority int) TaskOption {
	return func(t *EvaluationTask) {
		t.Priority = priority
	}
}

// WithDeadline sets task deadline
func WithDeadline(deadline time.Time) TaskOption {
	return func(t *EvaluationTask) {
		t.Deadline = deadline
	}
}

// WithMetadata adds metadata to task
func WithMetadata(key string, value interface{}) TaskOption {
	return func(t *EvaluationTask) {
		t.Metadata[key] = value
	}
}

// Load balancer methods

func (lb *EvaluatorLoadBalancer) SelectEvaluator(preferred core.Evaluator) core.Evaluator {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	switch lb.strategy {
	case "round_robin":
		return lb.roundRobinSelect()
	case "least_recently_used":
		return lb.leastRecentlyUsedSelect()
	case "weighted":
		return lb.weightedSelect()
	default:
		return preferred
	}
}

func (lb *EvaluatorLoadBalancer) roundRobinSelect() core.Evaluator {
	if len(lb.evaluators) == 0 {
		return nil
	}

	// Simple round-robin (would need to track index in real implementation)
	return lb.evaluators[0]
}

func (lb *EvaluatorLoadBalancer) leastRecentlyUsedSelect() core.Evaluator {
	var selected core.Evaluator
	var oldestTime time.Time = time.Now()

	for _, evaluator := range lb.evaluators {
		if lastUsed, exists := lb.lastUsed[evaluator.Name()]; !exists || lastUsed.Before(oldestTime) {
			selected = evaluator
			oldestTime = lastUsed
		}
	}

	if selected != nil {
		lb.lastUsed[selected.Name()] = time.Now()
	}

	return selected
}

func (lb *EvaluatorLoadBalancer) weightedSelect() core.Evaluator {
	// Simplified weighted selection
	var bestEvaluator core.Evaluator
	var bestWeight float64 = -1

	for i, evaluator := range lb.evaluators {
		if i < len(lb.weights) && lb.weights[i] > bestWeight {
			bestEvaluator = evaluator
			bestWeight = lb.weights[i]
		}
	}

	return bestEvaluator
}

// Rate limiter methods

func (rl *RateLimiter) Allow() bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(rl.lastTime).Seconds()

	// Add tokens based on elapsed time
	rl.tokens += elapsed * rl.rate
	if rl.tokens > rl.rate {
		rl.tokens = rl.rate
	}

	rl.lastTime = now

	if rl.tokens >= 1 {
		rl.tokens--
		return true
	}

	return false
}

// Circuit breaker methods

func (cb *CircuitBreaker) IsOpen() bool {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	if cb.state == "open" {
		// Check if we should transition to half-open
		if time.Since(cb.lastFailure) > cb.windowSize {
			cb.state = "half-open"
		}
	}

	return cb.state == "open"
}

func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failures++
	cb.requests++
	cb.lastFailure = time.Now()

	if cb.failures > 0 && cb.requests > 0 {
		failureRate := float64(cb.failures) / float64(cb.requests)
		if failureRate >= cb.threshold {
			cb.state = "open"
		}
	}
}

func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.requests++

	if cb.state == "half-open" {
		cb.state = "closed"
		cb.failures = 0
		cb.requests = 0
	}
}

// GetMetrics returns pool metrics
func (ep *EvaluatorPool) GetMetrics() *PoolMetrics {
	ep.metrics.mu.RLock()
	defer ep.metrics.mu.RUnlock()

	return &PoolMetrics{
		TotalTasks:          ep.metrics.TotalTasks,
		CompletedTasks:      ep.metrics.CompletedTasks,
		FailedTasks:         ep.metrics.FailedTasks,
		QueuedTasks:         ep.metrics.QueuedTasks,
		ActiveTasks:         ep.metrics.ActiveTasks,
		AverageThroughput:   ep.metrics.AverageThroughput,
		AverageLatency:      ep.metrics.AverageLatency,
		PoolUtilization:     ep.metrics.PoolUtilization,
		LoadBalancerHits:    ep.metrics.LoadBalancerHits,
		CircuitBreakerTrips: ep.metrics.CircuitBreakerTrips,
		RateLimitExceeded:   ep.metrics.RateLimitExceeded,
		LastMetricsUpdate:   ep.metrics.LastMetricsUpdate,
	}
}

// GetWorkerMetrics returns metrics for all workers
func (ep *EvaluatorPool) GetWorkerMetrics() []*WorkerMetrics {
	metrics := make([]*WorkerMetrics, len(ep.workers))

	for i, worker := range ep.workers {
		worker.metrics.mu.RLock()
		metrics[i] = &WorkerMetrics{
			TasksProcessed: worker.metrics.TasksProcessed,
			TasksCompleted: worker.metrics.TasksCompleted,
			TasksFailed:    worker.metrics.TasksFailed,
			AverageLatency: worker.metrics.AverageLatency,
			LastActivity:   worker.metrics.LastActivity,
			Utilization:    worker.metrics.Utilization,
			ErrorRate:      worker.metrics.ErrorRate,
		}
		worker.metrics.mu.RUnlock()
	}

	return metrics
}

func (ep *EvaluatorPool) startMetricsCollection() {
	go func() {
		ticker := time.NewTicker(ep.config.MetricsInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ep.shutdown:
				return
			case <-ticker.C:
				ep.updatePoolMetrics()
			}
		}
	}()
}

// Shutdown gracefully shuts down the evaluator pool
func (ep *EvaluatorPool) Shutdown(ctx context.Context) error {
	ep.logger.Info("Shutting down evaluator pool")

	// Signal shutdown
	close(ep.shutdown)

	// Wait for workers to finish
	done := make(chan struct{})
	go func() {
		ep.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		ep.logger.Info("Evaluator pool shutdown completed")
		return nil
	case <-ctx.Done():
		ep.logger.Warn("Evaluator pool shutdown timed out")
		return ctx.Err()
	}
}
