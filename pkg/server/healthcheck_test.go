package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/swartisan/gopherevals/pkg/logging"
)

func TestNewHealthCheckManager(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	hm := NewHealthCheckManager(logger)
	assert.NotNil(t, hm)
	assert.NotNil(t, hm.checkers)
	assert.Equal(t, logger, hm.logger)
}

func TestHealthCheckManagerRegister(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	hm := NewHealthCheckManager(logger)
	checker := NewPingHealthChecker("test-ping")

	hm.Register(checker)
	assert.Len(t, hm.checkers, 1)
	assert.Contains(t, hm.checkers, "test-ping")
}

func TestHealthCheckManagerUnregister(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	hm := NewHealthCheckManager(logger)
	checker := NewPingHealthChecker("test-ping")

	hm.Register(checker)
	assert.Len(t, hm.checkers, 1)

	hm.Unregister("test-ping")
	assert.Len(t, hm.checkers, 0)
}

func TestHealthCheckManagerCheck(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	hm := NewHealthCheckManager(logger)

	// Add healthy checker
	healthyChecker := NewPingHealthChecker("healthy-ping")
	hm.Register(healthyChecker)

	// Add unhealthy checker
	unhealthyChecker := &mockHealthChecker{
		name:   "unhealthy",
		status: HealthStatusUnhealthy,
		err:    "service down",
	}
	hm.Register(unhealthyChecker)

	ctx := context.Background()
	results := hm.Check(ctx)

	assert.Len(t, results, 2)
	assert.Equal(t, HealthStatusHealthy, results["healthy-ping"].Status)
	assert.Equal(t, HealthStatusUnhealthy, results["unhealthy"].Status)
}

func TestHealthCheckManagerCheckSingle(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	hm := NewHealthCheckManager(logger)
	checker := NewPingHealthChecker("test-ping")
	hm.Register(checker)

	ctx := context.Background()

	// Test existing checker
	result := hm.CheckSingle(ctx, "test-ping")
	assert.Equal(t, "test-ping", result.Name)
	assert.Equal(t, HealthStatusHealthy, result.Status)

	// Test non-existent checker
	result = hm.CheckSingle(ctx, "non-existent")
	assert.Equal(t, "non-existent", result.Name)
	assert.Equal(t, HealthStatusUnknown, result.Status)
}

func TestHealthCheckManagerGetOverallHealth(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	hm := NewHealthCheckManager(logger)

	tests := []struct {
		name           string
		checkers       []HealthChecker
		expectedStatus HealthStatus
	}{
		{
			name: "all healthy",
			checkers: []HealthChecker{
				&mockHealthChecker{name: "check1", status: HealthStatusHealthy},
				&mockHealthChecker{name: "check2", status: HealthStatusHealthy},
			},
			expectedStatus: HealthStatusHealthy,
		},
		{
			name: "one degraded",
			checkers: []HealthChecker{
				&mockHealthChecker{name: "check1", status: HealthStatusHealthy},
				&mockHealthChecker{name: "check2", status: HealthStatusDegraded},
			},
			expectedStatus: HealthStatusDegraded,
		},
		{
			name: "one unhealthy",
			checkers: []HealthChecker{
				&mockHealthChecker{name: "check1", status: HealthStatusHealthy},
				&mockHealthChecker{name: "check2", status: HealthStatusUnhealthy},
			},
			expectedStatus: HealthStatusUnhealthy,
		},
		{
			name: "one unknown",
			checkers: []HealthChecker{
				&mockHealthChecker{name: "check1", status: HealthStatusHealthy},
				&mockHealthChecker{name: "check2", status: HealthStatusUnknown},
			},
			expectedStatus: HealthStatusUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear previous checkers
			hm = NewHealthCheckManager(logger)

			// Register test checkers
			for _, checker := range tt.checkers {
				hm.Register(checker)
			}

			ctx := context.Background()
			overall := hm.GetOverallHealth(ctx)

			assert.Equal(t, tt.expectedStatus, overall.Status)
			assert.Len(t, overall.Checks, len(tt.checkers))
			assert.NotNil(t, overall.Summary)
		})
	}
}

func TestPingHealthChecker(t *testing.T) {
	checker := NewPingHealthChecker("test-ping")
	assert.Equal(t, "test-ping", checker.Name())

	ctx := context.Background()
	result := checker.Check(ctx)

	assert.Equal(t, "test-ping", result.Name)
	assert.Equal(t, HealthStatusHealthy, result.Status)
	assert.Equal(t, "Ping successful", result.Message)
	assert.Greater(t, result.Duration, time.Duration(0))
}

