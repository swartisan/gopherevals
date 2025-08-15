package optimization

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/logging"
)

// CostOptimizer intelligently routes requests to the most cost-effective providers
type CostOptimizer struct {
	providers       map[string]*ProviderInfo
	qualityTracker  *QualityTracker
	costTracker     *CostTracker
	routingStrategy RoutingStrategy
	logger          logging.Logger
	mu              sync.RWMutex
}

// ProviderInfo contains information about a model provider
type ProviderInfo struct {
	Name           string                 `json:"name"`
	Model          evaluation.Model       `json:"-"`
	CostPerToken   float64                `json:"cost_per_token"`
	CostPerRequest float64                `json:"cost_per_request"`
	MaxTokens      int                    `json:"max_tokens"`
	AvgLatency     time.Duration          `json:"avg_latency"`
	QualityScore   float64                `json:"quality_score"`
	Reliability    float64                `json:"reliability"`
	Features       []string               `json:"features"`
	Limits         map[string]interface{} `json:"limits"`
	LastUpdated    time.Time              `json:"last_updated"`
}

// RoutingStrategy defines how requests should be routed
type RoutingStrategy string

const (
	RoutingCostOptimal    RoutingStrategy = "cost_optimal"
	RoutingQualityFirst   RoutingStrategy = "quality_first"
	RoutingBalanced       RoutingStrategy = "balanced"
	RoutingLatencyOptimal RoutingStrategy = "latency_optimal"
	RoutingCustom         RoutingStrategy = "custom"
)

// CostOptimizationConfig configures the cost optimizer
type CostOptimizationConfig struct {
	Strategy         RoutingStrategy                                 `json:"strategy"`
	QualityThreshold float64                                         `json:"quality_threshold"`
	CostBudget       float64                                         `json:"cost_budget"`
	LatencyThreshold time.Duration                                   `json:"latency_threshold"`
	FallbackChain    []string                                        `json:"fallback_chain"`
	WeightQuality    float64                                         `json:"weight_quality"`
	WeightCost       float64                                         `json:"weight_cost"`
	WeightLatency    float64                                         `json:"weight_latency"`
	CustomScorer     func(*ProviderInfo, *EvaluationRequest) float64 `json:"-"`
}

// DefaultCostOptimizationConfig returns default cost optimization configuration
func DefaultCostOptimizationConfig() *CostOptimizationConfig {
	return &CostOptimizationConfig{
		Strategy:         RoutingBalanced,
		QualityThreshold: 0.7,
		CostBudget:       0.01, // $0.01 per request
		LatencyThreshold: 5 * time.Second,
		WeightQuality:    0.4,
		WeightCost:       0.4,
		WeightLatency:    0.2,
		FallbackChain:    []string{},
	}
}

// NewCostOptimizer creates a new cost optimizer
func NewCostOptimizer(config *CostOptimizationConfig) *CostOptimizer {
	if config == nil {
		config = DefaultCostOptimizationConfig()
	}

	return &CostOptimizer{
		providers:       make(map[string]*ProviderInfo),
		qualityTracker:  NewQualityTracker(),
		costTracker:     NewCostTracker(),
		routingStrategy: config.Strategy,
		logger:          logging.GetGlobalLogger(),
	}
}

// RegisterProvider registers a new provider with the optimizer
func (co *CostOptimizer) RegisterProvider(info *ProviderInfo) error {
	co.mu.Lock()
	defer co.mu.Unlock()

	if info.Name == "" {
		return fmt.Errorf("provider name cannot be empty")
	}

	if info.Model == nil {
		return fmt.Errorf("provider model cannot be nil")
	}

	info.LastUpdated = time.Now()
	co.providers[info.Name] = info

	co.logger.WithFields(logging.Fields{
		"provider":       info.Name,
		"cost_per_token": info.CostPerToken,
		"quality_score":  info.QualityScore,
	}).Info("Registered provider for cost optimization")

	return nil
}

