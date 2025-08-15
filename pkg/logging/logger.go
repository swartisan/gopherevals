package logging

import (
	"context"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
	"go.opentelemetry.io/otel/trace"
)

// LogLevel represents the severity level of a log entry
type LogLevel string

const (
	LevelTrace LogLevel = "trace"
	LevelDebug LogLevel = "debug"
	LevelInfo  LogLevel = "info"
	LevelWarn  LogLevel = "warn"
	LevelError LogLevel = "error"
	LevelFatal LogLevel = "fatal"
	LevelPanic LogLevel = "panic"
)

// LogFormat represents the output format for logs
type LogFormat string

const (
	FormatJSON LogFormat = "json"
	FormatText LogFormat = "text"
)

// Fields represents a map of structured log fields
type Fields map[string]interface{}

// Logger interface defines the logging contract
type Logger interface {
	// Level operations
	SetLevel(level LogLevel)
	GetLevel() LogLevel
	IsLevelEnabled(level LogLevel) bool

	// Structured logging with fields
	WithField(key string, value interface{}) Logger
	WithFields(fields Fields) Logger
	WithError(err error) Logger
	WithContext(ctx context.Context) Logger

	// Log methods
	Trace(msg string)
	Debug(msg string)
	Info(msg string)
	Warn(msg string)
	Error(msg string)
	Fatal(msg string)
	Panic(msg string)

	// Formatted log methods
	Tracef(format string, args ...interface{})
	Debugf(format string, args ...interface{})
	Infof(format string, args ...interface{})
	Warnf(format string, args ...interface{})
	Errorf(format string, args ...interface{})
	Fatalf(format string, args ...interface{})
	Panicf(format string, args ...interface{})

	// Tracing integration
	TraceID(ctx context.Context) string
	SpanID(ctx context.Context) string
}

// Config holds logger configuration
type Config struct {
	Level          LogLevel  `yaml:"level" json:"level"`
	Format         LogFormat `yaml:"format" json:"format"`
	Output         string    `yaml:"output" json:"output"`
	DisableColors  bool      `yaml:"disable_colors" json:"disable_colors"`
	EnableCaller   bool      `yaml:"enable_caller" json:"enable_caller"`
	CallerSkip     int       `yaml:"caller_skip" json:"caller_skip"`
	ServiceName    string    `yaml:"service_name" json:"service_name"`
	ServiceVersion string    `yaml:"service_version" json:"service_version"`
	Environment    string    `yaml:"environment" json:"environment"`
}

// DefaultConfig returns a default logger configuration
func DefaultConfig() *Config {
	return &Config{
		Level:          LevelInfo,
		Format:         FormatText,
		Output:         "stdout",
		DisableColors:  false,
		EnableCaller:   true,
		CallerSkip:     2,
		ServiceName:    "gopherevals",
		ServiceVersion: "dev",
		Environment:    "development",
	}
}

// logger is the concrete implementation of Logger using logrus
type logger struct {
	entry  *logrus.Entry
	config *Config
	mutex  sync.RWMutex
}

// NewLogger creates a new structured logger with the given configuration
func NewLogger(config *Config) (Logger, error) {
	if config == nil {
		config = DefaultConfig()
	}

	// Create logrus instance
	logrusLogger := logrus.New()

	// Set log level
	level, err := logrus.ParseLevel(string(config.Level))
	if err != nil {
		return nil, fmt.Errorf("invalid log level %s: %w", config.Level, err)
	}
	logrusLogger.SetLevel(level)

	// Set output
	output, err := getOutput(config.Output)
	if err != nil {
		return nil, fmt.Errorf("failed to configure output: %w", err)
	}
	logrusLogger.SetOutput(output)

	// Set formatter
	formatter, err := getFormatter(config)
	if err != nil {
		return nil, fmt.Errorf("failed to configure formatter: %w", err)
	}
	logrusLogger.SetFormatter(formatter)

	// Create entry with default fields
	entry := logrusLogger.WithFields(logrus.Fields{
		"service":     config.ServiceName,
		"version":     config.ServiceVersion,
		"environment": config.Environment,
	})

	return &logger{
		entry:  entry,
		config: config,
	}, nil
}

