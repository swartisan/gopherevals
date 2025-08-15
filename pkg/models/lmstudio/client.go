package lmstudio

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/models/openai"
)

const (
	defaultBaseURL   = "http://localhost:1234"
	defaultUserAgent = "gopherevals/1.0"
)

// Client represents an LM Studio client (OpenAI-compatible)
type Client struct {
	openaiClient *openai.Client
	tracer       trace.Tracer
	config       Config
}

// Config holds configuration for the LM Studio client
type Config struct {
	BaseURL          string        `yaml:"base_url" json:"base_url"`
	APIKey           string        `yaml:"api_key" json:"api_key"` // Optional for LM Studio
	Model            string        `yaml:"model" json:"model"`
	Temperature      *float64      `yaml:"temperature" json:"temperature"`
	TopP             *float64      `yaml:"top_p" json:"top_p"`
	MaxTokens        int           `yaml:"max_tokens" json:"max_tokens"`
	FrequencyPenalty *float64      `yaml:"frequency_penalty" json:"frequency_penalty"`
	PresencePenalty  *float64      `yaml:"presence_penalty" json:"presence_penalty"`
	StopSequences    []string      `yaml:"stop_sequences" json:"stop_sequences"`
	Seed             *int          `yaml:"seed" json:"seed"`
	Timeout          time.Duration `yaml:"timeout" json:"timeout"`
	MaxRetries       int           `yaml:"max_retries" json:"max_retries"`
	RetryDelay       time.Duration `yaml:"retry_delay" json:"retry_delay"`

	// LM Studio specific parameters
	RepeatPenalty float64 `yaml:"repeat_penalty" json:"repeat_penalty"`
	TopK          int     `yaml:"top_k" json:"top_k"`
	MinP          float64 `yaml:"min_p" json:"min_p"`
	TypicalP      float64 `yaml:"typical_p" json:"typical_p"`
	TfsZ          float64 `yaml:"tfs_z" json:"tfs_z"`
	MirostatMode  int     `yaml:"mirostat_mode" json:"mirostat_mode"`
	MirostatTau   float64 `yaml:"mirostat_tau" json:"mirostat_tau"`
	MirostatEta   float64 `yaml:"mirostat_eta" json:"mirostat_eta"`

	// Model loading preferences
	GPULayers     int     `yaml:"gpu_layers" json:"gpu_layers"`
	ContextLength int     `yaml:"context_length" json:"context_length"`
	RopeFreqBase  float64 `yaml:"rope_freq_base" json:"rope_freq_base"`
	RopeFreqScale float64 `yaml:"rope_freq_scale" json:"rope_freq_scale"`
}

// GenerateOptions holds additional options for text generation
type GenerateOptions struct {
	MaxTokens        int
	Temperature      *float64
	TopP             *float64
	FrequencyPenalty *float64
	PresencePenalty  *float64
	StopSequences    []string
	Seed             *int
	User             string
	RepeatPenalty    float64
	TopK             int
	MinP             float64
	TypicalP         float64
	TfsZ             float64
	MirostatMode     int
	MirostatTau      float64
	MirostatEta      float64
}

// ChatOptions holds additional options for chat
type ChatOptions struct {
	MaxTokens        int
	Temperature      *float64
	TopP             *float64
	FrequencyPenalty *float64
	PresencePenalty  *float64
	StopSequences    []string
	Seed             *int
	User             string
	RepeatPenalty    float64
	TopK             int
	MinP             float64
	TypicalP         float64
	TfsZ             float64
	MirostatMode     int
	MirostatTau      float64
	MirostatEta      float64
}

// NewClient creates a new LM Studio client
func NewClient(config Config) (*Client, error) {
	if config.BaseURL == "" {
		config.BaseURL = defaultBaseURL
	}

	if config.Model == "" {
		// LM Studio typically loads one model at a time, so we use a generic identifier
		config.Model = "lm-studio"
	}

	if config.MaxTokens == 0 {
		config.MaxTokens = 1000
	}

	if config.Timeout == 0 {
		config.Timeout = 60 * time.Second // LM Studio can be slow for local inference
	}

	if config.MaxRetries == 0 {
		config.MaxRetries = 3
	}

	if config.RetryDelay == 0 {
		config.RetryDelay = 2 * time.Second
	}

	// Create OpenAI client with LM Studio configuration
	// Use the simple NewClient method that takes baseURL, apiKey, modelName
	apiKey := config.APIKey
	if apiKey == "" {
		apiKey = "lm-studio" // LM Studio often doesn't require API keys
	}

	openaiClient := openai.NewClient(config.BaseURL+"/v1", apiKey, config.Model)

	tracer := otel.Tracer("gopherevals.lmstudio")

	return &Client{
		openaiClient: openaiClient,
		tracer:       tracer,
		config:       config,
	}, nil
}

