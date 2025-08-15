package monitoring

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()
	assert.NotNil(t, config)
	assert.Equal(t, "gopherevals", config.ServiceName)
	assert.Equal(t, "dev", config.ServiceVersion)
	assert.Equal(t, "development", config.Environment)
	assert.True(t, config.Enabled)
	assert.Equal(t, "http://localhost:4317", config.Endpoint)
	assert.Equal(t, 10*time.Second, config.Interval)
	assert.Equal(t, 5*time.Second, config.Timeout)
}

func TestNewMetricsProvider(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name        string
		config      *Config
		expectError bool
	}{
		{
			name:        "nil config uses defaults",
			config:      nil,
			expectError: false,
		},
		{
			name: "valid config",
			config: &Config{
				ServiceName:    "test-service",
				ServiceVersion: "v1.0.0",
				Environment:    "test",
				Enabled:        true,
			},
			expectError: false,
		},
		{
			name: "disabled config",
			config: &Config{
				Enabled: false,
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mp, err := NewMetricsProvider(ctx, tt.config)
			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, mp)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, mp)
			}
		})
	}
}

func TestMetricsProviderRecording(t *testing.T) {
	ctx := context.Background()
	config := &Config{
		ServiceName:    "test-service",
		ServiceVersion: "v1.0.0",
		Environment:    "test",
		Enabled:        true,
	}

	mp, err := NewMetricsProvider(ctx, config)
	require.NoError(t, err)
	require.NotNil(t, mp)

	// Test recording evaluation
	mp.RecordEvaluation(ctx, "faithfulness", "completed", 2*time.Second)
	mp.RecordEvaluation(ctx, "relevancy", "failed", 1*time.Second)

	// Test recording error
	mp.RecordError(ctx, "timeout", "llm_client")
	mp.RecordError(ctx, "parse_error", "evaluator")

	// Test recording request
	mp.RecordRequest(ctx, "openai", "gpt-4", 1500*time.Millisecond, 150)
	mp.RecordRequest(ctx, "gemini", "gemini-pro", 2000*time.Millisecond, 200)

	// Test active evaluations
	mp.IncrementActiveEvaluations(ctx)
	mp.IncrementActiveEvaluations(ctx)
	mp.DecrementActiveEvaluations(ctx)
}

func TestMetricsProviderWithDisabledConfig(t *testing.T) {
	ctx := context.Background()
	config := &Config{
		Enabled: false,
	}

	mp, err := NewMetricsProvider(ctx, config)
	require.NoError(t, err)
	require.NotNil(t, mp)

	// These should not panic even with disabled metrics
	assert.NotPanics(t, func() {
		mp.RecordEvaluation(ctx, "test", "completed", time.Second)
		mp.RecordError(ctx, "test", "component")
		mp.RecordRequest(ctx, "provider", "model", time.Second, 100)
		mp.IncrementActiveEvaluations(ctx)
		mp.DecrementActiveEvaluations(ctx)
	})
}

func TestTimer(t *testing.T) {
	ctx := context.Background()
	config := &Config{
		ServiceName: "test",
		Enabled:     true,
	}

	mp, err := NewMetricsProvider(ctx, config)
	require.NoError(t, err)

	// Test timer functionality
	var recordedDuration time.Duration
	timer := mp.NewTimer(ctx, func(ctx context.Context, duration time.Duration) {
		recordedDuration = duration
	})

	// Sleep for a short duration
	time.Sleep(10 * time.Millisecond)
	timer.Stop()

	// Duration should be at least 10ms
	assert.True(t, recordedDuration >= 10*time.Millisecond)
}

func TestEvaluationTimer(t *testing.T) {
	ctx := context.Background()
	config := &Config{
		ServiceName: "test",
		Enabled:     true,
	}

	mp, err := NewMetricsProvider(ctx, config)
	require.NoError(t, err)

	// Test evaluation timer
	timer := mp.EvaluationTimer(ctx, "faithfulness")
	assert.NotNil(t, timer)

	time.Sleep(5 * time.Millisecond)
	timer.Stop()
}