func TestPingHealthCheckerWithCancelledContext(t *testing.T) {
	checker := NewPingHealthChecker("test-ping")

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	result := checker.Check(ctx)

	assert.Equal(t, "test-ping", result.Name)
	assert.Equal(t, HealthStatusUnhealthy, result.Status)
	assert.Equal(t, "Context cancelled", result.Message)
	assert.NotEmpty(t, result.Error)
}

func TestHTTPHealthChecker(t *testing.T) {
	tests := []struct {
		name           string
		statusCode     int
		expectedStatus HealthStatus
		expectedMsg    string
	}{
		{
			name:           "healthy 200",
			statusCode:     200,
			expectedStatus: HealthStatusHealthy,
			expectedMsg:    "HTTP endpoint responsive",
		},
		{
			name:           "degraded 404",
			statusCode:     404,
			expectedStatus: HealthStatusDegraded,
			expectedMsg:    "HTTP 404 client error",
		},
		{
			name:           "unhealthy 500",
			statusCode:     500,
			expectedStatus: HealthStatusUnhealthy,
			expectedMsg:    "HTTP 500 error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create test server
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
			}))
			defer server.Close()

			checker := NewHTTPHealthChecker("test-http", server.URL, 5*time.Second)
			ctx := context.Background()
			result := checker.Check(ctx)

			assert.Equal(t, "test-http", result.Name)
			assert.Equal(t, tt.expectedStatus, result.Status)
			assert.Contains(t, result.Message, tt.expectedMsg)
			assert.Equal(t, tt.statusCode, result.Metadata["status_code"])
		})
	}
}

func TestHTTPHealthCheckerTimeout(t *testing.T) {
	// Create server that takes too long to respond
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(200)
	}))
	defer server.Close()

	checker := NewHTTPHealthChecker("test-http", server.URL, 50*time.Millisecond)
	ctx := context.Background()
	result := checker.Check(ctx)

	assert.Equal(t, "test-http", result.Name)
	assert.Equal(t, HealthStatusUnhealthy, result.Status)
	assert.Equal(t, "HTTP request failed", result.Message)
	assert.NotEmpty(t, result.Error)
}

func TestDatabaseHealthChecker(t *testing.T) {
	// Test healthy database
	healthyChecker := NewDatabaseHealthChecker("test-db", func(ctx context.Context) error {
		return nil
	})

	ctx := context.Background()
	result := healthyChecker.Check(ctx)

	assert.Equal(t, "test-db", result.Name)
	assert.Equal(t, HealthStatusHealthy, result.Status)
	assert.Equal(t, "Database connection healthy", result.Message)

	// Test unhealthy database
	unhealthyChecker := NewDatabaseHealthChecker("test-db", func(ctx context.Context) error {
		return errors.New("connection failed")
	})

	result = unhealthyChecker.Check(ctx)

	assert.Equal(t, "test-db", result.Name)
	assert.Equal(t, HealthStatusUnhealthy, result.Status)
	assert.Equal(t, "Database check failed", result.Message)
	assert.Equal(t, "connection failed", result.Error)

	// Test no check function
	noCheckChecker := NewDatabaseHealthChecker("test-db", nil)
	result = noCheckChecker.Check(ctx)

	assert.Equal(t, HealthStatusUnknown, result.Status)
	assert.Equal(t, "No check function provided", result.Message)
}

func TestResourceHealthChecker(t *testing.T) {
	checker := NewResourceHealthChecker("test-resources", 80.0, 80.0)
	assert.Equal(t, "test-resources", checker.Name())

	ctx := context.Background()
	result := checker.Check(ctx)

	assert.Equal(t, "test-resources", result.Name)
	assert.Equal(t, HealthStatusHealthy, result.Status) // Mock functions return low usage
	assert.NotNil(t, result.Metadata)
	assert.Contains(t, result.Metadata, "memory_usage_percent")
	assert.Contains(t, result.Metadata, "disk_usage_percent")
}

func TestServiceHealthChecker(t *testing.T) {
	// Test healthy service
	healthyService := &mockService{name: "test-service", started: true}
	checker := NewServiceHealthChecker("test-service-check", healthyService)

	ctx := context.Background()
	result := checker.Check(ctx)

	assert.Equal(t, "test-service-check", result.Name)
	assert.Equal(t, HealthStatusHealthy, result.Status)

	// Test unhealthy service
	unhealthyService := &mockService{
		name:        "test-service",
		started:     true,
		healthError: errors.New("service error"),
	}
	unhealthyChecker := NewServiceHealthChecker("test-service-check", unhealthyService)

	result = unhealthyChecker.Check(ctx)

	assert.Equal(t, "test-service-check", result.Name)
	assert.Equal(t, HealthStatusUnhealthy, result.Status)
	assert.Equal(t, "Service health check failed", result.Message)
}