// GetGlobalLogger returns the global logger instance
var (
	globalLogger Logger
	globalMutex  sync.RWMutex
)

func GetGlobalLogger() Logger {
	globalMutex.RLock()
	defer globalMutex.RUnlock()

	if globalLogger == nil {
		// Create default logger if not initialized
		logger, err := NewLogger(DefaultConfig())
		if err != nil {
			panic(fmt.Sprintf("failed to create default logger: %v", err))
		}
		globalLogger = logger
	}

	return globalLogger
}

// SetGlobalLogger sets the global logger instance
func SetGlobalLogger(l Logger) {
	globalMutex.Lock()
	defer globalMutex.Unlock()
	globalLogger = l
}

// InitGlobalLogger initializes the global logger with the given configuration
func InitGlobalLogger(config *Config) error {
	l, err := NewLogger(config)
	if err != nil {
		return err
	}
	SetGlobalLogger(l)
	return nil
}

// Level operations
func (l *logger) SetLevel(level LogLevel) {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	logrusLevel, err := logrus.ParseLevel(string(level))
	if err != nil {
		l.entry.Errorf("Invalid log level %s: %v", level, err)
		return
	}

	l.entry.Logger.SetLevel(logrusLevel)
	l.config.Level = level
}

func (l *logger) GetLevel() LogLevel {
	l.mutex.RLock()
	defer l.mutex.RUnlock()
	return l.config.Level
}

func (l *logger) IsLevelEnabled(level LogLevel) bool {
	logrusLevel, err := logrus.ParseLevel(string(level))
	if err != nil {
		return false
	}
	return l.entry.Logger.IsLevelEnabled(logrusLevel)
}

// Structured logging with fields
func (l *logger) WithField(key string, value interface{}) Logger {
	return &logger{
		entry:  l.entry.WithField(key, value),
		config: l.config,
	}
}

func (l *logger) WithFields(fields Fields) Logger {
	logrusFields := make(logrus.Fields, len(fields))
	for k, v := range fields {
		logrusFields[k] = v
	}
	return &logger{
		entry:  l.entry.WithFields(logrusFields),
		config: l.config,
	}
}

func (l *logger) WithError(err error) Logger {
	return &logger{
		entry:  l.entry.WithError(err),
		config: l.config,
	}
}

func (l *logger) WithContext(ctx context.Context) Logger {
	entry := l.entry.WithContext(ctx)

	// Add tracing information if available
	if traceID := l.TraceID(ctx); traceID != "" {
		entry = entry.WithField("trace_id", traceID)
	}
	if spanID := l.SpanID(ctx); spanID != "" {
		entry = entry.WithField("span_id", spanID)
	}

	return &logger{
		entry:  entry,
		config: l.config,
	}
}

// Log methods
func (l *logger) Trace(msg string) {
	l.addCaller().entry.Trace(msg)
}

func (l *logger) Debug(msg string) {
	l.addCaller().entry.Debug(msg)
}

func (l *logger) Info(msg string) {
	l.addCaller().entry.Info(msg)
}

func (l *logger) Warn(msg string) {
	l.addCaller().entry.Warn(msg)
}

func (l *logger) Error(msg string) {
	l.addCaller().entry.Error(msg)
}

func (l *logger) Fatal(msg string) {
	l.addCaller().entry.Fatal(msg)
}

func (l *logger) Panic(msg string) {
	l.addCaller().entry.Panic(msg)
}

// Formatted log methods
func (l *logger) Tracef(format string, args ...interface{}) {
	l.addCaller().entry.Tracef(format, args...)
}

func (l *logger) Debugf(format string, args ...interface{}) {
	l.addCaller().entry.Debugf(format, args...)
}

func (l *logger) Infof(format string, args ...interface{}) {
	l.addCaller().entry.Infof(format, args...)
}

func (l *logger) Warnf(format string, args ...interface{}) {
	l.addCaller().entry.Warnf(format, args...)
}

func (l *logger) Errorf(format string, args ...interface{}) {
	l.addCaller().entry.Errorf(format, args...)
}

func (l *logger) Fatalf(format string, args ...interface{}) {
	l.addCaller().entry.Fatalf(format, args...)
}

