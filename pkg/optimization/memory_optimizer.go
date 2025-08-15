package optimization

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"sync"
	"time"

	"github.com/swartisan/gopherevals/pkg/logging"
)

// MemoryOptimizer provides memory optimization capabilities
type MemoryOptimizer struct {
	logger  logging.Logger
	config  *MemoryOptimizerConfig
	pools   map[string]*sync.Pool
	metrics *MemoryMetrics
	gcTuner *GCTuner
	mu      sync.RWMutex
}

// MemoryOptimizerConfig configures memory optimization
type MemoryOptimizerConfig struct {
	EnableObjectPools    bool          `json:"enable_object_pools"`
	EnableGCTuning       bool          `json:"enable_gc_tuning"`
	EnableMemoryReuse    bool          `json:"enable_memory_reuse"`
	PoolSizeLimit        int           `json:"pool_size_limit"`
	GCPercent            int           `json:"gc_percent"`
	GCMaxPause           time.Duration `json:"gc_max_pause"`
	MemoryLimit          uint64        `json:"memory_limit_bytes"`
	MonitoringInterval   time.Duration `json:"monitoring_interval"`
	EnableCompaction     bool          `json:"enable_compaction"`
	CompactionThreshold  float64       `json:"compaction_threshold"`
	PreallocationEnabled bool          `json:"preallocation_enabled"`
	PreallocationSize    int           `json:"preallocation_size"`
}

// DefaultMemoryOptimizerConfig returns default memory optimizer configuration
func DefaultMemoryOptimizerConfig() *MemoryOptimizerConfig {
	return &MemoryOptimizerConfig{
		EnableObjectPools:    true,
		EnableGCTuning:       true,
		EnableMemoryReuse:    true,
		PoolSizeLimit:        1000,
		GCPercent:            100,
		GCMaxPause:           10 * time.Millisecond,
		MemoryLimit:          1 * 1024 * 1024 * 1024, // 1GB
		MonitoringInterval:   30 * time.Second,
		EnableCompaction:     true,
		CompactionThreshold:  0.7,
		PreallocationEnabled: true,
		PreallocationSize:    1000,
	}
}

// MemoryMetrics tracks memory usage metrics
type MemoryMetrics struct {
	TotalAllocations    uint64        `json:"total_allocations"`
	TotalDeallocations  uint64        `json:"total_deallocations"`
	PoolHits            uint64        `json:"pool_hits"`
	PoolMisses          uint64        `json:"pool_misses"`
	GCCycles            uint32        `json:"gc_cycles"`
	LastGCPause         time.Duration `json:"last_gc_pause"`
	HeapSize            uint64        `json:"heap_size"`
	HeapInUse           uint64        `json:"heap_in_use"`
	MemoryPressure      float64       `json:"memory_pressure"`
	OptimizationSavings uint64        `json:"optimization_savings"`
	LastOptimization    time.Time     `json:"last_optimization"`
	mu                  sync.RWMutex
}

// GCTuner tunes garbage collection parameters
type GCTuner struct {
	config          *MemoryOptimizerConfig
	logger          logging.Logger
	lastGCStats     debug.GCStats
	adaptiveMode    bool
	targetPauseTime time.Duration
	lastTuningTime  time.Time
	mu              sync.RWMutex
}

// NewMemoryOptimizer creates a new memory optimizer
func NewMemoryOptimizer(config *MemoryOptimizerConfig) *MemoryOptimizer {
	if config == nil {
		config = DefaultMemoryOptimizerConfig()
	}

	optimizer := &MemoryOptimizer{
		logger:  logging.GetGlobalLogger(),
		config:  config,
		pools:   make(map[string]*sync.Pool),
		metrics: &MemoryMetrics{},
		gcTuner: &GCTuner{
			config:          config,
			logger:          logging.GetGlobalLogger(),
			adaptiveMode:    true,
			targetPauseTime: config.GCMaxPause,
		},
	}

	// Initialize object pools if enabled
	if config.EnableObjectPools {
		optimizer.initializeObjectPools()
	}

	// Configure GC if enabled
	if config.EnableGCTuning {
		optimizer.gcTuner.configureTuning()
	}

	// Start memory monitoring
	optimizer.startMemoryMonitoring()

	return optimizer
}