func TestHealthCheckHandler(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	hm := NewHealthCheckManager(logger)
	handler := NewHealthCheckHandler(hm, logger)

	// Add test checkers
	hm.Register(&mockHealthChecker{name: "healthy", status: HealthStatusHealthy})
	hm.Register(&mockHealthChecker{name: "unhealthy", status: HealthStatusUnhealthy})

	// Test health endpoint
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	handler.HandleHealth(w, req)

	assert.Equal(t, http.StatusServiceUnavailable, w.Code) // Unhealthy overall
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var response OverallHealthResult
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, HealthStatusUnhealthy, response.Status)
	assert.Len(t, response.Checks, 2)
}

func TestHealthCheckHandlerLiveness(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	hm := NewHealthCheckManager(logger)
	handler := NewHealthCheckHandler(hm, logger)

	req := httptest.NewRequest("GET", "/health/live", nil)
	w := httptest.NewRecorder()

	handler.HandleLiveness(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "alive", response["status"])
}

func TestHealthCheckHandlerReadiness(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	hm := NewHealthCheckManager(logger)
	handler := NewHealthCheckHandler(hm, logger)

	tests := []struct {
		name           string
		checkers       []HealthChecker
		expectedStatus int
		expectedReady  string
	}{
		{
			name:           "ready - healthy",
			checkers:       []HealthChecker{&mockHealthChecker{name: "healthy", status: HealthStatusHealthy}},
			expectedStatus: http.StatusOK,
			expectedReady:  "ready",
		},
		{
			name:           "ready - degraded",
			checkers:       []HealthChecker{&mockHealthChecker{name: "degraded", status: HealthStatusDegraded}},
			expectedStatus: http.StatusOK,
			expectedReady:  "ready",
		},
		{
			name:           "not ready - unhealthy",
			checkers:       []HealthChecker{&mockHealthChecker{name: "unhealthy", status: HealthStatusUnhealthy}},
			expectedStatus: http.StatusServiceUnavailable,
			expectedReady:  "not_ready",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hm = NewHealthCheckManager(logger)
			handler = NewHealthCheckHandler(hm, logger)

			for _, checker := range tt.checkers {
				hm.Register(checker)
			}

			req := httptest.NewRequest("GET", "/health/ready", nil)
			w := httptest.NewRecorder()

			handler.HandleReadiness(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			err = json.Unmarshal(w.Body.Bytes(), &response)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedReady, response["status"])
		})
	}
}

func TestHealthCheckHandlerSingleCheck(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	hm := NewHealthCheckManager(logger)
	handler := NewHealthCheckHandler(hm, logger)

	hm.Register(&mockHealthChecker{name: "test-check", status: HealthStatusHealthy})

	// Test with valid check name
	req := httptest.NewRequest("GET", "/health/check?check=test-check", nil)
	w := httptest.NewRecorder()

	handler.HandleSingleCheck(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response HealthCheckResult
	err = json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.Equal(t, "test-check", response.Name)
	assert.Equal(t, HealthStatusHealthy, response.Status)

	// Test without check parameter
	req = httptest.NewRequest("GET", "/health/check", nil)
	w = httptest.NewRecorder()

	handler.HandleSingleCheck(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// Mock health checker for testing
type mockHealthChecker struct {
	name   string
	status HealthStatus
	err    string
}

func (m *mockHealthChecker) Name() string {
	return m.name
}

func (m *mockHealthChecker) Check(ctx context.Context) *HealthCheckResult {
	result := &HealthCheckResult{
		Name:      m.name,
		Status:    m.status,
		Timestamp: time.Now(),
		Duration:  time.Millisecond,
	}

	if m.err != "" {
		result.Error = m.err
		result.Message = "Check failed"
	} else {
		result.Message = "Check passed"
	}

	return result
}

// Benchmark tests

func BenchmarkHealthCheckManagerCheck(b *testing.B) {
	logger, err := logging.NewLogger(nil)
	require.NoError(b, err)

	hm := NewHealthCheckManager(logger)

	// Add multiple checkers
	for i := 0; i < 10; i++ {
		checker := &mockHealthChecker{
			name:   "checker",
			status: HealthStatusHealthy,
		}
		hm.Register(checker)
	}

	ctx := context.Background()

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		hm.Check(ctx)
	}
}

func BenchmarkPingHealthChecker(b *testing.B) {
	checker := NewPingHealthChecker("benchmark-ping")
	ctx := context.Background()

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		checker.Check(ctx)
	}
}
