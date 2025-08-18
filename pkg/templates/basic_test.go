package templates

import "testing"

func TestEvaluationTemplateBasics(t *testing.T) {
	template := EvaluationTemplate{
		Name:        "Basic Template",
		Description: "Test template",
		Domain:      "test",
		MetricNames: []string{"accuracy", "relevance"},
		Thresholds: map[string]float64{
			"accuracy":  0.8,
			"relevance": 0.7,
		},
		Weights: map[string]float64{
			"accuracy":  0.6,
			"relevance": 0.4,
		},
	}
	
	if template.Name == "" {
		t.Error("Template name should not be empty")
	}
	
	if template.Domain == "" {
		t.Error("Template domain should not be empty")
	}
	
	if len(template.MetricNames) == 0 {
		t.Error("Template should have metric names")
	}
}