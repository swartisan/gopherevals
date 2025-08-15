package benchmark

import (
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"runtime/trace"
	"sync"
	"time"

	"github.com/swartisan/gopherevals/pkg/logging"
)

// Profiler provides performance profiling capabilities
type Profiler struct {
	logger         logging.Logger
	outputDir      string
	activeProfiles map[string]*os.File
	mu             sync.RWMutex
	traceFile      *os.File
	tracing        bool
}

// ProfilerConfig configures the profiler
type ProfilerConfig struct {
	OutputDir       string        `json:"output_dir"`
	EnableCPU       bool          `json:"enable_cpu"`
	EnableMemory    bool          `json:"enable_memory"`
	EnableMutex     bool          `json:"enable_mutex"`
	EnableBlock     bool          `json:"enable_block"`
	EnableGoroutine bool          `json:"enable_goroutine"`
	EnableTrace     bool          `json:"enable_trace"`
	ProfileDuration time.Duration `json:"profile_duration"`
	MemoryRate      int           `json:"memory_rate"`
	MutexFraction   int           `json:"mutex_fraction"`
	BlockRate       int           `json:"block_rate"`
}

// DefaultProfilerConfig returns default profiler configuration
func DefaultProfilerConfig() *ProfilerConfig {
	return &ProfilerConfig{
		OutputDir:       "./profiles",
		EnableCPU:       true,
		EnableMemory:    true,
		EnableMutex:     false,
		EnableBlock:     false,
		EnableGoroutine: true,
		EnableTrace:     false,
		ProfileDuration: 30 * time.Second,
		MemoryRate:      1,
		MutexFraction:   1,
		BlockRate:       1,
	}
}

// NewProfiler creates a new profiler
func NewProfiler(config *ProfilerConfig) *Profiler {
	if config == nil {
		config = DefaultProfilerConfig()
	}

	// Ensure output directory exists
	if err := os.MkdirAll(config.OutputDir, 0o755); err != nil {
		config.OutputDir = "./profiles"
		os.MkdirAll(config.OutputDir, 0o755)
	}

	profiler := &Profiler{
		logger:         logging.GetGlobalLogger(),
		outputDir:      config.OutputDir,
		activeProfiles: make(map[string]*os.File),
	}

	// Configure runtime profiling settings
	if config.MemoryRate > 0 {
		runtime.MemProfileRate = config.MemoryRate
	}
	if config.MutexFraction > 0 {
		runtime.SetMutexProfileFraction(config.MutexFraction)
	}
	if config.BlockRate > 0 {
		runtime.SetBlockProfileRate(config.BlockRate)
	}

	return profiler
}

// ProfileSession represents an active profiling session
type ProfileSession struct {
	profiler  *Profiler
	sessionID string
	startTime time.Time
	config    *ProfilerConfig
	cleanup   []func() error
}

// StartSession starts a comprehensive profiling session
func (p *Profiler) StartSession(sessionID string, config *ProfilerConfig) (*ProfileSession, error) {
	if config == nil {
		config = DefaultProfilerConfig()
	}

	session := &ProfileSession{
		profiler:  p,
		sessionID: sessionID,
		startTime: time.Now(),
		config:    config,
		cleanup:   make([]func() error, 0),
	}

	p.logger.WithFields(logging.Fields{
		"session_id": sessionID,
		"output_dir": p.outputDir,
	}).Info("Starting profiling session")

	// Start CPU profiling
	if config.EnableCPU {
		if err := session.startCPUProfile(); err != nil {
			p.logger.WithError(err).Error("Failed to start CPU profiling")
		}
	}

	// Start trace if enabled
	if config.EnableTrace {
		if err := session.startTrace(); err != nil {
			p.logger.WithError(err).Error("Failed to start execution trace")
		}
	}

	// Start memory profiling (continuous)
	if config.EnableMemory {
		session.scheduleMemoryProfile()
	}

	// Start goroutine profiling (continuous)
	if config.EnableGoroutine {
		session.scheduleGoroutineProfile()
	}

	// Start mutex profiling if enabled
	if config.EnableMutex {
		session.scheduleMutexProfile()
	}

	// Start block profiling if enabled
	if config.EnableBlock {
		session.scheduleBlockProfile()
	}

	return session, nil
}

