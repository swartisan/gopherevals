# Experiment Tracking Examples

This example demonstrates comprehensive experiment management and analytics capabilities for ML evaluation workflows.

## Files

- `basic-experiment.go` - Simple experiment tracking
- `comparison-experiment.go` - Model comparison with statistics
- `hyperparameter-optimization.go` - Parameter tuning workflow
- `regression-detection.go` - Performance regression monitoring

## Key Features

### Experiment Management
- **Version control**: Track evaluation runs with metadata
- **Reproducibility**: Store complete configuration and results
- **Comparison**: Statistical significance testing between runs
- **Regression detection**: Automated performance monitoring
- **Export**: Integration with external ML platforms

### Analytics Capabilities
- **Statistical analysis**: Mean, median, confidence intervals
- **Significance testing**: t-tests, Mann-Whitney U tests
- **Trend detection**: Performance over time analysis
- **Cost tracking**: Token usage and API cost monitoring

## Basic Usage

### CLI Experiment Tracking
```bash
# Run named experiment
../../gopherevals run -c config.yaml --experiment-name "baseline-v1"

# Compare experiments
../../gopherevals compare baseline-v1 improved-v2

# List all experiments
../../gopherevals experiments list
```

### Programmatic API
```go
// Create experiment tracker
tracker := analytics.NewExperimentTracker()

// Start experiment
experiment := tracker.StartExperiment("model-comparison-v1", map[string]interface{}{
    "model": "gpt-4",
    "temperature": 0.7,
    "dataset": "qa-eval-v2",
})

// Run evaluation
results, err := runner.Run(ctx, dataset, model, evaluators)

// Track results
experiment.RecordRun(results)

// Statistical analysis
stats := experiment.GetStatistics()
fmt.Printf("Mean score: %.3f ± %.3f\n", stats.Mean, stats.StdDev)
```

## Experiment Types

### 1. Model Comparison
```go
func CompareModels() {
    tracker := analytics.NewExperimentTracker()
    
    models := []struct{
        name string
        client core.Model
    }{
        {"gpt-3.5-turbo", openai.NewClient("gpt-3.5-turbo", apiKey)},
        {"gpt-4", openai.NewClient("gpt-4", apiKey)},
        {"claude-v2", bedrock.NewClient("anthropic.claude-v2", "us-east-1")},
    }
    
    for _, model := range models {
        exp := tracker.StartExperiment(model.name, map[string]interface{}{
            "model_type": model.name,
            "evaluation_date": time.Now(),
        })
        
        results, _ := runner.Run(ctx, dataset, model.client, evaluators)
        exp.RecordRun(results)
    }
    
    // Compare results
    comparison := tracker.CompareExperiments([]string{"gpt-3.5-turbo", "gpt-4"})
    if comparison.IsSignificant(0.05) {
        fmt.Printf("Significant difference detected: p=%.4f\n", comparison.PValue)
    }
}
```

### 2. Hyperparameter Optimization
```go
func OptimizeHyperparameters() {
    temperatures := []float64{0.0, 0.3, 0.7, 1.0}
    maxTokens := []int{100, 500, 1000}
    
    bestScore := 0.0
    bestConfig := map[string]interface{}{}
    
    for _, temp := range temperatures {
        for _, tokens := range maxTokens {
            config := openai.Config{
                Temperature: temp,
                MaxTokens: tokens,
            }
            
            model := openai.NewClientWithConfig(config)
            results, _ := runner.Run(ctx, dataset, model, evaluators)
            
            avgScore := calculateAverageScore(results)
            if avgScore > bestScore {
                bestScore = avgScore
                bestConfig = map[string]interface{}{
                    "temperature": temp,
                    "max_tokens": tokens,
                }
            }
            
            // Track experiment
            exp := tracker.StartExperiment(fmt.Sprintf("temp-%.1f-tokens-%d", temp, tokens), map[string]interface{}{
                "temperature": temp,
                "max_tokens": tokens,
                "avg_score": avgScore,
            })
            exp.RecordRun(results)
        }
    }
    
    fmt.Printf("Best configuration: %+v (score: %.3f)\n", bestConfig, bestScore)
}
```

