package vllm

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
	defaultBaseURL   = "http://localhost:8000"
	defaultUserAgent = "gopherevals/1.0"
)

// Client represents a vLLM inference server client
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	tracer     trace.Tracer
	config     Config
}

// Config holds configuration for the vLLM client
type Config struct {
	BaseURL              string        `yaml:"base_url" json:"base_url"`
	APIKey               string        `yaml:"api_key" json:"api_key"` // Optional for vLLM
	Model                string        `yaml:"model" json:"model"`
	Temperature          float64       `yaml:"temperature" json:"temperature"`
	TopP                 float64       `yaml:"top_p" json:"top_p"`
	TopK                 int           `yaml:"top_k" json:"top_k"`
	MaxTokens            int           `yaml:"max_tokens" json:"max_tokens"`
	FrequencyPenalty     float64       `yaml:"frequency_penalty" json:"frequency_penalty"`
	PresencePenalty      float64       `yaml:"presence_penalty" json:"presence_penalty"`
	RepetitionPenalty    float64       `yaml:"repetition_penalty" json:"repetition_penalty"`
	StopSequences        []string      `yaml:"stop_sequences" json:"stop_sequences"`
	Seed                 int           `yaml:"seed" json:"seed"`
	BestOf               int           `yaml:"best_of" json:"best_of"`
	UseBeamSearch        bool          `yaml:"use_beam_search" json:"use_beam_search"`
	N                    int           `yaml:"n" json:"n"`
	Timeout              time.Duration `yaml:"timeout" json:"timeout"`
	MaxRetries           int           `yaml:"max_retries" json:"max_retries"`
	RetryDelay           time.Duration `yaml:"retry_delay" json:"retry_delay"`
	TrustRemoteCode      bool          `yaml:"trust_remote_code" json:"trust_remote_code"`
	TensorParallelSize   int           `yaml:"tensor_parallel_size" json:"tensor_parallel_size"`
	GPUMemoryUtilization float64       `yaml:"gpu_memory_utilization" json:"gpu_memory_utilization"`
}

// CompletionsRequest represents a vLLM completions request (OpenAI-compatible)
type CompletionsRequest struct {
	Model            string   `json:"model"`
	Prompt           string   `json:"prompt"`
	MaxTokens        int      `json:"max_tokens,omitempty"`
	Temperature      float64  `json:"temperature,omitempty"`
	TopP             float64  `json:"top_p,omitempty"`
	TopK             int      `json:"top_k,omitempty"`
	N                int      `json:"n,omitempty"`
	Stream           bool     `json:"stream,omitempty"`
	Stop             []string `json:"stop,omitempty"`
	FrequencyPenalty float64  `json:"frequency_penalty,omitempty"`
	PresencePenalty  float64  `json:"presence_penalty,omitempty"`
	Seed             int      `json:"seed,omitempty"`
	BestOf           int      `json:"best_of,omitempty"`
	UseBeamSearch    bool     `json:"use_beam_search,omitempty"`
	User             string   `json:"user,omitempty"`

	// vLLM specific parameters
	RepetitionPenalty float64 `json:"repetition_penalty,omitempty"`
	IgnoreEos         bool    `json:"ignore_eos,omitempty"`
}

// ChatCompletionsRequest represents a vLLM chat completions request
type ChatCompletionsRequest struct {
	Model            string    `json:"model"`
	Messages         []Message `json:"messages"`
	MaxTokens        int       `json:"max_tokens,omitempty"`
	Temperature      float64   `json:"temperature,omitempty"`
	TopP             float64   `json:"top_p,omitempty"`
	TopK             int       `json:"top_k,omitempty"`
	N                int       `json:"n,omitempty"`
	Stream           bool      `json:"stream,omitempty"`
	Stop             []string  `json:"stop,omitempty"`
	FrequencyPenalty float64   `json:"frequency_penalty,omitempty"`
	PresencePenalty  float64   `json:"presence_penalty,omitempty"`
	Seed             int       `json:"seed,omitempty"`
	User             string    `json:"user,omitempty"`

	// vLLM specific parameters
	RepetitionPenalty float64 `json:"repetition_penalty,omitempty"`
	BestOf            int     `json:"best_of,omitempty"`
	UseBeamSearch     bool    `json:"use_beam_search,omitempty"`
	IgnoreEos         bool    `json:"ignore_eos,omitempty"`
}