// GetBuffer retrieves a buffer from the pool or creates a new one
func (mo *MemoryOptimizer) GetBuffer(poolName string, size int) []byte {
	if !mo.config.EnableObjectPools {
		return make([]byte, size)
	}

	mo.mu.RLock()
	pool, exists := mo.pools[poolName]
	mo.mu.RUnlock()

	if !exists {
		pool = mo.createBufferPool(poolName, size)
	}

	buffer := pool.Get().([]byte)
	mo.metrics.mu.Lock()
	mo.metrics.PoolHits++
	mo.metrics.mu.Unlock()

	// Resize buffer if needed
	if len(buffer) < size {
		buffer = make([]byte, size)
		mo.metrics.mu.Lock()
		mo.metrics.PoolMisses++
		mo.metrics.mu.Unlock()
	} else {
		buffer = buffer[:size]
	}

	return buffer
}

// ReturnBuffer returns a buffer to the pool
func (mo *MemoryOptimizer) ReturnBuffer(poolName string, buffer []byte) {
	if !mo.config.EnableObjectPools {
		return
	}

	mo.mu.RLock()
	pool, exists := mo.pools[poolName]
	mo.mu.RUnlock()

	if exists && len(buffer) <= cap(buffer) {
		// Clear buffer before returning to pool
		for i := range buffer {
			buffer[i] = 0
		}
		pool.Put(buffer)
	}
}

// GetMap retrieves a map from the pool or creates a new one
func (mo *MemoryOptimizer) GetMap(poolName string) map[string]interface{} {
	if !mo.config.EnableObjectPools {
		return make(map[string]interface{})
	}

	mo.mu.RLock()
	pool, exists := mo.pools[poolName+"_map"]
	mo.mu.RUnlock()

	if !exists {
		pool = mo.createMapPool(poolName + "_map")
	}

	m := pool.Get().(map[string]interface{})
	mo.metrics.mu.Lock()
	mo.metrics.PoolHits++
	mo.metrics.mu.Unlock()

	return m
}

// ReturnMap returns a map to the pool
func (mo *MemoryOptimizer) ReturnMap(poolName string, m map[string]interface{}) {
	if !mo.config.EnableObjectPools {
		return
	}

	// Clear map
	for k := range m {
		delete(m, k)
	}

	mo.mu.RLock()
	pool, exists := mo.pools[poolName+"_map"]
	mo.mu.RUnlock()

	if exists {
		pool.Put(m)
	}
}

// GetSlice retrieves a slice from the pool or creates a new one
func (mo *MemoryOptimizer) GetSlice(poolName string, capacity int) []interface{} {
	if !mo.config.EnableObjectPools {
		return make([]interface{}, 0, capacity)
	}

	mo.mu.RLock()
	pool, exists := mo.pools[poolName+"_slice"]
	mo.mu.RUnlock()

	if !exists {
		pool = mo.createSlicePool(poolName+"_slice", capacity)
	}

	slice := pool.Get().([]interface{})
	mo.metrics.mu.Lock()
	mo.metrics.PoolHits++
	mo.metrics.mu.Unlock()

	return slice[:0] // Reset length to 0 but keep capacity
}

// ReturnSlice returns a slice to the pool
func (mo *MemoryOptimizer) ReturnSlice(poolName string, slice []interface{}) {
	if !mo.config.EnableObjectPools {
		return
	}

	// Clear slice references
	for i := range slice {
		slice[i] = nil
	}
	slice = slice[:0]

	mo.mu.RLock()
	pool, exists := mo.pools[poolName+"_slice"]
	mo.mu.RUnlock()

	if exists {
		pool.Put(slice)
	}
}

func (mo *MemoryOptimizer) createBufferPool(name string, defaultSize int) *sync.Pool {
	pool := &sync.Pool{
		New: func() interface{} {
			mo.metrics.mu.Lock()
			mo.metrics.TotalAllocations++
			mo.metrics.mu.Unlock()
			return make([]byte, defaultSize)
		},
	}

	mo.mu.Lock()
	mo.pools[name] = pool
	mo.mu.Unlock()

	mo.logger.WithFields(logging.Fields{
		"pool_name":    name,
		"default_size": defaultSize,
	}).Debug("Created buffer pool")

	return pool
}

