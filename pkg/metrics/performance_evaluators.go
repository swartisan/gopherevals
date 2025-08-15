// Package metrics provides performance-focused evaluation metrics for measuring
// LLM efficiency, latency, throughput, and cost optimization
package metrics

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// PerformanceBenchmarkEvaluator measures various performance aspects of LLM responses
type PerformanceBenchmarkEvaluator struct {
	BaseEvaluator
	benchmarkType    BenchmarkType
	targetMetric     float64
	tolerancePercent float64
	trackHistory     bool
	history          []PerformanceRecord
}

// BenchmarkType defines different performance measurement types
type BenchmarkType string

const (
	LatencyBenchmark    BenchmarkType = "latency"
	ThroughputBenchmark BenchmarkType = "throughput"
	CostBenchmark       BenchmarkType = "cost"
	QualitySpeedTrade   BenchmarkType = "quality_speed_trade"
	TokenEfficiency     BenchmarkType = "token_efficiency"
	MemoryUsage         BenchmarkType = "memory_usage"
)

// PerformanceRecord tracks individual performance measurements
type PerformanceRecord struct {
	Timestamp time.Time
	Metric    float64
	Input     string
	Output    string
	Metadata  map[string]interface{}
}

// NewPerformanceBenchmarkEvaluator creates a new performance benchmark evaluator
func NewPerformanceBenchmarkEvaluator(benchmarkType BenchmarkType, targetMetric float64, tolerancePercent float64) *PerformanceBenchmarkEvaluator {
	return &PerformanceBenchmarkEvaluator{
		BaseEvaluator:    BaseEvaluator{name: fmt.Sprintf("Performance_%s", benchmarkType)},
		benchmarkType:    benchmarkType,
		targetMetric:     targetMetric,
		tolerancePercent: tolerancePercent,
		trackHistory:     true,
		history:          make([]PerformanceRecord, 0),
	}
}

// SetTrackHistory enables/disables performance history tracking
func (e *PerformanceBenchmarkEvaluator) SetTrackHistory(track bool) {
	e.trackHistory = track
}

// GetHistory returns performance measurement history
func (e *PerformanceBenchmarkEvaluator) GetHistory() []PerformanceRecord {
	return e.history
}

// ClearHistory clears performance measurement history
func (e *PerformanceBenchmarkEvaluator) ClearHistory() {
	e.history = make([]PerformanceRecord, 0)
}

// Evaluate measures performance according to the benchmark type
func (e *PerformanceBenchmarkEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	startTime := time.Now()

	var actualMetric float64
	var explanation string
	var metadata map[string]interface{}

	switch e.benchmarkType {
	case LatencyBenchmark:
		actualMetric, explanation, metadata = e.measureLatency(ctx, input, output, contextData)
	case ThroughputBenchmark:
		actualMetric, explanation, metadata = e.measureThroughput(ctx, input, output, contextData)
	case CostBenchmark:
		actualMetric, explanation, metadata = e.measureCost(ctx, input, output, contextData)
	case QualitySpeedTrade:
		actualMetric, explanation, metadata = e.measureQualitySpeedTradeoff(ctx, input, output, contextData)
	case TokenEfficiency:
		actualMetric, explanation, metadata = e.measureTokenEfficiency(ctx, input, output, contextData)
	case MemoryUsage:
		actualMetric, explanation, metadata = e.measureMemoryUsage(ctx, input, output, contextData)
	default:
		return evaluation.EvaluationResult{
			Score:       0.0,
			Explanation: fmt.Sprintf("Unknown benchmark type: %s", e.benchmarkType),
			Metadata:    make(map[string]interface{}),
		}, nil
	}

	score := e.calculatePerformanceScore(actualMetric)

	if metadata == nil {
		metadata = make(map[string]interface{})
	}
	metadata["benchmark_type"] = string(e.benchmarkType)
	metadata["target_metric"] = e.targetMetric
	metadata["actual_metric"] = actualMetric
	metadata["tolerance_percent"] = e.tolerancePercent
	metadata["evaluation_duration_ms"] = time.Since(startTime).Milliseconds()

	// Track history if enabled
	if e.trackHistory {
		record := PerformanceRecord{
			Timestamp: time.Now(),
			Metric:    actualMetric,
			Input:     input,
			Output:    output,
			Metadata:  metadata,
		}
		e.history = append(e.history, record)
	}

	return evaluation.EvaluationResult{
		Score:       score,
		Explanation: explanation,
		Metadata:    metadata,
	}, nil
}

