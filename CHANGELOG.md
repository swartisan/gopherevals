# Changelog

All notable changes to GopherEvals will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Production-ready logging and monitoring system with OpenTelemetry integration
- Comprehensive graceful shutdown and health check system
- Advanced CLI with rich formatting and progress indicators
- Configuration management with profiles and aliases
- Docker multi-stage builds for production deployment
- Kubernetes manifests with security best practices
- GitHub Actions CI/CD pipeline
- Comprehensive experiment tracking and analytics
- 25+ built-in evaluators across multiple domains
- RAG-specific evaluation metrics
- Agent trajectory and tool usage evaluators
- Domain-specific evaluators for code, math, and creative tasks
- Output file writing support in evaluation runner

### Changed
- Enhanced OpenAI and Bedrock providers with advanced features
- Improved dataset management with multi-format support
- Upgraded to latest OpenTelemetry v1.37.0
- Refactored package structure following domain-driven design
- Migrated repository to github.com/swartisan/gopherevals
- Standardized contact email to plindsay@swartisan.com

### Fixed
- Memory leak in metrics collection
- Race condition in concurrent evaluations
- Token counting accuracy for streaming responses
- Integration test data format issues with JSONL context fields
- Example configuration instantiation patterns
- Missing output file generation in evaluation runner
- Unused package imports in example files

## [1.0.0] - 2024-12-09

### Added
- Initial release of GopherEvals framework
- Core evaluation engine with parallel execution
- OpenAI and AWS Bedrock provider support
- Built-in evaluators (Faithfulness, Relevancy, Toxicity, JSONValidity)
- LLM-as-judge evaluation capability
- Dataset loading from JSONL/JSON/CSV formats
- CLI tool with YAML configuration
- OpenTelemetry tracing with Arize OpenInference conventions
- Comprehensive test suite with >80% coverage
- Complete documentation and examples

### Features
- **Evaluation Framework**: Robust toolkit for evaluating LLMs and agents
- **Multiple Providers**: Support for OpenAI, Bedrock, and custom providers
- **Extensible Architecture**: Easy to add custom evaluators and providers
- **Production Ready**: Built with observability, monitoring, and reliability
- **Performance**: Optimized for high-throughput evaluation workloads

## [0.9.0-beta] - 2024-11-15

### Added
- Beta release for testing
- Core interfaces and abstractions
- Basic evaluator implementations
- Initial provider support
- CLI scaffolding

### Known Issues
- Limited provider support
- Basic error handling
- Minimal documentation

## [0.5.0-alpha] - 2024-10-01

### Added
- Initial alpha release
- Proof of concept implementation
- Basic evaluation pipeline
- Simple CLI interface

---

## Version History Summary

### Major Versions
- **v1.x**: Production-ready release with full feature set
- **v0.9.x**: Beta releases with core functionality
- **v0.5.x**: Alpha releases for early testing

### Versioning Policy
We follow Semantic Versioning:
- **MAJOR**: Incompatible API changes
- **MINOR**: Backwards-compatible functionality additions
- **PATCH**: Backwards-compatible bug fixes

### Deprecation Policy
- Features marked for deprecation will be maintained for at least 2 minor versions
- Deprecation notices will be clearly documented in release notes
- Migration guides will be provided for breaking changes

### Release Schedule
- **Patch releases**: As needed for bug fixes
- **Minor releases**: Monthly with new features
- **Major releases**: Annually or for significant changes

[Unreleased]: https://github.com/swartisan/gopherevals/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/swartisan/gopherevals/releases/tag/v1.0.0
[0.9.0-beta]: https://github.com/swartisan/gopherevals/releases/tag/v0.9.0-beta
[0.5.0-alpha]: https://github.com/swartisan/gopherevals/releases/tag/v0.5.0-alpha