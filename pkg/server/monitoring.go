package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/swartisan/gopherevals/pkg/logging"
	"github.com/swartisan/gopherevals/pkg/monitoring"
)

// MonitoringServer provides HTTP endpoints for monitoring
type MonitoringServer struct {
	logger  logging.Logger
	metrics *monitoring.MetricsProvider
	health  *monitoring.HealthMonitor
	alerts  *monitoring.AlertManager
	addr    string
	server  *http.Server
}

// NewMonitoringServer creates a new monitoring server
func NewMonitoringServer(addr string, logger logging.Logger, metrics *monitoring.MetricsProvider) *MonitoringServer {
	health := monitoring.NewHealthMonitor()
	alerts := monitoring.NewAlertManager(logger)

	// Add default health checks
	health.AddChecker(monitoring.NewMemoryHealthChecker(1024 * 1024 * 1024))        // 1GB threshold
	health.AddChecker(monitoring.NewDiskSpaceHealthChecker("/tmp", 1024*1024*1024)) // 1GB threshold

	// Add default alert rules
	alerts.AddRule(monitoring.ErrorRateRule(0.05))   // 5% error rate
	alerts.AddRule(monitoring.LatencyRule(2000))     // 2 second latency
	alerts.AddRule(monitoring.MemoryUsageRule(80))   // 80% memory usage
	alerts.AddRule(monitoring.TokenUsageRule(10000)) // 10k tokens/minute

	// Add log alert handler
	alerts.AddHandler(monitoring.NewLogAlertHandler(logger))

	return &MonitoringServer{
		logger:  logger,
		metrics: metrics,
		health:  health,
		alerts:  alerts,
		addr:    addr,
	}
}

// Start starts the monitoring server
func (ms *MonitoringServer) Start(ctx context.Context) error {
	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("/health", ms.handleHealth)
	mux.HandleFunc("/health/live", ms.handleLiveness)
	mux.HandleFunc("/health/ready", ms.handleReadiness)

	// Metrics endpoints
	mux.HandleFunc("/metrics", ms.handleMetrics)
	mux.HandleFunc("/metrics/prometheus", ms.handlePrometheusMetrics)

	// Alert endpoints
	mux.HandleFunc("/alerts", ms.handleAlerts)
	mux.HandleFunc("/alerts/active", ms.handleActiveAlerts)
	mux.HandleFunc("/alerts/silence", ms.handleSilenceAlert)

	// Status endpoints
	mux.HandleFunc("/status", ms.handleStatus)
	mux.HandleFunc("/version", ms.handleVersion)

	ms.server = &http.Server{
		Addr:         ms.addr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start alert manager
	if err := ms.alerts.Start(ctx); err != nil {
		return fmt.Errorf("failed to start alert manager: %w", err)
	}

	ms.logger.WithField("addr", ms.addr).Info("Starting monitoring server")

	go func() {
		if err := ms.server.ListenAndServe(); err != http.ErrServerClosed {
			ms.logger.WithError(err).Error("Monitoring server failed")
		}
	}()

	return nil
}

// Stop stops the monitoring server
func (ms *MonitoringServer) Stop(ctx context.Context) error {
	ms.alerts.Stop()

	if ms.server != nil {
		ms.logger.Info("Stopping monitoring server")
		return ms.server.Shutdown(ctx)
	}

	return nil
}

// Health check handlers

func (ms *MonitoringServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	health := ms.health.Check(ctx)

	w.Header().Set("Content-Type", "application/json")
	if health.Status != "healthy" {
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	json.NewEncoder(w).Encode(health)
}

func (ms *MonitoringServer) handleLiveness(w http.ResponseWriter, r *http.Request) {
	// Simple liveness check - server is running
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "alive",
		"timestamp": time.Now(),
	})
}

func (ms *MonitoringServer) handleReadiness(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	health := ms.health.Check(ctx)

	w.Header().Set("Content-Type", "application/json")
	if health.Status != "healthy" {
		w.WriteHeader(http.StatusServiceUnavailable)
	} else {
		w.WriteHeader(http.StatusOK)
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "ready",
		"healthy":   health.Status == "healthy",
		"timestamp": time.Now(),
		"checks":    health.Details,
	})
}

// Metrics handlers

func (ms *MonitoringServer) handleMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// Return basic metrics summary
	json.NewEncoder(w).Encode(map[string]interface{}{
		"timestamp":    time.Now(),
		"service":      "gopherevals",
		"version":      "v1.0.0",
		"environment":  "production",
		"metrics_info": "Use /metrics/prometheus for Prometheus format",
	})
}

func (ms *MonitoringServer) handlePrometheusMetrics(w http.ResponseWriter, r *http.Request) {
	// Placeholder for Prometheus metrics
	// In a full implementation, this would integrate with the Prometheus client
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	fmt.Fprintf(w, "# HELP gopherevals_info Service information\n")
	fmt.Fprintf(w, "# TYPE gopherevals_info gauge\n")
	fmt.Fprintf(w, "gopherevals_info{service=\"gopherevals\",version=\"v1.0.0\"} 1\n")

	fmt.Fprintf(w, "# HELP gopherevals_uptime_seconds Service uptime in seconds\n")
	fmt.Fprintf(w, "# TYPE gopherevals_uptime_seconds counter\n")
	fmt.Fprintf(w, "gopherevals_uptime_seconds %d\n", time.Now().Unix())
}