// EvaluationRequest represents a request for evaluation
type EvaluationRequest struct {
	Input            string                 `json:"input"`
	Output           string                 `json:"output"`
	Context          string                 `json:"context"`
	Evaluators       []evaluation.Evaluator `json:"-"`
	RequiredFeatures []string               `json:"required_features"`
	MaxCost          float64                `json:"max_cost"`
	MaxLatency       time.Duration          `json:"max_latency"`
	QualityTarget    float64                `json:"quality_target"`
	Priority         string                 `json:"priority"` // high, medium, low
}

// OptimizationResult contains the result of provider optimization
type CostOptimizationResult struct {
	SelectedProvider string            `json:"selected_provider"`
	EstimatedCost    float64           `json:"estimated_cost"`
	EstimatedLatency time.Duration     `json:"estimated_latency"`
	ExpectedQuality  float64           `json:"expected_quality"`
	Confidence       float64           `json:"confidence"`
	Alternatives     []ProviderRanking `json:"alternatives"`
	ReasoningSteps   []string          `json:"reasoning_steps"`
	CostSavings      float64           `json:"cost_savings"` // vs most expensive option
}

// ProviderRanking represents a provider ranking for a request
type ProviderRanking struct {
	Provider         string        `json:"provider"`
	Score            float64       `json:"score"`
	EstimatedCost    float64       `json:"estimated_cost"`
	EstimatedLatency time.Duration `json:"estimated_latency"`
	QualityScore     float64       `json:"quality_score"`
	Reasons          []string      `json:"reasons"`
}

// OptimizeProvider selects the best provider for a given request
func (co *CostOptimizer) OptimizeProvider(ctx context.Context, request *EvaluationRequest) (*CostOptimizationResult, error) {
	co.mu.RLock()
	defer co.mu.RUnlock()

	if len(co.providers) == 0 {
		return nil, fmt.Errorf("no providers registered")
	}

	rankings := co.rankProviders(request)
	if len(rankings) == 0 {
		return nil, fmt.Errorf("no suitable providers found")
	}

	bestProvider := rankings[0]

	// Calculate cost savings vs most expensive
	maxCost := 0.0
	for _, ranking := range rankings {
		if ranking.EstimatedCost > maxCost {
			maxCost = ranking.EstimatedCost
		}
	}

	costSavings := maxCost - bestProvider.EstimatedCost

	result := &CostOptimizationResult{
		SelectedProvider: bestProvider.Provider,
		EstimatedCost:    bestProvider.EstimatedCost,
		EstimatedLatency: bestProvider.EstimatedLatency,
		ExpectedQuality:  bestProvider.QualityScore,
		Confidence:       co.calculateConfidence(bestProvider),
		Alternatives:     rankings[1:], // Skip the selected one
		CostSavings:      costSavings,
		ReasoningSteps:   co.generateReasoningSteps(bestProvider, request),
	}

	co.logger.WithFields(logging.Fields{
		"selected_provider": result.SelectedProvider,
		"estimated_cost":    result.EstimatedCost,
		"cost_savings":      result.CostSavings,
		"expected_quality":  result.ExpectedQuality,
	}).Info("Provider optimization completed")

	return result, nil
}

// rankProviders ranks providers based on the optimization strategy
func (co *CostOptimizer) rankProviders(request *EvaluationRequest) []ProviderRanking {
	rankings := make([]ProviderRanking, 0, len(co.providers))

	for name, provider := range co.providers {
		// Check if provider meets requirements
		if !co.meetsRequirements(provider, request) {
			continue
		}

		// Calculate estimated metrics
		cost := co.estimateCost(provider, request)
		latency := provider.AvgLatency
		quality := provider.QualityScore

		// Calculate composite score based on strategy
		score := co.calculateCompositeScore(provider, request, cost, latency.Seconds(), quality)

		ranking := ProviderRanking{
			Provider:         name,
			Score:            score,
			EstimatedCost:    cost,
			EstimatedLatency: latency,
			QualityScore:     quality,
			Reasons:          co.generateRankingReasons(provider, request),
		}

		rankings = append(rankings, ranking)
	}

	// Sort by score (descending)
	sort.Slice(rankings, func(i, j int) bool {
		return rankings[i].Score > rankings[j].Score
	})

	return rankings
}