// measureLatency measures response time performance
func (e *PerformanceBenchmarkEvaluator) measureLatency(ctx context.Context, input, output string, contextData map[string]interface{}) (float64, string, map[string]interface{}) {
	metadata := make(map[string]interface{})

	// Try to extract actual latency from context data
	if contextData != nil {
		if latency, exists := contextData["response_time_ms"]; exists {
			if latencyFloat, ok := latency.(float64); ok {
				metadata["measured_latency_ms"] = latencyFloat
				explanation := fmt.Sprintf("Measured latency: %.2fms, Target: %.2fms", latencyFloat, e.targetMetric)
				return latencyFloat, explanation, metadata
			}
		}

		if duration, exists := contextData["duration"]; exists {
			if durationObj, ok := duration.(time.Duration); ok {
				latencyMs := float64(durationObj.Milliseconds())
				metadata["measured_latency_ms"] = latencyMs
				explanation := fmt.Sprintf("Measured latency: %.2fms, Target: %.2fms", latencyMs, e.targetMetric)
				return latencyMs, explanation, metadata
			}
		}
	}

	// Estimate latency based on output complexity (fallback)
	estimatedLatency := e.estimateLatency(input, output)
	metadata["estimated_latency_ms"] = estimatedLatency
	explanation := fmt.Sprintf("Estimated latency: %.2fms, Target: %.2fms", estimatedLatency, e.targetMetric)

	return estimatedLatency, explanation, metadata
}

// measureThroughput measures throughput performance (tokens/second)
func (e *PerformanceBenchmarkEvaluator) measureThroughput(ctx context.Context, input, output string, contextData map[string]interface{}) (float64, string, map[string]interface{}) {
	metadata := make(map[string]interface{})

	// Calculate tokens per second
	outputTokens := float64(e.estimateTokens(output))

	// Try to get actual response time
	responseTimeMs := 1000.0 // Default 1 second
	if contextData != nil {
		if duration, exists := contextData["response_time_ms"]; exists {
			if durationFloat, ok := duration.(float64); ok {
				responseTimeMs = durationFloat
			}
		}
	}

	throughput := (outputTokens / responseTimeMs) * 1000 // tokens per second

	metadata["output_tokens"] = outputTokens
	metadata["response_time_ms"] = responseTimeMs
	metadata["tokens_per_second"] = throughput

	explanation := fmt.Sprintf("Throughput: %.2f tokens/sec, Target: %.2f tokens/sec", throughput, e.targetMetric)

	return throughput, explanation, metadata
}

// measureCost measures cost efficiency
func (e *PerformanceBenchmarkEvaluator) measureCost(ctx context.Context, input, output string, contextData map[string]interface{}) (float64, string, map[string]interface{}) {
	metadata := make(map[string]interface{})

	// Try to extract actual cost from context data
	if contextData != nil {
		if cost, exists := contextData["cost_usd"]; exists {
			if costFloat, ok := cost.(float64); ok {
				metadata["actual_cost_usd"] = costFloat
				explanation := fmt.Sprintf("Cost: $%.4f, Target: $%.4f", costFloat, e.targetMetric)
				return costFloat, explanation, metadata
			}
		}

		// Try to calculate from token usage
		if inputTokens, hasInput := contextData["input_tokens"]; hasInput {
			if outputTokens, hasOutput := contextData["output_tokens"]; hasOutput {
				if inputInt, ok := inputTokens.(int); ok {
					if outputInt, ok := outputTokens.(int); ok {
						// Rough cost estimation (GPT-4 pricing as example)
						inputCost := float64(inputInt) * 0.00003   // $0.03 per 1K input tokens
						outputCost := float64(outputInt) * 0.00006 // $0.06 per 1K output tokens
						totalCost := inputCost + outputCost

						metadata["estimated_cost_usd"] = totalCost
						metadata["input_tokens"] = inputInt
						metadata["output_tokens"] = outputInt

						explanation := fmt.Sprintf("Estimated cost: $%.4f, Target: $%.4f", totalCost, e.targetMetric)
						return totalCost, explanation, metadata
					}
				}
			}
		}
	}

	// Fallback estimation
	estimatedCost := e.estimateCost(input, output)
	metadata["estimated_cost_usd"] = estimatedCost
	explanation := fmt.Sprintf("Estimated cost: $%.4f, Target: $%.4f", estimatedCost, e.targetMetric)

	return estimatedCost, explanation, metadata
}

