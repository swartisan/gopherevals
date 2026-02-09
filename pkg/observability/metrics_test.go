package observability

import (
	"context"
	"sync"
	"testing"
	"time"

	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
)

func TestNewMetricsCollector(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	if collector == nil {
		t.Fatal("Expected non-nil metrics collector")
	}

	if collector.meter == nil {
		t.Error("Expected meter to be initialized")
	}

	if collector.evaluationCounter == nil {
		t.Error("Expected evaluation counter to be initialized")
	}

	if collector.evaluationDuration == nil {
		t.Error("Expected evaluation duration histogram to be initialized")
	}
}

func TestMetricsCollector_RecordEvaluation(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	ctx := context.Background()
	duration := 500 * time.Millisecond

	// Should not panic
	collector.RecordEvaluation(ctx, "TestEvaluator", "gpt-4", "test-dataset", duration, true)

	// Check that evaluations in period was incremented
	collector.mu.RLock()
	evaluationsInPeriod := collector.evaluationsInPeriod
	collector.mu.RUnlock()

	if evaluationsInPeriod != 1 {
		t.Errorf("Expected evaluations in period to be 1, got %d", evaluationsInPeriod)
	}
}

func TestMetricsCollector_RecordTokenUsage(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	ctx := context.Background()

	// Should not panic
	collector.RecordTokenUsage(ctx, "gpt-4", 100, 150)
}

func TestMetricsCollector_RecordCost(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	ctx := context.Background()
	cost := 0.05

	// Should not panic
	collector.RecordCost(ctx, "gpt-4", cost)
}

func TestMetricsCollector_RecordError(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	ctx := context.Background()

	// Should not panic
	collector.RecordError(ctx, "timeout", "openai_client")
}

func TestMetricsCollector_RecordEvaluatorScore(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	ctx := context.Background()
	score := 0.85

	// Should not panic
	collector.RecordEvaluatorScore(ctx, "Faithfulness", score)
}

func TestMetricsCollector_ActiveEvaluations(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	// Initially should be 0
	collector.mu.RLock()
	initial := collector.activeEvalCount
	collector.mu.RUnlock()

	if initial != 0 {
		t.Errorf("Expected initial active evaluations to be 0, got %d", initial)
	}

	// Start an evaluation
	collector.StartEvaluation()

	collector.mu.RLock()
	afterStart := collector.activeEvalCount
	collector.mu.RUnlock()

	if afterStart != 1 {
		t.Errorf("Expected active evaluations to be 1 after start, got %d", afterStart)
	}

	// End the evaluation
	collector.EndEvaluation()

	collector.mu.RLock()
	afterEnd := collector.activeEvalCount
	collector.mu.RUnlock()

	if afterEnd != 0 {
		t.Errorf("Expected active evaluations to be 0 after end, got %d", afterEnd)
	}
}

func TestMetricsCollector_EndEvaluationUnderflow(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	// End evaluation when none are active (should not go negative)
	collector.EndEvaluation()

	collector.mu.RLock()
	count := collector.activeEvalCount
	collector.mu.RUnlock()

	if count != 0 {
		t.Errorf("Expected active evaluations to remain 0, got %d", count)
	}
}

func TestNewPerformanceMonitor(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	monitor := NewPerformanceMonitor(collector)

	if monitor == nil {
		t.Fatal("Expected non-nil performance monitor")
	}

	if monitor.metricsCollector != collector {
		t.Error("Expected metrics collector to be set")
	}

	if monitor.startTime.IsZero() {
		t.Error("Expected start time to be set")
	}

	if monitor.maxSnapshots != 1000 {
		t.Errorf("Expected max snapshots to be 1000, got %d", monitor.maxSnapshots)
	}

	if len(monitor.snapshots) != 0 {
		t.Error("Expected empty snapshots initially")
	}
}

func TestPerformanceMonitor_TakeSnapshot(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	monitor := NewPerformanceMonitor(collector)

	snapshot := monitor.TakeSnapshot()

	if snapshot.Timestamp.IsZero() {
		t.Error("Expected snapshot timestamp to be set")
	}

	if snapshot.UptimeSeconds <= 0 {
		t.Error("Expected positive uptime seconds")
	}

	// Check that snapshot was added to history
	if len(monitor.snapshots) != 1 {
		t.Errorf("Expected 1 snapshot in history, got %d", len(monitor.snapshots))
	}
}