// Message represents a chat message
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// CompletionsResponse represents a vLLM completions response
type CompletionsResponse struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

// ChatCompletionsResponse represents a vLLM chat completions response
type ChatCompletionsResponse struct {
	ID      string       `json:"id"`
	Object  string       `json:"object"`
	Created int64        `json:"created"`
	Model   string       `json:"model"`
	Choices []ChatChoice `json:"choices"`
	Usage   Usage        `json:"usage"`
}

// Choice represents a completion choice
type Choice struct {
	Index        int         `json:"index"`
	Text         string      `json:"text"`
	FinishReason string      `json:"finish_reason"`
	Logprobs     interface{} `json:"logprobs"`
}

// ChatChoice represents a chat completion choice
type ChatChoice struct {
	Index        int         `json:"index"`
	Message      Message     `json:"message"`
	FinishReason string      `json:"finish_reason"`
	Logprobs     interface{} `json:"logprobs"`
}

// Usage represents token usage information
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ModelsResponse represents the models endpoint response
type ModelsResponse struct {
	Object string  `json:"object"`
	Data   []Model `json:"data"`
}

// Model represents model information
type Model struct {
	ID         string       `json:"id"`
	Object     string       `json:"object"`
	OwnedBy    string       `json:"owned_by"`
	Permission []Permission `json:"permission"`
}

// Permission represents model permissions
type Permission struct {
	ID                 string      `json:"id"`
	Object             string      `json:"object"`
	Created            int64       `json:"created"`
	AllowCreateEngine  bool        `json:"allow_create_engine"`
	AllowSampling      bool        `json:"allow_sampling"`
	AllowLogprobs      bool        `json:"allow_logprobs"`
	AllowSearchIndices bool        `json:"allow_search_indices"`
	AllowView          bool        `json:"allow_view"`
	AllowFineTuning    bool        `json:"allow_fine_tuning"`
	Organization       string      `json:"organization"`
	Group              interface{} `json:"group"`
	IsBlocking         bool        `json:"is_blocking"`
}

// Error represents a vLLM API error
type Error struct {
	Message string      `json:"message"`
	Type    string      `json:"type"`
	Param   interface{} `json:"param"`
	Code    interface{} `json:"code"`
}

func (e Error) Error() string {
	return fmt.Sprintf("vllm: %s", e.Message)
}

// ErrorResponse represents an error response from the API
type ErrorResponse struct {
	Error Error `json:"error"`
}