### 3. Regression Detection
```go
func MonitorRegression() {
    tracker := analytics.NewExperimentTracker()
    
    // Load baseline experiment
    baseline := tracker.GetExperiment("baseline-v1")
    baselineStats := baseline.GetStatistics()
    
    // Run current evaluation
    currentExp := tracker.StartExperiment("current", map[string]interface{}{
        "baseline_comparison": true,
    })
    
    results, _ := runner.Run(ctx, dataset, model, evaluators)
    currentExp.RecordRun(results)
    
    // Detect regression
    regression := tracker.DetectRegression(baseline, currentExp, analytics.RegressionConfig{
        Threshold: 0.05,  // 5% degradation threshold
        Confidence: 0.95, // 95% confidence level
    })
    
    if regression.IsRegression {
        fmt.Printf("⚠️  Performance regression detected!\n")
        fmt.Printf("   Baseline: %.3f ± %.3f\n", baselineStats.Mean, baselineStats.StdDev)
        fmt.Printf("   Current:  %.3f ± %.3f\n", regression.CurrentStats.Mean, regression.CurrentStats.StdDev)
        fmt.Printf("   Change:   %.1f%%\n", regression.PercentageChange*100)
        
        // Send alerts, fail CI/CD, etc.
    }
}
```

## Statistical Analysis

### Significance Testing
```go
// t-test for normally distributed scores
ttest := analytics.TTest(experiment1.GetScores(), experiment2.GetScores())
if ttest.PValue < 0.05 {
    fmt.Printf("Statistically significant difference (p=%.4f)\n", ttest.PValue)
}

// Mann-Whitney U test for non-normal distributions
utest := analytics.MannWhitneyU(experiment1.GetScores(), experiment2.GetScores())
if utest.PValue < 0.05 {
    fmt.Printf("Significant difference (non-parametric, p=%.4f)\n", utest.PValue)
}
```

### Confidence Intervals
```go
stats := experiment.GetStatistics()
ci95 := stats.ConfidenceInterval(0.95)
fmt.Printf("95%% CI: [%.3f, %.3f]\n", ci95.Lower, ci95.Upper)
```

### Effect Size
```go
comparison := tracker.CompareExperiments([]string{"exp1", "exp2"})
cohensd := comparison.CohensD()
fmt.Printf("Effect size (Cohen's d): %.3f\n", cohensd)

// Interpretation:
// 0.2 = small effect
// 0.5 = medium effect  
// 0.8 = large effect
```

## Cost and Performance Tracking

### Token Usage Analysis
```go
experiment := tracker.GetExperiment("cost-analysis")
costStats := experiment.GetCostStatistics()

fmt.Printf("Cost Analysis:\n")
fmt.Printf("  Total tokens: %d\n", costStats.TotalTokens)
fmt.Printf("  Prompt tokens: %d\n", costStats.PromptTokens)
fmt.Printf("  Completion tokens: %d\n", costStats.CompletionTokens)
fmt.Printf("  Estimated cost: $%.4f\n", costStats.EstimatedCost)
fmt.Printf("  Avg cost per test: $%.6f\n", costStats.CostPerTest)
```

### Performance Metrics
```go
perfStats := experiment.GetPerformanceStatistics()

fmt.Printf("Performance Analysis:\n")
fmt.Printf("  Avg latency: %v\n", perfStats.AvgLatency)
fmt.Printf("  P95 latency: %v\n", perfStats.P95Latency)
fmt.Printf("  P99 latency: %v\n", perfStats.P99Latency)
fmt.Printf("  Throughput: %.2f req/s\n", perfStats.Throughput)
fmt.Printf("  Error rate: %.2f%%\n", perfStats.ErrorRate*100)
```

## Export and Integration

### MLflow Integration
```go
// Export to MLflow
exporter := analytics.NewMLflowExporter("http://localhost:5000")
err := exporter.ExportExperiment(experiment)
```

### Weights & Biases Integration
```go
// Export to W&B
exporter := analytics.NewWandBExporter(apiKey, projectName)
err := exporter.ExportExperiment(experiment)
```

### Custom Export
```go
// Export to custom format
data := experiment.ExportData()
json.Marshal(data) // Export as JSON
csv.Write(data)    // Export as CSV
```

## Best Practices

1. **Meaningful names**: Use descriptive experiment names
2. **Consistent metadata**: Track relevant hyperparameters
3. **Sufficient samples**: Run multiple iterations for statistical power
4. **Baseline comparison**: Always compare against established baselines
5. **Cost awareness**: Monitor token usage and API costs
6. **Documentation**: Record experiment purpose and findings

## Running the Examples

```bash
# Set up environment
export OPENAI_API_KEY="your-key"

# Run basic experiment tracking
go run basic-experiment.go

# Model comparison with statistics
go run comparison-experiment.go

# Hyperparameter optimization
go run hyperparameter-optimization.go

# Regression detection
go run regression-detection.go
```

## Next Steps

- Advanced analytics in [`../14-analytics/`](../14-analytics/)
- Statistical comparisons in [`../15-comparison/`](../15-comparison/)
- Performance monitoring in [`../17-monitoring/`](../17-monitoring/)