// Alert handlers

func (ms *MonitoringServer) handleAlerts(w http.ResponseWriter, r *http.Request) {
	alerts := ms.alerts.GetAllAlerts()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"alerts": alerts,
		"count":  len(alerts),
	})
}

func (ms *MonitoringServer) handleActiveAlerts(w http.ResponseWriter, r *http.Request) {
	alerts := ms.alerts.GetActiveAlerts()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"active_alerts": alerts,
		"count":         len(alerts),
	})
}

func (ms *MonitoringServer) handleSilenceAlert(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		AlertID  string `json:"alert_id"`
		Duration string `json:"duration"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	duration, err := time.ParseDuration(req.Duration)
	if err != nil {
		http.Error(w, "Invalid duration format", http.StatusBadRequest)
		return
	}

	if err := ms.alerts.SilenceAlert(req.AlertID, duration); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":  "Alert silenced successfully",
		"alert_id": req.AlertID,
		"duration": req.Duration,
	})
}

// Status handlers

func (ms *MonitoringServer) handleStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	health := ms.health.Check(ctx)
	activeAlerts := ms.alerts.GetActiveAlerts()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"service":       "gopherevals",
		"version":       "v1.0.0",
		"environment":   "production",
		"timestamp":     time.Now(),
		"health":        health,
		"active_alerts": len(activeAlerts),
		"uptime":        time.Now().Unix(),
	})
}

func (ms *MonitoringServer) handleVersion(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"service":     "gopherevals",
		"version":     "v1.0.0",
		"go_version":  "go1.24",
		"build_time":  time.Now().Format(time.RFC3339),
		"environment": "production",
	})
}

// Middleware for request monitoring
func (ms *MonitoringServer) MonitoringMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ctx := r.Context()

		// Record request
		if ms.metrics != nil {
			ms.metrics.RecordRequest(ctx, "http", r.Method, 0, 0)
		}

		// Wrap response writer to capture status code
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		// Process request
		next.ServeHTTP(wrapped, r)

		// Record metrics
		duration := time.Since(start)
		if ms.metrics != nil {
			if wrapped.statusCode >= 400 {
				ms.metrics.RecordError(ctx, "http_error", "server")
			}
			ms.metrics.RecordRequest(ctx, "http", r.Method, duration, 0)
		}

		// Log request
		ms.logger.WithFields(logging.Fields{
			"method":      r.Method,
			"path":        r.URL.Path,
			"status_code": wrapped.statusCode,
			"duration_ms": duration.Milliseconds(),
			"remote_addr": r.RemoteAddr,
			"user_agent":  r.UserAgent(),
		}).Info("HTTP request processed")
	})
}

// responseWriter wrapper to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// MonitoringConfig holds configuration for monitoring setup
type MonitoringConfig struct {
	Enabled       bool                `yaml:"enabled" json:"enabled"`
	ServerAddr    string              `yaml:"server_addr" json:"server_addr"`
	LoggingConfig *logging.Config     `yaml:"logging" json:"logging"`
	MetricsConfig *monitoring.Config  `yaml:"metrics" json:"metrics"`
	HealthChecks  []HealthCheckConfig `yaml:"health_checks" json:"health_checks"`
	AlertRules    []AlertRuleConfig   `yaml:"alert_rules" json:"alert_rules"`
}

type HealthCheckConfig struct {
	Name    string                 `yaml:"name" json:"name"`
	Type    string                 `yaml:"type" json:"type"`
	Enabled bool                   `yaml:"enabled" json:"enabled"`
	Config  map[string]interface{} `yaml:"config" json:"config"`
}

type AlertRuleConfig struct {
	Name        string            `yaml:"name" json:"name"`
	Type        string            `yaml:"type" json:"type"`
	Threshold   float64           `yaml:"threshold" json:"threshold"`
	Enabled     bool              `yaml:"enabled" json:"enabled"`
	Labels      map[string]string `yaml:"labels" json:"labels"`
	Annotations map[string]string `yaml:"annotations" json:"annotations"`
}

// SetupMonitoring initializes monitoring components from configuration
func SetupMonitoring(ctx context.Context, config *MonitoringConfig) (*MonitoringServer, error) {
	if !config.Enabled {
		return nil, nil
	}

	// Initialize logging
	logger, err := logging.NewLogger(config.LoggingConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}

	logging.SetGlobalLogger(logger)

	// Initialize metrics
	metrics, err := monitoring.NewMetricsProvider(ctx, config.MetricsConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize metrics: %w", err)
	}

	monitoring.SetGlobalMetricsProvider(metrics)

	// Create monitoring server
	server := NewMonitoringServer(config.ServerAddr, logger, metrics)

	// Add custom health checks
	for _, hcConfig := range config.HealthChecks {
		if !hcConfig.Enabled {
			continue
		}

		switch hcConfig.Type {
		case "memory":
			if threshold, ok := hcConfig.Config["threshold"].(int64); ok {
				server.health.AddChecker(monitoring.NewMemoryHealthChecker(threshold))
			}
		case "disk":
			if path, ok := hcConfig.Config["path"].(string); ok {
				if threshold, ok := hcConfig.Config["threshold"].(int64); ok {
					server.health.AddChecker(monitoring.NewDiskSpaceHealthChecker(path, threshold))
				}
			}
		}
	}

	return server, nil
}
