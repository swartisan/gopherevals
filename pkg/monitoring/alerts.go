package monitoring

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/swartisan/gopherevals/pkg/logging"
)

// AlertSeverity represents the severity of an alert
type AlertSeverity string

const (
	SeverityInfo     AlertSeverity = "info"
	SeverityWarning  AlertSeverity = "warning"
	SeverityError    AlertSeverity = "error"
	SeverityCritical AlertSeverity = "critical"
)

// AlertStatus represents the current status of an alert
type AlertStatus string

const (
	StatusActive   AlertStatus = "active"
	StatusResolved AlertStatus = "resolved"
	StatusSilenced AlertStatus = "silenced"
)

// Alert represents a monitoring alert
type Alert struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Severity    AlertSeverity          `json:"severity"`
	Status      AlertStatus            `json:"status"`
	Labels      map[string]string      `json:"labels"`
	Annotations map[string]string      `json:"annotations"`
	StartsAt    time.Time              `json:"starts_at"`
	EndsAt      *time.Time             `json:"ends_at,omitempty"`
	UpdatedAt   time.Time              `json:"updated_at"`
	GeneratorID string                 `json:"generator_id"`
	Value       float64                `json:"value"`
	Threshold   float64                `json:"threshold"`
	Context     map[string]interface{} `json:"context"`
	mu          sync.RWMutex
}

// AlertRule defines conditions that trigger an alert
type AlertRule struct {
	ID          string                                           `json:"id"`
	Name        string                                           `json:"name"`
	Description string                                           `json:"description"`
	Severity    AlertSeverity                                    `json:"severity"`
	Condition   func(ctx context.Context) (bool, float64, error) `json:"-"`
	Threshold   float64                                          `json:"threshold"`
	Labels      map[string]string                                `json:"labels"`
	Annotations map[string]string                                `json:"annotations"`
	Enabled     bool                                             `json:"enabled"`
	Interval    time.Duration                                    `json:"interval"`
}

// AlertHandler handles alert notifications
type AlertHandler interface {
	HandleAlert(ctx context.Context, alert *Alert) error
	Name() string
}

// AlertManager manages alerts and notifications
type AlertManager struct {
	rules    map[string]*AlertRule
	alerts   map[string]*Alert
	handlers []AlertHandler
	logger   logging.Logger
	mu       sync.RWMutex
	stopCh   chan struct{}
	stopped  bool
}

// NewAlertManager creates a new alert manager
func NewAlertManager(logger logging.Logger) *AlertManager {
	return &AlertManager{
		rules:    make(map[string]*AlertRule),
		alerts:   make(map[string]*Alert),
		handlers: make([]AlertHandler, 0),
		logger:   logger,
		stopCh:   make(chan struct{}),
	}
}

// AddRule adds an alert rule
func (am *AlertManager) AddRule(rule *AlertRule) {
	am.mu.Lock()
	defer am.mu.Unlock()

	if rule.ID == "" {
		rule.ID = fmt.Sprintf("rule_%d", time.Now().UnixNano())
	}

	if rule.Interval == 0 {
		rule.Interval = 30 * time.Second
	}

	am.rules[rule.ID] = rule
	am.logger.WithField("rule_id", rule.ID).Info("Added alert rule")
}

// RemoveRule removes an alert rule
func (am *AlertManager) RemoveRule(ruleID string) {
	am.mu.Lock()
	defer am.mu.Unlock()

	delete(am.rules, ruleID)
	am.logger.WithField("rule_id", ruleID).Info("Removed alert rule")
}

// AddHandler adds an alert handler
func (am *AlertManager) AddHandler(handler AlertHandler) {
	am.mu.Lock()
	defer am.mu.Unlock()

	am.handlers = append(am.handlers, handler)
	am.logger.WithField("handler", handler.Name()).Info("Added alert handler")
}

// Start starts the alert manager
func (am *AlertManager) Start(ctx context.Context) error {
	am.mu.Lock()
	if am.stopped {
		am.mu.Unlock()
		return fmt.Errorf("alert manager is stopped")
	}
	am.mu.Unlock()

	go am.run(ctx)
	am.logger.Info("Alert manager started")
	return nil
}

// Stop stops the alert manager
func (am *AlertManager) Stop() {
	am.mu.Lock()
	defer am.mu.Unlock()

	if !am.stopped {
		close(am.stopCh)
		am.stopped = true
		am.logger.Info("Alert manager stopped")
	}
}

// run runs the main alert checking loop
func (am *AlertManager) run(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-am.stopCh:
			return
		case <-ticker.C:
			am.checkRules(ctx)
		}
	}
}

// checkRules evaluates all alert rules
func (am *AlertManager) checkRules(ctx context.Context) {
	am.mu.RLock()
	rules := make([]*AlertRule, 0, len(am.rules))
	for _, rule := range am.rules {
		if rule.Enabled {
			rules = append(rules, rule)
		}
	}
	am.mu.RUnlock()

	for _, rule := range rules {
		go am.evaluateRule(ctx, rule)
	}
}