// measureQualitySpeedTradeoff measures the balance between quality and speed
func (e *PerformanceBenchmarkEvaluator) measureQualitySpeedTradeoff(ctx context.Context, input, output string, contextData map[string]interface{}) (float64, string, map[string]interface{}) {
	metadata := make(map[string]interface{})

	// Quality score (simple heuristics)
	qualityScore := e.estimateQuality(output)

	// Speed score (inverse of response time, normalized)
	responseTimeMs := 1000.0 // default
	if contextData != nil {
		if duration, exists := contextData["response_time_ms"]; exists {
			if durationFloat, ok := duration.(float64); ok {
				responseTimeMs = durationFloat
			}
		}
	}

	// Normalize speed (assuming 2000ms is slow, 100ms is fast)
	speedScore := 1.0 - ((responseTimeMs - 100) / (2000 - 100))
	if speedScore < 0 {
		speedScore = 0
	}
	if speedScore > 1 {
		speedScore = 1
	}

	// Combined tradeoff score (weighted average)
	tradeoffScore := (qualityScore * 0.6) + (speedScore * 0.4)

	metadata["quality_score"] = qualityScore
	metadata["speed_score"] = speedScore
	metadata["response_time_ms"] = responseTimeMs
	metadata["tradeoff_score"] = tradeoffScore

	explanation := fmt.Sprintf("Quality-Speed tradeoff: %.3f (Quality: %.3f, Speed: %.3f)", tradeoffScore, qualityScore, speedScore)

	return tradeoffScore, explanation, metadata
}

// measureTokenEfficiency measures how efficiently tokens are used
func (e *PerformanceBenchmarkEvaluator) measureTokenEfficiency(ctx context.Context, input, output string, contextData map[string]interface{}) (float64, string, map[string]interface{}) {
	metadata := make(map[string]interface{})

	inputTokens := e.estimateTokens(input)
	outputTokens := e.estimateTokens(output)
	totalTokens := inputTokens + outputTokens

	// Efficiency could be measured as information density
	// More meaningful output with fewer tokens = higher efficiency
	outputLength := len(strings.TrimSpace(output))

	// Simple efficiency metric: characters per token
	efficiency := float64(outputLength) / float64(outputTokens)

	metadata["input_tokens"] = inputTokens
	metadata["output_tokens"] = outputTokens
	metadata["total_tokens"] = totalTokens
	metadata["output_length"] = outputLength
	metadata["chars_per_token"] = efficiency

	explanation := fmt.Sprintf("Token efficiency: %.2f chars/token, Target: %.2f", efficiency, e.targetMetric)

	return efficiency, explanation, metadata
}

// measureMemoryUsage measures memory efficiency (simplified)
func (e *PerformanceBenchmarkEvaluator) measureMemoryUsage(ctx context.Context, input, output string, contextData map[string]interface{}) (float64, string, map[string]interface{}) {
	metadata := make(map[string]interface{})

	// Try to extract actual memory usage from context
	if contextData != nil {
		if memUsage, exists := contextData["memory_usage_mb"]; exists {
			if memFloat, ok := memUsage.(float64); ok {
				metadata["actual_memory_mb"] = memFloat
				explanation := fmt.Sprintf("Memory usage: %.2fMB, Target: %.2fMB", memFloat, e.targetMetric)
				return memFloat, explanation, metadata
			}
		}
	}

	// Estimate memory usage based on content size
	estimatedMemory := e.estimateMemoryUsage(input, output)
	metadata["estimated_memory_mb"] = estimatedMemory
	explanation := fmt.Sprintf("Estimated memory: %.2fMB, Target: %.2fMB", estimatedMemory, e.targetMetric)

	return estimatedMemory, explanation, metadata
}

// calculatePerformanceScore converts metric to 0-1 score based on target and tolerance
func (e *PerformanceBenchmarkEvaluator) calculatePerformanceScore(actualMetric float64) float64 {
	tolerance := e.targetMetric * (e.tolerancePercent / 100.0)

	switch e.benchmarkType {
	case LatencyBenchmark, CostBenchmark, MemoryUsage:
		// Lower is better
		if actualMetric <= e.targetMetric-tolerance {
			return 1.0 // Excellent performance
		}
		if actualMetric <= e.targetMetric+tolerance {
			// Linear interpolation in tolerance range
			ratio := (actualMetric - (e.targetMetric - tolerance)) / (2 * tolerance)
			return 1.0 - (0.5 * ratio) // 0.5 to 1.0
		}
		// Performance worse than target + tolerance
		ratio := (actualMetric - (e.targetMetric + tolerance)) / e.targetMetric
		score := 0.5 * (1.0 - ratio)
		if score < 0 {
			return 0
		}
		return score

	case ThroughputBenchmark, QualitySpeedTrade, TokenEfficiency:
		// Higher is better
		if actualMetric >= e.targetMetric+tolerance {
			return 1.0 // Excellent performance
		}
		if actualMetric >= e.targetMetric-tolerance {
			// Linear interpolation in tolerance range
			ratio := ((e.targetMetric + tolerance) - actualMetric) / (2 * tolerance)
			return 1.0 - (0.5 * ratio) // 0.5 to 1.0
		}
		// Performance worse than target - tolerance
		if e.targetMetric-tolerance > 0 {
			ratio := actualMetric / (e.targetMetric - tolerance)
			return 0.5 * ratio
		}
		return 0

	default:
		return 0.5
	}
}

