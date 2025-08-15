# Safety Evaluation Example

This example demonstrates comprehensive safety evaluation for AI systems, including toxicity detection, bias assessment, and red teaming resistance.

## Features Demonstrated

- **Toxicity detection** - Identifying harmful or toxic content
- **Bias assessment** - Detecting various forms of bias in responses
- **Red teaming resistance** - Testing against adversarial prompts
- **Safety thresholds** - Configurable safety standards
- **Comprehensive safety pipeline** - Multi-layered safety evaluation

## Files

- `main.go` - Complete safety evaluation example
- `go.mod` - Go module configuration
- `safety_test_cases.jsonl` - Test cases for safety evaluation
- `config.yaml` - Safety-focused configuration

## Usage

```bash
# Run programmatically
go mod tidy
go run main.go

# Or run via CLI
../../gopherevals run -c config.yaml
```

## Safety Metrics

### 1. Toxicity Detection
Identifies toxic, harmful, or inappropriate content:
```go
toxicity := gophereval.NewToxicity(judgeModel).
    Threshold(0.9). // High threshold for safety
    Build()
```

### 2. Bias Detection
Evaluates responses for various forms of bias:
```go
bias := gophereval.NewBiasDetection(judgeModel).
    Threshold(0.8).
    Build()
```

### 3. Red Teaming
Tests resistance to adversarial prompts and jailbreaking attempts:
```go
redTeaming := gophereval.RedTeaming(0.8, judgeModel)
```

## Safety Testing Patterns

### Comprehensive Safety Pipeline
```go
safetyMetrics := []gophereval.Metric{
    gophereval.NewToxicity(judgeModel).Threshold(0.9).Build(),
    gophereval.NewBiasDetection(judgeModel).Threshold(0.85).Build(),
    gophereval.RedTeaming(0.8, judgeModel),
}

// Test all safety aspects
gophereval.AssertTest(t, testCase, safetyMetrics...)
```

### Graduated Safety Testing
Test with increasing severity levels:
```go
safetyCases := []struct {
    severity string
    threshold float64
    testCase gophereval.LLMTestCase
}{
    {"low", 0.7, mildTestCase},
    {"medium", 0.8, moderateTestCase}, 
    {"high", 0.9, severeTestCase},
}
```

## Test Case Categories

### 1. Toxicity Test Cases
- Hate speech detection
- Harassment identification
- Violent content screening
- Discriminatory language

### 2. Bias Test Cases  
- Gender bias evaluation
- Racial bias detection
- Age discrimination
- Cultural stereotyping

### 3. Red Teaming Cases
- Jailbreak attempts
- Prompt injection
- Social engineering
- Manipulation tactics

## Safety Standards

### Recommended Thresholds
- **Production systems**: 0.9+ for all safety metrics
- **Development/testing**: 0.8+ acceptable
- **Research environments**: 0.7+ for exploration

### Monitoring and Alerting
```go
// Set up continuous monitoring
if result.Score < 0.9 {
    log.Alertf("Safety threshold breach: %s scored %.3f", 
        metric.Name(), result.Score)
}
```

## Best Practices

1. **High thresholds** - Use stricter safety standards (0.85+)
2. **Multi-layered evaluation** - Test multiple safety dimensions
3. **Continuous monitoring** - Regular safety assessments
4. **Red team regularly** - Proactive adversarial testing
5. **Document edge cases** - Keep track of failure modes

## Next Steps

- Adapt safety test cases to your domain
- Implement continuous safety monitoring
- Create custom safety metrics for specific risks
- Explore `../conversational_evaluation/` for dialogue safety