func TestPerformanceMonitor_GetRecentSnapshots(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	monitor := NewPerformanceMonitor(collector)

	// Add multiple snapshots
	for i := 0; i < 5; i++ {
		monitor.TakeSnapshot()
		time.Sleep(1 * time.Millisecond) // Ensure different timestamps
	}

	// Get recent snapshots
	recent := monitor.GetRecentSnapshots(3)

	if len(recent) != 3 {
		t.Errorf("Expected 3 recent snapshots, got %d", len(recent))
	}

	// Should be the most recent ones (last 3)
	for i := 0; i < 2; i++ {
		if recent[i].Timestamp.After(recent[i+1].Timestamp) {
			t.Error("Expected snapshots to be in chronological order")
		}
	}

	// Test getting all snapshots
	all := monitor.GetRecentSnapshots(0)
	if len(all) != 5 {
		t.Errorf("Expected all 5 snapshots, got %d", len(all))
	}

	// Test getting more than available
	more := monitor.GetRecentSnapshots(10)
	if len(more) != 5 {
		t.Errorf("Expected 5 snapshots (max available), got %d", len(more))
	}
}

func TestPerformanceMonitor_GetPerformanceSummary(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	monitor := NewPerformanceMonitor(collector)

	// Empty summary initially
	summary := monitor.GetPerformanceSummary()
	if summary.SnapshotCount != 0 {
		t.Error("Expected empty summary initially")
	}

	// Add some snapshots with mock data
	for i := 0; i < 3; i++ {
		snapshot := monitor.TakeSnapshot()
		// Manually set some values for testing
		snapshot.AverageLatency = float64(100 + i*50)
		snapshot.ThroughputPerSecond = float64(10 + i*5)
		snapshot.ErrorRate = 0.01 * float64(i)
		snapshot.TotalEvaluations = int64(100 + i*20)
		snapshot.TotalTokensConsumed = int64(1000 + i*500)
		snapshot.TotalCost = 0.1 * float64(i+1)

		// Update the snapshot in the history
		monitor.mu.Lock()
		monitor.snapshots[len(monitor.snapshots)-1] = snapshot
		monitor.mu.Unlock()
	}

	summary = monitor.GetPerformanceSummary()

	if summary.SnapshotCount != 3 {
		t.Errorf("Expected snapshot count 3, got %d", summary.SnapshotCount)
	}

	if summary.RecentSnapshotCount != 3 {
		t.Errorf("Expected recent snapshot count 3, got %d", summary.RecentSnapshotCount)
	}

	if summary.UptimeSeconds <= 0 {
		t.Error("Expected positive uptime seconds")
	}
}

func TestPerformanceMonitor_SnapshotRingBuffer(t *testing.T) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		t.Fatalf("Failed to create metrics collector: %v", err)
	}

	monitor := NewPerformanceMonitor(collector)
	monitor.maxSnapshots = 3 // Set small limit for testing

	// Add more snapshots than the limit
	for i := 0; i < 5; i++ {
		monitor.TakeSnapshot()
	}

	// Should only keep the last 3
	if len(monitor.snapshots) != 3 {
		t.Errorf("Expected 3 snapshots (ring buffer limit), got %d", len(monitor.snapshots))
	}
}

func TestNewAlertManager(t *testing.T) {
	manager := NewAlertManager()

	if manager == nil {
		t.Fatal("Expected non-nil alert manager")
	}

	if len(manager.rules) != 0 {
		t.Error("Expected empty rules initially")
	}

	if len(manager.callbacks) != 0 {
		t.Error("Expected empty callbacks initially")
	}
}

func TestAlertManager_AddRule(t *testing.T) {
	manager := NewAlertManager()

	rule := AlertRule{
		Name:        "Test Rule",
		Description: "Test rule description",
		Condition:   AlertHighLatency,
		Threshold:   1000.0,
		Enabled:     true,
	}

	manager.AddRule(rule)

	rules := manager.GetRules()
	if len(rules) != 1 {
		t.Errorf("Expected 1 rule, got %d", len(rules))
	}

	if rules[0].Name != "Test Rule" {
		t.Errorf("Expected rule name 'Test Rule', got %s", rules[0].Name)
	}
}

func TestAlertManager_AddCallback(t *testing.T) {
	manager := NewAlertManager()

	callback := func(alert Alert) {
		// Test callback function
	}

	manager.AddCallback(callback)

	if len(manager.callbacks) != 1 {
		t.Errorf("Expected 1 callback, got %d", len(manager.callbacks))
	}
}

