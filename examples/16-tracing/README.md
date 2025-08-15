# OpenTelemetry Tracing Examples

This example demonstrates comprehensive OpenTelemetry integration with OpenInference semantic conventions for LLM observability.

## Files

- `jaeger-config.yaml` - Jaeger tracing setup
- `otlp-config.yaml` - OTLP gRPC exporter
- `custom-tracing.go` - Programmatic tracing setup
- `docker-compose.yml` - Local observability stack

## Tracing Features

### OpenInference Compliance
- Full semantic conventions for LLM operations
- Span hierarchy: evaluation → test_case → llm_call → evaluator
- Structured attributes for models, prompts, and responses
- Performance metrics and token usage tracking

### Supported Exporters
- **Jaeger**: Popular open-source tracing system
- **OTLP gRPC/HTTP**: OpenTelemetry standard protocol
- **Zipkin**: Distributed tracing system
- **Custom**: Extensible exporter interface

## Configuration

### Basic Tracing Setup
```yaml
tracing:
  enabled: true
  service_name: "gopherevals-app"
  endpoint: "http://localhost:14268/api/traces"
  exporter_type: "jaeger"
```

### OTLP Configuration
```yaml
tracing:
  enabled: true
  service_name: "gopherevals-production" 
  endpoint: "https://api.honeycomb.io:443"
  exporter_type: "otlp"
  headers:
    "x-honeycomb-team": "${HONEYCOMB_API_KEY}"
```

## Span Hierarchy

```
evaluation.run
├── evaluation.test_case (test_1)
│   ├── llm.call
│   │   ├── llm.input_messages
│   │   ├── llm.output_messages  
│   │   └── llm.usage.*
│   └── evaluator.run (JSONValidity)
│       ├── evaluation.metric.name
│       ├── evaluation.metric.value
│       └── evaluation.metric.explanation
├── evaluation.test_case (test_2)
│   └── ...
```

## OpenInference Attributes

### LLM Call Spans
```
llm.model_name: "gpt-4"
llm.input_messages: [{"role": "user", "content": "..."}]
llm.output_messages: [{"role": "assistant", "content": "..."}]
llm.usage.prompt_tokens: 50
llm.usage.completion_tokens: 25
llm.usage.total_tokens: 75
```

### Evaluator Spans  
```
evaluation.metric.name: "JSONValidity"
evaluation.metric.value: 1.0
evaluation.metric.explanation: "Valid JSON structure"
evaluator.input: "..."
evaluator.output: "..."
```

## Local Development Setup

### Docker Compose Stack
```bash
# Start local observability stack
docker-compose up -d

# Services available:
# - Jaeger UI: http://localhost:16686
# - OTLP Collector: http://localhost:4317
```

### Manual Jaeger Setup
```bash
# Start Jaeger all-in-one
docker run -d --name jaeger \
  -p 16686:16686 \
  -p 14268:14268 \
  jaegertracing/all-in-one:latest
```

## Usage Examples

### CLI with Tracing
```bash
# Enable Jaeger tracing
../../gopherevals run -c jaeger-config.yaml

# Enable OTLP tracing
../../gopherevals run -c otlp-config.yaml
```

### Programmatic Setup
```go
// Initialize tracing
tracer, err := tracing.InitTracer("my-service", "http://localhost:14268/api/traces")
if err != nil {
    log.Fatal(err)
}
defer tracer.Shutdown(context.Background())

// Create custom spans
ctx, span := tracer.Start(ctx, "custom.operation")
defer span.End()

span.SetAttributes(
    attribute.String("operation.type", "evaluation"),
    attribute.Int("test_cases.count", 10),
)
```

## Observability Platforms

### Jaeger (Open Source)
- **Pros**: Free, easy setup, good UI
- **Cons**: Limited analytics, no SLA
- **Setup**: Single Docker container

### Honeycomb  
- **Pros**: Advanced analytics, SLA monitoring
- **Cons**: Commercial service
- **Setup**: OTLP endpoint + API key

### Datadog
- **Pros**: Full observability suite
- **Cons**: Expensive, complex setup
- **Setup**: Datadog agent + configuration

### New Relic
- **Pros**: AI-powered insights
- **Cons**: Commercial service
- **Setup**: OTLP endpoint + license key

## Advanced Patterns

### Custom Attributes
```go
span.SetAttributes(
    attribute.String("evaluation.dataset", dataset.Name),
    attribute.String("model.provider", "openai"),
    attribute.Float64("model.temperature", 0.7),
    attribute.StringSlice("evaluators.used", evaluatorNames),
)
```

### Error Tracking
```go
if err != nil {
    span.RecordError(err)
    span.SetStatus(codes.Error, err.Error())
    return err
}
```

### Custom Metrics
```go
// Create custom meter
meter := otel.Meter("gopherevals")

// Create counters and histograms
evalCounter, _ := meter.Int64Counter("evaluations.total")
latencyHist, _ := meter.Float64Histogram("llm.call.duration")

// Record metrics
evalCounter.Add(ctx, 1, metric.WithAttributes(
    attribute.String("model", "gpt-4"),
    attribute.String("evaluator", "JSONValidity"),
))
```

## Performance Impact

### Overhead Analysis
- **Tracing enabled**: ~2-5ms per evaluation
- **Local export**: Minimal network impact  
- **Remote export**: 10-50ms additional latency
- **Sampling**: Reduces overhead proportionally

### Sampling Strategies
```go
// Always sample in development
sampler := sdktrace.AlwaysSample()

// Probabilistic sampling in production  
sampler := sdktrace.TraceIDRatioBased(0.1) // 10%

// Parent-based sampling
sampler := sdktrace.ParentBased(sdktrace.TraceIDRatioBased(0.1))
```

## Troubleshooting

### Common Issues
1. **Connection refused**: Check exporter endpoint
2. **No traces visible**: Verify service name and sampling
3. **High memory usage**: Implement batching and sampling
4. **Authentication errors**: Check API keys and headers

### Debug Configuration
```yaml
tracing:
  enabled: true
  debug: true  # Enable debug logging
  batch_timeout: "5s"
  max_batch_size: 100
```

## Production Recommendations

1. **Use sampling**: Don't trace every request in production
2. **Batch exports**: Reduce network overhead
3. **Set resource limits**: Prevent memory leaks
4. **Monitor exporter health**: Set up alerts
5. **Secure endpoints**: Use HTTPS and authentication

## Next Steps

- Monitor performance in [`../17-monitoring/`](../17-monitoring/)
- Analyze traces in [`../14-analytics/`](../14-analytics/)
- Production deployment patterns