// evaluateRule evaluates a single alert rule
func (am *AlertManager) evaluateRule(ctx context.Context, rule *AlertRule) {
	logger := am.logger.WithFields(logging.Fields{
		"rule_id":   rule.ID,
		"rule_name": rule.Name,
	})

	triggered, value, err := rule.Condition(ctx)
	if err != nil {
		logger.WithError(err).Error("Failed to evaluate alert rule")
		return
	}

	am.mu.Lock()
	defer am.mu.Unlock()

	alertID := fmt.Sprintf("%s_%s", rule.ID, "alert")
	existingAlert, exists := am.alerts[alertID]

	if triggered {
		if !exists {
			// Create new alert
			alert := &Alert{
				ID:          alertID,
				Name:        rule.Name,
				Description: rule.Description,
				Severity:    rule.Severity,
				Status:      StatusActive,
				Labels:      copyMap(rule.Labels),
				Annotations: copyMap(rule.Annotations),
				StartsAt:    time.Now(),
				UpdatedAt:   time.Now(),
				GeneratorID: rule.ID,
				Value:       value,
				Threshold:   rule.Threshold,
				Context:     make(map[string]interface{}),
			}

			am.alerts[alertID] = alert
			logger.WithFields(logging.Fields{
				"value":     value,
				"threshold": rule.Threshold,
				"severity":  rule.Severity,
			}).Warn("Alert triggered")

			am.notifyHandlers(ctx, alert)
		} else if existingAlert.Status == StatusResolved {
			// Reactivate resolved alert
			existingAlert.mu.Lock()
			existingAlert.Status = StatusActive
			existingAlert.UpdatedAt = time.Now()
			existingAlert.Value = value
			existingAlert.EndsAt = nil
			existingAlert.mu.Unlock()

			logger.WithFields(logging.Fields{
				"value":     value,
				"threshold": rule.Threshold,
			}).Warn("Alert reactivated")

			am.notifyHandlers(ctx, existingAlert)
		}
	} else if exists && existingAlert.Status == StatusActive {
		// Resolve active alert
		now := time.Now()
		existingAlert.mu.Lock()
		existingAlert.Status = StatusResolved
		existingAlert.UpdatedAt = now
		existingAlert.EndsAt = &now
		existingAlert.Value = value
		existingAlert.mu.Unlock()

		logger.WithFields(logging.Fields{
			"value":     value,
			"threshold": rule.Threshold,
			"duration":  now.Sub(existingAlert.StartsAt),
		}).Info("Alert resolved")

		am.notifyHandlers(ctx, existingAlert)
	}
}

// notifyHandlers notifies all registered handlers about an alert
func (am *AlertManager) notifyHandlers(ctx context.Context, alert *Alert) {
	for _, handler := range am.handlers {
		go func(h AlertHandler) {
			if err := h.HandleAlert(ctx, alert); err != nil {
				am.logger.WithError(err).
					WithField("handler", h.Name()).
					WithField("alert_id", alert.ID).
					Error("Failed to handle alert")
			}
		}(handler)
	}
}

// GetActiveAlerts returns all active alerts
func (am *AlertManager) GetActiveAlerts() []*Alert {
	am.mu.RLock()
	defer am.mu.RUnlock()

	alerts := make([]*Alert, 0)
	for _, alert := range am.alerts {
		alert.mu.RLock()
		if alert.Status == StatusActive {
			alerts = append(alerts, alert)
		}
		alert.mu.RUnlock()
	}

	return alerts
}

// GetAllAlerts returns all alerts
func (am *AlertManager) GetAllAlerts() []*Alert {
	am.mu.RLock()
	defer am.mu.RUnlock()

	alerts := make([]*Alert, 0, len(am.alerts))
	for _, alert := range am.alerts {
		alerts = append(alerts, alert)
	}

	return alerts
}

// SilenceAlert silences an alert
func (am *AlertManager) SilenceAlert(alertID string, duration time.Duration) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	alert, exists := am.alerts[alertID]
	if !exists {
		return fmt.Errorf("alert not found: %s", alertID)
	}

	alert.mu.Lock()
	alert.Status = StatusSilenced
	alert.UpdatedAt = time.Now()
	alert.mu.Unlock()

	// Auto-unsilence after duration
	go func() {
		time.Sleep(duration)
		am.mu.Lock()
		defer am.mu.Unlock()

		alert.mu.Lock()
		defer alert.mu.Unlock()
		if alert.Status == StatusSilenced {
			alert.Status = StatusActive
			alert.UpdatedAt = time.Now()
		}
	}()

	return nil
}

// Built-in alert handlers

// LogAlertHandler logs alerts
type LogAlertHandler struct {
	logger logging.Logger
}