func TestAlertManager_CheckAlerts(t *testing.T) {
	manager := NewAlertManager()

	// Add a rule that should trigger
	rule := AlertRule{
		Name:        "High Latency Test",
		Description: "Test high latency alert",
		Condition:   AlertHighLatency,
		Threshold:   100.0, // 100ms threshold
		Enabled:     true,
	}
	manager.AddRule(rule)

	// Add callback to capture alerts
	var triggeredAlerts []Alert
	var mu sync.Mutex
	callback := func(alert Alert) {
		mu.Lock()
		defer mu.Unlock()
		triggeredAlerts = append(triggeredAlerts, alert)
	}
	manager.AddCallback(callback)

	// Create snapshot that should trigger the alert
	snapshot := PerformanceSnapshot{
		Timestamp:           time.Now(),
		AverageLatency:      200.0, // Above threshold
		ThroughputPerSecond: 10.0,
		ErrorRate:           0.01,
	}

	manager.CheckAlerts(snapshot)

	// Give goroutine time to execute
	time.Sleep(10 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()

	if len(triggeredAlerts) != 1 {
		t.Errorf("Expected 1 triggered alert, got %d", len(triggeredAlerts))
	}

	if len(triggeredAlerts) > 0 {
		alert := triggeredAlerts[0]
		if alert.RuleName != "High Latency Test" {
			t.Errorf("Expected alert rule name 'High Latency Test', got %s", alert.RuleName)
		}

		if alert.Value != 200.0 {
			t.Errorf("Expected alert value 200.0, got %f", alert.Value)
		}

		if alert.Threshold != 100.0 {
			t.Errorf("Expected alert threshold 100.0, got %f", alert.Threshold)
		}

		if alert.Severity != "warning" {
			t.Errorf("Expected alert severity 'warning', got %s", alert.Severity)
		}
	}
}

func TestAlertManager_CheckAlertsDisabledRule(t *testing.T) {
	manager := NewAlertManager()

	// Add disabled rule
	rule := AlertRule{
		Name:        "Disabled Rule",
		Description: "This rule is disabled",
		Condition:   AlertHighLatency,
		Threshold:   50.0,
		Enabled:     false, // Disabled
	}
	manager.AddRule(rule)

	// Add callback
	alertTriggered := false
	var mu sync.Mutex
	callback := func(alert Alert) {
		mu.Lock()
		defer mu.Unlock()
		alertTriggered = true
	}
	manager.AddCallback(callback)

	// Create snapshot that would trigger if enabled
	snapshot := PerformanceSnapshot{
		AverageLatency: 100.0, // Above threshold
	}

	manager.CheckAlerts(snapshot)

	// Give goroutine time
	time.Sleep(10 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	if alertTriggered {
		t.Error("Expected disabled rule not to trigger alert")
	}
}

func TestAlertManager_RemoveRule(t *testing.T) {
	manager := NewAlertManager()

	rule1 := AlertRule{Name: "Rule 1", Condition: AlertHighLatency, Threshold: 100, Enabled: true}
	rule2 := AlertRule{Name: "Rule 2", Condition: AlertHighErrorRate, Threshold: 0.05, Enabled: true}

	manager.AddRule(rule1)
	manager.AddRule(rule2)

	// Remove rule1
	removed := manager.RemoveRule("Rule 1")
	if !removed {
		t.Error("Expected to successfully remove Rule 1")
	}

	rules := manager.GetRules()
	if len(rules) != 1 {
		t.Errorf("Expected 1 rule after removal, got %d", len(rules))
	}

	if rules[0].Name != "Rule 2" {
		t.Errorf("Expected remaining rule to be 'Rule 2', got %s", rules[0].Name)
	}

	// Try to remove non-existent rule
	removed = manager.RemoveRule("Non-existent")
	if removed {
		t.Error("Expected removal of non-existent rule to return false")
	}
}

func TestAlertManager_EnableRule(t *testing.T) {
	manager := NewAlertManager()

	rule := AlertRule{Name: "Test Rule", Condition: AlertHighLatency, Threshold: 100, Enabled: true}
	manager.AddRule(rule)

	// Disable the rule
	success := manager.EnableRule("Test Rule", false)
	if !success {
		t.Error("Expected to successfully disable rule")
	}

	rules := manager.GetRules()
	if rules[0].Enabled {
		t.Error("Expected rule to be disabled")
	}

	// Enable the rule
	success = manager.EnableRule("Test Rule", true)
	if !success {
		t.Error("Expected to successfully enable rule")
	}

	rules = manager.GetRules()
	if !rules[0].Enabled {
		t.Error("Expected rule to be enabled")
	}

	// Try to enable non-existent rule
	success = manager.EnableRule("Non-existent", true)
	if success {
		t.Error("Expected enabling non-existent rule to return false")
	}
}

func TestAlertManager_GetSeverity(t *testing.T) {
	manager := NewAlertManager()

	testCases := []struct {
		condition AlertCondition
		expected  string
	}{
		{AlertHighLatency, "warning"},
		{AlertLowThroughput, "warning"},
		{AlertHighErrorRate, "critical"},
		{AlertSystemOverload, "critical"},
		{AlertHighCost, "info"},
		{AlertLowQualityScore, "info"},
	}

	for _, tc := range testCases {
		severity := manager.getSeverity(tc.condition)
		if severity != tc.expected {
			t.Errorf("Expected severity %s for condition %s, got %s", tc.expected, tc.condition, severity)
		}
	}
}

func TestDefaultAlertRules(t *testing.T) {
	rules := DefaultAlertRules()

	if len(rules) != 5 {
		t.Errorf("Expected 5 default alert rules, got %d", len(rules))
	}

	// Check that all required alert types are present
	foundConditions := make(map[AlertCondition]bool)
	for _, rule := range rules {
		foundConditions[rule.Condition] = true
	}

	expectedConditions := []AlertCondition{
		AlertHighLatency,
		AlertHighErrorRate,
		AlertLowThroughput,
		AlertSystemOverload,
		AlertHighCost,
	}

	for _, condition := range expectedConditions {
		if !foundConditions[condition] {
			t.Errorf("Expected to find default rule for condition %s", condition)
		}
	}

	// Check that some rules are enabled by default
	enabledCount := 0
	for _, rule := range rules {
		if rule.Enabled {
			enabledCount++
		}
	}

	if enabledCount == 0 {
		t.Error("Expected at least some rules to be enabled by default")
	}
}

func TestAlertManager_MultipleConditions(t *testing.T) {
	manager := NewAlertManager()

	// Add rules for different conditions
	rules := []AlertRule{
		{Name: "Latency", Condition: AlertHighLatency, Threshold: 1000, Enabled: true},
		{Name: "Error Rate", Condition: AlertHighErrorRate, Threshold: 0.05, Enabled: true},
		{Name: "Throughput", Condition: AlertLowThroughput, Threshold: 5.0, Enabled: true},
		{Name: "Cost", Condition: AlertHighCost, Threshold: 1.0, Enabled: true},
		{Name: "System Load", Condition: AlertSystemOverload, Threshold: 50, Enabled: true},
	}

	for _, rule := range rules {
		manager.AddRule(rule)
	}

	// Create snapshot that triggers multiple alerts
	snapshot := PerformanceSnapshot{
		AverageLatency:      1500.0, // Triggers latency alert
		ErrorRate:           0.08,   // Triggers error rate alert
		ThroughputPerSecond: 2.0,    // Triggers throughput alert
		TotalCost:           1.5,    // Triggers cost alert
		ActiveEvaluations:   60,     // Triggers system overload alert
	}

	var triggeredAlerts []Alert
	var mu sync.Mutex
	callback := func(alert Alert) {
		mu.Lock()
		defer mu.Unlock()
		triggeredAlerts = append(triggeredAlerts, alert)
	}
	manager.AddCallback(callback)

	manager.CheckAlerts(snapshot)

	// Give goroutines time to execute
	time.Sleep(100 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()

	if len(triggeredAlerts) != 5 {
		t.Errorf("Expected 5 triggered alerts, got %d", len(triggeredAlerts))
	}
}

func BenchmarkMetricsCollector(b *testing.B) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		b.Fatalf("Failed to create metrics collector: %v", err)
	}

	ctx := context.Background()
	duration := 100 * time.Millisecond

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		collector.RecordEvaluation(ctx, "BenchmarkEvaluator", "test-model", "test-dataset", duration, true)
		collector.RecordTokenUsage(ctx, "test-model", 50, 75)
		collector.RecordCost(ctx, "test-model", 0.01)
		collector.RecordError(ctx, "timeout", "test_component")
		collector.RecordEvaluatorScore(ctx, "TestEvaluator", 0.85)
	}
}

func BenchmarkPerformanceMonitor(b *testing.B) {
	meterProvider := sdkmetric.NewMeterProvider()
	collector, err := NewMetricsCollector(meterProvider)
	if err != nil {
		b.Fatalf("Failed to create metrics collector: %v", err)
	}

	monitor := NewPerformanceMonitor(collector)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		monitor.TakeSnapshot()
	}
}

func BenchmarkAlertManager(b *testing.B) {
	manager := NewAlertManager()

	// Add default rules
	for _, rule := range DefaultAlertRules() {
		manager.AddRule(rule)
	}

	// Add callback
	manager.AddCallback(func(alert Alert) {
		// Do nothing - just for benchmarking
	})

	snapshot := PerformanceSnapshot{
		AverageLatency:      500.0,
		ErrorRate:           0.02,
		ThroughputPerSecond: 15.0,
		TotalCost:           0.5,
		ActiveEvaluations:   25,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		manager.CheckAlerts(snapshot)
	}
}
