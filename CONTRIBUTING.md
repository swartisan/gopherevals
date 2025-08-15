# Contributing to GopherEvals

We welcome contributions to GopherEvals! This document provides guidelines for contributing to the project.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Setup](#development-setup)
- [How to Contribute](#how-to-contribute)
- [Pull Request Process](#pull-request-process)
- [Issue Guidelines](#issue-guidelines)
- [Coding Standards](#coding-standards)
- [Testing Guidelines](#testing-guidelines)
- [Documentation](#documentation)
- [Community](#community)

## Code of Conduct

This project and everyone participating in it is governed by our [Code of Conduct](CODE_OF_CONDUCT.md). By participating, you are expected to uphold this code.

## Getting Started

### Prerequisites

- Go 1.24 or later
- Git
- Make (optional, for using Makefile commands)

### Development Setup

1. **Fork the repository**
   ```bash
   # Fork on GitHub, then clone your fork
   git clone https://github.com/YOUR_USERNAME/gopherevals.git
   cd gopherevals
   ```

2. **Set up upstream remote**
   ```bash
   git remote add upstream https://github.com/swartisan/gopherevals.git
   ```

3. **Install dependencies**
   ```bash
   go mod download
   ```

4. **Build the project**
   ```bash
   go build -o gopherevals cmd/gopherevals/main.go
   ```

5. **Run tests**
   ```bash
   go test ./...
   ```

## How to Contribute

### Types of Contributions

We welcome several types of contributions:

- **Bug reports and fixes**
- **Feature requests and implementations**
- **Documentation improvements**
- **Performance optimizations**
- **Test coverage improvements**
- **Example applications**
- **Blog posts and tutorials**

### Before You Start

1. **Check existing issues**: Look for existing issues or discussions about your contribution
2. **Create an issue**: For significant changes, create an issue to discuss the approach
3. **Start small**: If you're new to the project, start with small contributions

## Pull Request Process

### 1. Create a Branch

```bash
git checkout -b feature/your-feature-name
# or
git checkout -b fix/issue-number-description
```

### 2. Make Changes

- Write clean, well-documented code
- Follow the project's coding standards
- Add tests for new functionality
- Update documentation as needed

### 3. Test Your Changes

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run linting
golangci-lint run

# Format code
go fmt ./...
```

### 4. Commit Your Changes

We follow [Conventional Commits](https://www.conventionalcommits.org/) specification:

```bash
# Examples of good commit messages:
git commit -m "feat: add new RAG evaluation metric"
git commit -m "fix: resolve memory leak in metrics collection"
git commit -m "docs: update API documentation for evaluators"
git commit -m "test: add integration tests for OpenAI client"
```

**Commit Types:**
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Code style changes (formatting, etc.)
- `refactor`: Code refactoring
- `test`: Adding or updating tests
- `chore`: Maintenance tasks
- `perf`: Performance improvements

### 5. Push and Create Pull Request

```bash
git push origin your-branch-name
```

Then create a pull request on GitHub with:
- Clear title describing the change
- Detailed description of what was changed and why
- Reference to related issues
- Screenshots for UI changes (if applicable)

### 6. Code Review Process

- All submissions require review from maintainers
- Address feedback and make requested changes
- Keep your branch up to date with main
- Be patient and responsive to feedback

## Issue Guidelines

### Bug Reports

When reporting bugs, please include:

```markdown
**Bug Description**
A clear description of what the bug is.

**Steps to Reproduce**
1. Go to '...'
2. Run command '....'
3. See error

**Expected Behavior**
What you expected to happen.

**Actual Behavior**
What actually happened.

**Environment**
- OS: [e.g., macOS, Linux, Windows]
- Go version: [e.g., 1.24.0]
- GopherEvals version: [e.g., v1.0.0]

**Additional Context**
Add any other context about the problem here.
```

### Feature Requests

When requesting features, please include:

```markdown
**Feature Description**
A clear description of the feature you'd like to see.

**Use Case**
Describe the problem this feature would solve.

**Proposed Solution**
If you have ideas about how to implement this, please share.

**Alternative Solutions**
Any alternative solutions or workarounds you've considered.

**Additional Context**
Add any other context or examples about the feature request.
```

## Coding Standards

### Go Style Guide

We follow the official [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments) and [Effective Go](https://golang.org/doc/effective_go.html).

### Key Guidelines

1. **Formatting**
   ```bash
   # Use gofmt to format code
   gofmt -w .
   
   # Use goimports to organize imports
   goimports -w .
   ```

2. **Naming Conventions**
   - Use camelCase for variables and functions
   - Use PascalCase for exported types and functions
   - Use descriptive names: `userCount` not `uc`
   - Avoid abbreviations unless well-known

3. **Error Handling**
   ```go
   // Good
   if err != nil {
       return fmt.Errorf("failed to connect to database: %w", err)
   }
   
   // Bad
   if err != nil {
       panic(err)
   }
   ```

4. **Comments**
   ```go
   // Good: Comments explain why, not what
   // Retry connection up to 3 times to handle temporary network issues
   for i := 0; i < 3; i++ {
       // ...
   }
   
   // Bad: Comments that just restate the code
   // Increment i
   i++
   ```

5. **Package Structure**
   - Keep packages focused on a single responsibility
   - Use package comments for exported packages
   - Organize imports: standard library, third-party, local

### Linting

We use `golangci-lint` with the configuration in `.golangci.yml`. Run:

```bash
golangci-lint run
```

## Testing Guidelines

### Test Organization

```
pkg/
├── evaluators/
│   ├── evaluators.go
│   ├── evaluators_test.go
│   └── testdata/
│       ├── valid_input.json
│       └── expected_output.json
```

### Test Types

1. **Unit Tests**: Test individual functions/methods
2. **Integration Tests**: Test component interactions
3. **Benchmark Tests**: Test performance characteristics
4. **Example Tests**: Executable documentation

### Writing Good Tests

```go
func TestEvaluatorName(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected float64
        wantErr  bool
    }{
        {
            name:     "valid input",
            input:    "test input",
            expected: 0.95,
            wantErr:  false,
        },
        {
            name:     "empty input",
            input:    "",
            expected: 0.0,
            wantErr:  true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, err := EvaluatorFunction(tt.input)
            
            if tt.wantErr {
                assert.Error(t, err)
                return
            }
            
            assert.NoError(t, err)
            assert.InDelta(t, tt.expected, result, 0.01)
        })
    }
}
```

### Test Coverage

- Aim for >80% test coverage
- Focus on testing public APIs
- Test error conditions
- Use table-driven tests where appropriate

## Documentation

### Code Documentation

- All exported functions and types must have comments
- Comments should explain the purpose and usage
- Include examples for complex functions

```go
// EvaluateFaithfulness measures how factually consistent a response is
// with the provided context. It returns a score between 0.0 and 1.0,
// where 1.0 indicates perfect faithfulness.
//
// Example:
//   score, err := EvaluateFaithfulness(context, response)
//   if err != nil {
//       log.Fatal(err)
//   }
//   fmt.Printf("Faithfulness score: %.2f\n", score)
func EvaluateFaithfulness(context, response string) (float64, error) {
    // Implementation...
}
```

### README Updates

When adding new features:
- Update the main README.md
- Add examples if applicable
- Update the feature list
- Add any new installation requirements

### API Documentation

- Use godoc-style comments
- Provide examples in documentation
- Keep documentation up to date with code changes

## Community

### Getting Help

- **GitHub Issues**: For bug reports and feature requests
- **GitHub Discussions**: For questions and general discussions
- **Documentation**: Check the README and examples first

### Communication Guidelines

- Be respectful and constructive
- Assume good intentions
- Ask questions if something is unclear
- Help others when you can

### Recognition

Contributors are recognized in:
- Release notes for significant contributions
- Contributors section of the README
- Special recognition for long-term contributors

## Development Workflow

### Typical Workflow

1. **Sync with upstream**
   ```bash
   git checkout main
   git pull upstream main
   ```

2. **Create feature branch**
   ```bash
   git checkout -b feature/new-evaluator
   ```

3. **Develop and test**
   ```bash
   # Make changes
   go test ./...
   golangci-lint run
   ```

4. **Commit and push**
   ```bash
   git add .
   git commit -m "feat: add semantic similarity evaluator"
   git push origin feature/new-evaluator
   ```

5. **Create pull request**

### Release Process

Releases are managed by maintainers:
- Semantic versioning (v1.2.3)
- Release notes with contributor recognition
- Automated builds and distribution

## Questions?

If you have questions about contributing, please:
1. Check this document first
2. Search existing issues and discussions
3. Create a new discussion or issue
4. Tag maintainers if needed

Thank you for contributing to GopherEvals! 🎉