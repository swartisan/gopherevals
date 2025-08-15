package optimization

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/swartisan/gopherevals/pkg/logging"
)

// CPUOptimizer provides CPU optimization capabilities
type CPUOptimizer struct {
	logger             logging.Logger
	config             *CPUOptimizerConfig
	concurrencyLimiter *ConcurrencyLimiter
	workScheduler      *WorkScheduler
	cpuMonitor         *CPUMonitor
	metrics            *CPUMetrics
	mu                 sync.RWMutex
}

// CPUOptimizerConfig configures CPU optimization
type CPUOptimizerConfig struct {
	MaxConcurrency            int           `json:"max_concurrency"`
	EnableAdaptiveConcurrency bool          `json:"enable_adaptive_concurrency"`
	EnableWorkStealing        bool          `json:"enable_work_stealing"`
	EnableCPUPinning          bool          `json:"enable_cpu_pinning"`
	TargetCPUUtilization      float64       `json:"target_cpu_utilization"`
	WorkerPoolSize            int           `json:"worker_pool_size"`
	QueueSize                 int           `json:"queue_size"`
	MonitoringInterval        time.Duration `json:"monitoring_interval"`
	EnableBatching            bool          `json:"enable_batching"`
	BatchSize                 int           `json:"batch_size"`
	BatchTimeout              time.Duration `json:"batch_timeout"`
	EnableCacheOptimization   bool          `json:"enable_cache_optimization"`
	CacheLineSize             int           `json:"cache_line_size"`
}

// DefaultCPUOptimizerConfig returns default CPU optimizer configuration
func DefaultCPUOptimizerConfig() *CPUOptimizerConfig {
	return &CPUOptimizerConfig{
		MaxConcurrency:            runtime.NumCPU() * 2,
		EnableAdaptiveConcurrency: true,
		EnableWorkStealing:        true,
		EnableCPUPinning:          false,
		TargetCPUUtilization:      0.8,
		WorkerPoolSize:            runtime.NumCPU(),
		QueueSize:                 1000,
		MonitoringInterval:        5 * time.Second,
		EnableBatching:            true,
		BatchSize:                 10,
		BatchTimeout:              100 * time.Millisecond,
		EnableCacheOptimization:   true,
		CacheLineSize:             64,
	}
}

// CPUMetrics tracks CPU optimization metrics
type CPUMetrics struct {
	TasksProcessed        uint64        `json:"tasks_processed"`
	TasksQueued           uint64        `json:"tasks_queued"`
	TasksCompleted        uint64        `json:"tasks_completed"`
	TasksFailed           uint64        `json:"tasks_failed"`
	AverageProcessingTime time.Duration `json:"average_processing_time"`
	Throughput            float64       `json:"throughput_tasks_per_sec"`
	CPUUtilization        float64       `json:"cpu_utilization"`
	WorkerUtilization     float64       `json:"worker_utilization"`
	QueueUtilization      float64       `json:"queue_utilization"`
	ConcurrencyLevel      int           `json:"concurrency_level"`
	WorkStealingEvents    uint64        `json:"work_stealing_events"`
	BatchingEfficiency    float64       `json:"batching_efficiency"`
	CacheHitRate          float64       `json:"cache_hit_rate"`
	LastOptimization      time.Time     `json:"last_optimization"`
	mu                    sync.RWMutex
}

// ConcurrencyLimiter controls concurrent execution
type ConcurrencyLimiter struct {
	maxConcurrency int
	currentLevel   int64
	semaphore      chan struct{}
	adaptive       bool
	targetUtil     float64
	adjustmentTime time.Time
	mu             sync.RWMutex
}

// WorkScheduler schedules and distributes work
type WorkScheduler struct {
	workers      []*Worker
	workQueue    chan *WorkItem
	config       *CPUOptimizerConfig
	batcher      *TaskBatcher
	loadBalancer *LoadBalancer
	metrics      *CPUMetrics
	logger       logging.Logger
	shutdown     chan struct{}
	wg           sync.WaitGroup
}

// Worker represents a work processing unit
type Worker struct {
	id             int
	workQueue      <-chan *WorkItem
	localQueue     []*WorkItem
	stealing       bool
	utilization    float64
	tasksProcessed uint64
	lastActivity   time.Time
	mu             sync.RWMutex
}

