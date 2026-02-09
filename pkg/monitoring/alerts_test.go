package monitoring

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/swartisan/gopherevals/pkg/logging"
)

func TestNewAlertManager(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	am := NewAlertManager(logger)
	assert.NotNil(t, am)
	assert.NotNil(t, am.rules)
	assert.NotNil(t, am.alerts)
	assert.NotNil(t, am.handlers)
	assert.NotNil(t, am.logger)
	assert.NotNil(t, am.stopCh)
	assert.False(t, am.stopped)
}

func TestAlertManagerAddRemoveRule(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	am := NewAlertManager(logger)

	// Create test rule
	rule := &AlertRule{
		ID:          "test-rule",
		Name:        "Test Rule",
		Description: "Test alert rule",
		Severity:    SeverityWarning,
		Condition: func(ctx context.Context) (bool, float64, error) {
			return false, 0.0, nil
		},
		Threshold: 10.0,
		Enabled:   true,
	}

	// Add rule
	am.AddRule(rule)
	assert.Len(t, am.rules, 1)
	assert.Contains(t, am.rules, "test-rule")
	assert.Equal(t, 30*time.Second, am.rules["test-rule"].Interval) // Default interval

	// Remove rule
	am.RemoveRule("test-rule")
	assert.Len(t, am.rules, 0)
}

func TestAlertManagerAddHandler(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	am := NewAlertManager(logger)
	handler := &mockAlertHandler{name: "test-handler"}

	am.AddHandler(handler)
	assert.Len(t, am.handlers, 1)
}

func TestAlertManagerRuleWithoutID(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	am := NewAlertManager(logger)

	// Create rule without ID
	rule := &AlertRule{
		Name:        "Test Rule",
		Description: "Test alert rule",
		Severity:    SeverityWarning,
		Condition: func(ctx context.Context) (bool, float64, error) {
			return false, 0.0, nil
		},
		Enabled: true,
	}

	am.AddRule(rule)
	assert.Len(t, am.rules, 1)

	// ID should be auto-generated
	for id := range am.rules {
		assert.NotEmpty(t, id)
		assert.Contains(t, id, "rule_")
	}
}

func TestAlertEvaluation(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	am := NewAlertManager(logger)
	handler := &mockAlertHandler{name: "test-handler"}
	am.AddHandler(handler)

	triggered := false
	rule := &AlertRule{
		ID:          "test-rule",
		Name:        "Test Rule",
		Description: "Test alert rule",
		Severity:    SeverityWarning,
		Condition: func(ctx context.Context) (bool, float64, error) {
			return triggered, 15.0, nil
		},
		Threshold: 10.0,
		Enabled:   true,
		Interval:  100 * time.Millisecond,
	}

	am.AddRule(rule)
	ctx := context.Background()

	// Initially no alerts
	alerts := am.GetActiveAlerts()
	assert.Len(t, alerts, 0)

	// Trigger the condition
	triggered = true
	am.evaluateRule(ctx, rule)

	// Wait for async handlers to complete
	time.Sleep(10 * time.Millisecond)

	// Should have one active alert
	alerts = am.GetActiveAlerts()
	assert.Len(t, alerts, 1)
	assert.Equal(t, StatusActive, alerts[0].Status)
	assert.Equal(t, 15.0, alerts[0].Value)
	assert.Equal(t, 10.0, alerts[0].Threshold)

	// Handler should have been called
	handler.mu.RLock()
	assert.Len(t, handler.alerts, 1)
	handler.mu.RUnlock()

	// Resolve the condition
	triggered = false
	am.evaluateRule(ctx, rule)

	// Wait for async handlers to complete
	time.Sleep(10 * time.Millisecond)

	// Alert should be resolved
	allAlerts := am.GetAllAlerts()
	assert.Len(t, allAlerts, 1)
	assert.Equal(t, StatusResolved, allAlerts[0].Status)
	assert.NotNil(t, allAlerts[0].EndsAt)

	// Handler should have been called again
	handler.mu.RLock()
	assert.Len(t, handler.alerts, 2) // Both trigger and resolve
	handler.mu.RUnlock()
}

