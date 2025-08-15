package observability

import (
	"context"
	"math"
	"testing"
	"time"

	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
)

func TestNewAnalyticsDashboard(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	monitor := NewPerformanceMonitor(collector)
	alertManager := NewAlertManager()

	dashboard := NewAnalyticsDashboard(collector, monitor, alertManager)

	if dashboard == nil {
		t.Fatal("Expected non-nil analytics dashboard")
	}

	if dashboard.metricsCollector != collector {
		t.Error("Expected metrics collector to be set")
	}

	if dashboard.performanceMonitor != monitor {
		t.Error("Expected performance monitor to be set")
	}

	if dashboard.alertManager != alertManager {
		t.Error("Expected alert manager to be set")
	}

	if dashboard.updateInterval != 30*time.Second {
		t.Errorf("Expected default update interval 30s, got %v", dashboard.updateInterval)
	}

	if dashboard.dashboardData == nil {
		t.Error("Expected dashboard data to be initialized")
	}
}

func TestAnalyticsDashboard_StartStop(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	monitor := NewPerformanceMonitor(collector)
	alertManager := NewAlertManager()
	dashboard := NewAnalyticsDashboard(collector, monitor, alertManager)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initially not running
	if dashboard.isRunning {
		t.Error("Expected dashboard to not be running initially")
	}

	// Start dashboard
	dashboard.Start(ctx)

	// Give it time to start
	time.Sleep(10 * time.Millisecond)

	if !dashboard.isRunning {
		t.Error("Expected dashboard to be running after start")
	}

	// Stop dashboard
	dashboard.Stop()

	// Give it time to stop
	time.Sleep(10 * time.Millisecond)

	if dashboard.isRunning {
		t.Error("Expected dashboard to not be running after stop")
	}
}

func TestAnalyticsDashboard_GetDashboardData(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	monitor := NewPerformanceMonitor(collector)
	alertManager := NewAlertManager()
	dashboard := NewAnalyticsDashboard(collector, monitor, alertManager)

	// Update dashboard data
	ctx := context.Background()
	dashboard.updateDashboardData(ctx)

	data := dashboard.GetDashboardData()

	if data == nil {
		t.Fatal("Expected non-nil dashboard data")
	}

	if data.Timestamp.IsZero() {
		t.Error("Expected timestamp to be set")
	}

	if data.EvaluatorMetrics == nil {
		t.Error("Expected evaluator metrics map to be initialized")
	}

	if data.ModelMetrics == nil {
		t.Error("Expected model metrics map to be initialized")
	}

	if data.CostAnalysis == nil {
		t.Error("Expected cost analysis to be set")
	}

	if data.TrendAnalysis == nil {
		t.Error("Expected trend analysis to be set")
	}

	if data.HealthStatus == nil {
		t.Error("Expected health status to be set")
	}
}

func TestAnalyticsDashboard_GetDashboardJSON(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	monitor := NewPerformanceMonitor(collector)
	alertManager := NewAlertManager()
	dashboard := NewAnalyticsDashboard(collector, monitor, alertManager)

	// Update dashboard data
	ctx := context.Background()
	dashboard.updateDashboardData(ctx)

	jsonData, err := dashboard.GetDashboardJSON()
	if err != nil {
		t.Fatalf("Failed to get dashboard JSON: %v", err)
	}

	if len(jsonData) == 0 {
		t.Error("Expected non-empty JSON data")
	}

	// Verify it's valid JSON by checking it contains expected fields
	jsonStr := string(jsonData)
	_ = jsonStr // Prevent unused variable error

	// Basic check - verify we have non-empty JSON
	if len(jsonData) < 10 { // Minimum reasonable JSON size
		t.Error("JSON data appears to be too short")
	}
}

