package logging

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
)

func TestNewLogger(t *testing.T) {
	tests := []struct {
		name        string
		config      *Config
		expectError bool
	}{
		{
			name:        "nil config uses defaults",
			config:      nil,
			expectError: false,
		},
		{
			name: "valid config",
			config: &Config{
				Level:         LevelDebug,
				Format:        FormatJSON,
				Output:        "stdout",
				DisableColors: true,
				EnableCaller:  false,
				ServiceName:   "test-service",
			},
			expectError: false,
		},
		{
			name: "invalid log level",
			config: &Config{
				Level: "invalid",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger, err := NewLogger(tt.config)
			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, logger)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, logger)
			}
		})
	}
}

func TestLoggerLevels(t *testing.T) {
	var buf bytes.Buffer
	config := &Config{
		Level:         LevelDebug,
		Format:        FormatJSON,
		Output:        "stdout",
		DisableColors: true,
		EnableCaller:  false,
	}

	logger, err := NewLogger(config)
	require.NoError(t, err)

	// Capture output by redirecting to buffer
	// This is a simplified test - in practice you'd need to redirect the output

	tests := []struct {
		name     string
		logFunc  func(string)
		level    LogLevel
		message  string
		expected bool
	}{
		{
			name:     "trace level enabled",
			logFunc:  logger.Trace,
			level:    LevelTrace,
			message:  "trace message",
			expected: false, // Debug level logger won't show trace
		},
		{
			name:     "debug level enabled",
			logFunc:  logger.Debug,
			level:    LevelDebug,
			message:  "debug message",
			expected: true,
		},
		{
			name:     "info level enabled",
			logFunc:  logger.Info,
			level:    LevelInfo,
			message:  "info message",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()
			enabled := logger.IsLevelEnabled(tt.level)
			assert.Equal(t, tt.expected, enabled)
		})
	}
}

func TestLoggerWithFields(t *testing.T) {
	config := &Config{
		Level:         LevelInfo,
		Format:        FormatJSON,
		Output:        "stdout",
		DisableColors: true,
		EnableCaller:  false,
	}

	logger, err := NewLogger(config)
	require.NoError(t, err)

	// Test WithField
	fieldLogger := logger.WithField("key", "value")
	assert.NotNil(t, fieldLogger)
	assert.NotEqual(t, logger, fieldLogger) // Should return new instance

	// Test WithFields
	fieldsLogger := logger.WithFields(Fields{
		"field1": "value1",
		"field2": 42,
		"field3": true,
	})
	assert.NotNil(t, fieldsLogger)

	// Test WithError
	testErr := assert.AnError
	errorLogger := logger.WithError(testErr)
	assert.NotNil(t, errorLogger)

	// Test method chaining
	chainedLogger := logger.
		WithField("service", "test").
		WithError(testErr).
		WithFields(Fields{"chain": "test"})
	assert.NotNil(t, chainedLogger)
}

func TestLoggerWithContext(t *testing.T) {
	config := &Config{
		Level:         LevelInfo,
		Format:        FormatJSON,
		Output:        "stdout",
		DisableColors: true,
		EnableCaller:  false,
	}

	logger, err := NewLogger(config)
	require.NoError(t, err)

	ctx := context.Background()
	contextLogger := logger.WithContext(ctx)
	assert.NotNil(t, contextLogger)

	// Test with trace context
	tracer := otel.Tracer("test")
	ctx, span := tracer.Start(ctx, "test-span")
	defer span.End()

	contextLoggerWithTrace := logger.WithContext(ctx)
	assert.NotNil(t, contextLoggerWithTrace)
}

