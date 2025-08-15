package observability

import (
	"context"
	"encoding/json"
	"math"
	"sort"
	"sync"
	"time"
)

// AnalyticsDashboard provides real-time analytics and reporting capabilities
type AnalyticsDashboard struct {
	metricsCollector   *MetricsCollector
	performanceMonitor *PerformanceMonitor
	alertManager       *AlertManager
	mu                 sync.RWMutex
	dashboardData      *DashboardData
	updateInterval     time.Duration
	stopChan           chan struct{}
	isRunning          bool
}

// DashboardData contains aggregated analytics data for visualization
type DashboardData struct {
	Timestamp         time.Time                  `json:"timestamp"`
	Summary           PerformanceSummary         `json:"summary"`
	RecentPerformance []PerformanceSnapshot      `json:"recent_performance"`
	ActiveAlerts      []Alert                    `json:"active_alerts"`
	EvaluatorMetrics  map[string]*EvaluatorStats `json:"evaluator_metrics"`
	ModelMetrics      map[string]*ModelStats     `json:"model_metrics"`
	CostAnalysis      *CostAnalysis              `json:"cost_analysis"`
	TrendAnalysis     *TrendAnalysis             `json:"trend_analysis"`
	HealthStatus      *SystemHealthStatus        `json:"health_status"`
}

// EvaluatorStats contains statistics for a specific evaluator
type EvaluatorStats struct {
	Name              string         `json:"name"`
	TotalExecutions   int64          `json:"total_executions"`
	AverageScore      float64        `json:"average_score"`
	MinScore          float64        `json:"min_score"`
	MaxScore          float64        `json:"max_score"`
	StdDeviation      float64        `json:"std_deviation"`
	SuccessRate       float64        `json:"success_rate"`
	AverageLatency    float64        `json:"average_latency_ms"`
	LastExecution     time.Time      `json:"last_execution"`
	ScoreDistribution map[string]int `json:"score_distribution"` // Score ranges to counts
}

// ModelStats contains statistics for a specific model
type ModelStats struct {
	Name                string    `json:"name"`
	TotalRequests       int64     `json:"total_requests"`
	TotalTokensInput    int64     `json:"total_tokens_input"`
	TotalTokensOutput   int64     `json:"total_tokens_output"`
	TotalCost           float64   `json:"total_cost"`
	AverageLatency      float64   `json:"average_latency_ms"`
	AverageTokensPerReq float64   `json:"average_tokens_per_request"`
	ErrorRate           float64   `json:"error_rate"`
	LastUsed            time.Time `json:"last_used"`
	CostPerToken        float64   `json:"cost_per_token"`
}

// CostAnalysis provides detailed cost breakdown and projections
type CostAnalysis struct {
	TotalCostToDate      float64            `json:"total_cost_to_date"`
	CostToday            float64            `json:"cost_today"`
	CostThisWeek         float64            `json:"cost_this_week"`
	CostThisMonth        float64            `json:"cost_this_month"`
	ProjectedMonthlyCost float64            `json:"projected_monthly_cost"`
	CostByModel          map[string]float64 `json:"cost_by_model"`
	CostByEvaluator      map[string]float64 `json:"cost_by_evaluator"`
	CostTrend            []CostDataPoint    `json:"cost_trend"`
	BudgetUtilization    float64            `json:"budget_utilization"`
}

// CostDataPoint represents a cost measurement at a specific time
type CostDataPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Cost      float64   `json:"cost"`
	Tokens    int64     `json:"tokens"`
}

// TrendAnalysis provides trend information and forecasting
type TrendAnalysis struct {
	LatencyTrend       string  `json:"latency_trend"`       // "improving", "degrading", "stable"
	ThroughputTrend    string  `json:"throughput_trend"`    // "improving", "degrading", "stable"
	ErrorRateTrend     string  `json:"error_rate_trend"`    // "improving", "degrading", "stable"
	QualityTrend       string  `json:"quality_trend"`       // "improving", "degrading", "stable"
	UsageTrend         string  `json:"usage_trend"`         // "increasing", "decreasing", "stable"
	LatencyForecast    float64 `json:"latency_forecast"`    // Predicted latency next period
	ThroughputForecast float64 `json:"throughput_forecast"` // Predicted throughput next period
	CostForecast       float64 `json:"cost_forecast"`       // Predicted cost next period
	TrendConfidence    float64 `json:"trend_confidence"`    // 0-1 confidence in trend analysis
}

