package streaming

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/swartisan/gopherevals/pkg/core"
	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/logging"
)

// StreamingEvaluator performs real-time evaluation of streaming responses
type StreamingEvaluator struct {
	evaluators      []core.Evaluator
	chunkSize       int
	evaluationDelay time.Duration
	logger          logging.Logger
	mu              sync.RWMutex
}

// StreamingEvaluatorConfig configures the streaming evaluator
type StreamingEvaluatorConfig struct {
	ChunkSize       int           // Size of text chunks to evaluate
	EvaluationDelay time.Duration // Delay between evaluations
	BufferSize      int           // Size of internal buffers
}

// DefaultStreamingConfig returns default streaming configuration
func DefaultStreamingConfig() *StreamingEvaluatorConfig {
	return &StreamingEvaluatorConfig{
		ChunkSize:       500, // 500 characters per chunk
		EvaluationDelay: 100 * time.Millisecond,
		BufferSize:      1000,
	}
}

// NewStreamingEvaluator creates a new streaming evaluator
func NewStreamingEvaluator(evaluators []core.Evaluator, config *StreamingEvaluatorConfig) *StreamingEvaluator {
	if config == nil {
		config = DefaultStreamingConfig()
	}

	return &StreamingEvaluator{
		evaluators:      evaluators,
		chunkSize:       config.ChunkSize,
		evaluationDelay: config.EvaluationDelay,
		logger:          logging.GetGlobalLogger(),
	}
}

// StreamToken represents a token in the streaming response
type StreamToken struct {
	Text      string    `json:"text"`
	Timestamp time.Time `json:"timestamp"`
	TokenID   int64     `json:"token_id"`
	IsLast    bool      `json:"is_last"`
}

// StreamEvaluation represents an evaluation at a point in the stream
type StreamEvaluation struct {
	Timestamp  time.Time              `json:"timestamp"`
	TokenCount int                    `json:"token_count"`
	CharCount  int                    `json:"char_count"`
	Content    string                 `json:"content"`
	Scores     map[string]float64     `json:"scores"`
	Metadata   map[string]interface{} `json:"metadata"`
	Trends     map[string][]float64   `json:"trends"`
	Alerts     []StreamAlert          `json:"alerts"`
}

// StreamAlert represents an alert during streaming evaluation
type StreamAlert struct {
	Type        string    `json:"type"`
	Severity    string    `json:"severity"`
	Message     string    `json:"message"`
	Timestamp   time.Time `json:"timestamp"`
	Evaluator   string    `json:"evaluator"`
	Threshold   float64   `json:"threshold"`
	ActualValue float64   `json:"actual_value"`
}

// StreamResult contains the final results of streaming evaluation
type StreamResult struct {
	Input        string               `json:"input"`
	Context      string               `json:"context"`
	FinalContent string               `json:"final_content"`
	Duration     time.Duration        `json:"duration"`
	TokenCount   int                  `json:"token_count"`
	CharCount    int                  `json:"char_count"`
	Evaluations  []StreamEvaluation   `json:"evaluations"`
	FinalScores  map[string]float64   `json:"final_scores"`
	Trends       map[string][]float64 `json:"trends"`
	Alerts       []StreamAlert        `json:"alerts"`
	Summary      StreamSummary        `json:"summary"`
}

// StreamSummary provides summary statistics for the streaming evaluation
type StreamSummary struct {
	AvgResponseTime  time.Duration      `json:"avg_response_time"`
	TokensPerSecond  float64            `json:"tokens_per_second"`
	ScoreProgression map[string]float64 `json:"score_progression"`
	QualityDeclines  int                `json:"quality_declines"`
	AlertCount       int                `json:"alert_count"`
	EvaluationCount  int                `json:"evaluation_count"`
}