// meetsRequirements checks if a provider meets the request requirements
func (co *CostOptimizer) meetsRequirements(provider *ProviderInfo, request *EvaluationRequest) bool {
	// Check cost constraint
	if request.MaxCost > 0 {
		estimatedCost := co.estimateCost(provider, request)
		if estimatedCost > request.MaxCost {
			return false
		}
	}

	// Check latency constraint
	if request.MaxLatency > 0 && provider.AvgLatency > request.MaxLatency {
		return false
	}

	// Check quality constraint
	if request.QualityTarget > 0 && provider.QualityScore < request.QualityTarget {
		return false
	}

	// Check required features
	for _, requiredFeature := range request.RequiredFeatures {
		hasFeature := false
		for _, feature := range provider.Features {
			if feature == requiredFeature {
				hasFeature = true
				break
			}
		}
		if !hasFeature {
			return false
		}
	}

	return true
}

// estimateCost estimates the cost for a request with a given provider
func (co *CostOptimizer) estimateCost(provider *ProviderInfo, request *EvaluationRequest) float64 {
	// Estimate token count (rough approximation)
	inputTokens := len(request.Input) / 4 // ~4 chars per token
	outputTokens := len(request.Output) / 4
	contextTokens := len(request.Context) / 4

	totalTokens := float64(inputTokens + outputTokens + contextTokens)

	// Calculate cost
	tokenCost := totalTokens * provider.CostPerToken
	requestCost := provider.CostPerRequest

	return tokenCost + requestCost
}

// calculateCompositeScore calculates a composite score for provider ranking
func (co *CostOptimizer) calculateCompositeScore(provider *ProviderInfo, request *EvaluationRequest, cost, latencyMs float64, quality float64) float64 {
	switch co.routingStrategy {
	case RoutingCostOptimal:
		return co.calculateCostOptimalScore(cost, quality, provider.Reliability)

	case RoutingQualityFirst:
		return co.calculateQualityFirstScore(quality, cost, latencyMs)

	case RoutingLatencyOptimal:
		return co.calculateLatencyOptimalScore(latencyMs, quality, cost)

	case RoutingBalanced:
		return co.calculateBalancedScore(cost, latencyMs, quality, provider.Reliability)

	default:
		return co.calculateBalancedScore(cost, latencyMs, quality, provider.Reliability)
	}
}

func (co *CostOptimizer) calculateCostOptimalScore(cost, quality, reliability float64) float64 {
	// Higher score for lower cost, with quality and reliability as secondary factors
	costScore := 1.0 / (1.0 + cost) // Inverse relationship with cost
	qualityBonus := quality * 0.3
	reliabilityBonus := reliability * 0.2

	return costScore + qualityBonus + reliabilityBonus
}

func (co *CostOptimizer) calculateQualityFirstScore(quality, cost, latencyMs float64) float64 {
	// Primary focus on quality, with cost efficiency as secondary
	qualityScore := quality * 2.0
	costPenalty := cost * 0.1
	latencyPenalty := latencyMs * 0.05

	return qualityScore - costPenalty - latencyPenalty
}

func (co *CostOptimizer) calculateLatencyOptimalScore(latencyMs, quality, cost float64) float64 {
	// Focus on low latency
	latencyScore := 1.0 / (1.0 + latencyMs/1000.0) // Convert to seconds
	qualityBonus := quality * 0.4
	costPenalty := cost * 0.1

	return latencyScore + qualityBonus - costPenalty
}

func (co *CostOptimizer) calculateBalancedScore(cost, latencyMs, quality, reliability float64) float64 {
	// Balanced approach considering all factors
	costScore := 1.0 / (1.0 + cost)
	latencyScore := 1.0 / (1.0 + latencyMs/1000.0)
	qualityScore := quality
	reliabilityScore := reliability

	// Weighted combination
	return (costScore * 0.3) + (latencyScore * 0.2) + (qualityScore * 0.4) + (reliabilityScore * 0.1)
}