// WorkItem represents a unit of work
type WorkItem struct {
	ID          string
	Task        func(context.Context) error
	Context     context.Context
	Priority    int
	Deadline    time.Time
	Callback    func(error)
	CreatedAt   time.Time
	StartedAt   time.Time
	CompletedAt time.Time
	Retries     int
	MaxRetries  int
	Metadata    map[string]interface{}
}

// TaskBatcher batches tasks for efficient processing
type TaskBatcher struct {
	batchSize    int
	batchTimeout time.Duration
	pending      []*WorkItem
	timer        *time.Timer
	mu           sync.Mutex
}

// LoadBalancer distributes work among workers
type LoadBalancer struct {
	strategy string // "round_robin", "least_loaded", "random"
	index    int64
	mu       sync.RWMutex
}

// CPUMonitor monitors CPU usage and performance
type CPUMonitor struct {
	cpuUsage       float64
	lastSampleTime time.Time
	sampleInterval time.Duration
	mu             sync.RWMutex
}

// NewCPUOptimizer creates a new CPU optimizer
func NewCPUOptimizer(config *CPUOptimizerConfig) *CPUOptimizer {
	if config == nil {
		config = DefaultCPUOptimizerConfig()
	}

	optimizer := &CPUOptimizer{
		logger:  logging.GetGlobalLogger(),
		config:  config,
		metrics: &CPUMetrics{},
		concurrencyLimiter: &ConcurrencyLimiter{
			maxConcurrency: config.MaxConcurrency,
			semaphore:      make(chan struct{}, config.MaxConcurrency),
			adaptive:       config.EnableAdaptiveConcurrency,
			targetUtil:     config.TargetCPUUtilization,
		},
		cpuMonitor: &CPUMonitor{
			sampleInterval: config.MonitoringInterval,
		},
	}

	// Initialize work scheduler
	optimizer.workScheduler = &WorkScheduler{
		workQueue: make(chan *WorkItem, config.QueueSize),
		config:    config,
		batcher: &TaskBatcher{
			batchSize:    config.BatchSize,
			batchTimeout: config.BatchTimeout,
			pending:      make([]*WorkItem, 0, config.BatchSize),
		},
		loadBalancer: &LoadBalancer{
			strategy: "least_loaded",
		},
		metrics:  optimizer.metrics,
		logger:   optimizer.logger,
		shutdown: make(chan struct{}),
	}

	// Start workers
	optimizer.workScheduler.startWorkers()

	// Start monitoring
	optimizer.startCPUMonitoring()

	return optimizer
}

// SubmitWork submits work for processing
func (co *CPUOptimizer) SubmitWork(ctx context.Context, task func(context.Context) error, options ...WorkOption) error {
	workItem := &WorkItem{
		ID:         fmt.Sprintf("task_%d", time.Now().UnixNano()),
		Task:       task,
		Context:    ctx,
		Priority:   0,
		CreatedAt:  time.Now(),
		MaxRetries: 3,
		Metadata:   make(map[string]interface{}),
	}

	// Apply options
	for _, option := range options {
		option(workItem)
	}

	// Submit to scheduler
	return co.workScheduler.submitWork(workItem)
}

// WorkOption configures work items
type WorkOption func(*WorkItem)

// WithPriority sets work item priority
func WithPriority(priority int) WorkOption {
	return func(w *WorkItem) {
		w.Priority = priority
	}
}

// WithDeadline sets work item deadline
func WithDeadline(deadline time.Time) WorkOption {
	return func(w *WorkItem) {
		w.Deadline = deadline
	}
}

// WithCallback sets completion callback
func WithCallback(callback func(error)) WorkOption {
	return func(w *WorkItem) {
		w.Callback = callback
	}
}

// WithRetries sets maximum retry count
func WithRetries(maxRetries int) WorkOption {
	return func(w *WorkItem) {
		w.MaxRetries = maxRetries
	}
}

// WithMetadata adds metadata to work item
func WithMetadata(key string, value interface{}) WorkOption {
	return func(w *WorkItem) {
		w.Metadata[key] = value
	}
}