// StopSession stops the profiling session and saves all profiles
func (session *ProfileSession) StopSession() error {
	session.profiler.logger.WithField("session_id", session.sessionID).Info("Stopping profiling session")

	var errors []error

	// Run cleanup functions
	for _, cleanup := range session.cleanup {
		if err := cleanup(); err != nil {
			errors = append(errors, err)
		}
	}

	// Save final profiles
	if session.config.EnableMemory {
		if err := session.saveMemoryProfile(); err != nil {
			errors = append(errors, err)
		}
	}

	if session.config.EnableGoroutine {
		if err := session.saveGoroutineProfile(); err != nil {
			errors = append(errors, err)
		}
	}

	if session.config.EnableMutex {
		if err := session.saveMutexProfile(); err != nil {
			errors = append(errors, err)
		}
	}

	if session.config.EnableBlock {
		if err := session.saveBlockProfile(); err != nil {
			errors = append(errors, err)
		}
	}

	duration := time.Since(session.startTime)
	session.profiler.logger.WithFields(logging.Fields{
		"session_id": session.sessionID,
		"duration":   duration,
		"errors":     len(errors),
	}).Info("Profiling session completed")

	if len(errors) > 0 {
		return fmt.Errorf("profiling session completed with %d errors: %v", len(errors), errors)
	}

	return nil
}

func (session *ProfileSession) startCPUProfile() error {
	filename := fmt.Sprintf("%s/cpu_%s_%d.pprof", session.profiler.outputDir, session.sessionID, session.startTime.Unix())
	f, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create CPU profile file: %w", err)
	}

	if err := pprof.StartCPUProfile(f); err != nil {
		f.Close()
		return fmt.Errorf("failed to start CPU profiling: %w", err)
	}

	session.cleanup = append(session.cleanup, func() error {
		pprof.StopCPUProfile()
		return f.Close()
	})

	session.profiler.logger.WithField("file", filename).Info("CPU profiling started")
	return nil
}

func (session *ProfileSession) startTrace() error {
	filename := fmt.Sprintf("%s/trace_%s_%d.trace", session.profiler.outputDir, session.sessionID, session.startTime.Unix())
	f, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create trace file: %w", err)
	}

	if err := trace.Start(f); err != nil {
		f.Close()
		return fmt.Errorf("failed to start execution trace: %w", err)
	}

	session.cleanup = append(session.cleanup, func() error {
		trace.Stop()
		return f.Close()
	})

	session.profiler.logger.WithField("file", filename).Info("Execution trace started")
	return nil
}

func (session *ProfileSession) scheduleMemoryProfile() {
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				session.saveMemoryProfile()
			case <-time.After(session.config.ProfileDuration):
				return
			}
		}
	}()
}

func (session *ProfileSession) saveMemoryProfile() error {
	runtime.GC() // Force garbage collection before memory profile

	filename := fmt.Sprintf("%s/memory_%s_%d.pprof", session.profiler.outputDir, session.sessionID, time.Now().Unix())
	f, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create memory profile file: %w", err)
	}
	defer f.Close()

	if err := pprof.WriteHeapProfile(f); err != nil {
		return fmt.Errorf("failed to write memory profile: %w", err)
	}

	return nil
}

func (session *ProfileSession) scheduleGoroutineProfile() {
	go func() {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				session.saveGoroutineProfile()
			case <-time.After(session.config.ProfileDuration):
				return
			}
		}
	}()
}

func (session *ProfileSession) saveGoroutineProfile() error {
	filename := fmt.Sprintf("%s/goroutine_%s_%d.pprof", session.profiler.outputDir, session.sessionID, time.Now().Unix())
	f, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create goroutine profile file: %w", err)
	}
	defer f.Close()

	if err := pprof.Lookup("goroutine").WriteTo(f, 0); err != nil {
		return fmt.Errorf("failed to write goroutine profile: %w", err)
	}

	return nil
}

