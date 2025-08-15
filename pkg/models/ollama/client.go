package ollama

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

const (
	defaultBaseURL   = "http://localhost:11434"
	defaultUserAgent = "gopherevals/1.0"
	defaultModel     = "llama2"
)

// Client represents an Ollama API client
type Client struct {
	baseURL    string
	httpClient *http.Client
	tracer     trace.Tracer
	config     Config
}

// Config holds configuration for the Ollama client
type Config struct {
	BaseURL       string                 `yaml:"base_url" json:"base_url"`
	Model         string                 `yaml:"model" json:"model"`
	Temperature   float64                `yaml:"temperature" json:"temperature"`
	TopP          float64                `yaml:"top_p" json:"top_p"`
	TopK          int                    `yaml:"top_k" json:"top_k"`
	RepeatPenalty float64                `yaml:"repeat_penalty" json:"repeat_penalty"`
	Seed          int                    `yaml:"seed" json:"seed"`
	NumPredict    int                    `yaml:"num_predict" json:"num_predict"`
	NumCtx        int                    `yaml:"num_ctx" json:"num_ctx"`
	StopSequences []string               `yaml:"stop_sequences" json:"stop_sequences"`
	Timeout       time.Duration          `yaml:"timeout" json:"timeout"`
	MaxRetries    int                    `yaml:"max_retries" json:"max_retries"`
	RetryDelay    time.Duration          `yaml:"retry_delay" json:"retry_delay"`
	Options       map[string]interface{} `yaml:"options" json:"options"`
	Stream        bool                   `yaml:"stream" json:"stream"`
}

// GenerateRequest represents an Ollama generate request
type GenerateRequest struct {
	Model    string                 `json:"model"`
	Prompt   string                 `json:"prompt"`
	System   string                 `json:"system,omitempty"`
	Template string                 `json:"template,omitempty"`
	Context  []int                  `json:"context,omitempty"`
	Stream   bool                   `json:"stream"`
	Raw      bool                   `json:"raw,omitempty"`
	Format   string                 `json:"format,omitempty"`
	Options  map[string]interface{} `json:"options,omitempty"`
}

// ChatRequest represents an Ollama chat request
type ChatRequest struct {
	Model    string                 `json:"model"`
	Messages []Message              `json:"messages"`
	Stream   bool                   `json:"stream"`
	Format   string                 `json:"format,omitempty"`
	Options  map[string]interface{} `json:"options,omitempty"`
}

// Message represents a chat message
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// GenerateResponse represents an Ollama generate response
type GenerateResponse struct {
	Model     string `json:"model"`
	CreatedAt string `json:"created_at"`
	Response  string `json:"response"`
	Done      bool   `json:"done"`
	Context   []int  `json:"context,omitempty"`

	// Metrics (only in final response when done=true)
	TotalDuration      int64 `json:"total_duration,omitempty"`
	LoadDuration       int64 `json:"load_duration,omitempty"`
	PromptEvalCount    int   `json:"prompt_eval_count,omitempty"`
	PromptEvalDuration int64 `json:"prompt_eval_duration,omitempty"`
	EvalCount          int   `json:"eval_count,omitempty"`
	EvalDuration       int64 `json:"eval_duration,omitempty"`
}

// ChatResponse represents an Ollama chat response
type ChatResponse struct {
	Model     string  `json:"model"`
	CreatedAt string  `json:"created_at"`
	Message   Message `json:"message"`
	Done      bool    `json:"done"`

	// Metrics (only in final response when done=true)
	TotalDuration      int64 `json:"total_duration,omitempty"`
	LoadDuration       int64 `json:"load_duration,omitempty"`
	PromptEvalCount    int   `json:"prompt_eval_count,omitempty"`
	PromptEvalDuration int64 `json:"prompt_eval_duration,omitempty"`
	EvalCount          int   `json:"eval_count,omitempty"`
	EvalDuration       int64 `json:"eval_duration,omitempty"`
}

// ListResponse represents a list of available models
type ListResponse struct {
	Models []Model `json:"models"`
}

