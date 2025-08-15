// Package openai provides OpenAI-compatible client implementation for the
// GopherEvals framework. It supports both OpenAI's official API and any
// OpenAI-compatible endpoints through configurable base URLs.
//
// The client implements the evaluation.Model interface and provides automatic
// retry logic, request/response logging, and OpenTelemetry tracing integration.
//
// Example usage:
//
//	client := openai.NewClient("", apiKey, "gpt-4")
//	response, err := client.Generate(ctx, "Hello, world!")
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Println(response)
package openai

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

// ClientConfig provides advanced configuration options for the OpenAI client
type ClientConfig struct {
	BaseURL       string        `json:"base_url"`
	APIKey        string        `json:"api_key"`
	ModelName     string        `json:"model_name"`
	Temperature   float64       `json:"temperature,omitempty"`
	MaxTokens     int           `json:"max_tokens,omitempty"`
	Timeout       time.Duration `json:"timeout,omitempty"`
	MaxRetries    int           `json:"max_retries,omitempty"`
	RetryDelay    time.Duration `json:"retry_delay,omitempty"`
	EnableTracing bool          `json:"enable_tracing,omitempty"`
	RateLimitRPM  int           `json:"rate_limit_rpm,omitempty"` // Requests per minute
	RateLimitTPM  int           `json:"rate_limit_tpm,omitempty"` // Tokens per minute
	Organization  string        `json:"organization,omitempty"`   // OpenAI organization
	UserAgent     string        `json:"user_agent,omitempty"`
}

// DefaultClientConfig returns sensible defaults for OpenAI client
func DefaultClientConfig() ClientConfig {
	return ClientConfig{
		BaseURL:       "https://api.openai.com/v1",
		Temperature:   0.7,
		MaxTokens:     1000,
		Timeout:       60 * time.Second,
		MaxRetries:    3,
		RetryDelay:    time.Second,
		EnableTracing: true,
		RateLimitRPM:  3500, // Conservative default for most plans
		UserAgent:     "GopherEvals/1.0",
	}
}

// Client implements the Model interface for OpenAI-compatible APIs
type Client struct {
	config      ClientConfig
	httpClient  *http.Client
	tracer      trace.Tracer
	rateLimiter *RateLimiter
}

// RateLimiter provides simple token bucket rate limiting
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

// NewClient creates a new OpenAI client with basic configuration
func NewClient(baseURL, apiKey, modelName string) *Client {
	config := DefaultClientConfig()
	if baseURL != "" {
		config.BaseURL = baseURL
	}
	config.APIKey = apiKey
	config.ModelName = modelName

	return NewClientWithConfig(config)
}

// NewClientWithConfig creates a new OpenAI client with advanced configuration
func NewClientWithConfig(config ClientConfig) *Client {
	// Apply defaults for missing values
	if config.BaseURL == "" {
		config.BaseURL = "https://api.openai.com/v1"
	}
	if config.Timeout == 0 {
		config.Timeout = 60 * time.Second
	}
	if config.MaxRetries == 0 {
		config.MaxRetries = 3
	}
	if config.RetryDelay == 0 {
		config.RetryDelay = time.Second
	}
	if config.UserAgent == "" {
		config.UserAgent = "GopherEvals/1.0"
	}

	client := &Client{
		config: config,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
	}

	// Initialize tracing if enabled
	if config.EnableTracing {
		client.tracer = otel.Tracer("gopherevals/openai")
	}

	// Initialize rate limiter if configured
	if config.RateLimitRPM > 0 || config.RateLimitTPM > 0 {
		client.rateLimiter = NewRateLimiter(config.RateLimitRPM, config.RateLimitTPM)
	}

	return client
}

// Generate implements the Model interface
func (c *Client) Generate(ctx context.Context, prompt string) (string, error) {
	messages := []evaluation.Message{
		{Role: "user", Content: prompt},
	}
	return c.GenerateWithMessages(ctx, messages)
}

// GenerateWithMessages implements the Model interface for message-based interactions
func (c *Client) GenerateWithMessages(ctx context.Context, messages []evaluation.Message) (string, error) {
	if c.tracer != nil {
		var span trace.Span
		ctx, span = c.tracer.Start(ctx, "openai.generate",
			trace.WithAttributes(
				attribute.String("model", c.config.ModelName),
				attribute.Int("message_count", len(messages)),
				attribute.String("provider", "openai"),
			))
		defer span.End()
	}

	// Rate limiting check
	if c.rateLimiter != nil {
		estimatedTokens := c.estimateTokens(messages)
		if !c.rateLimiter.Check(estimatedTokens) {
			return "", fmt.Errorf("rate limit exceeded")
		}
	}

	// Retry logic
	var lastErr error
	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff
			delay := time.Duration(math.Pow(2, float64(attempt-1))) * c.config.RetryDelay
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(delay):
			}
		}

		response, err := c.makeRequest(ctx, messages)
		if err == nil {
			return response, nil
		}

		lastErr = err

		// Don't retry certain errors
		if !c.shouldRetry(err) {
			break
		}
	}

	return "", fmt.Errorf("request failed after %d retries: %w", c.config.MaxRetries, lastErr)
}