func (session *ProfileSession) scheduleMutexProfile() {
	go func() {
		ticker := time.NewTicker(20 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				session.saveMutexProfile()
			case <-time.After(session.config.ProfileDuration):
				return
			}
		}
	}()
}

func (session *ProfileSession) saveMutexProfile() error {
	filename := fmt.Sprintf("%s/mutex_%s_%d.pprof", session.profiler.outputDir, session.sessionID, time.Now().Unix())
	f, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create mutex profile file: %w", err)
	}
	defer f.Close()

	if err := pprof.Lookup("mutex").WriteTo(f, 0); err != nil {
		return fmt.Errorf("failed to write mutex profile: %w", err)
	}

	return nil
}

func (session *ProfileSession) scheduleBlockProfile() {
	go func() {
		ticker := time.NewTicker(20 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				session.saveBlockProfile()
			case <-time.After(session.config.ProfileDuration):
				return
			}
		}
	}()
}

func (session *ProfileSession) saveBlockProfile() error {
	filename := fmt.Sprintf("%s/block_%s_%d.pprof", session.profiler.outputDir, session.sessionID, time.Now().Unix())
	f, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create block profile file: %w", err)
	}
	defer f.Close()

	if err := pprof.Lookup("block").WriteTo(f, 0); err != nil {
		return fmt.Errorf("failed to write block profile: %w", err)
	}

	return nil
}

// MemorySnapshot captures a point-in-time memory snapshot
type MemorySnapshot struct {
	Timestamp  time.Time              `json:"timestamp"`
	Stats      runtime.MemStats       `json:"stats"`
	Goroutines int                    `json:"goroutines"`
	CGoCalls   int64                  `json:"cgo_calls"`
	Metadata   map[string]interface{} `json:"metadata"`
}

// TakeMemorySnapshot captures current memory state
func (p *Profiler) TakeMemorySnapshot(metadata map[string]interface{}) *MemorySnapshot {
	var memStats runtime.MemStats

	runtime.ReadMemStats(&memStats)

	return &MemorySnapshot{
		Timestamp:  time.Now(),
		Stats:      memStats,
		Goroutines: runtime.NumGoroutine(),
		CGoCalls:   runtime.NumCgoCall(),
		Metadata:   metadata,
	}
}

// PerformanceMonitor continuously monitors performance metrics
type PerformanceMonitor struct {
	profiler     *Profiler
	snapshots    []MemorySnapshot
	ticker       *time.Ticker
	stopChan     chan struct{}
	mu           sync.RWMutex
	interval     time.Duration
	maxSnapshots int
}

// NewPerformanceMonitor creates a new performance monitor
func (p *Profiler) NewPerformanceMonitor(interval time.Duration, maxSnapshots int) *PerformanceMonitor {
	return &PerformanceMonitor{
		profiler:     p,
		snapshots:    make([]MemorySnapshot, 0, maxSnapshots),
		interval:     interval,
		maxSnapshots: maxSnapshots,
		stopChan:     make(chan struct{}),
	}
}

// Start begins performance monitoring
func (pm *PerformanceMonitor) Start() {
	pm.ticker = time.NewTicker(pm.interval)

	go func() {
		for {
			select {
			case <-pm.ticker.C:
				snapshot := pm.profiler.TakeMemorySnapshot(map[string]interface{}{
					"monitor_interval": pm.interval,
				})

				pm.mu.Lock()
				pm.snapshots = append(pm.snapshots, *snapshot)

				// Keep only the latest snapshots
				if len(pm.snapshots) > pm.maxSnapshots {
					pm.snapshots = pm.snapshots[len(pm.snapshots)-pm.maxSnapshots:]
				}
				pm.mu.Unlock()

			case <-pm.stopChan:
				pm.ticker.Stop()
				return
			}
		}
	}()

	pm.profiler.logger.WithFields(logging.Fields{
		"interval":      pm.interval,
		"max_snapshots": pm.maxSnapshots,
	}).Info("Performance monitor started")
}