// SystemHealthStatus provides overall system health assessment
type SystemHealthStatus struct {
	OverallHealth   string            `json:"overall_health"`   // "healthy", "warning", "critical"
	HealthScore     float64           `json:"health_score"`     // 0-1 composite health score
	ComponentHealth map[string]string `json:"component_health"` // Component-specific health
	Issues          []string          `json:"issues"`           // Current issues
	Recommendations []string          `json:"recommendations"`  // System recommendations
	LastHealthCheck time.Time         `json:"last_health_check"`
}

// NewAnalyticsDashboard creates a new analytics dashboard
func NewAnalyticsDashboard(metricsCollector *MetricsCollector, performanceMonitor *PerformanceMonitor, alertManager *AlertManager) *AnalyticsDashboard {
	return &AnalyticsDashboard{
		metricsCollector:   metricsCollector,
		performanceMonitor: performanceMonitor,
		alertManager:       alertManager,
		updateInterval:     30 * time.Second, // Update every 30 seconds
		stopChan:           make(chan struct{}),
		dashboardData: &DashboardData{
			EvaluatorMetrics: make(map[string]*EvaluatorStats),
			ModelMetrics:     make(map[string]*ModelStats),
		},
	}
}

// Start begins the analytics dashboard background updates
func (ad *AnalyticsDashboard) Start(ctx context.Context) {
	ad.mu.Lock()
	if ad.isRunning {
		ad.mu.Unlock()
		return
	}
	ad.isRunning = true
	ad.mu.Unlock()

	go ad.updateLoop(ctx)
}

// Stop stops the analytics dashboard background updates
func (ad *AnalyticsDashboard) Stop() {
	ad.mu.Lock()
	if !ad.isRunning {
		ad.mu.Unlock()
		return
	}
	ad.isRunning = false
	ad.mu.Unlock()

	close(ad.stopChan)
}

// updateLoop runs the periodic dashboard data updates
func (ad *AnalyticsDashboard) updateLoop(ctx context.Context) {
	ticker := time.NewTicker(ad.updateInterval)
	defer ticker.Stop()

	// Initial update
	ad.updateDashboardData(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ad.stopChan:
			return
		case <-ticker.C:
			ad.updateDashboardData(ctx)
		}
	}
}

// updateDashboardData refreshes all dashboard data
func (ad *AnalyticsDashboard) updateDashboardData(ctx context.Context) {
	ad.mu.Lock()
	defer ad.mu.Unlock()

	now := time.Now()
	ad.dashboardData.Timestamp = now

	// Update performance summary
	ad.dashboardData.Summary = ad.performanceMonitor.GetPerformanceSummary()

	// Update recent performance snapshots
	ad.dashboardData.RecentPerformance = ad.performanceMonitor.GetRecentSnapshots(20)

	// Update active alerts (simulate for now - in real implementation, would track active alerts)
	ad.dashboardData.ActiveAlerts = []Alert{} // Would be populated from alert manager

	// Update cost analysis
	ad.dashboardData.CostAnalysis = ad.calculateCostAnalysis()

	// Update trend analysis
	ad.dashboardData.TrendAnalysis = ad.calculateTrendAnalysis()

	// Update health status
	ad.dashboardData.HealthStatus = ad.calculateHealthStatus()
}

// GetDashboardData returns the current dashboard data
func (ad *AnalyticsDashboard) GetDashboardData() *DashboardData {
	ad.mu.RLock()
	defer ad.mu.RUnlock()

	// Return a copy to avoid concurrent modification
	data := *ad.dashboardData
	return &data
}

// GetDashboardJSON returns the dashboard data as JSON
func (ad *AnalyticsDashboard) GetDashboardJSON() ([]byte, error) {
	data := ad.GetDashboardData()
	return json.MarshalIndent(data, "", "  ")
}