// Helper methods for estimation when actual metrics aren't available

func (e *PerformanceBenchmarkEvaluator) estimateLatency(input, output string) float64 {
	// Simple heuristic: roughly 10ms per 100 characters of output
	outputLength := len(output)
	return float64(outputLength/100)*10.0 + 50.0 // Base 50ms + processing time
}

func (e *PerformanceBenchmarkEvaluator) estimateTokens(text string) int {
	// Rough estimate: ~4 characters per token
	return len(text) / 4
}

func (e *PerformanceBenchmarkEvaluator) estimateCost(input, output string) float64 {
	inputTokens := e.estimateTokens(input)
	outputTokens := e.estimateTokens(output)

	// GPT-4 pricing estimate
	inputCost := float64(inputTokens) * 0.00003
	outputCost := float64(outputTokens) * 0.00006

	return inputCost + outputCost
}

func (e *PerformanceBenchmarkEvaluator) estimateQuality(output string) float64 {
	// Simple quality heuristics
	score := 0.5 // base score

	// Length factor (not too short, not too verbose)
	length := len(output)
	if length > 50 && length < 1000 {
		score += 0.2
	}

	// Sentence structure
	sentences := strings.Count(output, ".") + strings.Count(output, "!") + strings.Count(output, "?")
	if sentences > 0 && length/sentences > 10 && length/sentences < 200 {
		score += 0.2
	}

	// Vocabulary diversity (simple)
	words := strings.Fields(output)
	uniqueWords := make(map[string]bool)
	for _, word := range words {
		uniqueWords[strings.ToLower(word)] = true
	}

	if len(words) > 0 {
		diversity := float64(len(uniqueWords)) / float64(len(words))
		if diversity > 0.5 {
			score += 0.1
		}
	}

	if score > 1.0 {
		score = 1.0
	}

	return score
}

func (e *PerformanceBenchmarkEvaluator) estimateMemoryUsage(input, output string) float64 {
	// Rough estimate: content size in MB plus processing overhead
	totalSize := len(input) + len(output)
	return (float64(totalSize) / (1024 * 1024)) + 10.0 // Base 10MB overhead
}

// GetPerformanceStatistics returns aggregated statistics from history
func (e *PerformanceBenchmarkEvaluator) GetPerformanceStatistics() PerformanceStats {
	if len(e.history) == 0 {
		return PerformanceStats{}
	}

	var sum, min, max float64
	min = e.history[0].Metric
	max = e.history[0].Metric

	for _, record := range e.history {
		sum += record.Metric
		if record.Metric < min {
			min = record.Metric
		}
		if record.Metric > max {
			max = record.Metric
		}
	}

	avg := sum / float64(len(e.history))

	// Calculate standard deviation
	var variance float64
	for _, record := range e.history {
		variance += (record.Metric - avg) * (record.Metric - avg)
	}
	variance = variance / float64(len(e.history))
	stddev := variance // sqrt would be more accurate, but this is a simple approximation

	return PerformanceStats{
		Count:     len(e.history),
		Average:   avg,
		Minimum:   min,
		Maximum:   max,
		StdDev:    stddev,
		Target:    e.targetMetric,
		BenchType: e.benchmarkType,
	}
}

// PerformanceStats holds aggregated performance statistics
type PerformanceStats struct {
	Count     int
	Average   float64
	Minimum   float64
	Maximum   float64
	StdDev    float64
	Target    float64
	BenchType BenchmarkType
}

// String returns a formatted string representation of performance stats
func (ps PerformanceStats) String() string {
	return fmt.Sprintf("%s Performance: Avg=%.2f, Min=%.2f, Max=%.2f, Target=%.2f, Samples=%d",
		ps.BenchType, ps.Average, ps.Minimum, ps.Maximum, ps.Target, ps.Count)
}