// Generate implements the evaluation.Model interface
func (c *Client) Generate(ctx context.Context, prompt string) (string, error) {
	return c.GenerateWithOptions(ctx, prompt, GenerateOptions{})
}

// GenerateWithMessages implements the evaluation.Model interface
func (c *Client) GenerateWithMessages(ctx context.Context, messages []evaluation.Message) (string, error) {
	return c.ChatWithOptions(ctx, messages, ChatOptions{})
}

// GetModelName implements the evaluation.Model interface
func (c *Client) GetModelName() string {
	return c.config.Model
}

// GenerateWithOptions generates text with additional options
func (c *Client) GenerateWithOptions(ctx context.Context, prompt string, options GenerateOptions) (string, error) {
	ctx, span := c.tracer.Start(ctx, "llm.call")
	defer span.End()

	// Set span attributes for OpenInference with LM Studio vendor
	span.SetAttributes(
		attribute.String("llm.vendor", "lmstudio"),
		attribute.String("llm.model_name", c.config.Model),
	)

	// Delegate to OpenAI client (it doesn't have GenerateWithOptions, so use Generate)
	result, err := c.openaiClient.Generate(ctx, prompt)
	if err != nil {
		span.RecordError(err)
		return "", err
	}

	return result, nil
}

// ChatWithOptions generates text using the chat API
func (c *Client) ChatWithOptions(ctx context.Context, messages []evaluation.Message, options ChatOptions) (string, error) {
	ctx, span := c.tracer.Start(ctx, "llm.call")
	defer span.End()

	// Set span attributes for OpenInference with LM Studio vendor
	span.SetAttributes(
		attribute.String("llm.vendor", "lmstudio"),
		attribute.String("llm.model_name", c.config.Model),
	)

	// Delegate to OpenAI client
	result, err := c.openaiClient.GenerateWithMessages(ctx, messages)
	if err != nil {
		span.RecordError(err)
		return "", err
	}

	return result, nil
}

// ListModels returns a list of available models (placeholder)
func (c *Client) ListModels(ctx context.Context) ([]string, error) {
	// Since the current OpenAI client doesn't have ListModels, we return a basic response
	// LM Studio typically loads one model at a time
	return []string{c.config.Model}, nil
}

// GetModelInfo returns information about the configured model
func (c *Client) GetModelInfo() evaluation.ModelInfo {
	return evaluation.ModelInfo{
		Provider:  "lmstudio",
		Name:      c.config.Model,
		Type:      "chat",
		MaxTokens: c.config.MaxTokens,
		Capabilities: []string{
			"chat",
			"text-generation",
			"local-inference",
			"openai-compatible",
			"gui-interface",
		},
	}
}

// ValidateConfig validates the client configuration
func (c *Client) ValidateConfig() error {
	if c.config.MaxTokens <= 0 {
		return fmt.Errorf("lmstudio: max_tokens must be positive")
	}

	if c.config.Temperature != nil && (*c.config.Temperature < 0 || *c.config.Temperature > 2) {
		return fmt.Errorf("lmstudio: temperature must be between 0 and 2")
	}

	if c.config.TopP != nil && (*c.config.TopP < 0 || *c.config.TopP > 1) {
		return fmt.Errorf("lmstudio: top_p must be between 0 and 1")
	}

	if c.config.FrequencyPenalty != nil && (*c.config.FrequencyPenalty < -2 || *c.config.FrequencyPenalty > 2) {
		return fmt.Errorf("lmstudio: frequency_penalty must be between -2 and 2")
	}

	if c.config.PresencePenalty != nil && (*c.config.PresencePenalty < -2 || *c.config.PresencePenalty > 2) {
		return fmt.Errorf("lmstudio: presence_penalty must be between -2 and 2")
	}

	if c.config.RepeatPenalty < 0 {
		return fmt.Errorf("lmstudio: repeat_penalty must be non-negative")
	}

	if c.config.TopK < 0 {
		return fmt.Errorf("lmstudio: top_k must be non-negative")
	}

	if c.config.MinP < 0 || c.config.MinP > 1 {
		return fmt.Errorf("lmstudio: min_p must be between 0 and 1")
	}

	if c.config.TypicalP < 0 || c.config.TypicalP > 1 {
		return fmt.Errorf("lmstudio: typical_p must be between 0 and 1")
	}

	if c.config.MirostatMode < 0 || c.config.MirostatMode > 2 {
		return fmt.Errorf("lmstudio: mirostat_mode must be 0, 1, or 2")
	}

	if c.config.ContextLength < 0 {
		return fmt.Errorf("lmstudio: context_length must be non-negative")
	}

	if c.config.GPULayers < 0 {
		return fmt.Errorf("lmstudio: gpu_layers must be non-negative")
	}

	return nil
}

