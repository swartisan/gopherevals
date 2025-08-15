# GopherEvals Examples (New GopherEval API)

This directory contains comprehensive examples demonstrating the **GopherEval DeepEval-inspired API** (`pkg/gophereval/`). Each example follows Go naming conventions and showcases the modern testing-focused evaluation approach.

> **Note**: For traditional evaluation engine examples, see the [`examples/`](../examples/) directory. This directory focuses on the recommended GopherEval API that provides a cleaner, more intuitive developer experience.

## 📁 Directory Structure

### 🚀 Basic Usage
- **[`basic_cli/`](basic_cli/)** - Simple CLI usage with configuration files
- **[`programmatic/`](programmatic/)** - Using GopherEvals as a Go library
- **[`configuration/`](configuration/)** - Advanced configuration options

### 📊 Evaluators  
- **[`builtin_evaluators/`](builtin_evaluators/)** - All built-in evaluator examples
- **[`custom_evaluators/`](custom_evaluators/)** - Creating custom evaluation metrics
- **[`llm_as_judge/`](llm_as_judge/)** - Using LLMs to evaluate outputs

### 🌐 Provider Integration
- **[`openai_provider/`](openai_provider/)** - OpenAI/compatible API integration  
- **[`bedrock_provider/`](bedrock_provider/)** - AWS Bedrock integration
- **[`multiple_providers/`](multiple_providers/)** - Multi-provider comparisons

### 📚 Dataset Management
- **[`dataset_formats/`](dataset_formats/)** - JSONL, JSON, CSV dataset examples
- **[`synthetic_datasets/`](synthetic_datasets/)** - LLM-generated test data
- **[`dataset_analysis/`](dataset_analysis/)** - Dataset profiling and statistics

### 🧪 Experiment Tracking
- **[`experiments/`](experiments/)** - Experiment management and versioning
- **[`analytics/`](analytics/)** - Performance analysis and regression detection
- **[`comparison/`](comparison/)** - Statistical significance testing

### 🔍 Observability  
- **[`tracing/`](tracing/)** - OpenTelemetry integration examples
- **[`monitoring/`](monitoring/)** - Performance monitoring and metrics

### 🎯 Domain-Specific Evaluation
- **[`rag_evaluation/`](rag_evaluation/)** - RAG system evaluation
- **[`agent_evaluation/`](agent_evaluation/)** - Multi-step agent evaluation
- **[`code_evaluation/`](code_evaluation/)** - Code generation assessment
- **[`conversational_evaluation/`](conversational_evaluation/)** - Chat/dialogue evaluation
- **[`safety_evaluation/`](safety_evaluation/)** - Safety and alignment testing
- **[`multimodal_evaluation/`](multimodal_evaluation/)** - Image and document evaluation

## 🚀 Quick Start

### CLI Usage
```bash
# Basic evaluation
./gopherevals run -c examples_new/basic_cli/config.yaml

# OpenAI provider  
./gopherevals run -c examples_new/openai_provider/basic_openai.yaml

# AWS Bedrock provider
./gopherevals run -c examples_new/bedrock_provider/claude_config.yaml
```

### Test All Examples
```bash
# Run comprehensive test suite
./examples_new/run_all_examples.sh

# Validates configurations, builds examples, checks documentation
```

### Programmatic Usage (GopherEval-inspired API)
```go
// See examples_new/programmatic/main.go for complete example
func main() {
    testCase := gophereval.LLMTestCase{
        Input:          "What's our return policy?",
        ActualOutput:   "You can return items within 30 days.",
        ExpectedOutput: "We offer 30-day returns.",
        Context:        []string{"Company policy: 30-day return window"},
    }

    // Test with multiple metrics using GopherEval-inspired API
    gophereval.AssertTest(t, testCase,
        gophereval.AnswerRelevancy(0.7, judgeModel),
        gophereval.Faithfulness(0.8, judgeModel),
        gophereval.JSONValidity(),
        gophereval.LengthConstraint(10, 200),
    )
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
   cd examples_new/basic_cli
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
- Custom G-Eval metrics

### RAG-Specific Evaluators
Examples for Retrieval-Augmented Generation:
- Context precision and recall
- Groundedness verification
- Retrieval relevancy
- Semantic similarity
- RAGAS comprehensive evaluation

### Agent Evaluators  
Examples for multi-step AI agents:
- Trajectory matching
- Tool usage accuracy
- Task completion rates
- Reasoning quality assessment

### Safety & Conversational
Examples for safety and dialogue evaluation:
- Toxicity detection
- Bias assessment
- Red teaming resistance
- Knowledge retention
- Role adherence
- Conversation coherence

### Multimodal Evaluators
Examples for vision and document tasks:
- Image description quality
- Document summarization
- Visual question answering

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

1. **Follow naming convention:** `descriptive_name/`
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