package cohere

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

const (
	defaultBaseURL   = "https://api.cohere.ai"
	defaultUserAgent = "gopherevals/1.0"
	defaultModel     = "command"
	defaultMaxTokens = 1000
)

// Client represents a Cohere API client
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	tracer     trace.Tracer
	config     Config
}

// Config holds configuration for the Cohere client
type Config struct {
	BaseURL          string        `yaml:"base_url" json:"base_url"`
	APIKey           string        `yaml:"api_key" json:"api_key"`
	Model            string        `yaml:"model" json:"model"`
	MaxTokens        int           `yaml:"max_tokens" json:"max_tokens"`
	Temperature      float64       `yaml:"temperature" json:"temperature"`
	P                float64       `yaml:"p" json:"p"`
	K                int           `yaml:"k" json:"k"`
	FrequencyPenalty float64       `yaml:"frequency_penalty" json:"frequency_penalty"`
	PresencePenalty  float64       `yaml:"presence_penalty" json:"presence_penalty"`
	StopSequences    []string      `yaml:"stop_sequences" json:"stop_sequences"`
	Timeout          time.Duration `yaml:"timeout" json:"timeout"`
	MaxRetries       int           `yaml:"max_retries" json:"max_retries"`
	RetryDelay       time.Duration `yaml:"retry_delay" json:"retry_delay"`
}

// GenerateRequest represents a Cohere generate request
type GenerateRequest struct {
	Model             string   `json:"model"`
	Prompt            string   `json:"prompt"`
	MaxTokens         int      `json:"max_tokens,omitempty"`
	Temperature       float64  `json:"temperature,omitempty"`
	P                 float64  `json:"p,omitempty"`
	K                 int      `json:"k,omitempty"`
	FrequencyPenalty  float64  `json:"frequency_penalty,omitempty"`
	PresencePenalty   float64  `json:"presence_penalty,omitempty"`
	StopSequences     []string `json:"stop_sequences,omitempty"`
	ReturnLikelihoods string   `json:"return_likelihoods,omitempty"`
}

// ChatRequest represents a Cohere chat request
type ChatRequest struct {
	Model            string      `json:"model"`
	Message          string      `json:"message"`
	ChatHistory      []Message   `json:"chat_history,omitempty"`
	Temperature      float64     `json:"temperature,omitempty"`
	P                float64     `json:"p,omitempty"`
	K                int         `json:"k,omitempty"`
	MaxTokens        int         `json:"max_tokens,omitempty"`
	StopSequences    []string    `json:"stop_sequences,omitempty"`
	FrequencyPenalty float64     `json:"frequency_penalty,omitempty"`
	PresencePenalty  float64     `json:"presence_penalty,omitempty"`
	Preamble         string      `json:"preamble,omitempty"`
	Connectors       []Connector `json:"connectors,omitempty"`
}

// Message represents a chat message
type Message struct {
	Role    string `json:"role"` // "USER" or "CHATBOT"
	Message string `json:"message"`
}

// Connector represents a connector for RAG
type Connector struct {
	ID string `json:"id"`
}

// GenerateResponse represents a Cohere generate response
type GenerateResponse struct {
	ID          string       `json:"id"`
	Generations []Generation `json:"generations"`
	Prompt      string       `json:"prompt"`
	Meta        Meta         `json:"meta,omitempty"`
}

// ChatResponse represents a Cohere chat response
type ChatResponse struct {
	ResponseID   string    `json:"response_id"`
	Text         string    `json:"text"`
	GenerationID string    `json:"generation_id"`
	ChatHistory  []Message `json:"chat_history,omitempty"`
	FinishReason string    `json:"finish_reason"`
	Meta         Meta      `json:"meta,omitempty"`
}

// Generation represents a generated text
type Generation struct {
	ID           string  `json:"id"`
	Text         string  `json:"text"`
	FinishReason string  `json:"finish_reason"`
	Index        int     `json:"index"`
	Likelihood   float64 `json:"likelihood,omitempty"`
}

// Meta contains metadata about the response
type Meta struct {
	APIVersion  APIVersion  `json:"api_version"`
	BilledUnits BilledUnits `json:"billed_units,omitempty"`
	Warnings    []string    `json:"warnings,omitempty"`
}

// APIVersion represents the API version
type APIVersion struct {
	Version string `json:"version"`
}

// BilledUnits represents billing information
type BilledUnits struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// Error represents a Cohere API error
type Error struct {
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

func (e Error) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("cohere: %s: %s", e.Code, e.Message)
	}
	return fmt.Sprintf("cohere: %s", e.Message)
}

// ErrorResponse represents an error response from the API
type ErrorResponse struct {
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

func (e ErrorResponse) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("cohere: %s: %s", e.Code, e.Message)
	}
	return fmt.Sprintf("cohere: %s", e.Message)
}