// Model represents model information
type Model struct {
	Name       string       `json:"name"`
	ModifiedAt string       `json:"modified_at"`
	Size       int64        `json:"size"`
	Digest     string       `json:"digest"`
	Details    ModelDetails `json:"details"`
}

// ModelDetails represents detailed model information
type ModelDetails struct {
	Format            string   `json:"format"`
	Family            string   `json:"family"`
	Families          []string `json:"families"`
	ParameterSize     string   `json:"parameter_size"`
	QuantizationLevel string   `json:"quantization_level"`
}

// APIError represents an Ollama API error
type APIError struct {
	ErrorMessage string `json:"error"`
}

func (e APIError) Error() string {
	return fmt.Sprintf("ollama: %s", e.ErrorMessage)
}

// NewClient creates a new Ollama client
func NewClient(config Config) (*Client, error) {
	if config.BaseURL == "" {
		config.BaseURL = defaultBaseURL
	}

	if config.Model == "" {
		config.Model = defaultModel
	}

	if config.Timeout == 0 {
		config.Timeout = 60 * time.Second // Ollama can be slow for local inference
	}

	if config.MaxRetries == 0 {
		config.MaxRetries = 3
	}

	if config.RetryDelay == 0 {
		config.RetryDelay = 2 * time.Second
	}

	httpClient := &http.Client{
		Timeout: config.Timeout,
	}

	tracer := otel.Tracer("gopherevals.ollama")

	return &Client{
		baseURL:    config.BaseURL,
		httpClient: httpClient,
		tracer:     tracer,
		config:     config,
	}, nil
}

// Generate implements the evaluation.Model interface
func (c *Client) Generate(ctx context.Context, prompt string) (string, error) {
	return c.GenerateWithOptions(ctx, prompt, GenerateOptions{})
}