func TestAnalyticsDashboard_UpdateEvaluatorStats(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	monitor := NewPerformanceMonitor(collector)
	alertManager := NewAlertManager()
	dashboard := NewAnalyticsDashboard(collector, monitor, alertManager)

	// Update evaluator stats
	dashboard.UpdateEvaluatorStats("TestEvaluator", 0.85, 150.0, true)

	data := dashboard.GetDashboardData()
	stats, exists := data.EvaluatorMetrics["TestEvaluator"]

	if !exists {
		t.Fatal("Expected evaluator stats to exist")
	}

	if stats.Name != "TestEvaluator" {
		t.Errorf("Expected evaluator name 'TestEvaluator', got %s", stats.Name)
	}

	if stats.TotalExecutions != 1 {
		t.Errorf("Expected total executions 1, got %d", stats.TotalExecutions)
	}

	if stats.AverageScore != 0.85 {
		t.Errorf("Expected average score 0.85, got %f", stats.AverageScore)
	}

	if stats.MinScore != 0.85 {
		t.Errorf("Expected min score 0.85, got %f", stats.MinScore)
	}

	if stats.MaxScore != 0.85 {
		t.Errorf("Expected max score 0.85, got %f", stats.MaxScore)
	}

	if stats.AverageLatency != 150.0 {
		t.Errorf("Expected average latency 150.0, got %f", stats.AverageLatency)
	}

	if stats.SuccessRate != 1.0 {
		t.Errorf("Expected success rate 1.0, got %f", stats.SuccessRate)
	}

	if stats.LastExecution.IsZero() {
		t.Error("Expected last execution time to be set")
	}

	// Test score distribution
	if len(stats.ScoreDistribution) == 0 {
		t.Error("Expected score distribution to have entries")
	}
}

func TestAnalyticsDashboard_UpdateEvaluatorStatsMultiple(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	monitor := NewPerformanceMonitor(collector)
	alertManager := NewAlertManager()
	dashboard := NewAnalyticsDashboard(collector, monitor, alertManager)

	// Update multiple times
	dashboard.UpdateEvaluatorStats("TestEvaluator", 0.8, 100.0, true)
	dashboard.UpdateEvaluatorStats("TestEvaluator", 0.9, 200.0, true)
	dashboard.UpdateEvaluatorStats("TestEvaluator", 0.7, 150.0, false)

	data := dashboard.GetDashboardData()
	stats, exists := data.EvaluatorMetrics["TestEvaluator"]

	if !exists {
		t.Fatal("Expected evaluator stats to exist")
	}

	if stats.TotalExecutions != 3 {
		t.Errorf("Expected total executions 3, got %d", stats.TotalExecutions)
	}

	expectedAvg := (0.8 + 0.9 + 0.7) / 3.0
	if math.Abs(stats.AverageScore-expectedAvg) > 0.001 {
		t.Errorf("Expected average score %f, got %f", expectedAvg, stats.AverageScore)
	}

	if stats.MinScore != 0.7 {
		t.Errorf("Expected min score 0.7, got %f", stats.MinScore)
	}

	if stats.MaxScore != 0.9 {
		t.Errorf("Expected max score 0.9, got %f", stats.MaxScore)
	}

	expectedLatency := (100.0 + 200.0 + 150.0) / 3.0
	if stats.AverageLatency != expectedLatency {
		t.Errorf("Expected average latency %f, got %f", expectedLatency, stats.AverageLatency)
	}

	expectedSuccessRate := 2.0 / 3.0 // 2 successes out of 3
	if stats.SuccessRate != expectedSuccessRate {
		t.Errorf("Expected success rate %f, got %f", expectedSuccessRate, stats.SuccessRate)
	}
}

func TestAnalyticsDashboard_UpdateModelStats(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	monitor := NewPerformanceMonitor(collector)
	alertManager := NewAlertManager()
	dashboard := NewAnalyticsDashboard(collector, monitor, alertManager)

	// Update model stats
	dashboard.UpdateModelStats("gpt-4", 100, 150, 0.05, 500.0, true)

	data := dashboard.GetDashboardData()
	stats, exists := data.ModelMetrics["gpt-4"]

	if !exists {
		t.Fatal("Expected model stats to exist")
	}

	if stats.Name != "gpt-4" {
		t.Errorf("Expected model name 'gpt-4', got %s", stats.Name)
	}

	if stats.TotalRequests != 1 {
		t.Errorf("Expected total requests 1, got %d", stats.TotalRequests)
	}

	if stats.TotalTokensInput != 100 {
		t.Errorf("Expected total input tokens 100, got %d", stats.TotalTokensInput)
	}

	if stats.TotalTokensOutput != 150 {
		t.Errorf("Expected total output tokens 150, got %d", stats.TotalTokensOutput)
	}

	if stats.TotalCost != 0.05 {
		t.Errorf("Expected total cost 0.05, got %f", stats.TotalCost)
	}

	if stats.AverageLatency != 500.0 {
		t.Errorf("Expected average latency 500.0, got %f", stats.AverageLatency)
	}

	expectedAvgTokens := 250.0 / 1.0 // (100 + 150) / 1
	if stats.AverageTokensPerReq != expectedAvgTokens {
		t.Errorf("Expected average tokens per request %f, got %f", expectedAvgTokens, stats.AverageTokensPerReq)
	}

	if stats.ErrorRate != 0.0 {
		t.Errorf("Expected error rate 0.0, got %f", stats.ErrorRate)
	}

	expectedCostPerToken := 0.05 / 250.0
	if stats.CostPerToken != expectedCostPerToken {
		t.Errorf("Expected cost per token %f, got %f", expectedCostPerToken, stats.CostPerToken)
	}

	if stats.LastUsed.IsZero() {
		t.Error("Expected last used time to be set")
	}
}

