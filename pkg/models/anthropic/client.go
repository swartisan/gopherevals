package anthropic

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

const (
	defaultBaseURL   = "https://api.anthropic.com"
	defaultUserAgent = "gopherevals/1.0"
)

// Client represents an Anthropic API client
type Client struct {
	baseURL     string
	apiKey      string
	httpClient  *http.Client
	tracer      trace.Tracer
	config      Config
	rateLimiter *RateLimiter
}

// RateLimiter provides simple token bucket rate limiting for Anthropic API
type RateLimiter struct {
	rpm        int
	tpm        int
	lastReset  time.Time
	reqCount   int
	tokenCount int
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(rpm, tpm int) *RateLimiter {
	return &RateLimiter{
		rpm:       rpm,
		tpm:       tpm,
		lastReset: time.Now(),
	}
}

// Check returns true if the request can proceed
func (rl *RateLimiter) Check(estimatedTokens int) bool {
	now := time.Now()

	// Reset counters every minute
	if now.Sub(rl.lastReset) >= time.Minute {
		rl.reqCount = 0
		rl.tokenCount = 0
		rl.lastReset = now
	}

	// Check if we would exceed limits
	if rl.reqCount >= rl.rpm {
		return false
	}
	if rl.tpm > 0 && rl.tokenCount+estimatedTokens > rl.tpm {
		return false
	}

	// Update counters
	rl.reqCount++
	rl.tokenCount += estimatedTokens
	return true
}

// Config holds configuration for the Anthropic client
type Config struct {
	BaseURL          string        `yaml:"base_url" json:"base_url"`
	APIKey           string        `yaml:"api_key" json:"api_key"`
	Model            string        `yaml:"model" json:"model"`
	MaxTokens        int           `yaml:"max_tokens" json:"max_tokens"`
	Temperature      *float64      `yaml:"temperature" json:"temperature"`
	TopP             *float64      `yaml:"top_p" json:"top_p"`
	TopK             *int          `yaml:"top_k" json:"top_k"`
	StopSequences    []string      `yaml:"stop_sequences" json:"stop_sequences"`
	Timeout          time.Duration `yaml:"timeout" json:"timeout"`
	MaxRetries       int           `yaml:"max_retries" json:"max_retries"`
	RetryDelay       time.Duration `yaml:"retry_delay" json:"retry_delay"`
	AnthropicVersion string        `yaml:"anthropic_version" json:"anthropic_version"`
	EnableTracing    bool          `yaml:"enable_tracing" json:"enable_tracing"`
	RateLimitRPM     int           `yaml:"rate_limit_rpm" json:"rate_limit_rpm"`
	RateLimitTPM     int           `yaml:"rate_limit_tpm" json:"rate_limit_tpm"`
	UserAgent        string        `yaml:"user_agent" json:"user_agent"`
}

// Request represents an Anthropic API request
type Request struct {
	Model         string    `json:"model"`
	MaxTokens     int       `json:"max_tokens"`
	Messages      []Message `json:"messages"`
	Temperature   *float64  `json:"temperature,omitempty"`
	TopP          *float64  `json:"top_p,omitempty"`
	TopK          *int      `json:"top_k,omitempty"`
	StopSequences []string  `json:"stop_sequences,omitempty"`
	Stream        bool      `json:"stream"`
	System        string    `json:"system,omitempty"`
}

// Message represents a message in the conversation
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Response represents an Anthropic API response
type Response struct {
	ID           string  `json:"id"`
	Type         string  `json:"type"`
	Role         string  `json:"role"`
	Content      []Block `json:"content"`
	Model        string  `json:"model"`
	StopReason   string  `json:"stop_reason"`
	StopSequence *string `json:"stop_sequence"`
	Usage        Usage   `json:"usage"`
}

// Block represents a content block in the response
type Block struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// Usage represents token usage information
type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// Error represents an Anthropic API error
type Error struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

func (e Error) Error() string {
	return fmt.Sprintf("anthropic: %s: %s", e.Type, e.Message)
}

// ErrorResponse represents an error response from the API
type ErrorResponse struct {
	Error Error `json:"error"`
}

// StreamResponse represents a streaming response chunk
type StreamResponse struct {
	Type  string      `json:"type"`
	Index int         `json:"index,omitempty"`
	Delta StreamDelta `json:"delta,omitempty"`
}

// StreamDelta represents the delta in a streaming response
type StreamDelta struct {
	Type string `json:"type,omitempty"`
	Text string `json:"text,omitempty"`
}

// NewClient creates a new Anthropic client
func NewClient(config Config) (*Client, error) {
	if config.APIKey == "" {
		return nil, fmt.Errorf("anthropic: API key is required")
	}

	if config.BaseURL == "" {
		config.BaseURL = defaultBaseURL
	}

	if config.Model == "" {
		config.Model = "claude-3-sonnet-20240229"
	}

	if config.MaxTokens == 0 {
		config.MaxTokens = 1000
	}

	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	if config.MaxRetries == 0 {
		config.MaxRetries = 3
	}

	if config.RetryDelay == 0 {
		config.RetryDelay = time.Second
	}

	if config.AnthropicVersion == "" {
		config.AnthropicVersion = "2023-06-01"
	}

	if config.UserAgent == "" {
		config.UserAgent = defaultUserAgent
	}

	if config.RateLimitRPM == 0 {
		config.RateLimitRPM = 1000 // Conservative default for Anthropic API
	}

	httpClient := &http.Client{
		Timeout: config.Timeout,
	}

	var tracer trace.Tracer
	if config.EnableTracing {
		tracer = otel.Tracer("gopherevals.anthropic")
	}

	client := &Client{
		baseURL:    config.BaseURL,
		apiKey:     config.APIKey,
		httpClient: httpClient,
		tracer:     tracer,
		config:     config,
	}

	// Initialize rate limiter if configured
	if config.RateLimitRPM > 0 || config.RateLimitTPM > 0 {
		client.rateLimiter = NewRateLimiter(config.RateLimitRPM, config.RateLimitTPM)
	}

	return client, nil
}

// Generate implements the evaluation.Model interface
func (c *Client) Generate(ctx context.Context, prompt string) (string, error) {
	return c.GenerateWithOptions(ctx, prompt, GenerateOptions{})
}

// GenerateWithMessages implements the evaluation.Model interface
func (c *Client) GenerateWithMessages(ctx context.Context, messages []evaluation.Message) (string, error) {
	// Convert evaluation.Message to Anthropic message format
	var anthropicMessages []Message
	for _, msg := range messages {
		anthropicMessages = append(anthropicMessages, Message{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	// Use the last message as the prompt if there's only one, otherwise format as conversation
	if len(anthropicMessages) == 1 {
		return c.Generate(ctx, anthropicMessages[0].Content)
	}

	// For multiple messages, format as a conversation
	var conversationText strings.Builder
	for _, msg := range anthropicMessages {
		switch strings.ToLower(msg.Role) {
		case "system":
			conversationText.WriteString("System: ")
		case "user":
			conversationText.WriteString("Human: ")
		case "assistant":
			conversationText.WriteString("Assistant: ")
		default:
			conversationText.WriteString(msg.Role + ": ")
		}
		conversationText.WriteString(msg.Content)
		conversationText.WriteString("\n\n")
	}

	return c.Generate(ctx, conversationText.String())
}

// GetModelName implements the evaluation.Model interface
func (c *Client) GetModelName() string {
	return c.config.Model
}

// GenerateOptions holds additional options for text generation
type GenerateOptions struct {
	System        string
	MaxTokens     int
	Temperature   *float64
	TopP          *float64
	TopK          *int
	StopSequences []string
}

// GenerateWithOptions generates text with additional options
func (c *Client) GenerateWithOptions(ctx context.Context, prompt string, options GenerateOptions) (string, error) {
	var span trace.Span
	if c.tracer != nil {
		ctx, span = c.tracer.Start(ctx, "llm.call")
		defer span.End()

		// Set span attributes for OpenInference
		span.SetAttributes(
			attribute.String("llm.vendor", "anthropic"),
			attribute.String("llm.model_name", c.config.Model),
			attribute.String("llm.provider", "anthropic"),
		)
	}

	// Rate limiting check
	if c.rateLimiter != nil {
		estimatedTokens := c.estimateTokens([]Message{{Role: "user", Content: prompt}})
		if !c.rateLimiter.Check(estimatedTokens) {
			return "", fmt.Errorf("rate limit exceeded")
		}
	}

	// Build request
	req := Request{
		Model:     c.config.Model,
		MaxTokens: c.config.MaxTokens,
		Messages: []Message{
			{Role: "user", Content: prompt},
		},
		Temperature:   c.config.Temperature,
		TopP:          c.config.TopP,
		TopK:          c.config.TopK,
		StopSequences: c.config.StopSequences,
		Stream:        false,
	}

	// Apply options
	if options.System != "" {
		req.System = options.System
	}
	if options.MaxTokens > 0 {
		req.MaxTokens = options.MaxTokens
	}
	if options.Temperature != nil {
		req.Temperature = options.Temperature
	}
	if options.TopP != nil {
		req.TopP = options.TopP
	}
	if options.TopK != nil {
		req.TopK = options.TopK
	}
	if len(options.StopSequences) > 0 {
		req.StopSequences = options.StopSequences
	}

	// Add input messages to span
	if span != nil {
		inputMessages, _ := json.Marshal(req.Messages)
		span.SetAttributes(attribute.String("llm.input_messages", string(inputMessages)))
	}

	// Make request with retries
	var response *Response
	var err error

	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		response, err = c.makeRequest(ctx, req)
		if err == nil {
			break
		}

		// Don't retry certain errors
		if !c.shouldRetry(err) {
			break
		}

		if attempt < c.config.MaxRetries {
			// Exponential backoff
			delay := time.Duration(math.Pow(2, float64(attempt))) * c.config.RetryDelay
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(delay):
			}
		}
	}

	if err != nil {
		if span != nil {
			span.RecordError(err)
		}
		return "", fmt.Errorf("request failed after %d retries: %w", c.config.MaxRetries, err)
	}

	// Extract response text
	var responseText string
	for _, block := range response.Content {
		if block.Type == "text" {
			responseText += block.Text
		}
	}

	// Add output messages and usage to span
	if span != nil {
		outputMessages, _ := json.Marshal([]Message{{Role: "assistant", Content: responseText}})
		span.SetAttributes(
			attribute.String("llm.output_messages", string(outputMessages)),
			attribute.Int("llm.usage.prompt_tokens", response.Usage.InputTokens),
			attribute.Int("llm.usage.completion_tokens", response.Usage.OutputTokens),
			attribute.Int("llm.usage.total_tokens", response.Usage.InputTokens+response.Usage.OutputTokens),
		)
	}

	return responseText, nil
}

// makeRequest makes a single HTTP request to the Anthropic API
func (c *Client) makeRequest(ctx context.Context, req Request) (*Response, error) {
	// Marshal request
	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("anthropic: failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/v1/messages", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("anthropic: failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-API-Key", c.apiKey)
	httpReq.Header.Set("User-Agent", defaultUserAgent)
	httpReq.Header.Set("Anthropic-Version", c.config.AnthropicVersion)

	// Make request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("anthropic: request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("anthropic: failed to read response: %w", err)
	}

	// Handle error responses
	if resp.StatusCode != http.StatusOK {
		var errorResp ErrorResponse
		if err := json.Unmarshal(respBody, &errorResp); err != nil {
			return nil, fmt.Errorf("anthropic: HTTP %d: %s", resp.StatusCode, string(respBody))
		}
		return nil, errorResp.Error
	}

	// Parse successful response
	var response Response
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("anthropic: failed to unmarshal response: %w", err)
	}

	return &response, nil
}

// GetModelInfo returns information about the configured model
func (c *Client) GetModelInfo() evaluation.ModelInfo {
	return evaluation.ModelInfo{
		Provider:     "anthropic",
		Name:         c.config.Model,
		Type:         "chat",
		MaxTokens:    c.config.MaxTokens,
		Capabilities: []string{"chat", "text-generation"},
	}
}

// ValidateConfig validates the client configuration
func (c *Client) ValidateConfig() error {
	if c.apiKey == "" {
		return fmt.Errorf("anthropic: API key is required")
	}

	if c.config.MaxTokens <= 0 {
		return fmt.Errorf("anthropic: max_tokens must be positive")
	}

	if c.config.Temperature != nil && (*c.config.Temperature < 0 || *c.config.Temperature > 1) {
		return fmt.Errorf("anthropic: temperature must be between 0 and 1")
	}

	if c.config.TopP != nil && (*c.config.TopP < 0 || *c.config.TopP > 1) {
		return fmt.Errorf("anthropic: top_p must be between 0 and 1")
	}

	if c.config.TopK != nil && *c.config.TopK <= 0 {
		return fmt.Errorf("anthropic: top_k must be positive")
	}

	return nil
}

// Close cleans up the client resources
func (c *Client) Close() error {
	// Close HTTP client connections
	if transport, ok := c.httpClient.Transport.(*http.Transport); ok {
		transport.CloseIdleConnections()
	}
	return nil
}

// GenerateStream generates a streaming response from the model
func (c *Client) GenerateStream(ctx context.Context, messages []evaluation.Message, callback func(string) error) error {
	// Convert evaluation.Message to Anthropic message format
	var anthropicMessages []Message
	for _, msg := range messages {
		anthropicMessages = append(anthropicMessages, Message{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	// Build streaming request
	req := Request{
		Model:         c.config.Model,
		MaxTokens:     c.config.MaxTokens,
		Messages:      anthropicMessages,
		Temperature:   c.config.Temperature,
		TopP:          c.config.TopP,
		TopK:          c.config.TopK,
		StopSequences: c.config.StopSequences,
		Stream:        true,
	}

	reqBody, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/v1/messages", bytes.NewBuffer(reqBody))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers for streaming
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-API-Key", c.apiKey)
	httpReq.Header.Set("User-Agent", c.config.UserAgent)
	httpReq.Header.Set("Anthropic-Version", c.config.AnthropicVersion)
	httpReq.Header.Set("Accept", "text/event-stream")
	httpReq.Header.Set("Cache-Control", "no-cache")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		var errorResp ErrorResponse
		if err := json.Unmarshal(body, &errorResp); err != nil {
			return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
		}
		return errorResp.Error
	}

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || !strings.HasPrefix(line, "data: ") {
			continue
		}

		// Remove "data: " prefix
		data := strings.TrimPrefix(line, "data: ")

		// Check for end of stream
		if data == "[DONE]" {
			break
		}

		// Parse stream response
		var streamResp StreamResponse
		if err := json.Unmarshal([]byte(data), &streamResp); err != nil {
			continue // Skip malformed responses
		}

		// Handle content delta
		if streamResp.Type == "content_block_delta" && streamResp.Delta.Text != "" {
			if err := callback(streamResp.Delta.Text); err != nil {
				return err
			}
		}
	}

	return scanner.Err()
}

// ValidateConnection validates the client connection and credentials
func (c *Client) ValidateConnection(ctx context.Context) error {
	// Simple validation using a minimal request
	messages := []Message{
		{Role: "user", Content: "test"},
	}

	req := Request{
		Model:     c.config.Model,
		Messages:  messages,
		MaxTokens: 1,
	}

	reqBody, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal validation request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/v1/messages", bytes.NewBuffer(reqBody))
	if err != nil {
		return fmt.Errorf("failed to create validation request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-API-Key", c.apiKey)
	httpReq.Header.Set("Anthropic-Version", c.config.AnthropicVersion)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("validation request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 401 {
		return fmt.Errorf("authentication failed: invalid API key")
	}
	if resp.StatusCode == 403 {
		return fmt.Errorf("authorization failed: insufficient permissions")
	}
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("validation failed (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}

// estimateTokens provides a rough estimate of token count for rate limiting
func (c *Client) estimateTokens(messages []Message) int {
	totalChars := 0
	for _, msg := range messages {
		totalChars += len(msg.Content) + len(msg.Role)
	}
	// Rough estimate: 4 characters per token (similar to OpenAI)
	return (totalChars / 4) + 50 // Add buffer for formatting
}

// shouldRetry determines if an error is retryable
func (c *Client) shouldRetry(err error) bool {
	if anthropicErr, ok := err.(Error); ok {
		// Retry on rate limits and server errors
		return anthropicErr.Type == "rate_limit_error" ||
			anthropicErr.Type == "api_error" ||
			anthropicErr.Type == "overloaded_error"
	}

	// Retry on network errors
	errStr := err.Error()
	return strings.Contains(errStr, "timeout") ||
		strings.Contains(errStr, "connection refused") ||
		strings.Contains(errStr, "network")
}

// DefaultConfig returns a default configuration for the Anthropic client
func DefaultConfig() Config {
	return Config{
		BaseURL:          defaultBaseURL,
		Model:            "claude-3-sonnet-20240229",
		MaxTokens:        1000,
		Timeout:          60 * time.Second,
		MaxRetries:       3,
		RetryDelay:       time.Second,
		AnthropicVersion: "2023-06-01",
		EnableTracing:    true,
		RateLimitRPM:     1000, // Conservative default for Anthropic API
		UserAgent:        defaultUserAgent,
	}
}