// GenerateWithMessages implements the evaluation.Model interface
func (c *Client) GenerateWithMessages(ctx context.Context, messages []evaluation.Message) (string, error) {
	// Convert evaluation.Message to Ollama Message format
	var ollamaMessages []Message

	for _, msg := range messages {
		ollamaMessages = append(ollamaMessages, Message{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	return c.ChatWithOptions(ctx, ollamaMessages, ChatOptions{})
}

// GetModelName implements the evaluation.Model interface
func (c *Client) GetModelName() string {
	return c.config.Model
}

// GenerateOptions holds additional options for text generation
type GenerateOptions struct {
	System   string
	Template string
	Context  []int
	Raw      bool
	Format   string
	Options  map[string]interface{}
	Stream   bool
}

// ChatOptions holds additional options for chat
type ChatOptions struct {
	Format  string
	Options map[string]interface{}
	Stream  bool
}

// GenerateWithOptions generates text with additional options
func (c *Client) GenerateWithOptions(ctx context.Context, prompt string, options GenerateOptions) (string, error) {
	ctx, span := c.tracer.Start(ctx, "llm.call")
	defer span.End()

	// Set span attributes for OpenInference
	span.SetAttributes(
		attribute.String("llm.vendor", "ollama"),
		attribute.String("llm.model_name", c.config.Model),
	)

	// Build options
	requestOptions := make(map[string]interface{})
	if c.config.Temperature > 0 {
		requestOptions["temperature"] = c.config.Temperature
	}
	if c.config.TopP > 0 {
		requestOptions["top_p"] = c.config.TopP
	}
	if c.config.TopK > 0 {
		requestOptions["top_k"] = c.config.TopK
	}
	if c.config.RepeatPenalty > 0 {
		requestOptions["repeat_penalty"] = c.config.RepeatPenalty
	}
	if c.config.Seed > 0 {
		requestOptions["seed"] = c.config.Seed
	}
	if c.config.NumPredict > 0 {
		requestOptions["num_predict"] = c.config.NumPredict
	}
	if c.config.NumCtx > 0 {
		requestOptions["num_ctx"] = c.config.NumCtx
	}
	if len(c.config.StopSequences) > 0 {
		requestOptions["stop"] = c.config.StopSequences
	}

	// Merge with config options
	for k, v := range c.config.Options {
		requestOptions[k] = v
	}

	// Apply generate options
	if options.Options != nil {
		for k, v := range options.Options {
			requestOptions[k] = v
		}
	}

	// Build request
	req := GenerateRequest{
		Model:   c.config.Model,
		Prompt:  prompt,
		Stream:  options.Stream || c.config.Stream,
		Options: requestOptions,
	}

	if options.System != "" {
		req.System = options.System
	}
	if options.Template != "" {
		req.Template = options.Template
	}
	if options.Context != nil {
		req.Context = options.Context
	}
	if options.Raw {
		req.Raw = options.Raw
	}
	if options.Format != "" {
		req.Format = options.Format
	}

	// Add input messages to span
	inputMessages, _ := json.Marshal([]evaluation.Message{{Role: "user", Content: prompt}})
	span.SetAttributes(attribute.String("llm.input_messages", string(inputMessages)))

	// Make request with retries
	var responseText string
	var promptTokens, completionTokens int
	var err error

	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		responseText, promptTokens, completionTokens, err = c.makeGenerateRequest(ctx, req)
		if err == nil {
			break
		}

		if attempt < c.config.MaxRetries {
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(c.config.RetryDelay * time.Duration(attempt+1)):
				// Exponential backoff
			}
		}
	}

	if err != nil {
		span.RecordError(err)
		return "", err
	}

	// Add output messages and usage to span
	outputMessages, _ := json.Marshal([]evaluation.Message{{Role: "assistant", Content: responseText}})
	span.SetAttributes(
		attribute.String("llm.output_messages", string(outputMessages)),
		attribute.Int("llm.usage.prompt_tokens", promptTokens),
		attribute.Int("llm.usage.completion_tokens", completionTokens),
		attribute.Int("llm.usage.total_tokens", promptTokens+completionTokens),
	)

	return responseText, nil
}

// ChatWithOptions generates text using the chat API
func (c *Client) ChatWithOptions(ctx context.Context, messages []Message, options ChatOptions) (string, error) {
	ctx, span := c.tracer.Start(ctx, "llm.call")
	defer span.End()

	// Set span attributes for OpenInference
	span.SetAttributes(
		attribute.String("llm.vendor", "ollama"),
		attribute.String("llm.model_name", c.config.Model),
	)

	// Build options
	requestOptions := make(map[string]interface{})
	if c.config.Temperature > 0 {
		requestOptions["temperature"] = c.config.Temperature
	}
	if c.config.TopP > 0 {
		requestOptions["top_p"] = c.config.TopP
	}
	if c.config.TopK > 0 {
		requestOptions["top_k"] = c.config.TopK
	}
	if c.config.RepeatPenalty > 0 {
		requestOptions["repeat_penalty"] = c.config.RepeatPenalty
	}
	if c.config.Seed > 0 {
		requestOptions["seed"] = c.config.Seed
	}
	if c.config.NumPredict > 0 {
		requestOptions["num_predict"] = c.config.NumPredict
	}
	if c.config.NumCtx > 0 {
		requestOptions["num_ctx"] = c.config.NumCtx
	}
	if len(c.config.StopSequences) > 0 {
		requestOptions["stop"] = c.config.StopSequences
	}

	// Merge with config options
	for k, v := range c.config.Options {
		requestOptions[k] = v
	}

	// Apply chat options
	if options.Options != nil {
		for k, v := range options.Options {
			requestOptions[k] = v
		}
	}

	// Build request
	req := ChatRequest{
		Model:    c.config.Model,
		Messages: messages,
		Stream:   options.Stream || c.config.Stream,
		Options:  requestOptions,
	}

	if options.Format != "" {
		req.Format = options.Format
	}

	// Convert messages to core format for tracing
	var coreMessages []evaluation.Message
	for _, msg := range messages {
		coreMessages = append(coreMessages, evaluation.Message{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	inputMessages, _ := json.Marshal(coreMessages)
	span.SetAttributes(attribute.String("llm.input_messages", string(inputMessages)))

	// Make request with retries
	var responseText string
	var promptTokens, completionTokens int
	var err error

	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		responseText, promptTokens, completionTokens, err = c.makeChatRequest(ctx, req)
		if err == nil {
			break
		}

		if attempt < c.config.MaxRetries {
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(c.config.RetryDelay * time.Duration(attempt+1)):
				// Exponential backoff
			}
		}
	}

	if err != nil {
		span.RecordError(err)
		return "", err
	}

	// Add output messages and usage to span
	outputMessages, _ := json.Marshal([]evaluation.Message{{Role: "assistant", Content: responseText}})
	span.SetAttributes(
		attribute.String("llm.output_messages", string(outputMessages)),
		attribute.Int("llm.usage.prompt_tokens", promptTokens),
		attribute.Int("llm.usage.completion_tokens", completionTokens),
		attribute.Int("llm.usage.total_tokens", promptTokens+completionTokens),
	)

	return responseText, nil
}

// makeGenerateRequest makes a single HTTP request to the generate endpoint
func (c *Client) makeGenerateRequest(ctx context.Context, req GenerateRequest) (string, int, int, error) {
	// Marshal request
	reqBody, err := json.Marshal(req)
	if err != nil {
		return "", 0, 0, fmt.Errorf("ollama: failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/api/generate", bytes.NewBuffer(reqBody))
	if err != nil {
		return "", 0, 0, fmt.Errorf("ollama: failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", defaultUserAgent)

	// Make request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return "", 0, 0, fmt.Errorf("ollama: request failed: %w", err)
	}
	defer resp.Body.Close()

	// Handle error responses
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		var errorResp APIError
		if err := json.Unmarshal(body, &errorResp); err != nil {
			return "", 0, 0, fmt.Errorf("ollama: HTTP %d: %s", resp.StatusCode, string(body))
		}
		return "", 0, 0, errorResp
	}

	// Handle streaming or non-streaming response
	if req.Stream {
		return c.handleStreamingGenerate(resp.Body)
	} else {
		return c.handleNonStreamingGenerate(resp.Body)
	}
}

// makeChatRequest makes a single HTTP request to the chat endpoint
func (c *Client) makeChatRequest(ctx context.Context, req ChatRequest) (string, int, int, error) {
	// Marshal request
	reqBody, err := json.Marshal(req)
	if err != nil {
		return "", 0, 0, fmt.Errorf("ollama: failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/api/chat", bytes.NewBuffer(reqBody))
	if err != nil {
		return "", 0, 0, fmt.Errorf("ollama: failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", defaultUserAgent)

	// Make request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return "", 0, 0, fmt.Errorf("ollama: request failed: %w", err)
	}
	defer resp.Body.Close()

	// Handle error responses
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		var errorResp APIError
		if err := json.Unmarshal(body, &errorResp); err != nil {
			return "", 0, 0, fmt.Errorf("ollama: HTTP %d: %s", resp.StatusCode, string(body))
		}
		return "", 0, 0, errorResp
	}

	// Handle streaming or non-streaming response
	if req.Stream {
		return c.handleStreamingChat(resp.Body)
	} else {
		return c.handleNonStreamingChat(resp.Body)
	}
}

// handleStreamingGenerate handles streaming generate responses
func (c *Client) handleStreamingGenerate(body io.Reader) (string, int, int, error) {
	var responseText strings.Builder
	var promptTokens, completionTokens int

	scanner := bufio.NewScanner(body)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		var resp GenerateResponse
		if err := json.Unmarshal([]byte(line), &resp); err != nil {
			return "", 0, 0, fmt.Errorf("ollama: failed to unmarshal streaming response: %w", err)
		}

		responseText.WriteString(resp.Response)

		if resp.Done {
			promptTokens = resp.PromptEvalCount
			completionTokens = resp.EvalCount
			break
		}
	}

	if err := scanner.Err(); err != nil {
		return "", 0, 0, fmt.Errorf("ollama: error reading streaming response: %w", err)
	}

	return responseText.String(), promptTokens, completionTokens, nil
}

// handleNonStreamingGenerate handles non-streaming generate responses
func (c *Client) handleNonStreamingGenerate(body io.Reader) (string, int, int, error) {
	respBody, err := io.ReadAll(body)
	if err != nil {
		return "", 0, 0, fmt.Errorf("ollama: failed to read response: %w", err)
	}

	var response GenerateResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return "", 0, 0, fmt.Errorf("ollama: failed to unmarshal response: %w", err)
	}

	return response.Response, response.PromptEvalCount, response.EvalCount, nil
}