// NewClient creates a new vLLM client
func NewClient(config Config) (*Client, error) {
	if config.BaseURL == "" {
		config.BaseURL = defaultBaseURL
	}

	if config.MaxTokens == 0 {
		config.MaxTokens = 1000
	}

	if config.Temperature == 0 {
		config.Temperature = 0.7
	}

	if config.TopP == 0 {
		config.TopP = 1.0
	}

	if config.N == 0 {
		config.N = 1
	}

	if config.Timeout == 0 {
		config.Timeout = 60 * time.Second // vLLM can be slow for large models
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

	tracer := otel.Tracer("gopherevals.vllm")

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
	// Convert evaluation.Message to vLLM Message format
	var vllmMessages []Message

	for _, msg := range messages {
		vllmMessages = append(vllmMessages, Message{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	return c.ChatWithOptions(ctx, vllmMessages, ChatOptions{})
}

// GetModelName implements the evaluation.Model interface
func (c *Client) GetModelName() string {
	return c.config.Model
}

// GenerateOptions holds additional options for text generation
type GenerateOptions struct {
	MaxTokens         int
	Temperature       float64
	TopP              float64
	TopK              int
	N                 int
	Stream            bool
	Stop              []string
	FrequencyPenalty  float64
	PresencePenalty   float64
	Seed              int
	BestOf            int
	UseBeamSearch     bool
	RepetitionPenalty float64
	IgnoreEos         bool
	User              string
}

// ChatOptions holds additional options for chat
type ChatOptions struct {
	MaxTokens         int
	Temperature       float64
	TopP              float64
	TopK              int
	N                 int
	Stream            bool
	Stop              []string
	FrequencyPenalty  float64
	PresencePenalty   float64
	Seed              int
	RepetitionPenalty float64
	BestOf            int
	UseBeamSearch     bool
	IgnoreEos         bool
	User              string
}

// GenerateWithOptions generates text with additional options
func (c *Client) GenerateWithOptions(ctx context.Context, prompt string, options GenerateOptions) (string, error) {
	ctx, span := c.tracer.Start(ctx, "llm.call")
	defer span.End()

	// Set span attributes for OpenInference
	span.SetAttributes(
		attribute.String("llm.vendor", "vllm"),
		attribute.String("llm.model_name", c.config.Model),
	)

	// Build request
	req := CompletionsRequest{
		Model:             c.config.Model,
		Prompt:            prompt,
		MaxTokens:         c.config.MaxTokens,
		Temperature:       c.config.Temperature,
		TopP:              c.config.TopP,
		TopK:              c.config.TopK,
		N:                 c.config.N,
		Stop:              c.config.StopSequences,
		FrequencyPenalty:  c.config.FrequencyPenalty,
		PresencePenalty:   c.config.PresencePenalty,
		RepetitionPenalty: c.config.RepetitionPenalty,
		Seed:              c.config.Seed,
		BestOf:            c.config.BestOf,
		UseBeamSearch:     c.config.UseBeamSearch,
	}

	// Apply options
	if options.MaxTokens > 0 {
		req.MaxTokens = options.MaxTokens
	}
	if options.Temperature > 0 {
		req.Temperature = options.Temperature
	}
	if options.TopP > 0 {
		req.TopP = options.TopP
	}
	if options.TopK > 0 {
		req.TopK = options.TopK
	}
	if options.N > 0 {
		req.N = options.N
	}
	if options.Stream {
		req.Stream = options.Stream
	}
	if len(options.Stop) > 0 {
		req.Stop = options.Stop
	}
	if options.FrequencyPenalty != 0 {
		req.FrequencyPenalty = options.FrequencyPenalty
	}
	if options.PresencePenalty != 0 {
		req.PresencePenalty = options.PresencePenalty
	}
	if options.Seed > 0 {
		req.Seed = options.Seed
	}
	if options.BestOf > 0 {
		req.BestOf = options.BestOf
	}
	if options.UseBeamSearch {
		req.UseBeamSearch = options.UseBeamSearch
	}
	if options.RepetitionPenalty != 0 {
		req.RepetitionPenalty = options.RepetitionPenalty
	}
	if options.IgnoreEos {
		req.IgnoreEos = options.IgnoreEos
	}
	if options.User != "" {
		req.User = options.User
	}

	// Add input messages to span
	inputMessages, _ := json.Marshal([]evaluation.Message{{Role: "user", Content: prompt}})
	span.SetAttributes(attribute.String("llm.input_messages", string(inputMessages)))

	// Make request with retries
	var response *CompletionsResponse
	var err error

	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		response, err = c.makeCompletionsRequest(ctx, req)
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
	if len(response.Choices) > 0 {
		responseText = response.Choices[0].Text
	}

	// Add output messages and usage to span
	outputMessages, _ := json.Marshal([]evaluation.Message{{Role: "assistant", Content: responseText}})
	span.SetAttributes(
		attribute.String("llm.output_messages", string(outputMessages)),
		attribute.Int("llm.usage.prompt_tokens", response.Usage.PromptTokens),
		attribute.Int("llm.usage.completion_tokens", response.Usage.CompletionTokens),
		attribute.Int("llm.usage.total_tokens", response.Usage.TotalTokens),
	)

	return responseText, nil
}

// ChatWithOptions generates text using the chat API
func (c *Client) ChatWithOptions(ctx context.Context, messages []Message, options ChatOptions) (string, error) {
	ctx, span := c.tracer.Start(ctx, "llm.call")
	defer span.End()

	// Set span attributes for OpenInference
	span.SetAttributes(
		attribute.String("llm.vendor", "vllm"),
		attribute.String("llm.model_name", c.config.Model),
	)

	// Build request
	req := ChatCompletionsRequest{
		Model:             c.config.Model,
		Messages:          messages,
		MaxTokens:         c.config.MaxTokens,
		Temperature:       c.config.Temperature,
		TopP:              c.config.TopP,
		TopK:              c.config.TopK,
		N:                 c.config.N,
		Stop:              c.config.StopSequences,
		FrequencyPenalty:  c.config.FrequencyPenalty,
		PresencePenalty:   c.config.PresencePenalty,
		RepetitionPenalty: c.config.RepetitionPenalty,
		Seed:              c.config.Seed,
		BestOf:            c.config.BestOf,
		UseBeamSearch:     c.config.UseBeamSearch,
	}

	// Apply options (same as GenerateWithOptions)
	if options.MaxTokens > 0 {
		req.MaxTokens = options.MaxTokens
	}
	if options.Temperature > 0 {
		req.Temperature = options.Temperature
	}
	if options.TopP > 0 {
		req.TopP = options.TopP
	}
	if options.TopK > 0 {
		req.TopK = options.TopK
	}
	if options.N > 0 {
		req.N = options.N
	}
	if options.Stream {
		req.Stream = options.Stream
	}
	if len(options.Stop) > 0 {
		req.Stop = options.Stop
	}
	if options.FrequencyPenalty != 0 {
		req.FrequencyPenalty = options.FrequencyPenalty
	}
	if options.PresencePenalty != 0 {
		req.PresencePenalty = options.PresencePenalty
	}
	if options.Seed > 0 {
		req.Seed = options.Seed
	}
	if options.RepetitionPenalty != 0 {
		req.RepetitionPenalty = options.RepetitionPenalty
	}
	if options.BestOf > 0 {
		req.BestOf = options.BestOf
	}
	if options.UseBeamSearch {
		req.UseBeamSearch = options.UseBeamSearch
	}
	if options.IgnoreEos {
		req.IgnoreEos = options.IgnoreEos
	}
	if options.User != "" {
		req.User = options.User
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
	var response *ChatCompletionsResponse
	var err error

	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		response, err = c.makeChatCompletionsRequest(ctx, req)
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
	if len(response.Choices) > 0 {
		responseText = response.Choices[0].Message.Content
	}

	// Add output messages and usage to span
	outputMessages, _ := json.Marshal([]evaluation.Message{{Role: "assistant", Content: responseText}})
	span.SetAttributes(
		attribute.String("llm.output_messages", string(outputMessages)),
		attribute.Int("llm.usage.prompt_tokens", response.Usage.PromptTokens),
		attribute.Int("llm.usage.completion_tokens", response.Usage.CompletionTokens),
		attribute.Int("llm.usage.total_tokens", response.Usage.TotalTokens),
	)

	return responseText, nil
}

// makeCompletionsRequest makes a single HTTP request to the completions endpoint
func (c *Client) makeCompletionsRequest(ctx context.Context, req CompletionsRequest) (*CompletionsResponse, error) {
	// Marshal request
	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("vllm: failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/v1/completions", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("vllm: failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", defaultUserAgent)

	if c.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	// Make request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("vllm: request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("vllm: failed to read response: %w", err)
	}

	// Handle error responses
	if resp.StatusCode != http.StatusOK {
		var errorResp ErrorResponse
		if err := json.Unmarshal(respBody, &errorResp); err != nil {
			return nil, fmt.Errorf("vllm: HTTP %d: %s", resp.StatusCode, string(respBody))
		}
		return nil, errorResp.Error
	}

	// Parse successful response
	var response CompletionsResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("vllm: failed to unmarshal response: %w", err)
	}

	return &response, nil
}

// makeChatCompletionsRequest makes a single HTTP request to the chat completions endpoint
func (c *Client) makeChatCompletionsRequest(ctx context.Context, req ChatCompletionsRequest) (*ChatCompletionsResponse, error) {
	// Marshal request
	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("vllm: failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/v1/chat/completions", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("vllm: failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", defaultUserAgent)

	if c.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	// Make request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("vllm: request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("vllm: failed to read response: %w", err)
	}

	// Handle error responses
	if resp.StatusCode != http.StatusOK {
		var errorResp ErrorResponse
		if err := json.Unmarshal(respBody, &errorResp); err != nil {
			return nil, fmt.Errorf("vllm: HTTP %d: %s", resp.StatusCode, string(respBody))
		}
		return nil, errorResp.Error
	}

	// Parse successful response
	var response ChatCompletionsResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("vllm: failed to unmarshal response: %w", err)
	}

	return &response, nil
}

// ListModels returns a list of available models
func (c *Client) ListModels(ctx context.Context) (*ModelsResponse, error) {
	httpReq, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/v1/models", nil)
	if err != nil {
		return nil, fmt.Errorf("vllm: failed to create request: %w", err)
	}

	httpReq.Header.Set("User-Agent", defaultUserAgent)
	if c.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("vllm: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("vllm: HTTP %d: %s", resp.StatusCode, string(body))
	}

	var modelsResp ModelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&modelsResp); err != nil {
		return nil, fmt.Errorf("vllm: failed to decode response: %w", err)
	}

	return &modelsResp, nil
}

// GetModelInfo returns information about the configured model
func (c *Client) GetModelInfo() evaluation.ModelInfo {
	return evaluation.ModelInfo{
		Provider:     "vllm",
		Name:         c.config.Model,
		Type:         "chat",
		MaxTokens:    c.config.MaxTokens,
		Capabilities: []string{"chat", "text-generation", "local-inference", "high-throughput"},
	}
}

// ValidateConfig validates the client configuration
func (c *Client) ValidateConfig() error {
	if c.config.MaxTokens <= 0 {
		return fmt.Errorf("vllm: max_tokens must be positive")
	}

	if c.config.Temperature < 0 || c.config.Temperature > 2 {
		return fmt.Errorf("vllm: temperature must be between 0 and 2")
	}

	if c.config.TopP < 0 || c.config.TopP > 1 {
		return fmt.Errorf("vllm: top_p must be between 0 and 1")
	}

	if c.config.TopK < 0 {
		return fmt.Errorf("vllm: top_k must be non-negative")
	}

	if c.config.N <= 0 {
		return fmt.Errorf("vllm: n must be positive")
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

// IsServerAvailable checks if the vLLM server is running
func (c *Client) IsServerAvailable(ctx context.Context) bool {
	httpReq, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/v1/models", nil)
	if err != nil {
		return false
	}

	if c.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}

// buildCompletionsRequest builds a completions request
func (c *Client) buildCompletionsRequest(prompt string) CompletionsRequest {
	return CompletionsRequest{
		Model:             c.config.Model,
		Prompt:            prompt,
		MaxTokens:         c.config.MaxTokens,
		Temperature:       c.config.Temperature,
		TopP:              c.config.TopP,
		TopK:              c.config.TopK,
		N:                 c.config.N,
		Stop:              c.config.StopSequences,
		FrequencyPenalty:  c.config.FrequencyPenalty,
		PresencePenalty:   c.config.PresencePenalty,
		RepetitionPenalty: c.config.RepetitionPenalty,
		Seed:              c.config.Seed,
		BestOf:            c.config.BestOf,
		UseBeamSearch:     c.config.UseBeamSearch,
	}
}

// buildChatRequest builds a chat completions request
func (c *Client) buildChatRequest(messages []Message) ChatCompletionsRequest {
	return ChatCompletionsRequest{
		Model:             c.config.Model,
		Messages:          messages,
		MaxTokens:         c.config.MaxTokens,
		Temperature:       c.config.Temperature,
		TopP:              c.config.TopP,
		TopK:              c.config.TopK,
		N:                 c.config.N,
		Stop:              c.config.StopSequences,
		FrequencyPenalty:  c.config.FrequencyPenalty,
		PresencePenalty:   c.config.PresencePenalty,
		RepetitionPenalty: c.config.RepetitionPenalty,
		Seed:              c.config.Seed,
		BestOf:            c.config.BestOf,
		UseBeamSearch:     c.config.UseBeamSearch,
	}
}

// GetSupportedModels returns a map of commonly supported vLLM models organized by provider
func GetSupportedModels() map[string][]string {
	return map[string][]string{
		"meta-llama": {
			"Llama-2-7b-hf",
			"Llama-2-7b-chat-hf",
			"Llama-2-13b-hf",
			"Llama-2-13b-chat-hf",
			"Llama-2-70b-hf",
			"Llama-2-70b-chat-hf",
			"Llama-3-8b-instruct",
			"Llama-3-70b-instruct",
		},
		"mistralai": {
			"Mistral-7B-v0.1",
			"Mistral-7B-Instruct-v0.1",
			"Mistral-7B-Instruct-v0.2",
			"Mixtral-8x7B-Instruct-v0.1",
		},
		"codellama": {
			"CodeLlama-7b-Instruct-hf",
			"CodeLlama-13b-Instruct-hf",
			"CodeLlama-34b-Instruct-hf",
		},
		"microsoft": {
			"DialoGPT-medium",
			"DialoGPT-large",
		},
		"teknium": {
			"OpenHermes-2.5-Mistral-7B",
		},
		"NousResearch": {
			"Nous-Hermes-2-Yi-34B",
		},
		"WizardLM": {
			"WizardCoder-Python-34B-V1.0",
		},
		"togethercomputer": {
			"RedPajama-INCITE-Chat-3B-v1",
			"RedPajama-INCITE-Chat-7B-v1",
		},
		"EleutherAI": {
			"gpt-j-6b",
			"gpt-neox-20b",
		},
		"huggingface": {
			"bigscience/bloom-560m",
			"bigscience/bloom-1b1",
			"bigscience/bloom-3b",
		},
	}
}

// GetOptimizationSettings returns recommended optimization settings for vLLM organized by use case
func GetOptimizationSettings() map[string]interface{} {
	return map[string]interface{}{
		"high_throughput": map[string]interface{}{
			"tensor_parallel_size":     4,
			"pipeline_parallel_size":   1,
			"block_size":               16,
			"max_num_batched_tokens":   4096,
			"max_num_seqs":             512,
			"gpu_memory_utilization":   0.95,
			"enforce_eager":            false,
		},
		"low_latency": map[string]interface{}{
			"tensor_parallel_size":     1,
			"pipeline_parallel_size":   1,
			"block_size":               8,
			"max_num_batched_tokens":   1024,
			"max_num_seqs":             128,
			"gpu_memory_utilization":   0.8,
			"enforce_eager":            true,
		},
		"memory_efficient": map[string]interface{}{
			"tensor_parallel_size":     2,
			"pipeline_parallel_size":   2,
			"block_size":               32,
			"max_num_batched_tokens":   2048,
			"max_num_seqs":             256,
			"quantization_method":      "awq",
			"gpu_memory_utilization":   0.9,
		},
		"default": map[string]interface{}{
			"tensor_parallel_size":     1,
			"pipeline_parallel_size":   1,
			"block_size":               16,
			"max_num_batched_tokens":   2048,
			"max_num_seqs":             256,
			"gpu_memory_utilization":   0.9,
			"enforce_eager":            false,
		},
	}
}
