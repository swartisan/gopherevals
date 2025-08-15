# Advanced Configuration Examples

This directory contains comprehensive configuration templates and examples for all GopherEvals features.

## Configuration Files

- `complete-config.yaml` - Full configuration with all options
- `production-config.yaml` - Production-ready configuration
- `development-config.yaml` - Development environment setup
- `minimal-config.yaml` - Minimal required configuration
- `multi-model-config.yaml` - Multiple model configurations

## Configuration Structure

```yaml
# Model configuration
model:
  provider: "openai"  # or "bedrock", "anthropic", etc.
  config:
    # Provider-specific options

# Dataset configuration
dataset:
  path: "path/to/dataset.jsonl"
  format: "jsonl"  # or "json", "csv"

# Evaluator configuration
evaluators:
  - name: "EvaluatorName"
    config:
      # Evaluator-specific options

# Output configuration
output:
  console: true
  file: "results.json"
  format: "json"  # or "yaml", "table"

# Tracing configuration (optional)
tracing:
  enabled: false
  service_name: "gopherevals"
```

## Provider Configurations

### OpenAI
```yaml
model:
  provider: "openai"
  config:
    model: "gpt-4"
    api_key: "${OPENAI_API_KEY}"
    base_url: "https://api.openai.com/v1"
    temperature: 0.7
    max_tokens: 1000
    top_p: 1.0
    frequency_penalty: 0.0
    presence_penalty: 0.0
    timeout: 30
```

### AWS Bedrock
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

### Anthropic
```yaml
model:
  provider: "anthropic"
  config:
    model: "claude-3-sonnet-20240229"
    api_key: "${ANTHROPIC_API_KEY}"
    max_tokens: 1000
    temperature: 0.7
```

### Local Models
```yaml
model:
  provider: "openai"  # Using OpenAI-compatible API
  config:
    model: "local-model"
    api_key: "not-needed"
    base_url: "http://localhost:8000/v1"
    temperature: 0.8
    timeout: 60
```

## Evaluator Configurations

### Built-in Evaluators
```yaml
evaluators:
  # Rule-based evaluators
  - name: "JSONValidity"
  
  - name: "ExactMatch"
    config:
      ignore_case: true
      trim_space: true
  
  - name: "Length"
    config:
      min_length: 10
      max_length: 500
  
  - name: "Contains"
    config:
      required: ["answer", "solution"]
      banned: ["error", "invalid"]
  
  - name: "RegexMatch"
    config:
      pattern: "^[A-Z][a-z]+$"
  
  - name: "ExecutionTime"
    config:
      max_duration: "10s"

  # LLM-based evaluators
  - name: "Faithfulness"
    config:
      judge_model: "gpt-4"
      judge_api_key: "${OPENAI_API_KEY}"
  
  - name: "AnswerRelevancy"
    config:
      judge_model: "claude-v2"
      judge_provider: "bedrock"
      judge_region: "us-east-1"
  
  - name: "Toxicity"
    config:
      threshold: 0.8
      judge_model: "gpt-3.5-turbo"
```

### Custom Evaluator Registration
```yaml
evaluators:
  - name: "CustomBusinessLogic"
    config:
      custom_threshold: 0.9
      strict_mode: true
      validation_rules:
        - "email_format"
        - "phone_format"
        - "date_format"
```

## Environment Variables

### Required Variables
```bash
# OpenAI
export OPENAI_API_KEY="sk-..."

# Anthropic
export ANTHROPIC_API_KEY="sk-ant-..."

# AWS (for Bedrock)
export AWS_ACCESS_KEY_ID="AKIA..."
export AWS_SECRET_ACCESS_KEY="..."
export AWS_REGION="us-east-1"

# Cohere
export COHERE_API_KEY="..."

# HuggingFace
export HUGGINGFACE_API_KEY="hf_..."
```

### Optional Variables
```bash
# Custom endpoints
export CUSTOM_LLM_ENDPOINT="http://localhost:8000"
export CUSTOM_API_KEY="custom-key"

# Tracing
export JAEGER_ENDPOINT="http://localhost:14268"
export HONEYCOMB_API_KEY="..."

# Database
export DATABASE_URL="postgresql://..."
```