// handleStreamingChat handles streaming chat responses
func (c *Client) handleStreamingChat(body io.Reader) (string, int, int, error) {
	var responseText strings.Builder
	var promptTokens, completionTokens int

	scanner := bufio.NewScanner(body)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		var resp ChatResponse
		if err := json.Unmarshal([]byte(line), &resp); err != nil {
			return "", 0, 0, fmt.Errorf("ollama: failed to unmarshal streaming response: %w", err)
		}

		responseText.WriteString(resp.Message.Content)

		if resp.Done {
			promptTokens = resp.PromptEvalCount
			completionTokens = resp.EvalCount
			break
		}
	}

	if err := scanner.Err(); err != nil {
		return "", 0, 0, fmt.Errorf("ollama: error reading streaming response: %w", err)
	}

	return responseText.String(), promptTokens, completionTokens, nil
}

// handleNonStreamingChat handles non-streaming chat responses
func (c *Client) handleNonStreamingChat(body io.Reader) (string, int, int, error) {
	respBody, err := io.ReadAll(body)
	if err != nil {
		return "", 0, 0, fmt.Errorf("ollama: failed to read response: %w", err)
	}

	var response ChatResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return "", 0, 0, fmt.Errorf("ollama: failed to unmarshal response: %w", err)
	}

	return response.Message.Content, response.PromptEvalCount, response.EvalCount, nil
}

