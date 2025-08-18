# GopherEvals Deployment Guide

This guide covers deploying GopherEvals in various environments from development to production.

## Quick Start

### Docker (Recommended)

```bash
# Pull the latest image
docker pull ghcr.io/swartisan/gopherevals:latest

# Run a simple evaluation
docker run --rm -v $(pwd)/data:/data \
  -e OPENAI_API_KEY=${OPENAI_API_KEY} \
  ghcr.io/swartisan/gopherevals:latest \
  run -c /data/config.yaml
```

### Binary Installation

```bash
# Download and install
curl -L https://github.com/swartisan/gopherevals/releases/latest/download/gopherevals-linux-amd64.tar.gz | tar xz
sudo mv gopherevals /usr/local/bin/

# Verify installation
gopherevals --version
```

## Deployment Options

- [Docker Deployment](./docker.md) - Containerized deployment
- [Kubernetes Deployment](./kubernetes.md) - Production Kubernetes setup
- [Cloud Deployment](./cloud.md) - AWS, GCP, Azure deployment
- [CI/CD Integration](./cicd.md) - Automated evaluation pipelines
- [Monitoring Setup](./monitoring.md) - Observability and alerting

## Environment Variables

| Variable | Description | Required | Default |
|----------|-------------|----------|---------|
| `OPENAI_API_KEY` | OpenAI API key | For OpenAI models | - |
| `ANTHROPIC_API_KEY` | Anthropic API key | For Claude models | - |
| `AWS_ACCESS_KEY_ID` | AWS access key | For Bedrock models | - |
| `AWS_SECRET_ACCESS_KEY` | AWS secret key | For Bedrock models | - |
| `AWS_REGION` | AWS region | For Bedrock models | `us-east-1` |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | OpenTelemetry endpoint | For tracing | - |
| `GOPHEREVALS_LOG_LEVEL` | Log level | No | `info` |
| `GOPHEREVALS_CONFIG_DIR` | Config directory | No | `~/.gopherevals` |

## Security Considerations

### Secrets Management

**Never hardcode API keys in configuration files.** Use environment variables or secret management systems:

```bash
# Environment variables (development)
export OPENAI_API_KEY="sk-..."

# Docker secrets (production)
docker run --rm \
  --secret openai_api_key \
  -e OPENAI_API_KEY_FILE=/run/secrets/openai_api_key \
  ghcr.io/swartisan/gopherevals:latest

# Kubernetes secrets
kubectl create secret generic gopherevals-secrets \
  --from-literal=openai-api-key="sk-..."
```

### Network Security

- Use HTTPS/TLS for all external communications
- Implement network policies in Kubernetes
- Use VPC/private networks in cloud deployments
- Configure firewall rules appropriately

### Container Security

The provided Docker images follow security best practices:

- Non-root user execution
- Minimal attack surface (scratch/distroless base)
- No unnecessary packages or tools
- Signed images with vulnerability scanning

## Production Checklist

- [ ] **Secrets Management**: API keys stored securely
- [ ] **Resource Limits**: CPU/memory limits configured
- [ ] **Health Checks**: Liveness/readiness probes configured
- [ ] **Monitoring**: Metrics and logs collection enabled
- [ ] **Backup Strategy**: Configuration and results backup
- [ ] **Network Security**: Private networks and firewalls
- [ ] **Access Control**: RBAC and service accounts
- [ ] **Disaster Recovery**: Recovery procedures documented

## Performance Tuning

### Resource Requirements

**Minimum Requirements:**
- CPU: 1 core
- Memory: 512MB
- Storage: 1GB

**Recommended for Production:**
- CPU: 2-4 cores
- Memory: 2-4GB
- Storage: 10GB SSD

### Optimization Settings

```yaml
# config.yaml
execution:
  parallel: true
  max_workers: 4
  timeout: 300s
  retry_count: 3

model:
  config:
    timeout: 30s
    max_retries: 3
    request_timeout: 60s
```

### Scaling Considerations

- **Horizontal Scaling**: Run multiple instances for different datasets
- **Vertical Scaling**: Increase resources for large evaluations
- **Load Balancing**: Distribute requests across model providers
- **Caching**: Enable result caching for repeated evaluations

## Troubleshooting

### Common Issues

**API Rate Limits:**
```bash
# Configure retry logic and timeouts
gopherevals run -c config.yaml --retry-count 5 --timeout 300s
```

**Memory Issues:**
```bash
# Process datasets in smaller batches
gopherevals run -c config.yaml --batch-size 10
```

**Network Connectivity:**
```bash
# Test connectivity to model providers
curl -H "Authorization: Bearer $OPENAI_API_KEY" \
  https://api.openai.com/v1/models
```

### Debugging

**Enable Debug Logging:**
```bash
export GOPHEREVALS_LOG_LEVEL=debug
gopherevals run -c config.yaml --verbose
```

**Docker Debug Container:**
```bash
docker run -it --rm \
  --target debug \
  ghcr.io/swartisan/gopherevals:latest \
  /bin/bash
```

**Kubernetes Debug Pod:**
```bash
kubectl run debug --rm -it --restart=Never \
  --image=ghcr.io/swartisan/gopherevals:debug \
  -- /bin/bash
```

## Support

- **Documentation**: [GitHub Wiki](https://github.com/swartisan/gopherevals/wiki)
- **Issues**: [GitHub Issues](https://github.com/swartisan/gopherevals/issues)
- **Discussions**: [GitHub Discussions](https://github.com/swartisan/gopherevals/discussions)
- **Security**: [Security Policy](https://github.com/swartisan/gopherevals/security/policy)