func TestAlertReactivation(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	am := NewAlertManager(logger)
	handler := &mockAlertHandler{name: "test-handler"}
	am.AddHandler(handler)

	triggered := false
	rule := &AlertRule{
		ID:          "test-rule",
		Name:        "Test Rule",
		Description: "Test alert rule",
		Severity:    SeverityWarning,
		Condition: func(ctx context.Context) (bool, float64, error) {
			return triggered, 15.0, nil
		},
		Threshold: 10.0,
		Enabled:   true,
	}

	am.AddRule(rule)
	ctx := context.Background()

	// Trigger -> Resolve -> Trigger again
	triggered = true
	am.evaluateRule(ctx, rule)
	triggered = false
	am.evaluateRule(ctx, rule)
	triggered = true
	am.evaluateRule(ctx, rule)

	// Wait for async handlers to complete
	time.Sleep(15 * time.Millisecond)

	// Should have one active alert (reactivated)
	activeAlerts := am.GetActiveAlerts()
	assert.Len(t, activeAlerts, 1)
	assert.Equal(t, StatusActive, activeAlerts[0].Status)
	assert.Nil(t, activeAlerts[0].EndsAt)

	// Handler should have been called 3 times (trigger, resolve, reactivate)
	handler.mu.RLock()
	assert.Len(t, handler.alerts, 3)
	handler.mu.RUnlock()
}

func TestAlertSilencing(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	am := NewAlertManager(logger)

	// Create an active alert
	alert := &Alert{
		ID:        "test-alert",
		Name:      "Test Alert",
		Status:    StatusActive,
		StartsAt:  time.Now(),
		UpdatedAt: time.Now(),
	}
	am.alerts[alert.ID] = alert

	// Silence the alert
	err = am.SilenceAlert(alert.ID, 100*time.Millisecond)
	assert.NoError(t, err)

	alert.mu.RLock()
	status := alert.Status
	alert.mu.RUnlock()
	assert.Equal(t, StatusSilenced, status)

	// Wait for auto-unsilence
	time.Sleep(150 * time.Millisecond)

	alert.mu.RLock()
	status = alert.Status
	alert.mu.RUnlock()
	assert.Equal(t, StatusActive, status)
}

func TestAlertSilencingNonExistentAlert(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	am := NewAlertManager(logger)

	err = am.SilenceAlert("non-existent", time.Second)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "alert not found")
}

func TestAlertManagerStartStop(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	am := NewAlertManager(logger)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start alert manager
	err = am.Start(ctx)
	assert.NoError(t, err)

	// Stop alert manager
	am.Stop()
	assert.True(t, am.stopped)

	// Starting stopped alert manager should fail
	err = am.Start(ctx)
	assert.Error(t, err)
}

func TestLogAlertHandler(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	handler := NewLogAlertHandler(logger)
	assert.NotNil(t, handler)
	assert.Equal(t, "log", handler.Name())

	ctx := context.Background()
	alert := &Alert{
		ID:          "test-alert",
		Name:        "Test Alert",
		Description: "Test description",
		Severity:    SeverityError,
		Status:      StatusActive,
		Value:       15.0,
		Threshold:   10.0,
		StartsAt:    time.Now(),
	}

	// Should not panic
	assert.NotPanics(t, func() {
		err := handler.HandleAlert(ctx, alert)
		assert.NoError(t, err)
	})
}

func TestWebhookAlertHandler(t *testing.T) {
	handler := NewWebhookAlertHandler("webhook", "https://example.com/webhook", 5*time.Second)
	assert.NotNil(t, handler)
	assert.Equal(t, "webhook", handler.Name())

	ctx := context.Background()
	alert := &Alert{
		ID:          "test-alert",
		Name:        "Test Alert",
		Description: "Test description",
		Severity:    SeverityError,
		Status:      StatusActive,
		Value:       15.0,
		Threshold:   10.0,
		StartsAt:    time.Now(),
	}

	// Should not panic (placeholder implementation)
	assert.NotPanics(t, func() {
		err := handler.HandleAlert(ctx, alert)
		assert.NoError(t, err)
	})
}