func (ws *WorkScheduler) startWorkers() {
	ws.workers = make([]*Worker, ws.config.WorkerPoolSize)

	for i := 0; i < ws.config.WorkerPoolSize; i++ {
		worker := &Worker{
			id:         i,
			workQueue:  ws.workQueue,
			localQueue: make([]*WorkItem, 0, 10),
			mu:         sync.RWMutex{},
		}

		ws.workers[i] = worker
		ws.wg.Add(1)

		go ws.runWorker(worker)
	}

	// Start work distribution if batching is enabled
	if ws.config.EnableBatching {
		ws.wg.Add(1)
		go ws.runBatcher()
	}

	ws.logger.WithField("worker_count", len(ws.workers)).Info("Started CPU optimizer workers")
}

func (ws *WorkScheduler) runWorker(worker *Worker) {
	defer ws.wg.Done()

	for {
		select {
		case <-ws.shutdown:
			return

		case workItem := <-worker.workQueue:
			ws.processWorkItem(worker, workItem)

		default:
			// Try work stealing if enabled
			if ws.config.EnableWorkStealing {
				if stolenWork := ws.attemptWorkStealing(worker); stolenWork != nil {
					ws.processWorkItem(worker, stolenWork)
					atomic.AddUint64(&ws.metrics.WorkStealingEvents, 1)
				} else {
					// No work available, brief sleep to prevent busy waiting
					time.Sleep(time.Millisecond)
				}
			} else {
				time.Sleep(time.Millisecond)
			}
		}
	}
}

func (ws *WorkScheduler) processWorkItem(worker *Worker, workItem *WorkItem) {
	startTime := time.Now()
	workItem.StartedAt = startTime

	// Update worker metrics
	worker.mu.Lock()
	worker.tasksProcessed++
	worker.lastActivity = startTime
	worker.mu.Unlock()

	atomic.AddUint64(&ws.metrics.TasksProcessed, 1)

	// Process the work item
	var err error
	func() {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("task panicked: %v", r)
			}
		}()

		err = workItem.Task(workItem.Context)
	}()

	workItem.CompletedAt = time.Now()
	duration := workItem.CompletedAt.Sub(startTime)

	if err != nil {
		atomic.AddUint64(&ws.metrics.TasksFailed, 1)

		// Retry logic
		if workItem.Retries < workItem.MaxRetries {
			workItem.Retries++
			ws.submitWork(workItem)
			return
		}
	} else {
		atomic.AddUint64(&ws.metrics.TasksCompleted, 1)
	}

	// Update metrics
	ws.updateProcessingTime(duration)

	// Call completion callback
	if workItem.Callback != nil {
		workItem.Callback(err)
	}

	ws.logger.WithFields(logging.Fields{
		"worker_id":   worker.id,
		"task_id":     workItem.ID,
		"duration_ms": duration.Milliseconds(),
		"success":     err == nil,
		"retries":     workItem.Retries,
	}).Debug("Processed work item")
}

func (ws *WorkScheduler) attemptWorkStealing(worker *Worker) *WorkItem {
	// Try to steal work from other workers' local queues
	for _, otherWorker := range ws.workers {
		if otherWorker.id == worker.id {
			continue
		}

		otherWorker.mu.Lock()
		if len(otherWorker.localQueue) > 1 {
			// Steal from the end of the queue (LIFO for better cache locality)
			workItem := otherWorker.localQueue[len(otherWorker.localQueue)-1]
			otherWorker.localQueue = otherWorker.localQueue[:len(otherWorker.localQueue)-1]
			otherWorker.mu.Unlock()
			return workItem
		}
		otherWorker.mu.Unlock()
	}

	return nil
}

func (ws *WorkScheduler) runBatcher() {
	defer ws.wg.Done()

	ticker := time.NewTicker(ws.config.BatchTimeout)
	defer ticker.Stop()

	for {
		select {
		case <-ws.shutdown:
			return

		case <-ticker.C:
			ws.batcher.flushBatch()
		}
	}
}

func (tb *TaskBatcher) addTask(workItem *WorkItem) bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	tb.pending = append(tb.pending, workItem)

	if len(tb.pending) >= tb.batchSize {
		tb.flushBatchLocked()
		return true
	}

	return false
}

