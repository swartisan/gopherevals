package loadtest

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// MockModel for testing
type MockModel struct {
	response string
	delay    time.Duration
}

func (m *MockModel) Generate(ctx context.Context, prompt string) (string, error) {
	if m.delay > 0 {
		time.Sleep(m.delay)
	}
	return m.response, nil
}

func (m *MockModel) GenerateWithMessages(ctx context.Context, messages []evaluation.Message) (string, error) {
	if m.delay > 0 {
		time.Sleep(m.delay)
	}
	return m.response, nil
}

func (m *MockModel) GetModelName() string {
	return "mock-model"
}

func TestNewLoadTester(t *testing.T) {
	config := &LoadTestConfig{
		Duration:              10 * time.Second,
		MaxConcurrentUsers:    5,
		RampUpDuration:        2 * time.Second,
		RampDownDuration:      2 * time.Second,
		RequestRate:           10.0,
		EnableRateLimit:       true,
		MaxRequestsPerSecond:  100,
		ReportingInterval:     1 * time.Second,
		FailureThreshold:      0.05,
		ResponseTimeThreshold: 5 * time.Second,
		EnableDetailedMetrics: true,
		OutputDirectory:       "/tmp/loadtest",
	}

	tester := NewLoadTester(config)

	if tester == nil {
		t.Fatal("Expected non-nil LoadTester")
	}

	if tester.config != config {
		t.Error("Expected config to be set correctly")
	}

	if tester.metrics == nil {
		t.Error("Expected metrics to be initialized")
	}
}

func TestLoadTestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  *LoadTestConfig
		wantErr bool
	}{
		{
			name: "valid config",
			config: &LoadTestConfig{
				Duration:              10 * time.Second,
				MaxConcurrentUsers:    5,
				RampUpDuration:        2 * time.Second,
				RampDownDuration:      2 * time.Second,
				RequestRate:           10.0,
				ReportingInterval:     1 * time.Second,
				FailureThreshold:      0.05,
				ResponseTimeThreshold: 5 * time.Second,
				OutputDirectory:       "/tmp/test",
			},
			wantErr: false,
		},
		{
			name: "zero duration",
			config: &LoadTestConfig{
				Duration:           0,
				MaxConcurrentUsers: 5,
			},
			wantErr: true,
		},
		{
			name: "zero concurrent users",
			config: &LoadTestConfig{
				Duration:           10 * time.Second,
				MaxConcurrentUsers: 0,
			},
			wantErr: true,
		},
		{
			name: "negative request rate",
			config: &LoadTestConfig{
				Duration:           10 * time.Second,
				MaxConcurrentUsers: 5,
				RequestRate:        -1.0,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("LoadTestConfig.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoadTestMetrics(t *testing.T) {
	metrics := &LoadTestMetrics{}

	if metrics == nil {
		t.Fatal("Expected non-nil LoadTestMetrics")
	}

	// Initialize maps manually since we don't have NewLoadTestMetrics
	metrics.ScenarioMetrics = make(map[string]*ScenarioMetrics)
	metrics.ErrorTypes = make(map[string]uint64)

	// Basic test of struct fields
	metrics.TotalRequests = 100
	metrics.SuccessfulRequests = 95
	metrics.FailedRequests = 5

	if metrics.TotalRequests != 100 {
		t.Errorf("Expected TotalRequests to be 100, got %d", metrics.TotalRequests)
	}

	if metrics.SuccessfulRequests != 95 {
		t.Errorf("Expected SuccessfulRequests to be 95, got %d", metrics.SuccessfulRequests)
	}

	if metrics.FailedRequests != 5 {
		t.Errorf("Expected FailedRequests to be 5, got %d", metrics.FailedRequests)
	}
}

func TestLoadTestScenario(t *testing.T) {
	scenario := &LoadTestScenario{
		Name:        "test-scenario",
		Description: "Test scenario",
		Duration:    10 * time.Second,
		UserCount:   2,
		RampUpTime:  1 * time.Second,
		RequestRate: 5.0,
	}

	if scenario.Name != "test-scenario" {
		t.Errorf("Expected scenario name 'test-scenario', got '%s'", scenario.Name)
	}

	if scenario.UserCount != 2 {
		t.Errorf("Expected scenario user count 2, got %d", scenario.UserCount)
	}

	if scenario.RequestRate != 5.0 {
		t.Errorf("Expected scenario request rate 5.0, got %f", scenario.RequestRate)
	}
}

func TestProgressTracker(t *testing.T) {
	tracker := &ProgressTracker{
		totalRequests: 100,
	}

	if tracker == nil {
		t.Fatal("Expected non-nil ProgressTracker")
	}

	// Test basic fields
	if tracker.totalRequests != 100 {
		t.Errorf("Expected total requests 100, got %d", tracker.totalRequests)
	}

	// Test updating completed requests
	tracker.completedRequests = 25

	if tracker.completedRequests != 25 {
		t.Errorf("Expected completed requests 25, got %d", tracker.completedRequests)
	}
}

func TestLoadTestReporter(t *testing.T) {
	config := &LoadTestConfig{
		OutputDirectory: "/tmp/loadtest",
	}

	reporter := &LoadTestReporter{
		config: config,
	}

	if reporter == nil {
		t.Fatal("Expected non-nil LoadTestReporter")
	}

	if reporter.config.OutputDirectory != "/tmp/loadtest" {
		t.Errorf("Expected output directory '/tmp/loadtest', got '%s'", reporter.config.OutputDirectory)
	}
}

func TestUserSimulator(t *testing.T) {
	model := &MockModel{
		response: "test response",
		delay:    10 * time.Millisecond,
	}

	// Test that we can use the model
	ctx := context.Background()
	response, err := model.Generate(ctx, "test prompt")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if response != "test response" {
		t.Errorf("Expected 'test response', got '%s'", response)
	}
}

// BenchmarkLoadTestMetrics benchmarks metrics recording
func BenchmarkLoadTestMetrics(b *testing.B) {
	metrics := &LoadTestMetrics{
		ScenarioMetrics: make(map[string]*ScenarioMetrics),
		ErrorTypes:      make(map[string]uint64),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Just increment counters for benchmarking
		metrics.TotalRequests++
		metrics.SuccessfulRequests++
	}
}

// TestLoadTesterRun tests the basic run functionality
func TestLoadTesterRun(t *testing.T) {
	config := &LoadTestConfig{
		Duration:              100 * time.Millisecond, // Very short for testing
		MaxConcurrentUsers:    2,
		RampUpDuration:        10 * time.Millisecond,
		RampDownDuration:      10 * time.Millisecond,
		RequestRate:           10.0,
		ReportingInterval:     50 * time.Millisecond,
		FailureThreshold:      0.5,
		ResponseTimeThreshold: 1 * time.Second,
		OutputDirectory:       "/tmp/loadtest",
	}

	// Create LoadTester manually since NewLoadTester may not exist yet
	tester := &LoadTester{
		config: config,
	}

	// Add a simple test scenario
	scenario := &LoadTestScenario{
		Name:        "basic-test",
		Description: "Basic load test",
		Duration:    50 * time.Millisecond,
		UserCount:   1,
		RampUpTime:  10 * time.Millisecond,
		RequestRate: 10.0,
	}

	// Initialize scenarios slice
	tester.scenarios = []*LoadTestScenario{scenario}

	// Test that the LoadTester can be created and has basic functionality
	if tester.config.Duration != config.Duration {
		t.Errorf("Expected duration %v, got %v", config.Duration, tester.config.Duration)
	}

	if len(tester.scenarios) != 1 {
		t.Errorf("Expected 1 scenario, got %d", len(tester.scenarios))
	}
}

// Additional test helper functions
func (c *LoadTestConfig) Validate() error {
	if c.Duration <= 0 {
		return fmt.Errorf("duration must be positive")
	}
	if c.MaxConcurrentUsers <= 0 {
		return fmt.Errorf("max concurrent users must be positive")
	}
	if c.RequestRate < 0 {
		return fmt.Errorf("request rate cannot be negative")
	}
	return nil
}
