package gophereval

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// GEvalBuilder builds a custom G-Eval metric
type GEvalBuilder struct {
	name      string
	criteria  string
	model     Model
	threshold float64
	examples  []GEvalExample
	metadata  map[string]interface{}
}

// GEvalExample represents an example for few-shot learning
type GEvalExample struct {
	Input       string
	Output      string
	Score       int
	Explanation string
}

// NewGEval creates a new G-Eval builder
func NewGEval() *GEvalBuilder {
	return &GEvalBuilder{
		threshold: 0.7,
		examples:  make([]GEvalExample, 0),
		metadata:  make(map[string]interface{}),
	}
}

// Name sets the metric name
func (b *GEvalBuilder) Name(name string) *GEvalBuilder {
	b.name = name
	return b
}

// Criteria sets the evaluation criteria
func (b *GEvalBuilder) Criteria(criteria string) *GEvalBuilder {
	b.criteria = criteria
	return b
}

// Model sets the judge model
func (b *GEvalBuilder) Model(model Model) *GEvalBuilder {
	b.model = model
	return b
}

// Threshold sets the passing threshold
func (b *GEvalBuilder) Threshold(threshold float64) *GEvalBuilder {
	b.threshold = threshold
	return b
}

// AddExample adds a few-shot example
func (b *GEvalBuilder) AddExample(input, output string, score int, explanation string) *GEvalBuilder {
	b.examples = append(b.examples, GEvalExample{
		Input:       input,
		Output:      output,
		Score:       score,
		Explanation: explanation,
	})
	return b
}

// WithMetadata adds metadata to the metric
func (b *GEvalBuilder) WithMetadata(key string, value interface{}) *GEvalBuilder {
	b.metadata[key] = value
	return b
}

// Build creates the configured G-Eval metric
func (b *GEvalBuilder) Build() Metric {
	if b.name == "" {
		b.name = "GEval"
	}
	if b.criteria == "" {
		b.criteria = "The response should be high quality and relevant"
	}
	
	return &GEvalMetric{
		BaseMetric: NewBaseMetric(b.name, b.threshold),
		criteria:   b.criteria,
		model:      b.model,
		examples:   b.examples,
		metadata:   b.metadata,
	}
}

// GEvalMetric implements custom evaluation using LLM-as-judge
type GEvalMetric struct {
	BaseMetric
	criteria string
	model    Model
	examples []GEvalExample
	metadata map[string]interface{}
}

// Evaluate runs the G-Eval metric
func (m *GEvalMetric) Evaluate(ctx context.Context, testCase LLMTestCase) (EvaluationResult, error) {
	start := time.Now()
	
	if m.model == nil {
		return EvaluationResult{}, fmt.Errorf("judge model not configured for G-Eval metric")
	}
	
	// Build the evaluation prompt
	prompt := m.buildPrompt(testCase)
	
	// Get evaluation from judge model
	response, err := m.model.Generate(ctx, prompt)
	if err != nil {
		return EvaluationResult{}, fmt.Errorf("judge model failed: %w", err)
	}
	
	// Parse the response
	score, explanation, err := m.parseResponse(response)
	if err != nil {
		return EvaluationResult{}, fmt.Errorf("failed to parse judge response: %w", err)
	}
	
	// Normalize score to 0-1 range if it's on a 1-5 scale
	normalizedScore := score
	if score > 1.0 {
		normalizedScore = score / 5.0
	}
	
	passed := normalizedScore >= m.threshold
	
	return EvaluationResult{
		Score:       normalizedScore,
		Passed:      passed,
		Explanation: explanation,
		Duration:    time.Since(start),
		Metadata: map[string]interface{}{
			"criteria":      m.criteria,
			"raw_score":     score,
			"judge_model":   m.model.GetModelName(),
			"custom_metadata": m.metadata,
		},
	}, nil
}