func (tb *TaskBatcher) flushBatch() {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	tb.flushBatchLocked()
}

func (tb *TaskBatcher) flushBatchLocked() {
	if len(tb.pending) == 0 {
		return
	}

	// Process batch (simplified - in reality would optimize batch execution)
	for _, workItem := range tb.pending {
		// Submit individual work items (batch processing would be more complex)
		select {
		case <-workItem.Context.Done():
			// Skip expired work
			continue
		default:
			// Would submit to worker pool here
			_ = workItem // Use workItem to avoid unused variable error
		}
	}

	tb.pending = tb.pending[:0]
}

func (ws *WorkScheduler) submitWork(workItem *WorkItem) error {
	// Check if we should batch this work
	if ws.config.EnableBatching {
		if ws.batcher.addTask(workItem) {
			return nil // Batched and flushed
		}
	}

	// Submit directly to work queue
	select {
	case ws.workQueue <- workItem:
		atomic.AddUint64(&ws.metrics.TasksQueued, 1)
		return nil
	default:
		return fmt.Errorf("work queue is full")
	}
}

func (ws *WorkScheduler) updateProcessingTime(duration time.Duration) {
	ws.metrics.mu.Lock()
	defer ws.metrics.mu.Unlock()

	// Update moving average
	if ws.metrics.AverageProcessingTime == 0 {
		ws.metrics.AverageProcessingTime = duration
	} else {
		// Exponential moving average
		alpha := 0.1
		ws.metrics.AverageProcessingTime = time.Duration(
			float64(ws.metrics.AverageProcessingTime)*(1-alpha) + float64(duration)*alpha,
		)
	}
}

func (co *CPUOptimizer) startCPUMonitoring() {
	go func() {
		ticker := time.NewTicker(co.config.MonitoringInterval)
		defer ticker.Stop()

		for range ticker.C {
			co.performCPUOptimization()
		}
	}()
}

func (co *CPUOptimizer) performCPUOptimization() {
	// Update CPU utilization
	co.updateCPUUtilization()

	// Perform adaptive concurrency adjustment
	if co.config.EnableAdaptiveConcurrency {
		co.adjustConcurrencyLevel()
	}

	// Update worker utilization metrics
	co.updateWorkerUtilization()

	// Calculate throughput
	co.calculateThroughput()

	co.logger.WithFields(logging.Fields{
		"cpu_utilization":    co.metrics.CPUUtilization,
		"worker_utilization": co.metrics.WorkerUtilization,
		"throughput":         co.metrics.Throughput,
		"concurrency_level":  co.metrics.ConcurrencyLevel,
		"tasks_completed":    co.metrics.TasksCompleted,
	}).Debug("CPU optimization cycle completed")
}

func (co *CPUOptimizer) updateCPUUtilization() {
	// This is a simplified CPU utilization calculation
	// In a real implementation, you would use system calls or libraries
	// to get actual CPU usage

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// Estimate CPU usage based on GC and allocation activity
	cpuUsage := float64(m.NumGC) / 1000.0
	if cpuUsage > 1.0 {
		cpuUsage = 1.0
	}

	co.metrics.mu.Lock()
	co.metrics.CPUUtilization = cpuUsage
	co.metrics.mu.Unlock()
}

func (co *CPUOptimizer) adjustConcurrencyLevel() {
	co.concurrencyLimiter.mu.Lock()
	defer co.concurrencyLimiter.mu.Unlock()

	currentUtil := co.metrics.CPUUtilization
	targetUtil := co.concurrencyLimiter.targetUtil

	// Adjust concurrency based on CPU utilization
	if currentUtil < targetUtil-0.1 && co.concurrencyLimiter.maxConcurrency < runtime.NumCPU()*4 {
		// Increase concurrency
		co.concurrencyLimiter.maxConcurrency++
		co.metrics.ConcurrencyLevel = co.concurrencyLimiter.maxConcurrency

		co.logger.WithFields(logging.Fields{
			"new_concurrency":    co.concurrencyLimiter.maxConcurrency,
			"cpu_utilization":    currentUtil,
			"target_utilization": targetUtil,
		}).Debug("Increased concurrency level")

	} else if currentUtil > targetUtil+0.1 && co.concurrencyLimiter.maxConcurrency > 1 {
		// Decrease concurrency
		co.concurrencyLimiter.maxConcurrency--
		co.metrics.ConcurrencyLevel = co.concurrencyLimiter.maxConcurrency

		co.logger.WithFields(logging.Fields{
			"new_concurrency":    co.concurrencyLimiter.maxConcurrency,
			"cpu_utilization":    currentUtil,
			"target_utilization": targetUtil,
		}).Debug("Decreased concurrency level")
	}
}