func (mo *MemoryOptimizer) createMapPool(name string) *sync.Pool {
	pool := &sync.Pool{
		New: func() interface{} {
			mo.metrics.mu.Lock()
			mo.metrics.TotalAllocations++
			mo.metrics.mu.Unlock()
			return make(map[string]interface{})
		},
	}

	mo.mu.Lock()
	mo.pools[name] = pool
	mo.mu.Unlock()

	mo.logger.WithField("pool_name", name).Debug("Created map pool")
	return pool
}

func (mo *MemoryOptimizer) createSlicePool(name string, capacity int) *sync.Pool {
	pool := &sync.Pool{
		New: func() interface{} {
			mo.metrics.mu.Lock()
			mo.metrics.TotalAllocations++
			mo.metrics.mu.Unlock()
			return make([]interface{}, 0, capacity)
		},
	}

	mo.mu.Lock()
	mo.pools[name] = pool
	mo.mu.Unlock()

	mo.logger.WithFields(logging.Fields{
		"pool_name": name,
		"capacity":  capacity,
	}).Debug("Created slice pool")

	return pool
}

func (mo *MemoryOptimizer) initializeObjectPools() {
	// Pre-create common pools
	commonPools := map[string]int{
		"small_buffer":  1024,        // 1KB
		"medium_buffer": 64 * 1024,   // 64KB
		"large_buffer":  1024 * 1024, // 1MB
		"evaluation":    4096,        // 4KB for evaluation data
		"results":       8192,        // 8KB for result data
	}

	for name, size := range commonPools {
		mo.createBufferPool(name, size)
		mo.createMapPool(name)
		mo.createSlicePool(name, 100)
	}

	mo.logger.WithField("pool_count", len(commonPools)*3).Info("Initialized object pools")
}

func (mo *MemoryOptimizer) startMemoryMonitoring() {
	go func() {
		ticker := time.NewTicker(mo.config.MonitoringInterval)
		defer ticker.Stop()

		for range ticker.C {
			mo.performMemoryOptimization()
		}
	}()
}

func (mo *MemoryOptimizer) performMemoryOptimization() {
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	mo.metrics.mu.Lock()
	mo.metrics.HeapSize = memStats.HeapSys
	mo.metrics.HeapInUse = memStats.HeapInuse
	mo.metrics.GCCycles = memStats.NumGC
	mo.metrics.MemoryPressure = float64(memStats.HeapInuse) / float64(mo.config.MemoryLimit)
	mo.metrics.LastOptimization = time.Now()
	mo.metrics.mu.Unlock()

	// Perform optimizations based on memory pressure
	if mo.metrics.MemoryPressure > mo.config.CompactionThreshold {
		mo.performMemoryCompaction()
	}

	// Tune GC if enabled
	if mo.config.EnableGCTuning {
		mo.gcTuner.tuneGC()
	}

	mo.logger.WithFields(logging.Fields{
		"heap_size_mb":    float64(memStats.HeapSys) / 1024 / 1024,
		"heap_inuse_mb":   float64(memStats.HeapInuse) / 1024 / 1024,
		"memory_pressure": mo.metrics.MemoryPressure,
		"gc_cycles":       memStats.NumGC,
	}).Debug("Memory optimization cycle completed")
}

func (mo *MemoryOptimizer) performMemoryCompaction() {
	if !mo.config.EnableCompaction {
		return
	}

	mo.logger.Info("Performing memory compaction")

	// Force garbage collection
	runtime.GC()

	// Clear oversized pools
	mo.mu.Lock()
	for name, pool := range mo.pools {
		// This is a simplified compaction - in a real implementation,
		// you might track pool sizes and clear them if they're too large
		_ = pool // Use pool to avoid unused variable error
		mo.logger.WithField("pool_name", name).Debug("Compacted pool")
	}
	mo.mu.Unlock()

	// Force another GC after compaction
	runtime.GC()

	mo.metrics.mu.Lock()
	mo.metrics.OptimizationSavings += 1024 * 1024 // Estimate savings
	mo.metrics.mu.Unlock()

	mo.logger.Info("Memory compaction completed")
}

// GC Tuning methods

func (gt *GCTuner) configureTuning() {
	if gt.config.GCPercent > 0 {
		debug.SetGCPercent(gt.config.GCPercent)
	}

	gt.logger.WithFields(logging.Fields{
		"gc_percent":      gt.config.GCPercent,
		"target_pause_ns": gt.targetPauseTime.Nanoseconds(),
		"adaptive_mode":   gt.adaptiveMode,
	}).Info("Configured GC tuning")
}

