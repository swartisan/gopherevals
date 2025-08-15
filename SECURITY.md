# Security Policy

## Supported Versions

We release patches for security vulnerabilities. Currently supported versions:

| Version | Supported          |
| ------- | ------------------ |
| 1.x.x   | :white_check_mark: |
| < 1.0   | :x:                |

## Reporting a Vulnerability

We take the security of GopherEvals seriously. If you believe you have found a security vulnerability, please report it to us as described below.

### Please do NOT:

- Open a public issue
- Disclose the vulnerability publicly before it has been addressed

### Please DO:

1. Email your findings to plindsay@swartisan.com
2. Include the following information:
   - Type of issue (e.g., buffer overflow, SQL injection, cross-site scripting, etc.)
   - Full paths of source file(s) related to the issue
   - Location of the affected source code (tag/branch/commit or direct URL)
   - Any special configuration required to reproduce the issue
   - Step-by-step instructions to reproduce the issue
   - Proof-of-concept or exploit code (if possible)
   - Impact of the issue

### What to expect:

- We will acknowledge receipt of your report within 48 hours
- We will confirm the issue and determine its impact within 1 week
- We will release a fix as soon as possible, depending on complexity
- We will credit you in the security advisory (unless you prefer to remain anonymous)

## Security Best Practices

When using GopherEvals in production:

### API Keys and Secrets

- Never commit API keys or secrets to version control
- Use environment variables or secure secret management systems
- Rotate credentials regularly
- Use separate credentials for development and production

### Input Validation

- Always validate and sanitize user inputs
- Be cautious with dynamic prompt construction
- Implement rate limiting for API endpoints
- Use timeouts for LLM calls

### Network Security

- Use TLS/HTTPS for all network communications
- Verify SSL certificates
- Implement proper authentication and authorization
- Use network policies in Kubernetes deployments

### Monitoring and Logging

- Enable audit logging for sensitive operations
- Monitor for unusual patterns or high token usage
- Set up alerts for security-relevant events
- Regularly review access logs

### Dependencies

- Keep all dependencies up to date
- Regularly run security audits with `go mod audit`
- Monitor security advisories for dependencies
- Use tools like Dependabot for automated updates

## Security Features

GopherEvals includes several security features:

- **Rate Limiting**: Built-in rate limiting for API calls
- **Input Sanitization**: Automatic sanitization of user inputs
- **Secure Defaults**: Security-first default configurations
- **Audit Logging**: Comprehensive logging of security events
- **Secret Redaction**: Automatic redaction of secrets in logs

## Security Checklist

Before deploying to production:

- [ ] All secrets are stored securely (not in code)
- [ ] TLS is enabled for all endpoints
- [ ] Authentication is properly configured
- [ ] Rate limiting is enabled
- [ ] Monitoring and alerting are configured
- [ ] Logs do not contain sensitive information
- [ ] Dependencies are up to date
- [ ] Security scanning is part of CI/CD pipeline

## Additional Resources

- [OWASP Top 10](https://owasp.org/www-project-top-ten/)
- [Go Security Best Practices](https://golang.org/doc/security)
- [CWE Top 25](https://cwe.mitre.org/top25/)

## Security Advisories

Security advisories will be published on:
- GitHub Security Advisories
- The project's security mailing list
- The project's blog

## Acknowledgments

We would like to thank the following individuals for responsibly disclosing security issues:

- (List will be updated as vulnerabilities are reported and fixed)