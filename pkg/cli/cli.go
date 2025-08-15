// Package cli provides enhanced command-line interface components for GopherEvals.
//
// This package includes rich formatting, progress tracking, comprehensive help systems,
// and an improved user experience for the GopherEvals LLM evaluation framework.
//
// Key Components:
//   - Formatter: Rich console output with colors and styles
//   - ProgressTracker: Real-time progress indicators with spinners
//   - HelpSystem: Comprehensive help and documentation
//   - App: Main CLI application with enhanced UX
//   - Logger: Structured logging integration
//
// Features:
//   - Colored output with automatic terminal detection
//   - Progress bars and status indicators
//   - Interactive help with examples
//   - Template generation for configurations
//   - Component listing and validation
//   - Verbose output and debugging support
//
// Usage:
//
//	app := cli.NewApp("1.0.0")
//	err := app.Run(os.Args)
package cli

const (
	// Version represents the CLI package version
	Version = "1.0.0"

	// DefaultConfigFile is the default configuration filename
	DefaultConfigFile = "gopherevals.yaml"

	// DefaultOutputFile is the default output filename
	DefaultOutputFile = "results.json"
)