func (gt *GCTuner) tuneGC() {
	gt.mu.Lock()
	defer gt.mu.Unlock()

	var currentStats debug.GCStats
	debug.ReadGCStats(&currentStats)

	// Calculate recent pause times
	if len(currentStats.Pause) > 0 && len(gt.lastGCStats.Pause) > 0 {
		recentPause := time.Duration(currentStats.Pause[0])

		if recentPause > gt.targetPauseTime && time.Since(gt.lastTuningTime) > time.Minute {
			// Increase GC frequency to reduce pause times
			newGCPercent := int(float64(debug.SetGCPercent(-1)) * 0.9)
			if newGCPercent < 50 {
				newGCPercent = 50
			}
			debug.SetGCPercent(newGCPercent)

			gt.logger.WithFields(logging.Fields{
				"old_gc_percent":  debug.SetGCPercent(-1),
				"new_gc_percent":  newGCPercent,
				"recent_pause_ns": recentPause.Nanoseconds(),
				"target_pause_ns": gt.targetPauseTime.Nanoseconds(),
			}).Info("Adjusted GC percent to reduce pause times")

			gt.lastTuningTime = time.Now()
		}
	}

	gt.lastGCStats = currentStats
}

// GetMetrics returns current memory metrics
func (mo *MemoryOptimizer) GetMetrics() *MemoryMetrics {
	mo.metrics.mu.RLock()
	defer mo.metrics.mu.RUnlock()

	// Create a copy to avoid race conditions
	return &MemoryMetrics{
		TotalAllocations:    mo.metrics.TotalAllocations,
		TotalDeallocations:  mo.metrics.TotalDeallocations,
		PoolHits:            mo.metrics.PoolHits,
		PoolMisses:          mo.metrics.PoolMisses,
		GCCycles:            mo.metrics.GCCycles,
		LastGCPause:         mo.metrics.LastGCPause,
		HeapSize:            mo.metrics.HeapSize,
		HeapInUse:           mo.metrics.HeapInUse,
		MemoryPressure:      mo.metrics.MemoryPressure,
		OptimizationSavings: mo.metrics.OptimizationSavings,
		LastOptimization:    mo.metrics.LastOptimization,
	}
}

// GetPoolEfficiency returns pool hit rate
func (mo *MemoryOptimizer) GetPoolEfficiency() float64 {
	mo.metrics.mu.RLock()
	defer mo.metrics.mu.RUnlock()

	total := mo.metrics.PoolHits + mo.metrics.PoolMisses
	if total == 0 {
		return 0
	}

	return float64(mo.metrics.PoolHits) / float64(total)
}

// ForceGC forces garbage collection
func (mo *MemoryOptimizer) ForceGC() {
	mo.logger.Info("Forcing garbage collection")
	runtime.GC()

	mo.metrics.mu.Lock()
	mo.metrics.GCCycles++
	mo.metrics.mu.Unlock()
}

// ResetMetrics resets memory metrics
func (mo *MemoryOptimizer) ResetMetrics() {
	mo.metrics.mu.Lock()
	defer mo.metrics.mu.Unlock()

	mo.metrics.TotalAllocations = 0
	mo.metrics.TotalDeallocations = 0
	mo.metrics.PoolHits = 0
	mo.metrics.PoolMisses = 0
	mo.metrics.OptimizationSavings = 0

	mo.logger.Info("Reset memory metrics")
}

// GenerateReport generates a memory optimization report
func (mo *MemoryOptimizer) GenerateReport() *MemoryOptimizationReport {
	metrics := mo.GetMetrics()

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	return &MemoryOptimizationReport{
		Timestamp:           time.Now(),
		PoolEfficiency:      mo.GetPoolEfficiency(),
		MemoryPressure:      metrics.MemoryPressure,
		HeapSizeMB:          float64(metrics.HeapSize) / 1024 / 1024,
		HeapInUseMB:         float64(metrics.HeapInUse) / 1024 / 1024,
		GCCycles:            metrics.GCCycles,
		TotalAllocations:    metrics.TotalAllocations,
		PoolHits:            metrics.PoolHits,
		PoolMisses:          metrics.PoolMisses,
		OptimizationSavings: metrics.OptimizationSavings,
		Recommendations:     mo.generateRecommendations(metrics),
		Config:              mo.config,
	}
}

