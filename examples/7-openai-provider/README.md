# OpenAI Provider Examples

This example demonstrates comprehensive usage of the OpenAI-compatible provider, including different models, configurations, and API options.

## Files

- `basic-openai.yaml` - Basic OpenAI configuration
- `chat-models.yaml` - Chat model configuration
- `custom-endpoint.yaml` - Custom API endpoint configuration
- `temperature-comparison.yaml` - Different temperature settings
- `streaming-config.yaml` - Streaming response configuration
- `main.go` - Programmatic OpenAI client usage

## Provider Configurations

### 1. Basic OpenAI Setup
```yaml
model:
  provider: "openai"
  config:
    model: "gpt-3.5-turbo"
    api_key: "${OPENAI_API_KEY}"
```

### 2. Advanced Configuration
```yaml
model:
  provider: "openai"
  config:
    model: "gpt-4"
    api_key: "${OPENAI_API_KEY}"
    base_url: "https://api.openai.com/v1"
    temperature: 0.7
    max_tokens: 1000
    top_p: 0.9
    frequency_penalty: 0.0
    presence_penalty: 0.0
```

### 3. Custom Endpoint (OpenAI-Compatible)
```yaml
model:
  provider: "openai"
  config:
    model: "llama2-13b"
    api_key: "local-key"
    base_url: "http://localhost:8000/v1"
```

## Supported Models

### OpenAI Official Models
- `gpt-4-turbo-preview`
- `gpt-4`  
- `gpt-3.5-turbo`
- `gpt-3.5-turbo-16k`

### OpenAI-Compatible Services
- **LM Studio**: Local model serving
- **LocalAI**: Self-hosted OpenAI API
- **Text Generation WebUI**: Gradio interface
- **vLLM**: High-performance inference
- **Ollama**: Local model runner

## Usage Examples

### CLI Usage
```bash
# Basic OpenAI evaluation
../../gopherevals run -c basic-openai.yaml

# Compare different temperatures
../../gopherevals run -c temperature-comparison.yaml

# Use custom endpoint
../../gopherevals run -c custom-endpoint.yaml
```

### Programmatic Usage
```go
// Basic client
client := openai.NewClient("gpt-3.5-turbo", apiKey)

// With custom configuration
config := openai.Config{
    Model:       "gpt-4",
    APIKey:      apiKey,
    BaseURL:     "https://api.openai.com/v1",
    Temperature: 0.7,
    MaxTokens:   1000,
}
client := openai.NewClientWithConfig(config)
```

## Configuration Parameters

| Parameter | Description | Default |
|-----------|-------------|---------|
| `model` | Model identifier | Required |
| `api_key` | Authentication key | Required |
| `base_url` | API endpoint URL | `https://api.openai.com/v1` |
| `temperature` | Randomness (0-2) | `1.0` |
| `max_tokens` | Response length limit | `null` |
| `top_p` | Nucleus sampling | `1.0` |
| `frequency_penalty` | Repetition penalty | `0.0` |
| `presence_penalty` | Topic penalty | `0.0` |
| `timeout` | Request timeout | `30s` |

## Error Handling

Common issues and solutions:

### Authentication Errors
```
Error: 401 Unauthorized
Solution: Check OPENAI_API_KEY environment variable
```

### Rate Limiting
```
Error: 429 Too Many Requests
Solution: Implement retry logic or reduce concurrency
```

### Model Not Found
```
Error: 404 Model not found
Solution: Verify model name and availability
```

## Best Practices

1. **API Key Security**: Use environment variables
2. **Rate Limiting**: Implement exponential backoff
3. **Cost Control**: Set `max_tokens` limits
4. **Temperature Settings**: 
   - Use `0.0-0.3` for factual tasks
   - Use `0.7-1.0` for creative tasks
5. **Error Handling**: Always check for API errors

## Running the Examples

```bash
# Set up environment
export OPENAI_API_KEY="your-api-key-here"

# Basic example
../../gopherevals run -c basic-openai.yaml

# Run programmatic example
go run main.go

# Temperature comparison
../../gopherevals run -c temperature-comparison.yaml
```

## Custom Endpoints

### LocalAI Setup
```bash
# Start LocalAI server
docker run -p 8080:8080 --name local-ai -ti localai/localai:latest

# Configure GopherEvals
model:
  provider: "openai"
  config:
    base_url: "http://localhost:8080/v1"
    model: "gpt-3.5-turbo"
    api_key: "not-needed"
```

### LM Studio Setup
```bash
# Start LM Studio server on port 1234
# Configure GopherEvals
model:
  provider: "openai"
  config:
    base_url: "http://localhost:1234/v1"
    model: "local-model"
    api_key: "lm-studio"
```

## Next Steps

- Compare with Bedrock in [`../8-bedrock-provider/`](../8-bedrock-provider/)
- Multi-provider testing in [`../9-multiple-providers/`](../9-multiple-providers/)
- LLM-as-judge examples in [`../6-llm-as-judge/`](../6-llm-as-judge/)