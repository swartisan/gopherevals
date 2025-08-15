package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/fatih/color"
)

// ProgressTracker manages multiple progress indicators and status updates
type ProgressTracker struct {
	formatter  *Formatter
	writer     io.Writer
	mu         sync.RWMutex
	indicators map[string]*ProgressIndicator
	startTime  time.Time
	useSpinner bool
	spinnerPos int
	stopChan   chan struct{}
	isRunning  bool
}

// ProgressIndicator represents a single progress tracking item
type ProgressIndicator struct {
	ID          string
	Label       string
	Current     int
	Total       int
	StartTime   time.Time
	Status      ProgressStatus
	Message     string
	SubProgress map[string]*ProgressIndicator
	mu          sync.RWMutex
}

// ProgressStatus represents the status of a progress item
type ProgressStatus int

const (
	StatusPending ProgressStatus = iota
	StatusRunning
	StatusCompleted
	StatusFailed
	StatusSkipped
)

// String returns string representation of progress status
func (s ProgressStatus) String() string {
	switch s {
	case StatusPending:
		return "pending"
	case StatusRunning:
		return "running"
	case StatusCompleted:
		return "completed"
	case StatusFailed:
		return "failed"
	case StatusSkipped:
		return "skipped"
	default:
		return "unknown"
	}
}

// NewProgressTracker creates a new progress tracker
func NewProgressTracker(writer io.Writer) *ProgressTracker {
	if writer == nil {
		writer = os.Stdout
	}

	return &ProgressTracker{
		formatter:  NewFormatter(writer),
		writer:     writer,
		indicators: make(map[string]*ProgressIndicator),
		startTime:  time.Now(),
		useSpinner: shouldUseColors(),
		stopChan:   make(chan struct{}),
	}
}

// Start begins the progress tracking with optional spinner animation
func (pt *ProgressTracker) Start(ctx context.Context) {
	pt.mu.Lock()
	if pt.isRunning {
		pt.mu.Unlock()
		return
	}
	pt.isRunning = true
	pt.mu.Unlock()

	if pt.useSpinner {
		go pt.spinnerLoop(ctx)
	}
}

// Stop stops the progress tracking
func (pt *ProgressTracker) Stop() {
	pt.mu.Lock()
	if !pt.isRunning {
		pt.mu.Unlock()
		return
	}
	pt.isRunning = false
	pt.mu.Unlock()

	close(pt.stopChan)
}

// AddProgress adds a new progress indicator
func (pt *ProgressTracker) AddProgress(id, label string, total int) *ProgressIndicator {
	pt.mu.Lock()
	defer pt.mu.Unlock()

	indicator := &ProgressIndicator{
		ID:          id,
		Label:       label,
		Current:     0,
		Total:       total,
		StartTime:   time.Now(),
		Status:      StatusPending,
		SubProgress: make(map[string]*ProgressIndicator),
	}

	pt.indicators[id] = indicator
	return indicator
}

// UpdateProgress updates the progress of an existing indicator
func (pt *ProgressTracker) UpdateProgress(id string, current int, message string) {
	pt.mu.RLock()
	indicator, exists := pt.indicators[id]
	pt.mu.RUnlock()

	if !exists {
		return
	}

	indicator.mu.Lock()
	indicator.Current = current
	indicator.Message = message
	if current > 0 && indicator.Status == StatusPending {
		indicator.Status = StatusRunning
	}
	if current >= indicator.Total && indicator.Status == StatusRunning {
		indicator.Status = StatusCompleted
	}
	indicator.mu.Unlock()
}

// SetStatus sets the status of a progress indicator
func (pt *ProgressTracker) SetStatus(id string, status ProgressStatus, message string) {
	pt.mu.RLock()
	indicator, exists := pt.indicators[id]
	pt.mu.RUnlock()

	if !exists {
		return
	}

	indicator.mu.Lock()
	indicator.Status = status
	indicator.Message = message
	indicator.mu.Unlock()
}

// CompleteProgress marks a progress indicator as completed
func (pt *ProgressTracker) CompleteProgress(id string, message string) {
	pt.SetStatus(id, StatusCompleted, message)
}

// FailProgress marks a progress indicator as failed
func (pt *ProgressTracker) FailProgress(id string, message string) {
	pt.SetStatus(id, StatusFailed, message)
}