func (l *logger) Panicf(format string, args ...interface{}) {
	l.addCaller().entry.Panicf(format, args...)
}

// Tracing integration
func (l *logger) TraceID(ctx context.Context) string {
	span := trace.SpanFromContext(ctx)
	if span.SpanContext().IsValid() {
		return span.SpanContext().TraceID().String()
	}
	return ""
}

func (l *logger) SpanID(ctx context.Context) string {
	span := trace.SpanFromContext(ctx)
	if span.SpanContext().IsValid() {
		return span.SpanContext().SpanID().String()
	}
	return ""
}

// addCaller adds caller information to the log entry
func (l *logger) addCaller() *logger {
	if !l.config.EnableCaller {
		return l
	}

	pc, file, line, ok := runtime.Caller(l.config.CallerSkip)
	if !ok {
		return l
	}

	// Get function name
	fn := runtime.FuncForPC(pc)
	var funcName string
	if fn != nil {
		funcName = fn.Name()
		// Strip package path for readability
		if idx := strings.LastIndex(funcName, "."); idx != -1 {
			funcName = funcName[idx+1:]
		}
	}

	// Strip file path for readability
	if idx := strings.LastIndex(file, "/"); idx != -1 {
		file = file[idx+1:]
	}

	entry := l.entry.WithFields(logrus.Fields{
		"caller": fmt.Sprintf("%s:%d", file, line),
		"func":   funcName,
	})

	return &logger{
		entry:  entry,
		config: l.config,
	}
}

// Helper functions for configuration

func getOutput(output string) (io.Writer, error) {
	switch strings.ToLower(output) {
	case "stdout", "":
		return os.Stdout, nil
	case "stderr":
		return os.Stderr, nil
	default:
		file, err := os.OpenFile(output, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o666)
		if err != nil {
			return nil, fmt.Errorf("failed to open log file %s: %w", output, err)
		}
		return file, nil
	}
}

func getFormatter(config *Config) (logrus.Formatter, error) {
	switch config.Format {
	case FormatJSON:
		return &logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
		}, nil
	case FormatText:
		return &logrus.TextFormatter{
			TimestampFormat: time.RFC3339,
			FullTimestamp:   true,
			DisableColors:   config.DisableColors,
		}, nil
	default:
		return nil, fmt.Errorf("unsupported log format: %s", config.Format)
	}
}

// Convenience functions for global logger

func Trace(msg string) {
	GetGlobalLogger().Trace(msg)
}

func Debug(msg string) {
	GetGlobalLogger().Debug(msg)
}

func Info(msg string) {
	GetGlobalLogger().Info(msg)
}

func Warn(msg string) {
	GetGlobalLogger().Warn(msg)
}

func Error(msg string) {
	GetGlobalLogger().Error(msg)
}

func Fatal(msg string) {
	GetGlobalLogger().Fatal(msg)
}

func Panic(msg string) {
	GetGlobalLogger().Panic(msg)
}

func Tracef(format string, args ...interface{}) {
	GetGlobalLogger().Tracef(format, args...)
}

func Debugf(format string, args ...interface{}) {
	GetGlobalLogger().Debugf(format, args...)
}

func Infof(format string, args ...interface{}) {
	GetGlobalLogger().Infof(format, args...)
}

func Warnf(format string, args ...interface{}) {
	GetGlobalLogger().Warnf(format, args...)
}

func Errorf(format string, args ...interface{}) {
	GetGlobalLogger().Errorf(format, args...)
}

func Fatalf(format string, args ...interface{}) {
	GetGlobalLogger().Fatalf(format, args...)
}

func Panicf(format string, args ...interface{}) {
	GetGlobalLogger().Panicf(format, args...)
}

func WithField(key string, value interface{}) Logger {
	return GetGlobalLogger().WithField(key, value)
}

func WithFields(fields Fields) Logger {
	return GetGlobalLogger().WithFields(fields)
}

func WithError(err error) Logger {
	return GetGlobalLogger().WithError(err)
}

func WithContext(ctx context.Context) Logger {
	return GetGlobalLogger().WithContext(ctx)
}