// buildPrompt constructs the evaluation prompt
func (m *GEvalMetric) buildPrompt(testCase LLMTestCase) string {
	var sb strings.Builder
	
	sb.WriteString("You are an expert evaluator. Please evaluate the following response based on the given criteria.\n\n")
	
	// Add criteria
	sb.WriteString(fmt.Sprintf("Evaluation Criteria: %s\n\n", m.criteria))
	
	// Add few-shot examples if provided
	if len(m.examples) > 0 {
		sb.WriteString("Examples:\n")
		for i, ex := range m.examples {
			sb.WriteString(fmt.Sprintf("\nExample %d:\n", i+1))
			sb.WriteString(fmt.Sprintf("Input: %s\n", ex.Input))
			sb.WriteString(fmt.Sprintf("Output: %s\n", ex.Output))
			sb.WriteString(fmt.Sprintf("Score: %d/5\n", ex.Score))
			sb.WriteString(fmt.Sprintf("Explanation: %s\n", ex.Explanation))
		}
		sb.WriteString("\n")
	}
	
	// Add the actual test case
	sb.WriteString("Now evaluate this response:\n\n")
	sb.WriteString(fmt.Sprintf("Input: %s\n", testCase.Input))
	sb.WriteString(fmt.Sprintf("Output: %s\n", testCase.ActualOutput))
	
	// Add context if available
	if len(testCase.Context) > 0 {
		sb.WriteString(fmt.Sprintf("\nContext: %s\n", strings.Join(testCase.Context, "; ")))
	}
	
	// Add expected output if available
	if testCase.ExpectedOutput != "" {
		sb.WriteString(fmt.Sprintf("\nExpected Output (for reference): %s\n", testCase.ExpectedOutput))
	}
	
	// Request structured output
	sb.WriteString("\nProvide your evaluation in the following JSON format:\n")
	sb.WriteString(`{
  "score": <integer from 1 to 5>,
  "explanation": "<detailed explanation of your evaluation>"
}`)
	
	return sb.String()
}

// parseResponse extracts score and explanation from judge response
func (m *GEvalMetric) parseResponse(response string) (float64, string, error) {
	// Try to parse as JSON first
	var result struct {
		Score       json.Number `json:"score"`
		Explanation string      `json:"explanation"`
	}
	
	if err := json.Unmarshal([]byte(response), &result); err == nil {
		score, err := result.Score.Float64()
		if err != nil {
			return 0, "", fmt.Errorf("invalid score format: %w", err)
		}
		return score, result.Explanation, nil
	}
	
	// Fallback: try to extract score and explanation from text
	// This is a simple heuristic - in production, you'd want more robust parsing
	lines := strings.Split(response, "\n")
	score := 3.0 // Default middle score
	explanation := response
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(strings.ToLower(line), "score:") {
			// Try to extract number from line
			parts := strings.Split(line, ":")
			if len(parts) >= 2 {
				scoreStr := strings.TrimSpace(parts[1])
				// Remove any "/5" suffix
				scoreStr = strings.Split(scoreStr, "/")[0]
				if s := parseFloat(scoreStr); s > 0 {
					score = s
				}
			}
		}
	}
	
	return score, explanation, nil
}

// parseFloat attempts to parse a float from a string
func parseFloat(s string) float64 {
	// Remove non-numeric characters except . and -
	cleaned := strings.Map(func(r rune) rune {
		if (r >= '0' && r <= '9') || r == '.' || r == '-' {
			return r
		}
		return -1
	}, s)
	
	var f float64
	fmt.Sscanf(cleaned, "%f", &f)
	return f
}

// Faithfulness evaluates if the output is faithful to the provided context
func Faithfulness(threshold float64, judgeModel Model) Metric {
	return NewGEval().
		Name("Faithfulness").
		Criteria("The output should be faithful to the provided context and not include information that contradicts or goes beyond what is stated in the context.").
		Model(judgeModel).
		Threshold(threshold).
		AddExample(
			"What is the capital of France according to the context?",
			"The capital of France is Paris.",
			5,
			"The response is completely faithful to common knowledge about France's capital.",
		).
		Build()
}

// AnswerRelevancy evaluates if the output is relevant to the input
func AnswerRelevancy(threshold float64, judgeModel Model) Metric {
	return NewGEval().
		Name("AnswerRelevancy").
		Criteria("The output should directly address and be relevant to the input question or prompt. It should provide a helpful and on-topic response.").
		Model(judgeModel).
		Threshold(threshold).
		AddExample(
			"How do I make a paper airplane?",
			"To make a paper airplane, start with a rectangular piece of paper. Fold it in half lengthwise, then unfold. Fold the top corners down to meet at the center crease. Then fold the angled edges down to meet the center crease again. Finally, fold the plane in half and create wings by folding each side down to align with the bottom edge.",
			5,
			"The response directly answers the question with clear, relevant instructions.",
		).
		Build()
}

// Coherence evaluates the logical flow and structure of the output
func Coherence(threshold float64, judgeModel Model) Metric {
	return NewGEval().
		Name("Coherence").
		Criteria("The output should be well-structured, logically organized, and flow naturally from one point to the next. Ideas should be connected clearly and the overall message should be easy to follow.").
		Model(judgeModel).
		Threshold(threshold).
		Build()
}