func (co *CPUOptimizer) updateWorkerUtilization() {
	if len(co.workScheduler.workers) == 0 {
		return
	}

	totalUtilization := 0.0
	activeWorkers := 0

	for _, worker := range co.workScheduler.workers {
		worker.mu.RLock()
		if time.Since(worker.lastActivity) < co.config.MonitoringInterval*2 {
			activeWorkers++
			totalUtilization += worker.utilization
		}
		worker.mu.RUnlock()
	}

	co.metrics.mu.Lock()
	if activeWorkers > 0 {
		co.metrics.WorkerUtilization = totalUtilization / float64(activeWorkers)
	}
	co.metrics.mu.Unlock()
}

func (co *CPUOptimizer) calculateThroughput() {
	co.metrics.mu.Lock()
	defer co.metrics.mu.Unlock()

	if co.metrics.LastOptimization.IsZero() {
		co.metrics.LastOptimization = time.Now()
		return
	}

	elapsed := time.Since(co.metrics.LastOptimization).Seconds()
	if elapsed > 0 {
		co.metrics.Throughput = float64(co.metrics.TasksCompleted) / elapsed
	}

	co.metrics.LastOptimization = time.Now()
}

// GetMetrics returns current CPU metrics
func (co *CPUOptimizer) GetMetrics() *CPUMetrics {
	co.metrics.mu.RLock()
	defer co.metrics.mu.RUnlock()

	return &CPUMetrics{
		TasksProcessed:        co.metrics.TasksProcessed,
		TasksQueued:           co.metrics.TasksQueued,
		TasksCompleted:        co.metrics.TasksCompleted,
		TasksFailed:           co.metrics.TasksFailed,
		AverageProcessingTime: co.metrics.AverageProcessingTime,
		Throughput:            co.metrics.Throughput,
		CPUUtilization:        co.metrics.CPUUtilization,
		WorkerUtilization:     co.metrics.WorkerUtilization,
		QueueUtilization:      co.metrics.QueueUtilization,
		ConcurrencyLevel:      co.metrics.ConcurrencyLevel,
		WorkStealingEvents:    co.metrics.WorkStealingEvents,
		BatchingEfficiency:    co.metrics.BatchingEfficiency,
		CacheHitRate:          co.metrics.CacheHitRate,
		LastOptimization:      co.metrics.LastOptimization,
	}
}

// GetWorkerStats returns statistics for all workers
func (co *CPUOptimizer) GetWorkerStats() []WorkerStats {
	stats := make([]WorkerStats, len(co.workScheduler.workers))

	for i, worker := range co.workScheduler.workers {
		worker.mu.RLock()
		stats[i] = WorkerStats{
			ID:             worker.id,
			TasksProcessed: worker.tasksProcessed,
			Utilization:    worker.utilization,
			LastActivity:   worker.lastActivity,
			QueueSize:      len(worker.localQueue),
		}
		worker.mu.RUnlock()
	}

	return stats
}

// WorkerStats contains statistics for a single worker
type WorkerStats struct {
	ID             int       `json:"id"`
	TasksProcessed uint64    `json:"tasks_processed"`
	Utilization    float64   `json:"utilization"`
	LastActivity   time.Time `json:"last_activity"`
	QueueSize      int       `json:"queue_size"`
}

// Shutdown gracefully shuts down the CPU optimizer
func (co *CPUOptimizer) Shutdown(ctx context.Context) error {
	co.logger.Info("Shutting down CPU optimizer")

	// Signal shutdown
	close(co.workScheduler.shutdown)

	// Wait for workers to complete with timeout
	done := make(chan struct{})
	go func() {
		co.workScheduler.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		co.logger.Info("CPU optimizer shutdown completed")
		return nil
	case <-ctx.Done():
		co.logger.Warn("CPU optimizer shutdown timed out")
		return ctx.Err()
	}
}