func TestLoggerFormattedMethods(t *testing.T) {
	config := &Config{
		Level:         LevelDebug,
		Format:        FormatJSON,
		Output:        "stdout",
		DisableColors: true,
		EnableCaller:  false,
	}

	logger, err := NewLogger(config)
	require.NoError(t, err)

	// Test formatted methods (these would normally output to stdout)
	logger.Tracef("trace: %s = %d", "value", 42)
	logger.Debugf("debug: %s = %d", "value", 42)
	logger.Infof("info: %s = %d", "value", 42)
	logger.Warnf("warn: %s = %d", "value", 42)
	logger.Errorf("error: %s = %d", "value", 42)

	// Don't test Fatal/Panic as they would exit/panic
}

func TestLoggerSetLevel(t *testing.T) {
	config := &Config{
		Level:         LevelInfo,
		Format:        FormatJSON,
		Output:        "stdout",
		DisableColors: true,
		EnableCaller:  false,
	}

	logger, err := NewLogger(config)
	require.NoError(t, err)

	// Test initial level
	assert.Equal(t, LevelInfo, logger.GetLevel())

	// Test setting valid level
	logger.SetLevel(LevelDebug)
	assert.Equal(t, LevelDebug, logger.GetLevel())

	// Test setting invalid level (should log error but not change level)
	logger.SetLevel("invalid")
	assert.Equal(t, LevelDebug, logger.GetLevel())
}

func TestLoggerTracing(t *testing.T) {
	config := &Config{
		Level:         LevelInfo,
		Format:        FormatJSON,
		Output:        "stdout",
		DisableColors: true,
		EnableCaller:  false,
	}

	logger, err := NewLogger(config)
	require.NoError(t, err)

	ctx := context.Background()

	// Test without trace context
	traceID := logger.TraceID(ctx)
	spanID := logger.SpanID(ctx)
	assert.Empty(t, traceID)
	assert.Empty(t, spanID)

	// Test with trace context
	tracer := otel.Tracer("test")
	ctx, span := tracer.Start(ctx, "test-span")
	defer span.End()

	traceID = logger.TraceID(ctx)
	spanID = logger.SpanID(ctx)

	// These might be empty in test environment without proper tracer setup
	// but the methods should not panic
	assert.NotPanics(t, func() {
		logger.TraceID(ctx)
		logger.SpanID(ctx)
	})
}

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()
	assert.NotNil(t, config)
	assert.Equal(t, LevelInfo, config.Level)
	assert.Equal(t, FormatText, config.Format)
	assert.Equal(t, "stdout", config.Output)
	assert.False(t, config.DisableColors)
	assert.True(t, config.EnableCaller)
	assert.Equal(t, 2, config.CallerSkip)
	assert.Equal(t, "gopherevals", config.ServiceName)
	assert.Equal(t, "dev", config.ServiceVersion)
	assert.Equal(t, "development", config.Environment)
}

func TestGlobalLogger(t *testing.T) {
	// Test default global logger
	globalLogger := GetGlobalLogger()
	assert.NotNil(t, globalLogger)

	// Test setting custom global logger
	config := &Config{
		Level:       LevelDebug,
		Format:      FormatText,
		ServiceName: "test-global",
	}

	customLogger, err := NewLogger(config)
	require.NoError(t, err)

	SetGlobalLogger(customLogger)

	retrievedLogger := GetGlobalLogger()
	assert.Equal(t, customLogger, retrievedLogger)
}

func TestInitGlobalLogger(t *testing.T) {
	config := &Config{
		Level:       LevelWarn,
		Format:      FormatText,
		ServiceName: "test-init",
	}

	err := InitGlobalLogger(config)
	assert.NoError(t, err)

	globalLogger := GetGlobalLogger()
	assert.NotNil(t, globalLogger)
	assert.Equal(t, LevelWarn, globalLogger.GetLevel())
}