// NewLogAlertHandler creates a log alert handler
func NewLogAlertHandler(logger logging.Logger) *LogAlertHandler {
	return &LogAlertHandler{
		logger: logger,
	}
}

func (lah *LogAlertHandler) Name() string {
	return "log"
}

func (lah *LogAlertHandler) HandleAlert(ctx context.Context, alert *Alert) error {
	alert.mu.RLock()
	defer alert.mu.RUnlock()

	logger := lah.logger.WithFields(logging.Fields{
		"alert_id":   alert.ID,
		"alert_name": alert.Name,
		"severity":   alert.Severity,
		"status":     alert.Status,
		"value":      alert.Value,
		"threshold":  alert.Threshold,
		"starts_at":  alert.StartsAt,
	})

	switch alert.Severity {
	case SeverityCritical, SeverityError:
		logger.Error(alert.Description)
	case SeverityWarning:
		logger.Warn(alert.Description)
	default:
		logger.Info(alert.Description)
	}

	return nil
}

// WebhookAlertHandler sends alerts via webhook
type WebhookAlertHandler struct {
	name    string
	url     string
	timeout time.Duration
}

// NewWebhookAlertHandler creates a webhook alert handler
func NewWebhookAlertHandler(name, url string, timeout time.Duration) *WebhookAlertHandler {
	return &WebhookAlertHandler{
		name:    name,
		url:     url,
		timeout: timeout,
	}
}

func (wah *WebhookAlertHandler) Name() string {
	return wah.name
}

func (wah *WebhookAlertHandler) HandleAlert(ctx context.Context, alert *Alert) error {
	// This is a placeholder implementation
	// In a real implementation, you would send HTTP POST to the webhook URL
	return nil
}

// Built-in alert rules

// ErrorRateRule creates an alert rule for error rate
func ErrorRateRule(threshold float64) *AlertRule {
	return &AlertRule{
		Name:        "High Error Rate",
		Description: "Error rate is above threshold",
		Severity:    SeverityError,
		Threshold:   threshold,
		Enabled:     true,
		Interval:    30 * time.Second,
		Condition: func(ctx context.Context) (bool, float64, error) {
			// This is a placeholder - implement actual error rate calculation
			errorRate := 0.05 // 5% error rate
			return errorRate > threshold, errorRate, nil
		},
		Labels: map[string]string{
			"type": "error_rate",
		},
		Annotations: map[string]string{
			"runbook": "https://docs.example.com/runbooks/error-rate",
		},
	}
}

// LatencyRule creates an alert rule for high latency
func LatencyRule(thresholdMs float64) *AlertRule {
	return &AlertRule{
		Name:        "High Latency",
		Description: "Response latency is above threshold",
		Severity:    SeverityWarning,
		Threshold:   thresholdMs,
		Enabled:     true,
		Interval:    30 * time.Second,
		Condition: func(ctx context.Context) (bool, float64, error) {
			// This is a placeholder - implement actual latency calculation
			latency := 250.0 // 250ms
			return latency > thresholdMs, latency, nil
		},
		Labels: map[string]string{
			"type": "latency",
		},
		Annotations: map[string]string{
			"runbook": "https://docs.example.com/runbooks/latency",
		},
	}
}

// MemoryUsageRule creates an alert rule for memory usage
func MemoryUsageRule(thresholdPercent float64) *AlertRule {
	return &AlertRule{
		Name:        "High Memory Usage",
		Description: "Memory usage is above threshold",
		Severity:    SeverityWarning,
		Threshold:   thresholdPercent,
		Enabled:     true,
		Interval:    60 * time.Second,
		Condition: func(ctx context.Context) (bool, float64, error) {
			// This is a placeholder - implement actual memory usage calculation
			memoryPercent := 75.0 // 75% memory usage
			return memoryPercent > thresholdPercent, memoryPercent, nil
		},
		Labels: map[string]string{
			"type": "memory",
		},
		Annotations: map[string]string{
			"runbook": "https://docs.example.com/runbooks/memory",
		},
	}
}

// TokenUsageRule creates an alert rule for token usage
func TokenUsageRule(thresholdPerMinute float64) *AlertRule {
	return &AlertRule{
		Name:        "High Token Usage",
		Description: "Token usage rate is above threshold",
		Severity:    SeverityInfo,
		Threshold:   thresholdPerMinute,
		Enabled:     true,
		Interval:    60 * time.Second,
		Condition: func(ctx context.Context) (bool, float64, error) {
			// This is a placeholder - implement actual token usage calculation
			tokensPerMinute := 1500.0 // 1500 tokens per minute
			return tokensPerMinute > thresholdPerMinute, tokensPerMinute, nil
		},
		Labels: map[string]string{
			"type": "token_usage",
		},
		Annotations: map[string]string{
			"runbook": "https://docs.example.com/runbooks/tokens",
		},
	}
}

// Helper functions

func copyMap(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	result := make(map[string]string, len(m))
	for k, v := range m {
		result[k] = v
	}
	return result
}