// UpdateEvaluatorStats updates statistics for a specific evaluator
func (ad *AnalyticsDashboard) UpdateEvaluatorStats(evaluatorName string, score, latency float64, success bool) {
	ad.mu.Lock()
	defer ad.mu.Unlock()

	stats, exists := ad.dashboardData.EvaluatorMetrics[evaluatorName]
	if !exists {
		stats = &EvaluatorStats{
			Name:              evaluatorName,
			MinScore:          score,
			MaxScore:          score,
			ScoreDistribution: make(map[string]int),
		}
		ad.dashboardData.EvaluatorMetrics[evaluatorName] = stats
	}

	stats.TotalExecutions++
	stats.LastExecution = time.Now()

	// Update score statistics
	prevTotal := stats.AverageScore * float64(stats.TotalExecutions-1)
	stats.AverageScore = (prevTotal + score) / float64(stats.TotalExecutions)

	if score < stats.MinScore {
		stats.MinScore = score
	}
	if score > stats.MaxScore {
		stats.MaxScore = score
	}

	// Update latency
	prevLatencyTotal := stats.AverageLatency * float64(stats.TotalExecutions-1)
	stats.AverageLatency = (prevLatencyTotal + latency) / float64(stats.TotalExecutions)

	// Update success rate
	if success {
		successCount := stats.SuccessRate * float64(stats.TotalExecutions-1)
		stats.SuccessRate = (successCount + 1) / float64(stats.TotalExecutions)
	} else {
		successCount := stats.SuccessRate * float64(stats.TotalExecutions-1)
		stats.SuccessRate = successCount / float64(stats.TotalExecutions)
	}

	// Update score distribution
	scoreRange := ad.getScoreRange(score)
	stats.ScoreDistribution[scoreRange]++
}

// UpdateModelStats updates statistics for a specific model
func (ad *AnalyticsDashboard) UpdateModelStats(modelName string, inputTokens, outputTokens int64, cost, latency float64, success bool) {
	ad.mu.Lock()
	defer ad.mu.Unlock()

	stats, exists := ad.dashboardData.ModelMetrics[modelName]
	if !exists {
		stats = &ModelStats{
			Name: modelName,
		}
		ad.dashboardData.ModelMetrics[modelName] = stats
	}

	stats.TotalRequests++
	stats.TotalTokensInput += inputTokens
	stats.TotalTokensOutput += outputTokens
	stats.TotalCost += cost
	stats.LastUsed = time.Now()

	// Update averages
	prevLatencyTotal := stats.AverageLatency * float64(stats.TotalRequests-1)
	stats.AverageLatency = (prevLatencyTotal + latency) / float64(stats.TotalRequests)

	totalTokens := stats.TotalTokensInput + stats.TotalTokensOutput
	stats.AverageTokensPerReq = float64(totalTokens) / float64(stats.TotalRequests)

	if totalTokens > 0 {
		stats.CostPerToken = stats.TotalCost / float64(totalTokens)
	}

	// Update error rate
	if !success {
		errorCount := stats.ErrorRate * float64(stats.TotalRequests-1)
		stats.ErrorRate = (errorCount + 1) / float64(stats.TotalRequests)
	} else {
		errorCount := stats.ErrorRate * float64(stats.TotalRequests-1)
		stats.ErrorRate = errorCount / float64(stats.TotalRequests)
	}
}

// calculateCostAnalysis computes cost analysis metrics
func (ad *AnalyticsDashboard) calculateCostAnalysis() *CostAnalysis {
	analysis := &CostAnalysis{
		CostByModel:     make(map[string]float64),
		CostByEvaluator: make(map[string]float64),
		CostTrend:       make([]CostDataPoint, 0),
	}

	// Calculate total costs from model stats
	for modelName, stats := range ad.dashboardData.ModelMetrics {
		analysis.TotalCostToDate += stats.TotalCost
		analysis.CostByModel[modelName] = stats.TotalCost
	}

	// Simple projections (in a real implementation, would use historical data)
	analysis.CostToday = analysis.TotalCostToDate * 0.1          // Assume 10% of total was today
	analysis.CostThisWeek = analysis.TotalCostToDate * 0.3       // Assume 30% was this week
	analysis.CostThisMonth = analysis.TotalCostToDate * 0.8      // Assume 80% was this month
	analysis.ProjectedMonthlyCost = analysis.CostThisMonth / 0.8 // Simple projection

	return analysis
}