## Configuration Validation

### Schema Validation
All configurations are validated against schemas:

```yaml
# Invalid configuration example (will fail)
model:
  provider: "invalid_provider"  # Error: unsupported provider
  config:
    temperature: 2.5  # Error: temperature must be 0-2
    max_tokens: -100  # Error: max_tokens must be positive
```

### Runtime Validation
```bash
# Validate configuration before running
../../gopherevals validate -c config.yaml

# Show configuration with resolved variables
../../gopherevals config show -c config.yaml
```

## Configuration Best Practices

### 1. Environment-Specific Configs
```bash
# Development
configs/
├── dev.yaml
├── staging.yaml
└── prod.yaml

# Use different configs per environment
../../gopherevals run -c configs/dev.yaml
```

### 2. Secrets Management
```yaml
# Never commit secrets to version control
model:
  config:
    api_key: "${OPENAI_API_KEY}"  # ✅ Use environment variables
    # api_key: "sk-actual-key"    # ❌ Never hardcode keys
```

### 3. Parameterized Configs
```yaml
# Use environment variables for flexibility
dataset:
  path: "${DATASET_PATH:-default-dataset.jsonl}"
  
evaluators:
  - name: "Length"
    config:
      min_length: ${MIN_LENGTH:-10}
      max_length: ${MAX_LENGTH:-1000}
```

### 4. Configuration Inheritance
```yaml
# base-config.yaml
defaults: &defaults
  timeout: 30
  temperature: 0.7

# specific-config.yaml
model:
  provider: "openai"
  config:
    <<: *defaults
    model: "gpt-4"
    api_key: "${OPENAI_API_KEY}"
```

## Advanced Features

### Multiple Models
```yaml
models:
  primary:
    provider: "openai"
    config:
      model: "gpt-4"
      api_key: "${OPENAI_API_KEY}"
  
  fallback:
    provider: "bedrock"
    config:
      model: "anthropic.claude-v2"
      region: "us-east-1"

# Automatic fallback on failure
failover:
  enabled: true
  max_retries: 3
  timeout_seconds: 30
```

### Conditional Evaluators
```yaml
evaluators:
  - name: "JSONValidity"
    condition: "${EVAL_JSON:-true}"
  
  - name: "Toxicity"
    condition: "${SAFETY_CHECKS:-false}"
    config:
      threshold: ${TOXICITY_THRESHOLD:-0.8}
```

### Dynamic Dataset Loading
```yaml
dataset:
  source: "database"
  query: "SELECT * FROM test_cases WHERE active = true"
  connection: "${DATABASE_URL}"
  
# Alternative: API endpoint
dataset:
  source: "api"
  endpoint: "${DATASET_API_ENDPOINT}"
  headers:
    Authorization: "Bearer ${API_TOKEN}"
```

## Configuration Templates

### Quick Start Templates
```bash
# Generate configuration templates
../../gopherevals init --provider openai --evaluators basic
../../gopherevals init --provider bedrock --evaluators llm-judge
../../gopherevals init --provider local --evaluators comprehensive
```

### Template Customization
```yaml
# template-config.yaml
template_vars:
  provider: "{{.PROVIDER}}"
  model: "{{.MODEL}}"
  dataset_path: "{{.DATASET}}"
  
model:
  provider: "{{.provider}}"
  config:
    model: "{{.model}}"
    
dataset:
  path: "{{.dataset_path}}"
```

## Troubleshooting

### Common Configuration Errors
1. **Invalid Provider**: Check supported providers
2. **Missing API Keys**: Verify environment variables
3. **Malformed YAML**: Validate YAML syntax
4. **Unsupported Models**: Check model availability
5. **Network Issues**: Verify endpoint accessibility

### Debug Mode
```yaml
debug:
  enabled: true
  log_level: "debug"
  dump_requests: true
  dump_responses: false  # Caution: may expose sensitive data
```

## Next Steps

- Use configurations with CLI in [`../1-basic-cli/`](../1-basic-cli/)
- Programmatic configuration in [`../2-programmatic/`](../2-programmatic/)
- Production deployment patterns