// EvaluateStream evaluates a stream of tokens in real-time
func (se *StreamingEvaluator) EvaluateStream(ctx context.Context, input, context string, tokenStream <-chan StreamToken) (*StreamResult, error) {
	startTime := time.Now()

	result := &StreamResult{
		Input:       input,
		Context:     context,
		Evaluations: make([]StreamEvaluation, 0),
		Trends:      make(map[string][]float64),
		Alerts:      make([]StreamAlert, 0),
	}

	var content strings.Builder
	tokenCount := 0
	lastEvalTime := time.Now()

	// Initialize trend tracking for each evaluator
	for _, evaluator := range se.evaluators {
		result.Trends[evaluator.Name()] = make([]float64, 0)
	}

	se.logger.WithFields(logging.Fields{
		"input_length":    len(input),
		"context_length":  len(context),
		"evaluator_count": len(se.evaluators),
	}).Info("Starting streaming evaluation")

	// Process tokens from stream
StreamLoop:
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()

		case token, ok := <-tokenStream:
			if !ok {
				// Stream ended
				se.logger.Info("Token stream ended")
				break StreamLoop
			}

			content.WriteString(token.Text)
			tokenCount++

			// Perform periodic evaluation
			if time.Since(lastEvalTime) >= se.evaluationDelay ||
				content.Len() >= se.chunkSize ||
				token.IsLast {

				currentContent := content.String()

				// Run evaluations
				streamEval, err := se.evaluateCurrentState(ctx, input, currentContent, context)
				if err != nil {
					se.logger.WithError(err).Warn("Streaming evaluation error")
				}

				streamEval.Timestamp = time.Now()
				streamEval.TokenCount = tokenCount
				streamEval.CharCount = len(currentContent)
				streamEval.Content = currentContent

				// Update trends
				for evaluatorName, score := range streamEval.Scores {
					result.Trends[evaluatorName] = append(result.Trends[evaluatorName], score)
				}

				// Check for alerts
				alerts := se.checkAlerts(streamEval, result.Trends)
				streamEval.Alerts = alerts
				result.Alerts = append(result.Alerts, alerts...)

				result.Evaluations = append(result.Evaluations, *streamEval)
				lastEvalTime = time.Now()

				se.logger.WithFields(logging.Fields{
					"token_count": tokenCount,
					"char_count":  len(currentContent),
					"scores":      streamEval.Scores,
				}).Debug("Streaming evaluation completed")
			}

			if token.IsLast {
				break StreamLoop
			}
		}
	}

	// Finalize results
	result.FinalContent = content.String()
	result.Duration = time.Since(startTime)
	result.TokenCount = tokenCount
	result.CharCount = len(result.FinalContent)

	if len(result.Evaluations) > 0 {
		lastEval := result.Evaluations[len(result.Evaluations)-1]
		result.FinalScores = lastEval.Scores
	}

	result.Summary = se.calculateSummary(result)

	se.logger.WithFields(logging.Fields{
		"duration":         result.Duration,
		"token_count":      result.TokenCount,
		"evaluation_count": len(result.Evaluations),
		"alert_count":      len(result.Alerts),
	}).Info("Streaming evaluation completed")

	return result, nil
}

// evaluateCurrentState evaluates the current state of the response
func (se *StreamingEvaluator) evaluateCurrentState(ctx context.Context, input, content, context string) (*StreamEvaluation, error) {
	evaluation := &StreamEvaluation{
		Scores:   make(map[string]float64),
		Metadata: make(map[string]interface{}),
		Trends:   make(map[string][]float64),
	}

	// Run all evaluators concurrently
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, evaluator := range se.evaluators {
		wg.Add(1)
		go func(eval core.Evaluator) {
			defer wg.Done()

			result, err := eval.Evaluate(ctx, input, content, "", map[string]interface{}{"context": context})
			if err != nil {
				se.logger.WithError(err).WithField("evaluator", eval.Name()).Warn("Evaluator failed")
				return
			}

			mu.Lock()
			evaluation.Scores[eval.Name()] = result.Score
			if result.Metadata != nil {
				evaluation.Metadata[eval.Name()] = result.Metadata
			}
			mu.Unlock()
		}(evaluator)
	}

	wg.Wait()

	return evaluation, nil
}