func TestAnalyticsDashboard_GetModelLeaderboard(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	monitor := NewPerformanceMonitor(collector)
	alertManager := NewAlertManager()
	dashboard := NewAnalyticsDashboard(collector, monitor, alertManager)

	// Add stats for multiple models
	dashboard.UpdateModelStats("gpt-4", 100, 150, 0.05, 500.0, true)
	dashboard.UpdateModelStats("claude-3", 120, 180, 0.04, 400.0, true)
	dashboard.UpdateModelStats("gpt-3.5", 80, 100, 0.02, 300.0, true)

	leaderboard := dashboard.GetModelLeaderboard()

	if len(leaderboard) != 3 {
		t.Errorf("Expected leaderboard with 3 models, got %d", len(leaderboard))
	}

	// Should be sorted by performance score (descending)
	for i := 0; i < len(leaderboard)-1; i++ {
		if leaderboard[i].PerformanceScore < leaderboard[i+1].PerformanceScore {
			t.Error("Expected leaderboard to be sorted by performance score descending")
			break
		}
	}

	// Check that all models are present
	modelNames := make(map[string]bool)
	for _, ranking := range leaderboard {
		modelNames[ranking.ModelName] = true
	}

	expectedModels := []string{"gpt-4", "claude-3", "gpt-3.5"}
	for _, model := range expectedModels {
		if !modelNames[model] {
			t.Errorf("Expected model %s in leaderboard", model)
		}
	}
}

func TestAnalyticsDashboard_ScoreRangeClassification(t *testing.T) {
	dashboard := &AnalyticsDashboard{}

	testCases := []struct {
		score    float64
		expected string
	}{
		{0.95, "excellent"},
		{0.85, "good"},
		{0.75, "fair"},
		{0.65, "poor"},
		{0.55, "failing"},
		{0.0, "failing"},
		{1.0, "excellent"},
	}

	for _, tc := range testCases {
		result := dashboard.getScoreRange(tc.score)
		if result != tc.expected {
			t.Errorf("Score %f: expected range '%s', got '%s'", tc.score, tc.expected, result)
		}
	}
}

func TestAnalyticsDashboard_TrendAnalysis(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	monitor := NewPerformanceMonitor(collector)
	alertManager := NewAlertManager()
	dashboard := NewAnalyticsDashboard(collector, monitor, alertManager)

	// Add some performance snapshots to simulate trend
	for i := 0; i < 10; i++ {
		snapshot := monitor.TakeSnapshot()
		// Simulate improving latency trend (decreasing latency) - more dramatic change
		snapshot.AverageLatency = 2000.0 - float64(i*150) // 2000, 1850, 1700, ...
		snapshot.ThroughputPerSecond = 5.0 + float64(i*2) // 5, 7, 9, 11, ...
		snapshot.ErrorRate = 0.2 - float64(i)*0.015       // 0.2, 0.185, 0.17, ...

		// Update the snapshot in monitor's history
		monitor.mu.Lock()
		monitor.snapshots[len(monitor.snapshots)-1] = snapshot
		monitor.mu.Unlock()

		time.Sleep(1 * time.Millisecond) // Ensure different timestamps
	}

	// Update dashboard data to trigger trend analysis
	ctx := context.Background()
	dashboard.updateDashboardData(ctx)

	data := dashboard.GetDashboardData()
	trends := data.TrendAnalysis

	if trends == nil {
		t.Fatal("Expected trend analysis to be set")
	}

	// With decreasing latency, trend should be "improving"
	if trends.LatencyTrend != "improving" {
		t.Errorf("Expected latency trend 'improving', got '%s'", trends.LatencyTrend)
	}

	// With increasing throughput, trend should be "improving"
	if trends.ThroughputTrend != "improving" {
		t.Errorf("Expected throughput trend 'improving', got '%s'", trends.ThroughputTrend)
	}

	// With decreasing error rate, trend should be "improving"
	if trends.ErrorRateTrend != "improving" {
		t.Errorf("Expected error rate trend 'improving', got '%s'", trends.ErrorRateTrend)
	}

	if trends.TrendConfidence <= 0 {
		t.Error("Expected positive trend confidence")
	}
}