func TestRequestTimer(t *testing.T) {
	ctx := context.Background()
	config := &Config{
		ServiceName: "test",
		Enabled:     true,
	}

	mp, err := NewMetricsProvider(ctx, config)
	require.NoError(t, err)

	// Test request timer
	timer := mp.RequestTimer(ctx, "openai", "gpt-4", 150)
	assert.NotNil(t, timer)

	time.Sleep(5 * time.Millisecond)
	timer.Stop()
}

func TestGlobalMetricsProvider(t *testing.T) {
	ctx := context.Background()

	// Test initial global provider (should be nil)
	_ = GetGlobalMetricsProvider()
	// Could be nil initially

	// Create and set a global metrics provider
	config := &Config{
		ServiceName: "global-test",
		Enabled:     true,
	}

	mp, err := NewMetricsProvider(ctx, config)
	require.NoError(t, err)

	SetGlobalMetricsProvider(mp)

	retrievedMP := GetGlobalMetricsProvider()
	assert.Equal(t, mp, retrievedMP)
}

func TestGlobalConvenienceFunctions(t *testing.T) {
	ctx := context.Background()

	// Set up global metrics provider
	config := &Config{
		ServiceName: "convenience-test",
		Enabled:     true,
	}

	mp, err := NewMetricsProvider(ctx, config)
	require.NoError(t, err)

	SetGlobalMetricsProvider(mp)

	// Test global convenience functions
	assert.NotPanics(t, func() {
		RecordEvaluation(ctx, "test", "completed", time.Second)
		RecordError(ctx, "test_error", "test_component")
		RecordRequest(ctx, "test_provider", "test_model", time.Second, 100)
		IncrementActiveEvaluations(ctx)
		DecrementActiveEvaluations(ctx)
	})
}

func TestGlobalConvenienceFunctionsWithNilProvider(t *testing.T) {
	ctx := context.Background()

	// Set global provider to nil
	SetGlobalMetricsProvider(nil)

	// Functions should not panic even with nil provider
	assert.NotPanics(t, func() {
		RecordEvaluation(ctx, "test", "completed", time.Second)
		RecordError(ctx, "test_error", "test_component")
		RecordRequest(ctx, "test_provider", "test_model", time.Second, 100)
		IncrementActiveEvaluations(ctx)
		DecrementActiveEvaluations(ctx)
	})
}

func TestHealthMonitor(t *testing.T) {
	hm := NewHealthMonitor()
	assert.NotNil(t, hm)

	ctx := context.Background()

	// Test health check with no checkers
	health := hm.Check(ctx)
	assert.NotNil(t, health)
	assert.Equal(t, "healthy", health.Status)
	assert.NotZero(t, health.Timestamp)
	assert.NotNil(t, health.Details)
	assert.Greater(t, health.Duration, time.Duration(0))
}

func TestHealthMonitorWithCheckers(t *testing.T) {
	hm := NewHealthMonitor()
	ctx := context.Background()

	// Add healthy checker
	healthyChecker := &mockHealthChecker{
		name:  "healthy_service",
		error: nil,
	}
	hm.AddChecker(healthyChecker)

	// Add unhealthy checker
	unhealthyChecker := &mockHealthChecker{
		name:  "unhealthy_service",
		error: assert.AnError,
	}
	hm.AddChecker(unhealthyChecker)

	// Check health
	health := hm.Check(ctx)
	assert.Equal(t, "unhealthy", health.Status)
	assert.Equal(t, "ok", health.Details["healthy_service"])
	assert.Contains(t, health.Details["unhealthy_service"], "assert.AnError")
}