// makeRequest performs the actual HTTP request
func (c *Client) makeRequest(ctx context.Context, messages []evaluation.Message) (string, error) {
	request := ChatCompletionRequest{
		Model:       c.config.ModelName,
		Messages:    messages,
		Temperature: c.config.Temperature,
		MaxTokens:   c.config.MaxTokens,
	}

	reqBody, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST",
		fmt.Sprintf("%s/chat/completions", c.config.BaseURL),
		bytes.NewReader(reqBody))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.config.APIKey))
	req.Header.Set("User-Agent", c.config.UserAgent)

	if c.config.Organization != "" {
		req.Header.Set("OpenAI-Organization", c.config.Organization)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errorResp ErrorResponse
		if err := json.Unmarshal(body, &errorResp); err != nil {
			return "", NewAPIError(resp.StatusCode, string(body))
		}
		return "", NewAPIError(resp.StatusCode, errorResp.Error.Message)
	}

	var completionResp ChatCompletionResponse
	if err := json.Unmarshal(body, &completionResp); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if len(completionResp.Choices) == 0 {
		return "", fmt.Errorf("no completion choices returned")
	}

	// Update tracing with response details
	if c.tracer != nil {
		if span := trace.SpanFromContext(ctx); span.IsRecording() {
			span.SetAttributes(
				attribute.Int("usage.prompt_tokens", completionResp.Usage.PromptTokens),
				attribute.Int("usage.completion_tokens", completionResp.Usage.CompletionTokens),
				attribute.Int("usage.total_tokens", completionResp.Usage.TotalTokens),
				attribute.String("finish_reason", completionResp.Choices[0].FinishReason),
			)
		}
	}

	return completionResp.Choices[0].Message.Content, nil
}

// shouldRetry determines if an error is retryable
func (c *Client) shouldRetry(err error) bool {
	if apiErr, ok := err.(*APIError); ok {
		// Retry on rate limits, server errors, and timeouts
		return apiErr.StatusCode == 429 || // Rate limit
			apiErr.StatusCode >= 500 || // Server error
			apiErr.StatusCode == 408 // Timeout
	}

	// Retry on network errors
	errStr := err.Error()
	return strings.Contains(errStr, "timeout") ||
		strings.Contains(errStr, "connection refused") ||
		strings.Contains(errStr, "network")
}

// estimateTokens provides a rough estimate of token count for rate limiting
func (c *Client) estimateTokens(messages []evaluation.Message) int {
	totalChars := 0
	for _, msg := range messages {
		totalChars += len(msg.Content) + len(msg.Role)
	}
	// Rough estimate: 4 characters per token
	return (totalChars / 4) + 50 // Add buffer for formatting
}

// GetModelName returns the name of the model
func (c *Client) GetModelName() string {
	return c.config.ModelName
}

// GetUsage returns token usage from the last API call
func (c *Client) GetUsage(ctx context.Context, messages []evaluation.Message) (*Usage, error) {
	request := ChatCompletionRequest{
		Model:    c.config.ModelName,
		Messages: messages,
	}

	reqBody, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST",
		fmt.Sprintf("%s/chat/completions", c.config.BaseURL),
		bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.config.APIKey))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error (status %d)", resp.StatusCode)
	}

	var completionResp ChatCompletionResponse
	if err := json.Unmarshal(body, &completionResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &completionResp.Usage, nil
}