// Render displays the current progress state
func (pt *ProgressTracker) Render() {
	pt.mu.RLock()
	indicators := make([]*ProgressIndicator, 0, len(pt.indicators))
	for _, indicator := range pt.indicators {
		indicators = append(indicators, indicator)
	}
	pt.mu.RUnlock()

	// Clear previous output (simplified)
	if pt.useSpinner {
		fmt.Fprint(pt.writer, "\r")
	}

	for _, indicator := range indicators {
		pt.renderIndicator(indicator, 0)
	}
}

// renderIndicator renders a single progress indicator
func (pt *ProgressTracker) renderIndicator(indicator *ProgressIndicator, depth int) {
	indicator.mu.RLock()
	_ = indicator.ID
	label := indicator.Label
	current := indicator.Current
	total := indicator.Total
	status := indicator.Status
	message := indicator.Message
	startTime := indicator.StartTime
	subProgress := make([]*ProgressIndicator, 0, len(indicator.SubProgress))
	for _, sub := range indicator.SubProgress {
		subProgress = append(subProgress, sub)
	}
	indicator.mu.RUnlock()

	indent := strings.Repeat("  ", depth)

	// Status icon
	var statusIcon string
	var statusColor *color.Color

	switch status {
	case StatusPending:
		statusIcon = "○"
		statusColor = color.New(color.FgHiBlack)
	case StatusRunning:
		statusIcon = pt.getSpinnerChar()
		statusColor = color.New(color.FgYellow)
	case StatusCompleted:
		statusIcon = "✓"
		statusColor = color.New(color.FgGreen)
	case StatusFailed:
		statusIcon = "✗"
		statusColor = color.New(color.FgRed)
	case StatusSkipped:
		statusIcon = "○"
		statusColor = color.New(color.FgHiBlack)
	}

	// Progress bar
	progressBar := ""
	if total > 0 {
		percent := float64(current) / float64(total)
		barWidth := 20
		filled := int(percent * float64(barWidth))
		progressBar = fmt.Sprintf("[%s%s] %d/%d (%.1f%%)",
			strings.Repeat("█", filled),
			strings.Repeat("░", barWidth-filled),
			current, total, percent*100)
	}

	// Duration
	duration := time.Since(startTime)
	durationStr := pt.formatter.Duration(duration)

	// Construct output line
	line := fmt.Sprintf("%s%s %s", indent, statusIcon, label)
	if progressBar != "" {
		line += " " + progressBar
	}
	if message != "" {
		line += " - " + message
	}
	line += " (" + durationStr + ")"

	// Apply colors
	if pt.formatter.useColors && statusColor != nil {
		line = statusColor.Sprint(line)
	}

	fmt.Fprintln(pt.writer, line)

	// Render sub-progress
	for _, sub := range subProgress {
		pt.renderIndicator(sub, depth+1)
	}
}

// getSpinnerChar returns the current spinner character
func (pt *ProgressTracker) getSpinnerChar() string {
	chars := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	return chars[pt.spinnerPos%len(chars)]
}

// spinnerLoop runs the spinner animation
func (pt *ProgressTracker) spinnerLoop(ctx context.Context) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-pt.stopChan:
			return
		case <-ticker.C:
			pt.spinnerPos++
		}
	}
}

// Summary displays a final summary of all progress indicators
func (pt *ProgressTracker) Summary() {
	pt.formatter.Header("Execution Summary")

	totalDuration := time.Since(pt.startTime)
	pt.formatter.KeyValue("Total Duration", pt.formatter.Duration(totalDuration))

	pt.mu.RLock()
	indicators := make([]*ProgressIndicator, 0, len(pt.indicators))
	for _, indicator := range pt.indicators {
		indicators = append(indicators, indicator)
	}
	pt.mu.RUnlock()

	// Count by status
	statusCounts := make(map[ProgressStatus]int)
	for _, indicator := range indicators {
		indicator.mu.RLock()
		statusCounts[indicator.Status]++
		indicator.mu.RUnlock()
	}

	pt.formatter.Println("")
	pt.formatter.Subtitle("Results:")
	if count := statusCounts[StatusCompleted]; count > 0 {
		pt.formatter.Success(fmt.Sprintf("Completed: %d", count))
	}
	if count := statusCounts[StatusFailed]; count > 0 {
		pt.formatter.Error(fmt.Sprintf("Failed: %d", count))
	}
	if count := statusCounts[StatusSkipped]; count > 0 {
		pt.formatter.Warning(fmt.Sprintf("Skipped: %d", count))
	}
	if count := statusCounts[StatusPending]; count > 0 {
		pt.formatter.Info(fmt.Sprintf("Pending: %d", count))
	}

	// Show detailed results
	pt.formatter.Println("")
	pt.formatter.Subtitle("Detailed Results:")
	for _, indicator := range indicators {
		pt.renderIndicator(indicator, 0)
	}
}