// Close cleans up the client resources
func (c *Client) Close() error {
	if c.openaiClient != nil {
		return nil // OpenAI client doesn't have Close method in current implementation
	}
	return nil
}

// IsServerAvailable checks if the LM Studio server is running
func (c *Client) IsServerAvailable(ctx context.Context) bool {
	// Simple health check using the generate endpoint
	_, err := c.openaiClient.Generate(ctx, "test")
	return err == nil
}

// GetServerInfo returns information about the LM Studio server
func (c *Client) GetServerInfo(ctx context.Context) (map[string]interface{}, error) {
	// LM Studio doesn't have a dedicated server info endpoint, so we'll return basic info
	models, err := c.ListModels(ctx)
	if err != nil {
		return nil, fmt.Errorf("lmstudio: failed to get server info: %w", err)
	}

	info := map[string]interface{}{
		"provider":         "lmstudio",
		"base_url":         c.config.BaseURL,
		"model":            c.config.Model,
		"available_models": len(models),
		"context_length":   c.config.ContextLength,
		"gpu_layers":       c.config.GPULayers,
		"features": []string{
			"openai-compatible",
			"local-inference",
			"gui-interface",
			"model-management",
			"real-time-inference",
		},
	}

	// Add sampling parameters if configured
	if c.config.Temperature != nil {
		info["temperature"] = *c.config.Temperature
	}
	if c.config.TopP != nil {
		info["top_p"] = *c.config.TopP
	}
	if c.config.RepeatPenalty > 0 {
		info["repeat_penalty"] = c.config.RepeatPenalty
	}
	if c.config.TopK > 0 {
		info["top_k"] = c.config.TopK
	}

	return info, nil
}

// GetSupportedParameters returns the parameters supported by LM Studio
func GetSupportedParameters() []string {
	return []string{
		"temperature",
		"top_p",
		"top_k",
		"min_p",
		"typical_p",
		"tfs_z",
		"repeat_penalty",
		"frequency_penalty",
		"presence_penalty",
		"mirostat_mode",
		"mirostat_tau",
		"mirostat_eta",
		"max_tokens",
		"stop",
		"seed",
	}
}

// GetModelFormats returns the model formats supported by LM Studio
func GetModelFormats() []string {
	return []string{
		"GGUF", // Primary format for LM Studio
		"GGML", // Legacy format
		"AWQ",  // Activation-aware Weight Quantization
		"GPTQ", // GPT Quantization
		"EXL2", // ExLlamaV2 format
		"MLX",  // Apple MLX format (on Apple Silicon)
	}
}

// GetSupportedModelTypes returns the types of models supported by LM Studio
func GetSupportedModelTypes() map[string][]string {
	return map[string][]string{
		"llama": {
			"Llama 2", "Llama 3", "Code Llama", "Alpaca",
			"Vicuna", "WizardLM", "Orca", "Wizard Coder",
		},
		"mistral": {
			"Mistral 7B", "Mixtral 8x7B", "Mistral Instruct",
		},
		"phi": {
			"Phi-2", "Phi-3", "Phi-3.5",
		},
		"gemma": {
			"Gemma 2B", "Gemma 7B", "CodeGemma",
		},
		"qwen": {
			"Qwen 1.5", "Qwen 2", "CodeQwen",
		},
		"yi": {
			"Yi 6B", "Yi 34B", "Yi-Coder",
		},
		"deepseek": {
			"DeepSeek Coder", "DeepSeek Chat",
		},
		"starcoder": {
			"StarCoder", "StarChat", "WizardCoder",
		},
	}
}

// BuildOptimalConfig helps build an optimal configuration for LM Studio
func BuildOptimalConfig(modelSize string, hardware string) Config {
	config := Config{
		BaseURL:   defaultBaseURL,
		MaxTokens: 1000,
		Timeout:   60 * time.Second,
	}

	// Adjust based on model size
	switch modelSize {
	case "small": // < 7B parameters
		config.ContextLength = 4096
		config.GPULayers = 32
		if hardware == "cpu" {
			config.GPULayers = 0
		}
	case "medium": // 7B-13B parameters
		config.ContextLength = 2048
		config.GPULayers = 28
		if hardware == "cpu" {
			config.GPULayers = 0
		}
	case "large": // > 13B parameters
		config.ContextLength = 1024
		config.GPULayers = 20
		if hardware == "cpu" {
			config.GPULayers = 0
		}
	}

	// Adjust based on hardware
	switch hardware {
	case "cpu":
		config.GPULayers = 0
	case "gpu":
		// Keep defaults
	case "apple_silicon":
		config.GPULayers = -1 // Use all layers on Apple Silicon
	}

	// Set reasonable sampling defaults
	temperature := 0.7
	config.Temperature = &temperature
	topP := 0.9
	config.TopP = &topP
	config.RepeatPenalty = 1.1
	config.TopK = 40

	return config
}