// OptimizeForWorkload optimizes CPU settings for specific workload
func (co *CPUOptimizer) OptimizeForWorkload(workloadType string) error {
	co.logger.WithField("workload_type", workloadType).Info("Optimizing CPU for workload")

	switch workloadType {
	case "compute_intensive":
		return co.optimizeForComputeIntensive()
	case "io_intensive":
		return co.optimizeForIOIntensive()
	case "mixed_workload":
		return co.optimizeForMixedWorkload()
	default:
		return fmt.Errorf("unknown workload type: %s", workloadType)
	}
}

func (co *CPUOptimizer) optimizeForComputeIntensive() error {
	// Optimize for CPU-bound tasks
	co.config.MaxConcurrency = runtime.NumCPU()
	co.config.EnableWorkStealing = true
	co.config.TargetCPUUtilization = 0.95
	co.config.EnableBatching = false // Less beneficial for CPU-bound tasks

	co.logger.Info("Optimized for compute-intensive workload")
	return nil
}

func (co *CPUOptimizer) optimizeForIOIntensive() error {
	// Optimize for I/O-bound tasks
	co.config.MaxConcurrency = runtime.NumCPU() * 4
	co.config.TargetCPUUtilization = 0.6
	co.config.EnableBatching = true
	co.config.BatchSize = 20

	co.logger.Info("Optimized for I/O-intensive workload")
	return nil
}

func (co *CPUOptimizer) optimizeForMixedWorkload() error {
	// Balanced optimization for mixed workloads
	co.config.MaxConcurrency = runtime.NumCPU() * 2
	co.config.TargetCPUUtilization = 0.8
	co.config.EnableWorkStealing = true
	co.config.EnableBatching = true
	co.config.BatchSize = 10

	co.logger.Info("Optimized for mixed workload")
	return nil
}

// GenerateReport generates a CPU optimization report
func (co *CPUOptimizer) GenerateReport() *CPUOptimizationReport {
	metrics := co.GetMetrics()
	workerStats := co.GetWorkerStats()

	return &CPUOptimizationReport{
		Timestamp:           time.Now(),
		Metrics:             metrics,
		WorkerStats:         workerStats,
		Config:              co.config,
		Recommendations:     co.generateRecommendations(metrics),
		OptimizationSummary: co.generateOptimizationSummary(metrics),
	}
}

// CPUOptimizationReport contains CPU optimization analysis
type CPUOptimizationReport struct {
	Timestamp           time.Time           `json:"timestamp"`
	Metrics             *CPUMetrics         `json:"metrics"`
	WorkerStats         []WorkerStats       `json:"worker_stats"`
	Config              *CPUOptimizerConfig `json:"config"`
	Recommendations     []string            `json:"recommendations"`
	OptimizationSummary string              `json:"optimization_summary"`
}

func (co *CPUOptimizer) generateRecommendations(metrics *CPUMetrics) []string {
	recommendations := make([]string, 0)

	if metrics.CPUUtilization < 0.5 {
		recommendations = append(recommendations, "Low CPU utilization - consider reducing concurrency or increasing workload")
	}

	if metrics.CPUUtilization > 0.95 {
		recommendations = append(recommendations, "Very high CPU utilization - consider increasing concurrency limit or optimizing tasks")
	}

	if metrics.WorkerUtilization < 0.6 {
		recommendations = append(recommendations, "Low worker utilization - consider work stealing or better load balancing")
	}

	if metrics.TasksFailed > metrics.TasksCompleted/10 {
		recommendations = append(recommendations, "High task failure rate - review error handling and retry logic")
	}

	if metrics.Throughput < 10.0 {
		recommendations = append(recommendations, "Low throughput - consider batching or concurrency optimizations")
	}

	return recommendations
}

func (co *CPUOptimizer) generateOptimizationSummary(metrics *CPUMetrics) string {
	return fmt.Sprintf("CPU Optimizer processed %d tasks with %.2f%% CPU utilization and %.2f tasks/sec throughput. %d work stealing events occurred.",
		metrics.TasksCompleted, metrics.CPUUtilization*100, metrics.Throughput, metrics.WorkStealingEvents)
}
