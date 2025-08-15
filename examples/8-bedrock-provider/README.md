# AWS Bedrock Provider Examples

This example demonstrates comprehensive usage of the AWS Bedrock provider with different foundation models available through Amazon Bedrock.

## Files

- `titan-config.yaml` - Amazon Titan configuration  
- `llama-config.yaml` - Meta Llama configuration
- `main.go` - Programmatic Bedrock client usage
- `regions-comparison.yaml` - Multi-region configuration

## Prerequisites

### AWS Credentials Setup
```bash
# Option 1: AWS CLI
aws configure

# Option 2: Environment variables
export AWS_ACCESS_KEY_ID="your-access-key"
export AWS_SECRET_ACCESS_KEY="your-secret-key"
export AWS_REGION="us-east-1"

# Option 3: IAM roles (for EC2/Lambda)
# Automatically detected
```

### Bedrock Model Access
1. Navigate to AWS Bedrock console
2. Request access to desired foundation models
3. Wait for approval (usually immediate for most models)

## Supported Models

### Anthropic Models
- `anthropic.claude-3-sonnet-20240229-v1:0`
- `anthropic.claude-3-haiku-20240307-v1:0`
- `anthropic.claude-v2`
- `anthropic.claude-instant-v1`

### Amazon Titan Models
- `amazon.titan-text-express-v1`
- `amazon.titan-text-lite-v1`
- `amazon.titan-embed-text-v1`

### Meta Llama Models
- `meta.llama2-70b-chat-v1`
- `meta.llama2-13b-chat-v1`

### AI21 Labs Models
- `ai21.j2-ultra-v1`
- `ai21.j2-mid-v1`

### Cohere Models
- `cohere.command-text-v14`
- `cohere.command-light-text-v14`

## Configuration Examples

### Basic Bedrock Setup
```yaml
model:
  provider: "bedrock"
  config:
    model: "anthropic.claude-3-sonnet-20240229-v1:0"
    region: "us-east-1"
```

### Advanced Configuration
```yaml
model:
  provider: "bedrock"
  config:
    model: "anthropic.claude-3-sonnet-20240229-v1:0"
    region: "us-east-1"
    max_tokens: 1000
    temperature: 0.7
    top_p: 0.9
    timeout: 30
```

### Cross-Region Setup
```yaml
model:
  provider: "bedrock"
  config:
    model: "anthropic.claude-v2"
    region: "us-west-2"  # Different region for compliance/latency
```

## Usage Examples

### CLI Usage
```bash
# Titan model evaluation
../../gopherevals run -c titan-config.yaml

# Llama model evaluation
../../gopherevals run -c llama-config.yaml
```

### Programmatic Usage
```go
// Basic Bedrock client
client := bedrock.NewClient("anthropic.claude-v2", "us-east-1")

// With custom configuration
config := bedrock.Config{
    ModelID:     "anthropic.claude-3-sonnet-20240229-v1:0",
    Region:      "us-east-1",
    MaxTokens:   1000,
    Temperature: 0.7,
}
client := bedrock.NewClientWithConfig(config)
```

## Model-Specific Configurations

### Anthropic
```yaml
model:
  provider: "bedrock"
  config:
    model: "anthropic.claude-3-sonnet-20240229-v1:0"
    region: "us-east-1"
    max_tokens: 4000  # Anthropic models support larger context
    temperature: 0.7
    top_p: 0.9
    top_k: 250
```

### Amazon Titan
```yaml
model:
  provider: "bedrock"
  config:
    model: "amazon.titan-text-express-v1"
    region: "us-east-1"
    max_tokens: 8000  # Titan Express supports large output
    temperature: 0.5
    top_p: 0.9
```

### Meta Llama
```yaml
model:
  provider: "bedrock"
  config:
    model: "meta.llama2-70b-chat-v1"
    region: "us-east-1"
    max_tokens: 2048
    temperature: 0.6
    top_p: 0.9
```

## Regional Availability

| Model Family | us-east-1 | us-west-2 | eu-west-1 | ap-southeast-1 |
|-------------|-----------|-----------|-----------|----------------|
| Anthropic | ✅ | ✅ | ✅ | ✅ |
| Titan | ✅ | ✅ | ✅ | ❌ |
| Llama | ✅ | ✅ | ❌ | ❌ |
| AI21 | ✅ | ✅ | ✅ | ✅ |
| Cohere | ✅ | ✅ | ✅ | ❌ |

## Cost Optimization

### Input/Output Token Pricing
```yaml
# For cost-sensitive evaluations, limit output tokens
model:
  config:
    max_tokens: 500  # Reduce for lower costs
    temperature: 0.3  # Lower temperature for more focused responses
```

### Batch Processing
```go
// Process multiple test cases efficiently
for _, testCase := range dataset.TestCases {
    // Batch multiple inputs in single request when possible
    result, err := client.Generate(ctx, combinedPrompt)
}
```

## Error Handling

### Common Bedrock Errors
```go
// Model access denied
if strings.Contains(err.Error(), "AccessDenied") {
    log.Fatal("Model access not enabled in Bedrock console")
}

// Regional availability
if strings.Contains(err.Error(), "ValidationException") {
    log.Fatal("Model not available in specified region")
}

// Rate limiting
if strings.Contains(err.Error(), "ThrottlingException") {
    // Implement exponential backoff
    time.Sleep(time.Second * 2)
}
```

## Best Practices

1. **Model Access**: Request model access before usage
2. **Region Selection**: Choose regions based on latency/compliance
3. **Cost Management**: Monitor token usage and set limits
4. **Error Handling**: Implement retry logic for throttling
5. **Security**: Use IAM roles instead of access keys when possible

## Performance Comparison

| Model | Avg Latency | Cost per 1K tokens | Context Length |
|-------|-------------|-------------------|----------------|
| Anthropic Sonnet | 2.1s | $0.003 | 200K |
| Anthropic Haiku | 0.8s | $0.00025 | 200K |
| Titan-Express | 1.5s | $0.0008 | 8K |
| Llama2-70B | 3.2s | $0.00065 | 4K |

## Running the Examples

```bash
# Set up AWS credentials
aws configure

# Test Anthropic model
../../gopherevals run -c titan-config.yaml

# Run programmatic example
go run main.go

# Compare different models
../../gopherevals run -c titan-config.yaml
../../gopherevals run -c llama-config.yaml
```

## Troubleshooting

### Model Access Issues
1. Check Bedrock console for model access status
2. Verify region availability
3. Confirm IAM permissions

### Authentication Problems
1. Verify AWS credentials
2. Check IAM policies
3. Test with AWS CLI first

### Performance Issues
1. Choose appropriate region
2. Consider model size vs. speed trade-offs
3. Implement request batching

## Next Steps

- Compare with OpenAI in [`../7-openai-provider/`](../7-openai-provider/)
- Multi-provider testing in [`../9-multiple-providers/`](../9-multiple-providers/)
- Cost analysis in [`../14-analytics/`](../14-analytics/)