func TestConvenienceFunctions(t *testing.T) {
	// Test that convenience functions don't panic
	assert.NotPanics(t, func() {
		Trace("trace message")
		Debug("debug message")
		Info("info message")
		Warn("warn message")
		Error("error message")

		Tracef("trace: %d", 1)
		Debugf("debug: %d", 2)
		Infof("info: %d", 3)
		Warnf("warn: %d", 4)
		Errorf("error: %d", 5)

		WithField("key", "value").Info("with field")
		WithFields(Fields{"a": 1, "b": 2}).Info("with fields")
		WithError(assert.AnError).Error("with error")
		WithContext(context.Background()).Info("with context")
	})
}

func TestGetOutput(t *testing.T) {
	tests := []struct {
		name        string
		output      string
		expectError bool
	}{
		{
			name:        "stdout",
			output:      "stdout",
			expectError: false,
		},
		{
			name:        "stderr",
			output:      "stderr",
			expectError: false,
		},
		{
			name:        "empty defaults to stdout",
			output:      "",
			expectError: false,
		},
		{
			name:        "invalid file path",
			output:      "/invalid/path/that/does/not/exist/file.log",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writer, err := getOutput(tt.output)
			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, writer)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, writer)
			}
		})
	}
}

func TestGetFormatter(t *testing.T) {
	tests := []struct {
		name        string
		config      *Config
		expectError bool
	}{
		{
			name: "JSON formatter",
			config: &Config{
				Format: FormatJSON,
			},
			expectError: false,
		},
		{
			name: "Text formatter",
			config: &Config{
				Format:        FormatText,
				DisableColors: true,
			},
			expectError: false,
		},
		{
			name: "Invalid format",
			config: &Config{
				Format: "invalid",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			formatter, err := getFormatter(tt.config)
			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, formatter)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, formatter)
			}
		})
	}
}

func TestLoggerConcurrency(t *testing.T) {
	config := &Config{
		Level:         LevelInfo,
		Format:        FormatJSON,
		Output:        "stdout",
		DisableColors: true,
		EnableCaller:  false,
	}

	logger, err := NewLogger(config)
	require.NoError(t, err)

	// Test concurrent logging
	done := make(chan bool)

	for i := 0; i < 10; i++ {
		go func(id int) {
			defer func() { done <- true }()

			for j := 0; j < 100; j++ {
				logger.WithField("goroutine", id).
					WithField("iteration", j).
					Info("concurrent log message")
			}
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestLoggerWithCallerInfo(t *testing.T) {
	config := &Config{
		Level:         LevelInfo,
		Format:        FormatJSON,
		Output:        "stdout",
		DisableColors: true,
		EnableCaller:  true,
		CallerSkip:    2,
	}

	logger, err := NewLogger(config)
	require.NoError(t, err)

	// Test that logger with caller info doesn't panic
	assert.NotPanics(t, func() {
		logger.Info("message with caller info")
	})
}

// Benchmark tests

func BenchmarkLogger(b *testing.B) {
	config := &Config{
		Level:         LevelInfo,
		Format:        FormatJSON,
		Output:        "stdout",
		DisableColors: true,
		EnableCaller:  false,
	}

	logger, err := NewLogger(config)
	require.NoError(b, err)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		logger.Info("benchmark message")
	}
}

func BenchmarkLoggerWithFields(b *testing.B) {
	config := &Config{
		Level:         LevelInfo,
		Format:        FormatJSON,
		Output:        "stdout",
		DisableColors: true,
		EnableCaller:  false,
	}

	logger, err := NewLogger(config)
	require.NoError(b, err)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		logger.WithFields(Fields{
			"field1": "value1",
			"field2": i,
			"field3": time.Now(),
		}).Info("benchmark message with fields")
	}
}

func BenchmarkLoggerFormatted(b *testing.B) {
	config := &Config{
		Level:         LevelInfo,
		Format:        FormatJSON,
		Output:        "stdout",
		DisableColors: true,
		EnableCaller:  false,
	}

	logger, err := NewLogger(config)
	require.NoError(b, err)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		logger.Infof("benchmark message %d with formatting %s", i, "test")
	}
}