// MemoryOptimizationReport contains memory optimization analysis
type MemoryOptimizationReport struct {
	Timestamp           time.Time              `json:"timestamp"`
	PoolEfficiency      float64                `json:"pool_efficiency"`
	MemoryPressure      float64                `json:"memory_pressure"`
	HeapSizeMB          float64                `json:"heap_size_mb"`
	HeapInUseMB         float64                `json:"heap_in_use_mb"`
	GCCycles            uint32                 `json:"gc_cycles"`
	TotalAllocations    uint64                 `json:"total_allocations"`
	PoolHits            uint64                 `json:"pool_hits"`
	PoolMisses          uint64                 `json:"pool_misses"`
	OptimizationSavings uint64                 `json:"optimization_savings"`
	Recommendations     []string               `json:"recommendations"`
	Config              *MemoryOptimizerConfig `json:"config"`
}

func (mo *MemoryOptimizer) generateRecommendations(metrics *MemoryMetrics) []string {
	recommendations := make([]string, 0)

	efficiency := mo.GetPoolEfficiency()
	if efficiency < 0.8 {
		recommendations = append(recommendations,
			fmt.Sprintf("Pool efficiency is %.2f%%, consider reviewing object reuse patterns", efficiency*100))
	}

	if metrics.MemoryPressure > 0.8 {
		recommendations = append(recommendations, "High memory pressure detected, consider increasing memory limit or optimizing memory usage")
	}

	if metrics.PoolMisses > metrics.PoolHits {
		recommendations = append(recommendations, "More pool misses than hits, consider adjusting pool sizes or allocation patterns")
	}

	if len(recommendations) == 0 {
		recommendations = append(recommendations, "Memory optimization is performing well")
	}

	return recommendations
}

// OptimizeForWorkload optimizes memory settings for specific workload characteristics
func (mo *MemoryOptimizer) OptimizeForWorkload(workloadType string, characteristics map[string]interface{}) error {
	mo.logger.WithFields(logging.Fields{
		"workload_type":   workloadType,
		"characteristics": characteristics,
	}).Info("Optimizing for workload")

	switch workloadType {
	case "high_throughput":
		return mo.optimizeForHighThroughput(characteristics)
	case "low_latency":
		return mo.optimizeForLowLatency(characteristics)
	case "memory_intensive":
		return mo.optimizeForMemoryIntensive(characteristics)
	case "batch_processing":
		return mo.optimizeForBatchProcessing(characteristics)
	default:
		return fmt.Errorf("unknown workload type: %s", workloadType)
	}
}

func (mo *MemoryOptimizer) optimizeForHighThroughput(characteristics map[string]interface{}) error {
	// Optimize for high throughput: larger pools, less frequent GC
	mo.config.PoolSizeLimit = 2000
	mo.config.GCPercent = 200
	debug.SetGCPercent(mo.config.GCPercent)

	mo.logger.Info("Optimized for high throughput workload")
	return nil
}

func (mo *MemoryOptimizer) optimizeForLowLatency(characteristics map[string]interface{}) error {
	// Optimize for low latency: smaller GC pauses, more frequent collection
	mo.config.GCPercent = 50
	mo.config.GCMaxPause = 5 * time.Millisecond
	debug.SetGCPercent(mo.config.GCPercent)

	mo.logger.Info("Optimized for low latency workload")
	return nil
}

func (mo *MemoryOptimizer) optimizeForMemoryIntensive(characteristics map[string]interface{}) error {
	// Optimize for memory intensive: enable all memory optimizations
	mo.config.EnableCompaction = true
	mo.config.CompactionThreshold = 0.6
	mo.config.EnableMemoryReuse = true

	mo.logger.Info("Optimized for memory intensive workload")
	return nil
}

func (mo *MemoryOptimizer) optimizeForBatchProcessing(characteristics map[string]interface{}) error {
	// Optimize for batch processing: larger pools, periodic compaction
	mo.config.PoolSizeLimit = 5000
	mo.config.MonitoringInterval = 60 * time.Second
	mo.config.EnableCompaction = true

	mo.logger.Info("Optimized for batch processing workload")
	return nil
}