// NewClient creates a new Cohere client
func NewClient(config Config) (*Client, error) {
	if config.APIKey == "" {
		return nil, fmt.Errorf("cohere: API key is required")
	}

	if config.BaseURL == "" {
		config.BaseURL = defaultBaseURL
	}

	if config.Model == "" {
		config.Model = defaultModel
	}

	if config.MaxTokens == 0 {
		config.MaxTokens = defaultMaxTokens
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

	httpClient := &http.Client{
		Timeout: config.Timeout,
	}

	tracer := otel.Tracer("gopherevals.cohere")

	return &Client{
		baseURL:    config.BaseURL,
		apiKey:     config.APIKey,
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
	// Convert evaluation.Message to Cohere chat format
	var chatHistory []Message
	var currentMessage string

	for i, msg := range messages {
		role := "USER"
		if msg.Role == "assistant" {
			role = "CHATBOT"
		}

		if i == len(messages)-1 {
			// Last message becomes the current message
			currentMessage = msg.Content
		} else {
			chatHistory = append(chatHistory, Message{
				Role:    role,
				Message: msg.Content,
			})
		}
	}

	return c.ChatWithOptions(ctx, currentMessage, chatHistory, ChatOptions{})
}

// GetModelName implements the evaluation.Model interface
func (c *Client) GetModelName() string {
	return c.config.Model
}

// GenerateOptions holds additional options for text generation
type GenerateOptions struct {
	MaxTokens         int
	Temperature       float64
	P                 float64
	K                 int
	FrequencyPenalty  float64
	PresencePenalty   float64
	StopSequences     []string
	ReturnLikelihoods string
}

// ChatOptions holds additional options for chat
type ChatOptions struct {
	MaxTokens        int
	Temperature      float64
	P                float64
	K                int
	FrequencyPenalty float64
	PresencePenalty  float64
	StopSequences    []string
	Preamble         string
	Connectors       []Connector
}

// GenerateWithOptions generates text with additional options using the generate API
func (c *Client) GenerateWithOptions(ctx context.Context, prompt string, options GenerateOptions) (string, error) {
	ctx, span := c.tracer.Start(ctx, "llm.call")
	defer span.End()

	// Set span attributes for OpenInference
	span.SetAttributes(
		attribute.String("llm.vendor", "cohere"),
		attribute.String("llm.model_name", c.config.Model),
	)

	// Build request
	req := GenerateRequest{
		Model:            c.config.Model,
		Prompt:           prompt,
		MaxTokens:        c.config.MaxTokens,
		Temperature:      c.config.Temperature,
		P:                c.config.P,
		K:                c.config.K,
		FrequencyPenalty: c.config.FrequencyPenalty,
		PresencePenalty:  c.config.PresencePenalty,
		StopSequences:    c.config.StopSequences,
	}

	// Apply options
	if options.MaxTokens > 0 {
		req.MaxTokens = options.MaxTokens
	}
	if options.Temperature > 0 {
		req.Temperature = options.Temperature
	}
	if options.P > 0 {
		req.P = options.P
	}
	if options.K > 0 {
		req.K = options.K
	}
	if options.FrequencyPenalty != 0 {
		req.FrequencyPenalty = options.FrequencyPenalty
	}
	if options.PresencePenalty != 0 {
		req.PresencePenalty = options.PresencePenalty
	}
	if len(options.StopSequences) > 0 {
		req.StopSequences = options.StopSequences
	}
	if options.ReturnLikelihoods != "" {
		req.ReturnLikelihoods = options.ReturnLikelihoods
	}

	// Add input messages to span
	inputMessages, _ := json.Marshal([]evaluation.Message{{Role: "user", Content: prompt}})
	span.SetAttributes(attribute.String("llm.input_messages", string(inputMessages)))

	// Make request with retries
	var response *GenerateResponse
	var err error

	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		response, err = c.makeGenerateRequest(ctx, req)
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

	// Extract response text
	var responseText string
	if len(response.Generations) > 0 {
		responseText = response.Generations[0].Text
	}

	// Add output messages and usage to span
	outputMessages, _ := json.Marshal([]evaluation.Message{{Role: "assistant", Content: responseText}})
	span.SetAttributes(
		attribute.String("llm.output_messages", string(outputMessages)),
		attribute.Int("llm.usage.prompt_tokens", response.Meta.BilledUnits.InputTokens),
		attribute.Int("llm.usage.completion_tokens", response.Meta.BilledUnits.OutputTokens),
		attribute.Int("llm.usage.total_tokens", response.Meta.BilledUnits.InputTokens+response.Meta.BilledUnits.OutputTokens),
	)

	return responseText, nil
}

// ChatWithOptions generates text using the chat API
func (c *Client) ChatWithOptions(ctx context.Context, message string, chatHistory []Message, options ChatOptions) (string, error) {
	ctx, span := c.tracer.Start(ctx, "llm.call")
	defer span.End()

	// Set span attributes for OpenInference
	span.SetAttributes(
		attribute.String("llm.vendor", "cohere"),
		attribute.String("llm.model_name", c.config.Model),
	)

	// Build request
	req := ChatRequest{
		Model:            c.config.Model,
		Message:          message,
		ChatHistory:      chatHistory,
		Temperature:      c.config.Temperature,
		P:                c.config.P,
		K:                c.config.K,
		MaxTokens:        c.config.MaxTokens,
		StopSequences:    c.config.StopSequences,
		FrequencyPenalty: c.config.FrequencyPenalty,
		PresencePenalty:  c.config.PresencePenalty,
	}

	// Apply options
	if options.MaxTokens > 0 {
		req.MaxTokens = options.MaxTokens
	}
	if options.Temperature > 0 {
		req.Temperature = options.Temperature
	}
	if options.P > 0 {
		req.P = options.P
	}
	if options.K > 0 {
		req.K = options.K
	}
	if options.FrequencyPenalty != 0 {
		req.FrequencyPenalty = options.FrequencyPenalty
	}
	if options.PresencePenalty != 0 {
		req.PresencePenalty = options.PresencePenalty
	}
	if len(options.StopSequences) > 0 {
		req.StopSequences = options.StopSequences
	}
	if options.Preamble != "" {
		req.Preamble = options.Preamble
	}
	if len(options.Connectors) > 0 {
		req.Connectors = options.Connectors
	}

	// Convert chat history to core messages for tracing
	var inputMessages []evaluation.Message
	for _, msg := range chatHistory {
		role := "user"
		if msg.Role == "CHATBOT" {
			role = "assistant"
		}
		inputMessages = append(inputMessages, evaluation.Message{Role: role, Content: msg.Message})
	}
	inputMessages = append(inputMessages, evaluation.Message{Role: "user", Content: message})

	inputMessagesJSON, _ := json.Marshal(inputMessages)
	span.SetAttributes(attribute.String("llm.input_messages", string(inputMessagesJSON)))

	// Make request with retries
	var response *ChatResponse
	var err error

	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		response, err = c.makeChatRequest(ctx, req)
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
	outputMessages, _ := json.Marshal([]evaluation.Message{{Role: "assistant", Content: response.Text}})
	span.SetAttributes(
		attribute.String("llm.output_messages", string(outputMessages)),
		attribute.Int("llm.usage.prompt_tokens", response.Meta.BilledUnits.InputTokens),
		attribute.Int("llm.usage.completion_tokens", response.Meta.BilledUnits.OutputTokens),
		attribute.Int("llm.usage.total_tokens", response.Meta.BilledUnits.InputTokens+response.Meta.BilledUnits.OutputTokens),
	)

	return response.Text, nil
}

// makeGenerateRequest makes a single HTTP request to the generate endpoint
func (c *Client) makeGenerateRequest(ctx context.Context, req GenerateRequest) (*GenerateResponse, error) {
	// Marshal request
	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("cohere: failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/v1/generate", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("cohere: failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("User-Agent", defaultUserAgent)

	// Make request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("cohere: request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("cohere: failed to read response: %w", err)
	}

	// Handle error responses
	if resp.StatusCode != http.StatusOK {
		var errorResp ErrorResponse
		if err := json.Unmarshal(respBody, &errorResp); err != nil {
			return nil, fmt.Errorf("cohere: HTTP %d: %s", resp.StatusCode, string(respBody))
		}
		return nil, errorResp
	}

	// Parse successful response
	var response GenerateResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("cohere: failed to unmarshal response: %w", err)
	}

	return &response, nil
}

// makeChatRequest makes a single HTTP request to the chat endpoint
func (c *Client) makeChatRequest(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	// Marshal request
	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("cohere: failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/v1/chat", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("cohere: failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("User-Agent", defaultUserAgent)

	// Make request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("cohere: request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("cohere: failed to read response: %w", err)
	}

	// Handle error responses
	if resp.StatusCode != http.StatusOK {
		var errorResp ErrorResponse
		if err := json.Unmarshal(respBody, &errorResp); err != nil {
			return nil, fmt.Errorf("cohere: HTTP %d: %s", resp.StatusCode, string(respBody))
		}
		return nil, errorResp
	}

	// Parse successful response
	var response ChatResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("cohere: failed to unmarshal response: %w", err)
	}

	return &response, nil
}

// GetModelInfo returns information about the configured model
func (c *Client) GetModelInfo() evaluation.ModelInfo {
	return evaluation.ModelInfo{
		Provider:     "cohere",
		Name:         c.config.Model,
		Type:         "chat",
		MaxTokens:    c.config.MaxTokens,
		Capabilities: []string{"chat", "text-generation", "rag"},
	}
}

// ValidateConfig validates the client configuration
func (c *Client) ValidateConfig() error {
	if c.apiKey == "" {
		return fmt.Errorf("cohere: API key is required")
	}

	if c.config.MaxTokens <= 0 {
		return fmt.Errorf("cohere: max_tokens must be positive")
	}

	if c.config.Temperature < 0 || c.config.Temperature > 5 {
		return fmt.Errorf("cohere: temperature must be between 0 and 5")
	}

	if c.config.P < 0 || c.config.P > 1 {
		return fmt.Errorf("cohere: p must be between 0 and 1")
	}

	if c.config.K <= 0 {
		return fmt.Errorf("cohere: k must be positive")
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

// GetSupportedModels returns a list of supported Cohere models
func GetSupportedModels() []string {
	return []string{
		"command",
		"command-light",
		"command-nightly",
		"command-light-nightly",
		"command-r",
		"command-r-plus",
	}
}