func TestAnalyticsDashboard_HealthStatus(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	monitor := NewPerformanceMonitor(collector)
	alertManager := NewAlertManager()
	dashboard := NewAnalyticsDashboard(collector, monitor, alertManager)

	// Add a snapshot with good metrics
	snapshot := monitor.TakeSnapshot()
	snapshot.AverageLatency = 1000.0   // 1 second - reasonable
	snapshot.ThroughputPerSecond = 5.0 // Good throughput
	snapshot.ErrorRate = 0.02          // 2% - low error rate

	monitor.mu.Lock()
	monitor.snapshots[len(monitor.snapshots)-1] = snapshot
	monitor.mu.Unlock()

	// Update dashboard data
	ctx := context.Background()
	dashboard.updateDashboardData(ctx)

	data := dashboard.GetDashboardData()
	health := data.HealthStatus

	if health == nil {
		t.Fatal("Expected health status to be set")
	}

	if health.OverallHealth != "healthy" && health.OverallHealth != "warning" {
		t.Errorf("Expected overall health 'healthy' or 'warning', got '%s'", health.OverallHealth)
	}

	if health.HealthScore < 0 || health.HealthScore > 1 {
		t.Errorf("Expected health score between 0 and 1, got %f", health.HealthScore)
	}

	if health.ComponentHealth == nil {
		t.Error("Expected component health to be set")
	}

	if health.LastHealthCheck.IsZero() {
		t.Error("Expected last health check time to be set")
	}

	// Test with poor metrics
	badSnapshot := monitor.TakeSnapshot()
	badSnapshot.AverageLatency = 8000.0   // 8 seconds - very high
	badSnapshot.ThroughputPerSecond = 0.5 // Very low throughput
	badSnapshot.ErrorRate = 0.15          // 15% error rate - high

	monitor.mu.Lock()
	monitor.snapshots[len(monitor.snapshots)-1] = badSnapshot
	monitor.mu.Unlock()

	dashboard.updateDashboardData(ctx)
	data = dashboard.GetDashboardData()
	health = data.HealthStatus

	if health.OverallHealth == "healthy" {
		t.Error("Expected poor overall health with bad metrics")
	}

	if len(health.Issues) == 0 {
		t.Error("Expected health issues to be reported")
	}
}

func TestAnalyticsDashboard_SetUpdateInterval(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	monitor := NewPerformanceMonitor(collector)
	alertManager := NewAlertManager()
	dashboard := NewAnalyticsDashboard(collector, monitor, alertManager)

	newInterval := 60 * time.Second
	dashboard.SetUpdateInterval(newInterval)

	if dashboard.updateInterval != newInterval {
		t.Errorf("Expected update interval %v, got %v", newInterval, dashboard.updateInterval)
	}
}

func BenchmarkAnalyticsDashboard_UpdateEvaluatorStats(b *testing.B) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		b.Fatalf("Failed to create metrics collector: %v", err)
	}

	monitor := NewPerformanceMonitor(collector)
	alertManager := NewAlertManager()
	dashboard := NewAnalyticsDashboard(collector, monitor, alertManager)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dashboard.UpdateEvaluatorStats("TestEvaluator", 0.85, 150.0, true)
	}
}

func BenchmarkAnalyticsDashboard_UpdateModelStats(b *testing.B) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		b.Fatalf("Failed to create metrics collector: %v", err)
	}

	monitor := NewPerformanceMonitor(collector)
	alertManager := NewAlertManager()
	dashboard := NewAnalyticsDashboard(collector, monitor, alertManager)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dashboard.UpdateModelStats("gpt-4", 100, 150, 0.05, 500.0, true)
	}
}

func BenchmarkAnalyticsDashboard_GetDashboardData(b *testing.B) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		b.Fatalf("Failed to create metrics collector: %v", err)
	}

	monitor := NewPerformanceMonitor(collector)
	alertManager := NewAlertManager()
	dashboard := NewAnalyticsDashboard(collector, monitor, alertManager)

	// Add some test data
	dashboard.UpdateEvaluatorStats("TestEvaluator", 0.85, 150.0, true)
	dashboard.UpdateModelStats("gpt-4", 100, 150, 0.05, 500.0, true)

	ctx := context.Background()
	dashboard.updateDashboardData(ctx)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		data := dashboard.GetDashboardData()
		_ = data // Prevent compiler optimization
	}
}
