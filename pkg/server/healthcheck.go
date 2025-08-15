package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/swartisan/gopherevals/pkg/logging"
)

// HealthStatus represents the health status of a component
type HealthStatus string

const (
	HealthStatusHealthy   HealthStatus = "healthy"
	HealthStatusUnhealthy HealthStatus = "unhealthy"
	HealthStatusDegraded  HealthStatus = "degraded"
	HealthStatusUnknown   HealthStatus = "unknown"
)

// HealthCheckResult represents the result of a health check
type HealthCheckResult struct {
	Name      string                 `json:"name"`
	Status    HealthStatus           `json:"status"`
	Message   string                 `json:"message,omitempty"`
	Error     string                 `json:"error,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	Duration  time.Duration          `json:"duration"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// HealthChecker interface for health check implementations
type HealthChecker interface {
	Name() string
	Check(ctx context.Context) *HealthCheckResult
}

// HealthCheckManager manages multiple health checkers
type HealthCheckManager struct {
	checkers map[string]HealthChecker
	logger   logging.Logger
	mu       sync.RWMutex
}

// NewHealthCheckManager creates a new health check manager
func NewHealthCheckManager(logger logging.Logger) *HealthCheckManager {
	return &HealthCheckManager{
		checkers: make(map[string]HealthChecker),
		logger:   logger,
	}
}

// Register registers a health checker
func (hm *HealthCheckManager) Register(checker HealthChecker) {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	hm.checkers[checker.Name()] = checker
	hm.logger.WithField("checker", checker.Name()).Info("Registered health checker")
}

// Unregister unregisters a health checker
func (hm *HealthCheckManager) Unregister(name string) {
	hm.mu.Lock()
	defer hm.mu.Unlock()

	delete(hm.checkers, name)
	hm.logger.WithField("checker", name).Info("Unregistered health checker")
}

// Check performs all registered health checks
func (hm *HealthCheckManager) Check(ctx context.Context) map[string]*HealthCheckResult {
	hm.mu.RLock()
	checkers := make(map[string]HealthChecker, len(hm.checkers))
	for name, checker := range hm.checkers {
		checkers[name] = checker
	}
	hm.mu.RUnlock()

	results := make(map[string]*HealthCheckResult, len(checkers))
	var wg sync.WaitGroup
	var mu sync.Mutex

	// Run all health checks concurrently
	for name, checker := range checkers {
		wg.Add(1)
		go func(n string, c HealthChecker) {
			defer wg.Done()

			result := c.Check(ctx)

			mu.Lock()
			results[n] = result
			mu.Unlock()
		}(name, checker)
	}

	wg.Wait()
	return results
}

// CheckSingle performs a single health check by name
func (hm *HealthCheckManager) CheckSingle(ctx context.Context, name string) *HealthCheckResult {
	hm.mu.RLock()
	checker, exists := hm.checkers[name]
	hm.mu.RUnlock()

	if !exists {
		return &HealthCheckResult{
			Name:      name,
			Status:    HealthStatusUnknown,
			Message:   "Health checker not found",
			Timestamp: time.Now(),
		}
	}

	return checker.Check(ctx)
}

// GetOverallHealth returns the overall health status
func (hm *HealthCheckManager) GetOverallHealth(ctx context.Context) *OverallHealthResult {
	results := hm.Check(ctx)

	overall := &OverallHealthResult{
		Status:    HealthStatusHealthy,
		Timestamp: time.Now(),
		Checks:    results,
		Summary:   make(map[HealthStatus]int),
	}

	// Calculate overall status and summary
	for _, result := range results {
		overall.Summary[result.Status]++

		// Overall status is the worst status of all checks
		switch result.Status {
		case HealthStatusUnhealthy:
			overall.Status = HealthStatusUnhealthy
		case HealthStatusDegraded:
			if overall.Status != HealthStatusUnhealthy {
				overall.Status = HealthStatusDegraded
			}
		case HealthStatusUnknown:
			if overall.Status == HealthStatusHealthy {
				overall.Status = HealthStatusUnknown
			}
		}
	}

	return overall
}

// OverallHealthResult represents the overall health of the system
type OverallHealthResult struct {
	Status    HealthStatus                  `json:"status"`
	Timestamp time.Time                     `json:"timestamp"`
	Checks    map[string]*HealthCheckResult `json:"checks"`
	Summary   map[HealthStatus]int          `json:"summary"`
}

// Built-in health checkers

// PingHealthChecker performs a simple ping check
type PingHealthChecker struct {
	name string
}

// NewPingHealthChecker creates a new ping health checker
func NewPingHealthChecker(name string) *PingHealthChecker {
	return &PingHealthChecker{name: name}
}

func (p *PingHealthChecker) Name() string {
	return p.name
}

func (p *PingHealthChecker) Check(ctx context.Context) *HealthCheckResult {
	start := time.Now()

	// Simple ping - always healthy unless context is cancelled
	select {
	case <-ctx.Done():
		return &HealthCheckResult{
			Name:      p.name,
			Status:    HealthStatusUnhealthy,
			Message:   "Context cancelled",
			Error:     ctx.Err().Error(),
			Timestamp: time.Now(),
			Duration:  time.Since(start),
		}
	default:
		return &HealthCheckResult{
			Name:      p.name,
			Status:    HealthStatusHealthy,
			Message:   "Ping successful",
			Timestamp: time.Now(),
			Duration:  time.Since(start),
		}
	}
}

// HTTPHealthChecker performs HTTP endpoint health checks
type HTTPHealthChecker struct {
	name    string
	url     string
	timeout time.Duration
	client  *http.Client
}

// NewHTTPHealthChecker creates a new HTTP health checker
func NewHTTPHealthChecker(name, url string, timeout time.Duration) *HTTPHealthChecker {
	return &HTTPHealthChecker{
		name:    name,
		url:     url,
		timeout: timeout,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

func (h *HTTPHealthChecker) Name() string {
	return h.name
}

func (h *HTTPHealthChecker) Check(ctx context.Context) *HealthCheckResult {
	start := time.Now()

	req, err := http.NewRequestWithContext(ctx, "GET", h.url, nil)
	if err != nil {
		return &HealthCheckResult{
			Name:      h.name,
			Status:    HealthStatusUnhealthy,
			Message:   "Failed to create HTTP request",
			Error:     err.Error(),
			Timestamp: time.Now(),
			Duration:  time.Since(start),
		}
	}

	resp, err := h.client.Do(req)
	if err != nil {
		return &HealthCheckResult{
			Name:      h.name,
			Status:    HealthStatusUnhealthy,
			Message:   "HTTP request failed",
			Error:     err.Error(),
			Timestamp: time.Now(),
			Duration:  time.Since(start),
		}
	}
	defer resp.Body.Close()

	status := HealthStatusHealthy
	message := "HTTP endpoint responsive"

	if resp.StatusCode >= 500 {
		status = HealthStatusUnhealthy
		message = fmt.Sprintf("HTTP %d error", resp.StatusCode)
	} else if resp.StatusCode >= 400 {
		status = HealthStatusDegraded
		message = fmt.Sprintf("HTTP %d client error", resp.StatusCode)
	}

	return &HealthCheckResult{
		Name:      h.name,
		Status:    status,
		Message:   message,
		Timestamp: time.Now(),
		Duration:  time.Since(start),
		Metadata: map[string]interface{}{
			"status_code": resp.StatusCode,
			"url":         h.url,
		},
	}
}

// DatabaseHealthChecker performs database connectivity checks
type DatabaseHealthChecker struct {
	name    string
	checkFn func(ctx context.Context) error
}

// NewDatabaseHealthChecker creates a new database health checker
func NewDatabaseHealthChecker(name string, checkFn func(ctx context.Context) error) *DatabaseHealthChecker {
	return &DatabaseHealthChecker{
		name:    name,
		checkFn: checkFn,
	}
}

func (d *DatabaseHealthChecker) Name() string {
	return d.name
}

func (d *DatabaseHealthChecker) Check(ctx context.Context) *HealthCheckResult {
	start := time.Now()

	if d.checkFn == nil {
		return &HealthCheckResult{
			Name:      d.name,
			Status:    HealthStatusUnknown,
			Message:   "No check function provided",
			Timestamp: time.Now(),
			Duration:  time.Since(start),
		}
	}

	if err := d.checkFn(ctx); err != nil {
		return &HealthCheckResult{
			Name:      d.name,
			Status:    HealthStatusUnhealthy,
			Message:   "Database check failed",
			Error:     err.Error(),
			Timestamp: time.Now(),
			Duration:  time.Since(start),
		}
	}

	return &HealthCheckResult{
		Name:      d.name,
		Status:    HealthStatusHealthy,
		Message:   "Database connection healthy",
		Timestamp: time.Now(),
		Duration:  time.Since(start),
	}
}

// ResourceHealthChecker checks system resource usage
type ResourceHealthChecker struct {
	name            string
	memoryThreshold float64 // percentage (0-100)
	diskThreshold   float64 // percentage (0-100)
	getMemoryUsage  func() float64
	getDiskUsage    func() float64
}

// NewResourceHealthChecker creates a new resource health checker
func NewResourceHealthChecker(name string, memoryThreshold, diskThreshold float64) *ResourceHealthChecker {
	return &ResourceHealthChecker{
		name:            name,
		memoryThreshold: memoryThreshold,
		diskThreshold:   diskThreshold,
		getMemoryUsage:  getMemoryUsagePercent,
		getDiskUsage:    getDiskUsagePercent,
	}
}

func (r *ResourceHealthChecker) Name() string {
	return r.name
}

func (r *ResourceHealthChecker) Check(ctx context.Context) *HealthCheckResult {
	start := time.Now()

	memUsage := r.getMemoryUsage()
	diskUsage := r.getDiskUsage()

	status := HealthStatusHealthy
	message := "Resource usage normal"

	metadata := map[string]interface{}{
		"memory_usage_percent": memUsage,
		"disk_usage_percent":   diskUsage,
		"memory_threshold":     r.memoryThreshold,
		"disk_threshold":       r.diskThreshold,
	}

	if memUsage > r.memoryThreshold || diskUsage > r.diskThreshold {
		if memUsage > 95 || diskUsage > 95 {
			status = HealthStatusUnhealthy
			message = "Critical resource usage"
		} else {
			status = HealthStatusDegraded
			message = "High resource usage"
		}
	}

	return &HealthCheckResult{
		Name:      r.name,
		Status:    status,
		Message:   message,
		Timestamp: time.Now(),
		Duration:  time.Since(start),
		Metadata:  metadata,
	}
}

// Placeholder functions for resource monitoring
// In a real implementation, these would use system APIs
func getMemoryUsagePercent() float64 {
	// Placeholder - return a mock value
	return 25.0
}

func getDiskUsagePercent() float64 {
	// Placeholder - return a mock value
	return 45.0
}

// ServiceHealthChecker checks if a service is running and healthy
type ServiceHealthChecker struct {
	name    string
	service Service
}

// NewServiceHealthChecker creates a new service health checker
func NewServiceHealthChecker(name string, service Service) *ServiceHealthChecker {
	return &ServiceHealthChecker{
		name:    name,
		service: service,
	}
}

func (s *ServiceHealthChecker) Name() string {
	return s.name
}

func (s *ServiceHealthChecker) Check(ctx context.Context) *HealthCheckResult {
	start := time.Now()

	if err := s.service.HealthCheck(ctx); err != nil {
		return &HealthCheckResult{
			Name:      s.name,
			Status:    HealthStatusUnhealthy,
			Message:   "Service health check failed",
			Error:     err.Error(),
			Timestamp: time.Now(),
			Duration:  time.Since(start),
		}
	}

	return &HealthCheckResult{
		Name:      s.name,
		Status:    HealthStatusHealthy,
		Message:   "Service is healthy",
		Timestamp: time.Now(),
		Duration:  time.Since(start),
	}
}

// HealthCheckHandler provides HTTP handlers for health checks
type HealthCheckHandler struct {
	manager *HealthCheckManager
	logger  logging.Logger
}

// NewHealthCheckHandler creates a new health check handler
func NewHealthCheckHandler(manager *HealthCheckManager, logger logging.Logger) *HealthCheckHandler {
	return &HealthCheckHandler{
		manager: manager,
		logger:  logger,
	}
}

// HandleHealth handles the main health check endpoint
func (h *HealthCheckHandler) HandleHealth(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	overall := h.manager.GetOverallHealth(ctx)

	w.Header().Set("Content-Type", "application/json")

	// Set appropriate HTTP status code
	switch overall.Status {
	case HealthStatusHealthy:
		w.WriteHeader(http.StatusOK)
	case HealthStatusDegraded:
		w.WriteHeader(http.StatusOK) // Still OK, but degraded
	case HealthStatusUnhealthy, HealthStatusUnknown:
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	if err := json.NewEncoder(w).Encode(overall); err != nil {
		h.logger.WithError(err).Error("Failed to encode health check response")
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// HandleLiveness handles Kubernetes liveness probe
func (h *HealthCheckHandler) HandleLiveness(w http.ResponseWriter, r *http.Request) {
	// Liveness probe - just check if the application is running
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "alive",
		"timestamp": time.Now(),
	})
}

// HandleReadiness handles Kubernetes readiness probe
func (h *HealthCheckHandler) HandleReadiness(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	overall := h.manager.GetOverallHealth(ctx)

	w.Header().Set("Content-Type", "application/json")

	// Ready only if all checks are healthy or degraded
	if overall.Status == HealthStatusHealthy || overall.Status == HealthStatusDegraded {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":    "ready",
			"timestamp": time.Now(),
		})
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":    "not_ready",
			"timestamp": time.Now(),
			"reason":    overall.Status,
		})
	}
}

// HandleSingleCheck handles single health check endpoint
func (h *HealthCheckHandler) HandleSingleCheck(w http.ResponseWriter, r *http.Request) {
	checkName := r.URL.Query().Get("check")
	if checkName == "" {
		http.Error(w, "Missing 'check' parameter", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	result := h.manager.CheckSingle(ctx, checkName)

	w.Header().Set("Content-Type", "application/json")

	switch result.Status {
	case HealthStatusHealthy:
		w.WriteHeader(http.StatusOK)
	case HealthStatusDegraded:
		w.WriteHeader(http.StatusOK)
	case HealthStatusUnhealthy, HealthStatusUnknown:
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	json.NewEncoder(w).Encode(result)
}