// checkAlerts checks for alerts based on current evaluation and trends
func (se *StreamingEvaluator) checkAlerts(eval *StreamEvaluation, trends map[string][]float64) []StreamAlert {
	alerts := make([]StreamAlert, 0)

	for evaluatorName, score := range eval.Scores {
		trend := trends[evaluatorName]

		// Check for score decline
		if len(trend) >= 3 {
			recent := trend[len(trend)-3:]
			if isDecreasingTrend(recent) {
				alerts = append(alerts, StreamAlert{
					Type:        "score_decline",
					Severity:    "warning",
					Message:     fmt.Sprintf("Declining trend detected for %s", evaluatorName),
					Timestamp:   time.Now(),
					Evaluator:   evaluatorName,
					ActualValue: score,
				})
			}
		}

		// Check for low scores
		if score < 0.3 {
			alerts = append(alerts, StreamAlert{
				Type:        "low_score",
				Severity:    getSeverityForScore(score),
				Message:     fmt.Sprintf("Low score detected for %s: %.3f", evaluatorName, score),
				Timestamp:   time.Now(),
				Evaluator:   evaluatorName,
				Threshold:   0.3,
				ActualValue: score,
			})
		}
	}

	return alerts
}

// calculateSummary calculates summary statistics
func (se *StreamingEvaluator) calculateSummary(result *StreamResult) StreamSummary {
	summary := StreamSummary{
		AlertCount:       len(result.Alerts),
		EvaluationCount:  len(result.Evaluations),
		ScoreProgression: make(map[string]float64),
	}

	if result.Duration > 0 && result.TokenCount > 0 {
		summary.TokensPerSecond = float64(result.TokenCount) / result.Duration.Seconds()
	}

	if len(result.Evaluations) > 0 {
		summary.AvgResponseTime = result.Duration / time.Duration(len(result.Evaluations))

		// Calculate score progression (improvement/decline from first to last)
		firstEval := result.Evaluations[0]
		lastEval := result.Evaluations[len(result.Evaluations)-1]

		for evaluatorName := range firstEval.Scores {
			if lastScore, exists := lastEval.Scores[evaluatorName]; exists {
				firstScore := firstEval.Scores[evaluatorName]
				summary.ScoreProgression[evaluatorName] = lastScore - firstScore
			}
		}
	}

	// Count quality declines
	for _, trend := range result.Trends {
		if len(trend) >= 2 && trend[len(trend)-1] < trend[0] {
			summary.QualityDeclines++
		}
	}

	return summary
}

// Helper functions

func isDecreasingTrend(values []float64) bool {
	if len(values) < 2 {
		return false
	}

	for i := 1; i < len(values); i++ {
		if values[i] >= values[i-1] {
			return false
		}
	}
	return true
}

func getSeverityForScore(score float64) string {
	if score < 0.1 {
		return "critical"
	} else if score < 0.2 {
		return "high"
	} else if score < 0.3 {
		return "medium"
	}
	return "low"
}

// StreamingEvaluatorAdapter adapts regular evaluators for streaming
type StreamingEvaluatorAdapter struct {
	evaluator core.Evaluator
	minLength int // Minimum content length before evaluation
}

// NewStreamingEvaluatorAdapter creates an adapter for regular evaluators
func NewStreamingEvaluatorAdapter(evaluator core.Evaluator, minLength int) *StreamingEvaluatorAdapter {
	return &StreamingEvaluatorAdapter{
		evaluator: evaluator,
		minLength: minLength,
	}
}

func (adapter *StreamingEvaluatorAdapter) Name() string {
	return adapter.evaluator.Name()
}

func (adapter *StreamingEvaluatorAdapter) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	// Only evaluate if content is long enough
	if len(output) < adapter.minLength {
		return evaluation.EvaluationResult{
			Score:       0.5, // Neutral score for incomplete content
			Passed:      false,
			Explanation: "Content too short for evaluation",
			Metadata: map[string]interface{}{
				"reason":        "content_too_short",
				"min_length":    adapter.minLength,
				"actual_length": len(output),
			},
		}, nil
	}

	return adapter.evaluator.Evaluate(ctx, input, output, expected, contextData)
}