// AddSubProgress adds a sub-progress indicator to an existing one
func (pt *ProgressTracker) AddSubProgress(parentID, subID, label string, total int) *ProgressIndicator {
	pt.mu.RLock()
	parent, exists := pt.indicators[parentID]
	pt.mu.RUnlock()

	if !exists {
		return nil
	}

	parent.mu.Lock()
	defer parent.mu.Unlock()

	subIndicator := &ProgressIndicator{
		ID:          subID,
		Label:       label,
		Current:     0,
		Total:       total,
		StartTime:   time.Now(),
		Status:      StatusPending,
		SubProgress: make(map[string]*ProgressIndicator),
	}

	parent.SubProgress[subID] = subIndicator
	return subIndicator
}

// UpdateSubProgress updates a sub-progress indicator
func (pt *ProgressTracker) UpdateSubProgress(parentID, subID string, current int, message string) {
	pt.mu.RLock()
	parent, exists := pt.indicators[parentID]
	pt.mu.RUnlock()

	if !exists {
		return
	}

	parent.mu.RLock()
	sub, subExists := parent.SubProgress[subID]
	parent.mu.RUnlock()

	if !subExists {
		return
	}

	sub.mu.Lock()
	sub.Current = current
	sub.Message = message
	if current > 0 && sub.Status == StatusPending {
		sub.Status = StatusRunning
	}
	if current >= sub.Total && sub.Status == StatusRunning {
		sub.Status = StatusCompleted
	}
	sub.mu.Unlock()
}

// LogEntry represents a log entry with timestamp and level
type LogEntry struct {
	Timestamp time.Time
	Level     LogLevel
	Message   string
	Context   map[string]interface{}
}

// LogLevel represents the severity level of a log entry
type LogLevel int

const (
	LogLevelDebug LogLevel = iota
	LogLevelInfo
	LogLevelWarn
	LogLevelError
)

// String returns string representation of log level
func (l LogLevel) String() string {
	switch l {
	case LogLevelDebug:
		return "DEBUG"
	case LogLevelInfo:
		return "INFO"
	case LogLevelWarn:
		return "WARN"
	case LogLevelError:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// Logger provides structured logging with progress integration
type Logger struct {
	formatter *Formatter
	level     LogLevel
}

// NewLogger creates a new logger
func NewLogger(level LogLevel) *Logger {
	return &Logger{
		formatter: NewFormatter(os.Stdout),
		level:     level,
	}
}

// Debug logs a debug message
func (l *Logger) Debug(message string, context ...map[string]interface{}) {
	if l.level <= LogLevelDebug {
		l.log(LogLevelDebug, message, context...)
	}
}

// Info logs an info message
func (l *Logger) Info(message string, context ...map[string]interface{}) {
	if l.level <= LogLevelInfo {
		l.log(LogLevelInfo, message, context...)
	}
}

// Warn logs a warning message
func (l *Logger) Warn(message string, context ...map[string]interface{}) {
	if l.level <= LogLevelWarn {
		l.log(LogLevelWarn, message, context...)
	}
}

// Error logs an error message
func (l *Logger) Error(message string, context ...map[string]interface{}) {
	if l.level <= LogLevelError {
		l.log(LogLevelError, message, context...)
	}
}

// log outputs a log entry with formatting
func (l *Logger) log(level LogLevel, message string, context ...map[string]interface{}) {
	timestamp := l.formatter.Timestamp()
	levelStr := level.String()

	var levelColor *color.Color
	switch level {
	case LogLevelDebug:
		levelColor = color.New(color.FgHiBlack)
	case LogLevelInfo:
		levelColor = color.New(color.FgBlue)
	case LogLevelWarn:
		levelColor = color.New(color.FgYellow)
	case LogLevelError:
		levelColor = color.New(color.FgRed)
	}

	if l.formatter.useColors && levelColor != nil {
		levelStr = levelColor.Sprint(levelStr)
	}

	output := fmt.Sprintf("%s [%s] %s", timestamp, levelStr, message)

	// Add context if provided
	if len(context) > 0 && context[0] != nil {
		contextStr := ""
		for key, value := range context[0] {
			if contextStr != "" {
				contextStr += ", "
			}
			contextStr += fmt.Sprintf("%s=%v", key, value)
		}
		output += fmt.Sprintf(" {%s}", contextStr)
	}

	l.formatter.Println(output)
}
