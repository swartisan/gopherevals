# Support

## Getting Help with GopherEvals

Thanks for using GopherEvals! Here's how to get help when you need it.

## Documentation

Start with our comprehensive documentation:

- **[README](README.md)**: Overview and quick start guide
- **[API Documentation](https://pkg.go.dev/github.com/swartisan/gopherevals)**: Complete API reference
- **[Examples](examples/)**: Working examples for common use cases
- **[Wiki](https://github.com/swartisan/gopherevals/wiki)**: Detailed guides and tutorials

## Community Support

### GitHub Discussions

For questions and community support:
- **[Q&A](https://github.com/swartisan/gopherevals/discussions/categories/q-a)**: Ask questions
- **[Ideas](https://github.com/swartisan/gopherevals/discussions/categories/ideas)**: Share ideas
- **[Show and Tell](https://github.com/swartisan/gopherevals/discussions/categories/show-and-tell)**: Share your projects

### GitHub Issues

For bugs and feature requests:
- **[Bug Reports](https://github.com/swartisan/gopherevals/issues/new?template=bug_report.md)**: Report bugs
- **[Feature Requests](https://github.com/swartisan/gopherevals/issues/new?template=feature_request.md)**: Request features
- **[Search Existing Issues](https://github.com/swartisan/gopherevals/issues)**: Check if already reported

## Getting Answers

### Before Asking

1. **Search documentation**: Check README, examples, and API docs
2. **Search issues**: Your question might already be answered
3. **Search discussions**: Community might have discussed it
4. **Try debugging**: Use verbose logging and check error messages

### How to Ask Good Questions

When asking for help, provide:

```markdown
**What I'm trying to do:**
Describe your goal

**What I tried:**
```go
// Show your code
```

**What happened:**
```
Error messages or unexpected behavior
```

**Environment:**
- GopherEvals version: 
- Go version:
- OS:
```

### Response Times

- **GitHub Issues**: Usually within 48 hours
- **GitHub Discussions**: Community-driven, varies
- **Security Issues**: Within 24 hours

## Professional Support

For enterprise support, consulting, or training:
- Email: plindsay@swartisan.com
- Include your organization and use case

## Contributing

Want to help others? See [CONTRIBUTING.md](CONTRIBUTING.md) for ways to contribute:
- Answer questions in discussions
- Improve documentation
- Fix bugs
- Add examples

## Resources

### Tutorials and Guides
- [Getting Started Guide](docs/getting-started.md)
- [Configuration Guide](docs/configuration.md)
- [Custom Evaluators Guide](docs/custom-evaluators.md)
- [Production Deployment](docs/deployment.md)

### Video Tutorials
- [YouTube Channel](https://youtube.com/@swartisan)
- [Conference Talks](docs/talks.md)

### Blog Posts
- [Official Blog](https://blog.swartisan.com)
- [Community Posts](docs/community-posts.md)

## FAQ

### Installation Issues

**Q: `go get` fails with permission errors**
A: Try using `go get -u` or check your GOPATH permissions

**Q: Import errors after installation**
A: Run `go mod tidy` to update dependencies

### Configuration Issues

**Q: How do I set API keys securely?**
A: Use environment variables, never commit keys to code

**Q: Config file not found**
A: Check the file path and ensure proper YAML formatting

### Runtime Issues

**Q: High memory usage**
A: Adjust batch size and concurrency settings

**Q: Timeout errors**
A: Increase timeout values in configuration

### Provider Issues

**Q: OpenAI API errors**
A: Check API key, rate limits, and network connectivity

**Q: Bedrock authentication fails**
A: Verify AWS credentials and region configuration

## Contact

- **General Questions**: plindsay@swartisan.com
- **Security Issues**: plindsay@swartisan.com
- **Enterprise Support**: plindsay@swartisan.com
- **Media Inquiries**: plindsay@swartisan.com

## Stay Updated

- **Twitter**: [@swartisan](https://twitter.com/swartisan)
- **Newsletter**: [Subscribe](https://swartisan.com/newsletter)
- **RSS Feed**: [Blog RSS](https://blog.swartisan.com/rss)