// calculateTrendAnalysis computes trend analysis
func (ad *AnalyticsDashboard) calculateTrendAnalysis() *TrendAnalysis {
	snapshots := ad.dashboardData.RecentPerformance
	if len(snapshots) < 2 {
		return &TrendAnalysis{
			LatencyTrend:    "stable",
			ThroughputTrend: "stable",
			ErrorRateTrend:  "stable",
			QualityTrend:    "stable",
			UsageTrend:      "stable",
			TrendConfidence: 0.5,
		}
	}

	// Simple trend analysis based on first vs last half of recent data
	half := len(snapshots) / 2
	firstHalf := snapshots[:half]
	secondHalf := snapshots[half:]

	firstAvgLatency := ad.averageLatency(firstHalf)
	secondAvgLatency := ad.averageLatency(secondHalf)

	firstAvgThroughput := ad.averageThroughput(firstHalf)
	secondAvgThroughput := ad.averageThroughput(secondHalf)

	firstAvgErrorRate := ad.averageErrorRate(firstHalf)
	secondAvgErrorRate := ad.averageErrorRate(secondHalf)

	analysis := &TrendAnalysis{
		LatencyTrend:       ad.classifyTrend(firstAvgLatency, secondAvgLatency, true),        // Lower is better
		ThroughputTrend:    ad.classifyTrend(firstAvgThroughput, secondAvgThroughput, false), // Higher is better
		ErrorRateTrend:     ad.classifyTrend(firstAvgErrorRate, secondAvgErrorRate, true),    // Lower is better
		QualityTrend:       "stable",                                                         // Would need quality scores to analyze
		UsageTrend:         "stable",                                                         // Would need usage data to analyze
		LatencyForecast:    secondAvgLatency,                                                 // Simple forecast = current average
		ThroughputForecast: secondAvgThroughput,                                              // Simple forecast = current average
		TrendConfidence:    0.7,                                                              // Medium confidence for simple analysis
	}

	return analysis
}

// calculateHealthStatus computes overall system health
func (ad *AnalyticsDashboard) calculateHealthStatus() *SystemHealthStatus {
	status := &SystemHealthStatus{
		ComponentHealth: make(map[string]string),
		Issues:          make([]string, 0),
		Recommendations: make([]string, 0),
		LastHealthCheck: time.Now(),
	}

	healthScore := 1.0

	// Check performance metrics
	summary := ad.dashboardData.Summary

	// Latency health
	if summary.AverageLatencyMs > 5000 { // > 5 seconds
		status.ComponentHealth["latency"] = "critical"
		healthScore -= 0.3
		status.Issues = append(status.Issues, "High average latency detected")
		status.Recommendations = append(status.Recommendations, "Consider optimizing model calls or increasing concurrency")
	} else if summary.AverageLatencyMs > 2000 { // > 2 seconds
		status.ComponentHealth["latency"] = "warning"
		healthScore -= 0.1
		status.Issues = append(status.Issues, "Elevated latency detected")
	} else {
		status.ComponentHealth["latency"] = "healthy"
	}

	// Error rate health
	if summary.AverageErrorRate > 0.1 { // > 10%
		status.ComponentHealth["error_rate"] = "critical"
		healthScore -= 0.4
		status.Issues = append(status.Issues, "High error rate detected")
		status.Recommendations = append(status.Recommendations, "Investigate and fix error causes")
	} else if summary.AverageErrorRate > 0.05 { // > 5%
		status.ComponentHealth["error_rate"] = "warning"
		healthScore -= 0.1
		status.Issues = append(status.Issues, "Elevated error rate detected")
	} else {
		status.ComponentHealth["error_rate"] = "healthy"
	}

	// Throughput health
	if summary.AverageThroughput < 1.0 { // < 1 eval/sec
		status.ComponentHealth["throughput"] = "warning"
		healthScore -= 0.1
		status.Issues = append(status.Issues, "Low throughput detected")
		status.Recommendations = append(status.Recommendations, "Consider performance optimization")
	} else {
		status.ComponentHealth["throughput"] = "healthy"
	}

	// Cost health (example thresholds)
	if ad.dashboardData.CostAnalysis != nil && ad.dashboardData.CostAnalysis.CostToday > 100 {
		status.ComponentHealth["cost"] = "warning"
		healthScore -= 0.1
		status.Issues = append(status.Issues, "High daily cost detected")
		status.Recommendations = append(status.Recommendations, "Monitor and optimize model usage costs")
	} else {
		status.ComponentHealth["cost"] = "healthy"
	}

	// Overall health classification
	status.HealthScore = math.Max(0, healthScore)

	if healthScore >= 0.9 {
		status.OverallHealth = "healthy"
	} else if healthScore >= 0.7 {
		status.OverallHealth = "warning"
	} else {
		status.OverallHealth = "critical"
	}

	return status
}

// Helper functions

