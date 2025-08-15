# Multiple Providers Integration Example

This example demonstrates how to evaluate and compare models from different providers using GopherEvals. It showcases:

- **Multi-Provider Support**: OpenAI, AWS Bedrock, and OpenAI-compatible APIs
- **Comparative Analysis**: Side-by-side model performance comparison
- **Comprehensive Reporting**: Detailed metrics and recommendations

## Supported Providers

### OpenAI
- GPT-3.5-turbo
- GPT-4 (with appropriate access)

### AWS Bedrock
- Anthropic 3 Haiku
- Anthropic 3 Sonnet
- (Easily extensible to other Bedrock models)

### OpenAI-Compatible APIs
- Local inference servers (Ollama, LocalAI, etc.)
- Custom hosted models
- Any OpenAI-compatible endpoint

## Configuration

### OpenAI
```bash
export OPENAI_API_KEY="your-openai-api-key"
```

### AWS Bedrock
```bash
export AWS_REGION="us-east-1"
# Configure AWS credentials via AWS CLI, IAM roles, or environment variables
aws configure
```

### OpenAI-Compatible APIs
```bash
export OPENAI_COMPATIBLE_URL="http://localhost:11434/v1"  # Example: Ollama
export OPENAI_COMPATIBLE_KEY="your-api-key-if-required"   # Optional
```

## Usage

```bash
# Run the multi-provider comparison
go run main.go
```

## Output

The example provides:

1. **Individual Model Results**: Pass rates, execution times, and evaluator scores for each model
2. **Comparison Table**: Side-by-side metrics for easy comparison
3. **Performance Analysis**: Best performing model identification
4. **Detailed Scoring**: Breakdown by evaluator type
5. **Recommendations**: Data-driven suggestions for model selection

## Evaluation Criteria

The example uses multiple evaluators:

- **Length Evaluation**: Response length appropriateness (20-500 characters)
- **Content Analysis**: Presence of helpful keywords, absence of error terms
- **Answer Relevancy**: LLM-based assessment of response relevance (if judge model available)
- **Coherence**: LLM-based evaluation of logical flow and structure

## Customization

You can easily customize this example by:

- **Adding More Models**: Extend the `initializeModels()` function
- **Custom Evaluators**: Add domain-specific evaluators to `evaluatorList`
- **Different Test Cases**: Modify `createTestDataset()` for your use case
- **Custom Metrics**: Add additional analysis in `generateComparisonReport()`

## Use Cases

This example is ideal for:

- **Model Selection**: Choosing the best model for your specific use case
- **A/B Testing**: Comparing different models or configurations
- **Performance Monitoring**: Regular evaluation of model performance
- **Cost Optimization**: Balancing quality and cost across providers
- **Compliance**: Ensuring models meet quality standards

The comprehensive reporting helps you make data-driven decisions about which models to use in production.