func (co *CostOptimizer) calculateConfidence(ranking ProviderRanking) float64 {
	// Base confidence on how much data we have about the provider
	provider := co.providers[ranking.Provider]

	confidence := 0.5 // Base confidence

	// Increase confidence based on reliability
	confidence += provider.Reliability * 0.3

	// Increase confidence if we have recent performance data
	daysSinceUpdate := time.Since(provider.LastUpdated).Hours() / 24
	if daysSinceUpdate < 1 {
		confidence += 0.2
	} else if daysSinceUpdate < 7 {
		confidence += 0.1
	}

	// Cap at 1.0
	if confidence > 1.0 {
		confidence = 1.0
	}

	return confidence
}

func (co *CostOptimizer) generateReasoningSteps(ranking ProviderRanking, request *EvaluationRequest) []string {
	steps := []string{}

	steps = append(steps, fmt.Sprintf("Evaluated %d available providers", len(co.providers)))
	steps = append(steps, fmt.Sprintf("Selected %s with score %.3f", ranking.Provider, ranking.Score))
	steps = append(steps, fmt.Sprintf("Estimated cost: $%.4f", ranking.EstimatedCost))
	steps = append(steps, fmt.Sprintf("Expected quality score: %.3f", ranking.QualityScore))

	if co.routingStrategy == RoutingCostOptimal {
		steps = append(steps, "Used cost-optimal strategy prioritizing low cost")
	} else if co.routingStrategy == RoutingQualityFirst {
		steps = append(steps, "Used quality-first strategy prioritizing high quality")
	} else {
		steps = append(steps, "Used balanced strategy considering cost, quality, and latency")
	}

	return steps
}

func (co *CostOptimizer) generateRankingReasons(provider *ProviderInfo, request *EvaluationRequest) []string {
	reasons := []string{}

	if provider.CostPerToken < 0.001 {
		reasons = append(reasons, "Low per-token cost")
	}

	if provider.QualityScore > 0.8 {
		reasons = append(reasons, "High quality score")
	}

	if provider.AvgLatency < 2*time.Second {
		reasons = append(reasons, "Low latency")
	}

	if provider.Reliability > 0.95 {
		reasons = append(reasons, "High reliability")
	}

	return reasons
}

// UpdateProviderMetrics updates provider performance metrics
func (co *CostOptimizer) UpdateProviderMetrics(providerName string, latency time.Duration, cost float64, quality float64) error {
	co.mu.Lock()
	defer co.mu.Unlock()

	provider, exists := co.providers[providerName]
	if !exists {
		return fmt.Errorf("provider %s not found", providerName)
	}

	// Update moving averages
	provider.AvgLatency = co.updateMovingAverage(provider.AvgLatency, latency, 0.1)
	provider.QualityScore = co.updateMovingAverage(time.Duration(provider.QualityScore*float64(time.Second)), time.Duration(quality*float64(time.Second)), 0.1).Seconds()
	provider.LastUpdated = time.Now()

	co.logger.WithFields(logging.Fields{
		"provider":            providerName,
		"new_latency":         latency,
		"new_quality":         quality,
		"updated_avg_latency": provider.AvgLatency,
		"updated_quality":     provider.QualityScore,
	}).Debug("Updated provider metrics")

	return nil
}

func (co *CostOptimizer) updateMovingAverage(current, new time.Duration, alpha float64) time.Duration {
	return time.Duration(float64(current)*(1-alpha) + float64(new)*alpha)
}

// QualityTracker tracks quality metrics over time
type QualityTracker struct {
	metrics map[string]*QualityMetrics
	mu      sync.RWMutex
}

type QualityMetrics struct {
	AverageScore   float64
	ScoreHistory   []float64
	TrendDirection string // "improving", "declining", "stable"
	LastUpdated    time.Time
}

func NewQualityTracker() *QualityTracker {
	return &QualityTracker{
		metrics: make(map[string]*QualityMetrics),
	}
}

// CostTracker tracks cost metrics over time
type CostTracker struct {
	costs map[string]*CostMetrics
	mu    sync.RWMutex
}

type CostMetrics struct {
	TotalSpent   float64
	AverageCost  float64
	CostHistory  []float64
	TokensUsed   int64
	RequestCount int64
	LastUpdated  time.Time
}

func NewCostTracker() *CostTracker {
	return &CostTracker{
		costs: make(map[string]*CostMetrics),
	}
}