func (ad *AnalyticsDashboard) getScoreRange(score float64) string {
	if score >= 0.9 {
		return "excellent"
	} else if score >= 0.8 {
		return "good"
	} else if score >= 0.7 {
		return "fair"
	} else if score >= 0.6 {
		return "poor"
	} else {
		return "failing"
	}
}

func (ad *AnalyticsDashboard) averageLatency(snapshots []PerformanceSnapshot) float64 {
	if len(snapshots) == 0 {
		return 0
	}

	total := 0.0
	for _, s := range snapshots {
		total += s.AverageLatency
	}
	return total / float64(len(snapshots))
}

func (ad *AnalyticsDashboard) averageThroughput(snapshots []PerformanceSnapshot) float64 {
	if len(snapshots) == 0 {
		return 0
	}

	total := 0.0
	for _, s := range snapshots {
		total += s.ThroughputPerSecond
	}
	return total / float64(len(snapshots))
}

func (ad *AnalyticsDashboard) averageErrorRate(snapshots []PerformanceSnapshot) float64 {
	if len(snapshots) == 0 {
		return 0
	}

	total := 0.0
	for _, s := range snapshots {
		total += s.ErrorRate
	}
	return total / float64(len(snapshots))
}

func (ad *AnalyticsDashboard) classifyTrend(first, second float64, lowerIsBetter bool) string {
	threshold := 0.05 // 5% change threshold

	if math.Abs(second-first) < threshold {
		return "stable"
	}

	if lowerIsBetter {
		if second < first {
			return "improving"
		} else {
			return "degrading"
		}
	} else {
		if second > first {
			return "improving"
		} else {
			return "degrading"
		}
	}
}

// GetModelLeaderboard returns models ranked by performance
func (ad *AnalyticsDashboard) GetModelLeaderboard() []ModelRanking {
	ad.mu.RLock()
	defer ad.mu.RUnlock()

	rankings := make([]ModelRanking, 0, len(ad.dashboardData.ModelMetrics))

	for _, stats := range ad.dashboardData.ModelMetrics {
		ranking := ModelRanking{
			ModelName:        stats.Name,
			TotalRequests:    stats.TotalRequests,
			AverageLatency:   stats.AverageLatency,
			ErrorRate:        stats.ErrorRate,
			CostEfficiency:   ad.calculateCostEfficiency(stats),
			PerformanceScore: ad.calculatePerformanceScore(stats),
		}
		rankings = append(rankings, ranking)
	}

	// Sort by performance score descending
	sort.Slice(rankings, func(i, j int) bool {
		return rankings[i].PerformanceScore > rankings[j].PerformanceScore
	})

	return rankings
}

// ModelRanking represents a model's performance ranking
type ModelRanking struct {
	ModelName        string  `json:"model_name"`
	TotalRequests    int64   `json:"total_requests"`
	AverageLatency   float64 `json:"average_latency"`
	ErrorRate        float64 `json:"error_rate"`
	CostEfficiency   float64 `json:"cost_efficiency"`
	PerformanceScore float64 `json:"performance_score"`
}

// calculateCostEfficiency computes cost efficiency score (higher is better)
func (ad *AnalyticsDashboard) calculateCostEfficiency(stats *ModelStats) float64 {
	if stats.CostPerToken == 0 {
		return 1.0
	}

	// Simple efficiency score: inverse of cost per token, normalized
	efficiency := 1.0 / (stats.CostPerToken * 1000) // Scale for readability
	return math.Min(1.0, efficiency)
}

// calculatePerformanceScore computes overall performance score
func (ad *AnalyticsDashboard) calculatePerformanceScore(stats *ModelStats) float64 {
	if stats.TotalRequests == 0 {
		return 0.0
	}

	// Weighted composite score
	latencyScore := math.Max(0, 1.0-stats.AverageLatency/10000) // Penalize high latency
	errorScore := math.Max(0, 1.0-stats.ErrorRate)              // Penalize errors
	efficiencyScore := ad.calculateCostEfficiency(stats)        // Reward efficiency

	// Weighted average
	return (latencyScore*0.4 + errorScore*0.4 + efficiencyScore*0.2)
}

// SetUpdateInterval sets the dashboard update interval
func (ad *AnalyticsDashboard) SetUpdateInterval(interval time.Duration) {
	ad.mu.Lock()
	defer ad.mu.Unlock()
	ad.updateInterval = interval
}