// ListModels returns a list of available models
func (c *Client) ListModels(ctx context.Context) (*ListResponse, error) {
	httpReq, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/api/tags", nil)
	if err != nil {
		return nil, fmt.Errorf("ollama: failed to create request: %w", err)
	}

	httpReq.Header.Set("User-Agent", defaultUserAgent)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("ollama: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ollama: HTTP %d: %s", resp.StatusCode, string(body))
	}

	var listResp ListResponse
	if err := json.NewDecoder(resp.Body).Decode(&listResp); err != nil {
		return nil, fmt.Errorf("ollama: failed to decode response: %w", err)
	}

	return &listResp, nil
}

// GetModelInfo returns information about the configured model
func (c *Client) GetModelInfo() evaluation.ModelInfo {
	return evaluation.ModelInfo{
		Provider:     "ollama",
		Name:         c.config.Model,
		Type:         "chat",
		MaxTokens:    c.config.NumPredict,
		Capabilities: []string{"chat", "text-generation", "local-inference"},
	}
}

// ValidateConfig validates the client configuration
func (c *Client) ValidateConfig() error {
	if c.config.Temperature < 0 || c.config.Temperature > 2 {
		return fmt.Errorf("ollama: temperature must be between 0 and 2")
	}

	if c.config.TopP < 0 || c.config.TopP > 1 {
		return fmt.Errorf("ollama: top_p must be between 0 and 1")
	}

	if c.config.TopK < 0 {
		return fmt.Errorf("ollama: top_k must be non-negative")
	}

	if c.config.RepeatPenalty < 0 {
		return fmt.Errorf("ollama: repeat_penalty must be non-negative")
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

// IsServerAvailable checks if the Ollama server is running
func (c *Client) IsServerAvailable(ctx context.Context) bool {
	httpReq, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/api/tags", nil)
	if err != nil {
		return false
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}