func TestDatabaseHealthChecker(t *testing.T) {
	ctx := context.Background()

	// Test successful check
	successChecker := NewDatabaseHealthChecker("test_db", func(ctx context.Context) error {
		return nil
	})

	assert.Equal(t, "test_db", successChecker.Name())
	assert.NoError(t, successChecker.Check(ctx))

	// Test failed check
	failChecker := NewDatabaseHealthChecker("fail_db", func(ctx context.Context) error {
		return assert.AnError
	})

	assert.Equal(t, "fail_db", failChecker.Name())
	assert.Error(t, failChecker.Check(ctx))
}

func TestDiskSpaceHealthChecker(t *testing.T) {
	ctx := context.Background()

	checker := NewDiskSpaceHealthChecker("/tmp", 1024*1024*1024) // 1GB threshold
	assert.Equal(t, "disk_space_/tmp", checker.Name())

	// This is a placeholder implementation, so it should not error
	assert.NoError(t, checker.Check(ctx))
}

func TestMemoryHealthChecker(t *testing.T) {
	ctx := context.Background()

	checker := NewMemoryHealthChecker(1024 * 1024 * 1024) // 1GB threshold
	assert.Equal(t, "memory", checker.Name())

	// This is a placeholder implementation, so it should not error
	assert.NoError(t, checker.Check(ctx))
}

func TestConcurrentMetrics(t *testing.T) {
	ctx := context.Background()
	config := &Config{
		ServiceName: "concurrent-test",
		Enabled:     true,
	}

	mp, err := NewMetricsProvider(ctx, config)
	require.NoError(t, err)

	// Test concurrent metric recording
	done := make(chan bool)

	for i := 0; i < 10; i++ {
		go func(id int) {
			defer func() { done <- true }()

			for j := 0; j < 50; j++ {
				mp.RecordEvaluation(ctx, "concurrent_test", "completed", time.Millisecond)
				mp.RecordError(ctx, "concurrent_error", "test_component")
				mp.RecordRequest(ctx, "test_provider", "test_model", time.Millisecond, 10)
				mp.IncrementActiveEvaluations(ctx)
				mp.DecrementActiveEvaluations(ctx)
			}
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}
}

// Mock health checker for testing
type mockHealthChecker struct {
	name  string
	error error
}

func (m *mockHealthChecker) Name() string {
	return m.name
}

func (m *mockHealthChecker) Check(ctx context.Context) error {
	return m.error
}

// Benchmark tests

func BenchmarkRecordEvaluation(b *testing.B) {
	ctx := context.Background()
	config := &Config{
		ServiceName: "benchmark",
		Enabled:     true,
	}

	mp, err := NewMetricsProvider(ctx, config)
	require.NoError(b, err)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		mp.RecordEvaluation(ctx, "benchmark", "completed", time.Millisecond)
	}
}

func BenchmarkRecordRequest(b *testing.B) {
	ctx := context.Background()
	config := &Config{
		ServiceName: "benchmark",
		Enabled:     true,
	}

	mp, err := NewMetricsProvider(ctx, config)
	require.NoError(b, err)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		mp.RecordRequest(ctx, "provider", "model", time.Millisecond, 100)
	}
}

func BenchmarkTimer(b *testing.B) {
	ctx := context.Background()
	config := &Config{
		ServiceName: "benchmark",
		Enabled:     true,
	}

	mp, err := NewMetricsProvider(ctx, config)
	require.NoError(b, err)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		timer := mp.NewTimer(ctx, func(ctx context.Context, duration time.Duration) {
			// No-op for benchmark
		})
		timer.Stop()
	}
}

func BenchmarkHealthCheck(b *testing.B) {
	hm := NewHealthMonitor()
	ctx := context.Background()

	// Add some checkers
	for i := 0; i < 5; i++ {
		checker := &mockHealthChecker{
			name:  "benchmark_checker",
			error: nil,
		}
		hm.AddChecker(checker)
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		hm.Check(ctx)
	}
}