// GenerateStream generates a streaming response from the model
func (c *Client) GenerateStream(ctx context.Context, messages []evaluation.Message, callback func(string) error) error {
	request := ChatCompletionRequest{
		Model:       c.config.ModelName,
		Messages:    messages,
		Temperature: c.config.Temperature,
		MaxTokens:   c.config.MaxTokens,
		Stream:      true,
	}

	reqBody, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST",
		fmt.Sprintf("%s/chat/completions", c.config.BaseURL),
		bytes.NewReader(reqBody))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.config.APIKey))
	req.Header.Set("User-Agent", c.config.UserAgent)
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Cache-Control", "no-cache")

	if c.config.Organization != "" {
		req.Header.Set("OpenAI-Organization", c.config.Organization)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		var errorResp ErrorResponse
		if err := json.Unmarshal(body, &errorResp); err != nil {
			return NewAPIError(resp.StatusCode, string(body))
		}
		return NewAPIError(resp.StatusCode, errorResp.Error.Message)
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

		var streamResp StreamResponse
		if err := json.Unmarshal([]byte(data), &streamResp); err != nil {
			continue // Skip malformed responses
		}

		if len(streamResp.Choices) > 0 && streamResp.Choices[0].Delta.Content != "" {
			if err := callback(streamResp.Choices[0].Delta.Content); err != nil {
				return err
			}
		}
	}

	return scanner.Err()
}

// ValidateConnection validates the client connection and credentials
func (c *Client) ValidateConnection(ctx context.Context) error {
	// Simple validation using a minimal request
	messages := []evaluation.Message{
		{Role: "user", Content: "test"},
	}

	request := ChatCompletionRequest{
		Model:     c.config.ModelName,
		Messages:  messages,
		MaxTokens: 1,
	}

	reqBody, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("failed to marshal validation request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST",
		fmt.Sprintf("%s/chat/completions", c.config.BaseURL),
		bytes.NewReader(reqBody))
	if err != nil {
		return fmt.Errorf("failed to create validation request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.config.APIKey))

	resp, err := c.httpClient.Do(req)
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

// GetModelInfo retrieves information about the model
func (c *Client) GetModelInfo(ctx context.Context) (*ModelInfo, error) {
	req, err := http.NewRequestWithContext(ctx, "GET",
		fmt.Sprintf("%s/models/%s", c.config.BaseURL, c.config.ModelName),
		nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create model info request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.config.APIKey))
	if c.config.Organization != "" {
		req.Header.Set("OpenAI-Organization", c.config.Organization)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("model info request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read model info response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("model info request failed (status %d): %s", resp.StatusCode, string(body))
	}

	var modelInfo ModelInfo
	if err := json.Unmarshal(body, &modelInfo); err != nil {
		return nil, fmt.Errorf("failed to parse model info: %w", err)
	}

	return &modelInfo, nil
}

// ChatCompletionRequest represents the request structure for OpenAI chat completions
type ChatCompletionRequest struct {
	Model            string               `json:"model"`
	Messages         []evaluation.Message `json:"messages"`
	Temperature      float64              `json:"temperature,omitempty"`
	MaxTokens        int                  `json:"max_tokens,omitempty"`
	Stream           bool                 `json:"stream,omitempty"`
	Stop             []string             `json:"stop,omitempty"`
	TopP             float64              `json:"top_p,omitempty"`
	N                int                  `json:"n,omitempty"`
	PresencePenalty  float64              `json:"presence_penalty,omitempty"`
	FrequencyPenalty float64              `json:"frequency_penalty,omitempty"`
}

// ChatCompletionResponse represents the response structure for OpenAI chat completions
type ChatCompletionResponse struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

// Choice represents a completion choice
type Choice struct {
	Index        int                `json:"index"`
	Message      evaluation.Message `json:"message"`
	FinishReason string             `json:"finish_reason"`
}

// Usage represents token usage information
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// APIError represents an API error with status code and message
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error (status %d): %s", e.StatusCode, e.Message)
}

// NewAPIError creates a new API error
func NewAPIError(statusCode int, message string) *APIError {
	return &APIError{
		StatusCode: statusCode,
		Message:    message,
	}
}

// ErrorResponse represents an error response from the API
type ErrorResponse struct {
	Error struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    string `json:"code"`
	} `json:"error"`
}

// StreamResponse represents a streaming response chunk
type StreamResponse struct {
	ID      string         `json:"id"`
	Object  string         `json:"object"`
	Created int64          `json:"created"`
	Model   string         `json:"model"`
	Choices []StreamChoice `json:"choices"`
}

// StreamChoice represents a streaming choice
type StreamChoice struct {
	Index        int         `json:"index"`
	Delta        StreamDelta `json:"delta"`
	FinishReason *string     `json:"finish_reason"`
}

// StreamDelta represents the delta in a streaming response
type StreamDelta struct {
	Role    string `json:"role,omitempty"`
	Content string `json:"content,omitempty"`
}

// ModelInfo represents model information
type ModelInfo struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	OwnedBy string `json:"owned_by"`
	Root    string `json:"root,omitempty"`
	Parent  string `json:"parent,omitempty"`
}
