package gophereval

import (
	"context"
	"time"
)

// Observer provides tracing and observability for metrics
type Observer struct {
	enabled bool
	spans   []Span
}

// Span represents a trace span
type Span struct {
	Name      string
	StartTime time.Time
	EndTime   time.Time
	Metadata  map[string]interface{}
}

// NewObserver creates a new observer
func NewObserver(enabled bool) *Observer {
	return &Observer{
		enabled: enabled,
		spans:   make([]Span, 0),
	}
}

// StartSpan begins a new trace span
func (o *Observer) StartSpan(name string) *Span {
	if !o.enabled {
		return &Span{Name: name, StartTime: time.Now()}
	}
	
	span := Span{
		Name:      name,
		StartTime: time.Now(),
		Metadata:  make(map[string]interface{}),
	}
	
	return &span
}

// EndSpan completes a trace span
func (o *Observer) EndSpan(span *Span) {
	if !o.enabled || span == nil {
		return
	}
	
	span.EndTime = time.Now()
	o.spans = append(o.spans, *span)
}

// Observe is a decorator for adding observability to metric evaluation
func Observe(metric Metric) Metric {
	return &ObservedMetric{
		inner:    metric,
		observer: NewObserver(true),
	}
}

// ObservedMetric wraps a metric with observability
type ObservedMetric struct {
	inner    Metric
	observer *Observer
}

// Evaluate runs the metric with tracing
func (m *ObservedMetric) Evaluate(ctx context.Context, testCase LLMTestCase) (EvaluationResult, error) {
	span := m.observer.StartSpan(m.inner.Name())
	defer m.observer.EndSpan(span)
	
	result, err := m.inner.Evaluate(ctx, testCase)
	
	if span != nil {
		span.Metadata["score"] = result.Score
		span.Metadata["passed"] = result.Passed
		if err != nil {
			span.Metadata["error"] = err.Error()
		}
	}
	
	return result, err
}

// Name returns the metric name
func (m *ObservedMetric) Name() string {
	return m.inner.Name()
}

// SetThreshold sets the threshold
func (m *ObservedMetric) SetThreshold(threshold float64) Metric {
	m.inner.SetThreshold(threshold)
	return m
}

// Threshold returns the threshold
func (m *ObservedMetric) Threshold() float64 {
	return m.inner.Threshold()
}