func TestBuiltInAlertRules(t *testing.T) {
	tests := []struct {
		name      string
		ruleFunc  func(float64) *AlertRule
		threshold float64
	}{
		{
			name:      "ErrorRateRule",
			ruleFunc:  ErrorRateRule,
			threshold: 0.05,
		},
		{
			name:      "LatencyRule",
			ruleFunc:  LatencyRule,
			threshold: 200.0,
		},
		{
			name:      "MemoryUsageRule",
			ruleFunc:  MemoryUsageRule,
			threshold: 80.0,
		},
		{
			name:      "TokenUsageRule",
			ruleFunc:  TokenUsageRule,
			threshold: 1000.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := tt.ruleFunc(tt.threshold)
			assert.NotNil(t, rule)
			assert.NotEmpty(t, rule.Name)
			assert.NotEmpty(t, rule.Description)
			assert.Equal(t, tt.threshold, rule.Threshold)
			assert.True(t, rule.Enabled)
			assert.NotNil(t, rule.Condition)
			assert.NotNil(t, rule.Labels)
			assert.NotNil(t, rule.Annotations)

			// Test condition function
			ctx := context.Background()
			triggered, value, err := rule.Condition(ctx)
			assert.NoError(t, err)
			assert.IsType(t, true, triggered) // bool type
			assert.IsType(t, 0.0, value)      // float64 type
		})
	}
}

func TestAlertConcurrency(t *testing.T) {
	logger, err := logging.NewLogger(nil)
	require.NoError(t, err)

	am := NewAlertManager(logger)
	handler := &mockAlertHandler{name: "concurrent-handler"}
	am.AddHandler(handler)

	// Add multiple rules
	for i := 0; i < 5; i++ {
		rule := &AlertRule{
			ID:          "rule-" + string(rune('a'+i)),
			Name:        "Concurrent Rule",
			Description: "Concurrent test rule",
			Severity:    SeverityWarning,
			Condition: func(ctx context.Context) (bool, float64, error) {
				return true, 15.0, nil
			},
			Threshold: 10.0,
			Enabled:   true,
		}
		am.AddRule(rule)
	}

	ctx := context.Background()
	var wg sync.WaitGroup

	// Evaluate rules concurrently
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				am.checkRules(ctx)
				time.Sleep(time.Millisecond)
			}
		}(i)
	}

	wg.Wait()

	// Should have alerts (exact count may vary due to concurrency)
	alerts := am.GetActiveAlerts()
	assert.GreaterOrEqual(t, len(alerts), 1)
}

func TestCopyMap(t *testing.T) {
	original := map[string]string{
		"key1": "value1",
		"key2": "value2",
	}

	copied := copyMap(original)
	assert.Equal(t, original, copied)

	// Verify they are independent copies by modifying original
	original["key3"] = "value3"
	assert.NotEqual(t, original, copied) // Copied map unchanged
	assert.Len(t, copied, 2)             // Original copy should still have 2 elements

	// Test nil map
	nilCopy := copyMap(nil)
	assert.Nil(t, nilCopy)

	// Test empty map
	empty := make(map[string]string)
	emptyCopy := copyMap(empty)
	assert.Equal(t, empty, emptyCopy)
	assert.Len(t, emptyCopy, 0) // Verify it's also empty
}

// Mock alert handler for testing
type mockAlertHandler struct {
	name   string
	alerts []*Alert
	mu     sync.RWMutex
}

func (m *mockAlertHandler) Name() string {
	return m.name
}

func (m *mockAlertHandler) HandleAlert(ctx context.Context, alert *Alert) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.alerts = append(m.alerts, alert)
	return nil
}

// Benchmark tests

func BenchmarkAlertEvaluation(b *testing.B) {
	logger, err := logging.NewLogger(nil)
	require.NoError(b, err)

	am := NewAlertManager(logger)
	rule := &AlertRule{
		ID:          "bench-rule",
		Name:        "Benchmark Rule",
		Description: "Benchmark test rule",
		Severity:    SeverityWarning,
		Condition: func(ctx context.Context) (bool, float64, error) {
			return true, 15.0, nil
		},
		Threshold: 10.0,
		Enabled:   true,
	}

	am.AddRule(rule)
	ctx := context.Background()

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		am.evaluateRule(ctx, rule)
	}
}

func BenchmarkAlertHandling(b *testing.B) {
	logger, err := logging.NewLogger(nil)
	require.NoError(b, err)

	handler := NewLogAlertHandler(logger)
	ctx := context.Background()
	alert := &Alert{
		ID:          "bench-alert",
		Name:        "Benchmark Alert",
		Description: "Benchmark test alert",
		Severity:    SeverityError,
		Status:      StatusActive,
		Value:       15.0,
		Threshold:   10.0,
		StartsAt:    time.Now(),
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		handler.HandleAlert(ctx, alert)
	}
}