// Stop stops performance monitoring
func (pm *PerformanceMonitor) Stop() {
	close(pm.stopChan)
	pm.profiler.logger.Info("Performance monitor stopped")
}

// GetSnapshots returns all captured snapshots
func (pm *PerformanceMonitor) GetSnapshots() []MemorySnapshot {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	snapshots := make([]MemorySnapshot, len(pm.snapshots))
	copy(snapshots, pm.snapshots)
	return snapshots
}

// GetMemoryTrend returns memory usage trend analysis
func (pm *PerformanceMonitor) GetMemoryTrend() MemoryTrendAnalysis {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	if len(pm.snapshots) < 2 {
		return MemoryTrendAnalysis{
			Status: "insufficient_data",
		}
	}

	first := pm.snapshots[0]
	last := pm.snapshots[len(pm.snapshots)-1]

	allocDiff := int64(last.Stats.Alloc) - int64(first.Stats.Alloc)
	sysDiff := int64(last.Stats.Sys) - int64(first.Stats.Sys)
	gcDiff := int64(last.Stats.NumGC) - int64(first.Stats.NumGC)
	goroutineDiff := last.Goroutines - first.Goroutines

	duration := last.Timestamp.Sub(first.Timestamp)

	trend := "stable"
	if allocDiff > 1024*1024 { // Growing by > 1MB
		trend = "growing"
	} else if allocDiff < -1024*1024 { // Shrinking by > 1MB
		trend = "shrinking"
	}

	return MemoryTrendAnalysis{
		Status:          trend,
		Duration:        duration,
		AllocChange:     allocDiff,
		SysChange:       sysDiff,
		GCCountChange:   gcDiff,
		GoroutineChange: goroutineDiff,
		AllocRate:       float64(allocDiff) / duration.Seconds(),
		GCRate:          float64(gcDiff) / duration.Seconds(),
		SnapshotCount:   len(pm.snapshots),
		Recommendations: pm.generateRecommendations(trend, allocDiff, gcDiff, goroutineDiff),
	}
}

// MemoryTrendAnalysis provides trend analysis of memory usage
type MemoryTrendAnalysis struct {
	Status          string        `json:"status"`
	Duration        time.Duration `json:"duration"`
	AllocChange     int64         `json:"alloc_change"`
	SysChange       int64         `json:"sys_change"`
	GCCountChange   int64         `json:"gc_count_change"`
	GoroutineChange int           `json:"goroutine_change"`
	AllocRate       float64       `json:"alloc_rate_bytes_per_sec"`
	GCRate          float64       `json:"gc_rate_per_sec"`
	SnapshotCount   int           `json:"snapshot_count"`
	Recommendations []string      `json:"recommendations"`
}

func (pm *PerformanceMonitor) generateRecommendations(trend string, allocDiff, gcDiff int64, goroutineDiff int) []string {
	recommendations := make([]string, 0)

	if trend == "growing" {
		recommendations = append(recommendations, "Memory usage is growing - check for memory leaks")
		if allocDiff > 10*1024*1024 { // > 10MB
			recommendations = append(recommendations, "Consider implementing memory pools or reducing allocation frequency")
		}
	}

	if gcDiff > 100 {
		recommendations = append(recommendations, "High GC activity detected - optimize memory allocation patterns")
	}

	if goroutineDiff > 100 {
		recommendations = append(recommendations, "Goroutine count increasing significantly - check for goroutine leaks")
	} else if goroutineDiff < -50 {
		recommendations = append(recommendations, "Goroutine count decreasing - verify proper resource cleanup")
	}

	if len(recommendations) == 0 {
		recommendations = append(recommendations, "Performance metrics are within normal ranges")
	}

	return recommendations
}
