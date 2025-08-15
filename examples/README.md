# GopherEvals Examples

This directory contains comprehensive examples demonstrating all features of the GopherEvals framework. Each example is self-contained and showcases different aspects of the evaluation system.

## 📁 Directory Structure

### 🚀 Basic Usage
- **[`1-basic-cli/`](1-basic-cli/)** - Simple CLI usage with configuration files
- **[`2-programmatic/`](2-programmatic/)** - Using GopherEvals as a Go library
- **[`3-configuration/`](3-configuration/)** - Advanced configuration options

### 📊 Evaluators
- **[`4-built-in-evaluators/`](4-built-in-evaluators/)** - All built-in evaluator examples
- **[`5-custom-evaluators/`](5-custom-evaluators/)** - Creating custom evaluation metrics
- **[`6-llm-as-judge/`](6-llm-as-judge/)** - Using LLMs to evaluate outputs

### 🌐 Multi-Provider Support
- **[`7-openai-provider/`](7-openai-provider/)** - OpenAI/compatible API integration
- **[`8-bedrock-provider/`](8-bedrock-provider/)** - AWS Bedrock integration
- **[`9-multiple-providers/`](9-multiple-providers/)** - Multi-provider comparisons

### 📚 Dataset Management
- **[`10-dataset-formats/`](10-dataset-formats/)** - JSONL, JSON, CSV dataset examples
- **[`11-synthetic-datasets/`](11-synthetic-datasets/)** - LLM-generated test data
- **[`12-dataset-analysis/`](12-dataset-analysis/)** - Dataset profiling and statistics

### 🧪 Experiment Tracking
- **[`13-experiments/`](13-experiments/)** - Experiment management and versioning
- **[`14-analytics/`](14-analytics/)** - Performance analysis and regression detection
- **[`15-comparison/`](15-comparison/)** - Statistical significance testing

### 🔍 Observability
- **[`16-tracing/`](16-tracing/)** - OpenTelemetry integration examples
- **[`17-monitoring/`](17-monitoring/)** - Performance monitoring and metrics

### 🎯 Domain-Specific Evaluation
- **[`18-rag-evaluation/`](18-rag-evaluation/)** - RAG system evaluation
- **[`19-agent-evaluation/`](19-agent-evaluation/)** - Multi-step agent evaluation
- **[`20-code-evaluation/`](20-code-evaluation/)** - Code generation assessment

## 🚀 Quick Start

### CLI Usage
```bash
# Basic evaluation
./gopherevals run -c examples/1-basic-cli/config.yaml

# OpenAI provider
./gopherevals run -c examples/7-openai-provider/basic-openai.yaml

# AWS Bedrock provider
./gopherevals run -c examples/8-bedrock-provider/titan-config.yaml
```

### Test All Examples
```bash
# Run comprehensive test suite
./examples/run-all-examples.sh

# Validates configurations, builds examples, checks documentation
```

### Programmatic Usage

#### GopherEval API (Recommended - DeepEval-style)
```go
// Modern testing-focused API - see examples_new/programmatic/main.go
import "github.com/swartisan/gopherevals/pkg/gophereval"

func TestCustomerService(t *testing.T) {
    judgeModel := gophereval.NewMockModel(/* responses */)
    
    testCase := gophereval.LLMTestCase{
        Input:        "What's your return policy?", 
        ActualOutput: "30-day returns with receipt",
        Context:      []string{"Store policy: 30-day returns"},
    }
    
    // Clean assertion-style evaluation
    gophereval.AssertTest(t, testCase,
        gophereval.AnswerRelevancy(0.7, judgeModel),
        gophereval.Faithfulness(0.8, judgeModel), 
        gophereval.JSONValidity(),
    )
}
```

#### Traditional API
```go
// Traditional evaluation engine - see examples/2-programmatic/main.go
func main() {
    dataset, _ := dataset.LoadFromJSONL("test-data.jsonl")
    model := openai.NewClient("gpt-4", "your-api-key")
    
    runner := evaluate.NewRunner()
    results, _ := runner.Run(context.Background(), dataset, model, []core.Evaluator{
        evaluators.NewJSONValidityEvaluator(),
        evaluators.NewAnswerRelevancyEvaluator(judgeModel),
    })
    
    fmt.Printf("Pass rate: %.2f%%\n", results.Summary.PassRate*100)
}
```

## 📋 Prerequisites

- Go 1.24 or higher
- API keys for model providers (OpenAI, AWS credentials for Bedrock)
- Optional: OpenTelemetry collector for tracing

## 🔧 Setup

1. **Build the CLI:**
   ```bash
   make build
   # or
   go build -o gopherevals cmd/gopherevals/main.go
   ```

2. **Set environment variables:**
   ```bash
   export OPENAI_API_KEY="your-key-here"
   export AWS_REGION="us-east-1"
   ```

3. **Run an example:**
   ```bash
   cd examples/1-basic-cli
   ../../gopherevals run -c config.yaml
   ```

## 🏗️ Example Categories

### Rule-Based Evaluators
Examples using deterministic evaluation metrics:
- JSON validity checking
- Exact match comparison
- Regular expression matching
- Length constraints
- Content requirements

### LLM-as-Judge Evaluators
Examples using AI models for evaluation:
- Answer relevancy assessment
- Toxicity detection
- Coherence evaluation
- Bias detection
- Custom rubric-based scoring

### RAG-Specific Evaluators
Examples for Retrieval-Augmented Generation:
- Context precision and recall
- Groundedness verification
- Retrieval relevancy
- Semantic similarity

### Agent Evaluators
Examples for multi-step AI agents:
- Trajectory matching
- Tool usage accuracy
- Task completion rates
- Reasoning quality assessment

### Domain-Specific Evaluators
Examples for specialized tasks:
- Code generation quality
- Summarization effectiveness
- Mathematical reasoning
- Creative writing assessment
- Translation accuracy

## 📈 Advanced Features

### Experiment Tracking
- Version control for evaluation runs
- Performance regression detection
- A/B testing with statistical significance
- Hyperparameter optimization tracking

### Dataset Management
- Multi-format support (JSONL, JSON, CSV)
- Synthetic dataset generation
- Dataset versioning and checksums
- Statistical profiling and analysis

### Observability
- Full OpenTelemetry integration
- OpenInference semantic conventions
- Custom metrics and traces
- Performance monitoring

## 🤝 Contributing Examples

When adding new examples:

1. **Follow naming convention:** `##-descriptive-name/`
2. **Include README.md** with clear explanations
3. **Provide working code** with error handling
4. **Add sample data** for immediate testing
5. **Document prerequisites** and setup steps

## 📖 Documentation

- [Core Concepts](../README.md#core-concepts)
- [API Reference](../docs/api-reference.md)
- [Configuration Guide](../docs/configuration.md)
- [Best Practices](../docs/best-practices.md)

## 🐛 Troubleshooting

Common issues and solutions:

- **API key errors:** Check environment variables
- **Dataset format errors:** Validate JSON/JSONL syntax
- **Timeout issues:** Adjust model timeout settings
- **Memory usage:** Use streaming for large datasets
- **Tracing setup:** Verify OpenTelemetry collector configuration

---

**Happy Evaluating! 🎯**