package localai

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
	defaultBaseURL   = "http://localhost:8080"
	defaultUserAgent = "gopherevals/1.0"
)

// Client represents a LocalAI client (OpenAI-compatible)
type Client struct {
	openaiClient *openai.Client
	tracer       trace.Tracer
	config       Config
}

// Config holds configuration for the LocalAI client
type Config struct {
	BaseURL          string        `yaml:"base_url" json:"base_url"`
	APIKey           string        `yaml:"api_key" json:"api_key"` // Optional for LocalAI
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

	// LocalAI specific parameters
	ContextSize      int  `yaml:"context_size" json:"context_size"`
	Threads          int  `yaml:"threads" json:"threads"`
	GPULayers        int  `yaml:"gpu_layers" json:"gpu_layers"`
	MMAP             bool `yaml:"mmap" json:"mmap"`
	MLOCK            bool `yaml:"mlock" json:"mlock"`
	Debug            bool `yaml:"debug" json:"debug"`
	F16              bool `yaml:"f16" json:"f16"`
	UseMLock         bool `yaml:"use_mlock" json:"use_mlock"`
	UseMemoryMapping bool `yaml:"use_memory_mapping" json:"use_memory_mapping"`

	// Backend configuration
	Backend    string `yaml:"backend" json:"backend"` // llama, gpt4all, rwkv, whisper, etc.
	Model_Path string `yaml:"model_path" json:"model_path"`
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
}

// NewClient creates a new LocalAI client
func NewClient(config Config) (*Client, error) {
	if config.BaseURL == "" {
		config.BaseURL = defaultBaseURL
	}

	if config.Model == "" {
		return nil, fmt.Errorf("localai: model is required")
	}

	if config.MaxTokens == 0 {
		config.MaxTokens = 1000
	}

	if config.Timeout == 0 {
		config.Timeout = 60 * time.Second // LocalAI can be slow for local inference
	}

	if config.MaxRetries == 0 {
		config.MaxRetries = 3
	}

	if config.RetryDelay == 0 {
		config.RetryDelay = 2 * time.Second
	}

	// Create OpenAI client with LocalAI configuration
	// Use the simple NewClient method that takes baseURL, apiKey, modelName
	apiKey := config.APIKey
	if apiKey == "" {
		apiKey = "not-needed" // LocalAI often doesn't require API keys
	}

	openaiClient := openai.NewClient(config.BaseURL, apiKey, config.Model)

	tracer := otel.Tracer("gopherevals.localai")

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

	// Set span attributes for OpenInference with LocalAI vendor
	span.SetAttributes(
		attribute.String("llm.vendor", "localai"),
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

	// Set span attributes for OpenInference with LocalAI vendor
	span.SetAttributes(
		attribute.String("llm.vendor", "localai"),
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

// ListModels returns a list of available models (placeholder - would need HTTP request)
func (c *Client) ListModels(ctx context.Context) ([]string, error) {
	// Since the current OpenAI client doesn't have ListModels, we return a basic response
	// In a real implementation, this would make an HTTP request to /v1/models
	return []string{c.config.Model}, nil
}

// GetModelInfo returns information about the configured model
func (c *Client) GetModelInfo() evaluation.ModelInfo {
	return evaluation.ModelInfo{
		Provider:     "localai",
		Name:         c.config.Model,
		Type:         "chat",
		MaxTokens:    c.config.MaxTokens,
		Capabilities: []string{"chat", "text-generation", "local-inference", "openai-compatible"},
	}
}

// ValidateConfig validates the client configuration
func (c *Client) ValidateConfig() error {
	if c.config.Model == "" {
		return fmt.Errorf("localai: model is required")
	}

	if c.config.MaxTokens <= 0 {
		return fmt.Errorf("localai: max_tokens must be positive")
	}

	if c.config.Temperature != nil && (*c.config.Temperature < 0 || *c.config.Temperature > 2) {
		return fmt.Errorf("localai: temperature must be between 0 and 2")
	}

	if c.config.TopP != nil && (*c.config.TopP < 0 || *c.config.TopP > 1) {
		return fmt.Errorf("localai: top_p must be between 0 and 1")
	}

	if c.config.FrequencyPenalty != nil && (*c.config.FrequencyPenalty < -2 || *c.config.FrequencyPenalty > 2) {
		return fmt.Errorf("localai: frequency_penalty must be between -2 and 2")
	}

	if c.config.PresencePenalty != nil && (*c.config.PresencePenalty < -2 || *c.config.PresencePenalty > 2) {
		return fmt.Errorf("localai: presence_penalty must be between -2 and 2")
	}

	if c.config.ContextSize < 0 {
		return fmt.Errorf("localai: context_size must be non-negative")
	}

	if c.config.Threads < 0 {
		return fmt.Errorf("localai: threads must be non-negative")
	}

	if c.config.GPULayers < 0 {
		return fmt.Errorf("localai: gpu_layers must be non-negative")
	}

	return nil
}

// Close cleans up the client resources
func (c *Client) Close() error {
	if c.openaiClient != nil {
		// OpenAI client doesn't have Close method in current implementation
		// Just return nil for now
		return nil
	}
	return nil
}

// IsServerAvailable checks if the LocalAI server is running
func (c *Client) IsServerAvailable(ctx context.Context) bool {
	// Simple health check using the generate endpoint
	_, err := c.openaiClient.Generate(ctx, "test")
	return err == nil
}

// GetServerInfo returns information about the LocalAI server
func (c *Client) GetServerInfo(ctx context.Context) (map[string]interface{}, error) {
	// LocalAI doesn't have a dedicated server info endpoint, so we'll return basic info
	models, err := c.ListModels(ctx)
	if err != nil {
		return nil, fmt.Errorf("localai: failed to get server info: %w", err)
	}

	info := map[string]interface{}{
		"provider":         "localai",
		"base_url":         c.config.BaseURL,
		"model":            c.config.Model,
		"backend":          c.config.Backend,
		"available_models": len(models),
		"context_size":     c.config.ContextSize,
		"threads":          c.config.Threads,
		"gpu_layers":       c.config.GPULayers,
		"features": []string{
			"openai-compatible",
			"local-inference",
			"multiple-backends",
			"custom-models",
		},
	}

	if c.config.Debug {
		info["debug_mode"] = true
	}

	return info, nil
}

// GetSupportedBackends returns a list of supported LocalAI backends
func GetSupportedBackends() []string {
	return []string{
		"llama",           // Llama models (llama.cpp)
		"gpt4all",         // GPT4All models
		"rwkv",            // RWKV models
		"whisper",         // Whisper speech-to-text
		"bert-embeddings", // BERT embeddings
		"diffusers",       // Stable Diffusion
		"piper",           // Text-to-speech
		"transformers",    // HuggingFace transformers
		"falcon",          // Falcon models
		"dolly",           // Databricks Dolly
		"replit",          // Replit Code models
		"starcoder",       // StarCoder models
		"gpt-j",           // GPT-J models
		"cerebras",        // Cerebras models
		"bloomz",          // BLOOMZ models
	}
}

// GetModelCategories returns model categories supported by LocalAI
func GetModelCategories() map[string][]string {
	return map[string][]string{
		"text-generation": {
			"llama", "gpt4all", "gpt-j", "dolly", "replit",
			"starcoder", "falcon", "cerebras", "bloomz",
		},
		"embeddings": {
			"bert-embeddings",
		},
		"speech-to-text": {
			"whisper",
		},
		"text-to-speech": {
			"piper",
		},
		"image-generation": {
			"diffusers",
		},
		"conversational": {
			"rwkv", "transformers",
		},
	}
}

// BuildModelConfig helps build a model configuration for LocalAI
func BuildModelConfig(modelName string, backend string, modelPath string) map[string]interface{} {
	config := map[string]interface{}{
		"name":    modelName,
		"backend": backend,
	}

	if modelPath != "" {
		config["model"] = modelPath
	}

	// Add backend-specific defaults
	switch backend {
	case "llama":
		config["context_size"] = 2048
		config["threads"] = 4
		config["f16"] = true
	case "gpt4all":
		config["context_size"] = 1024
		config["threads"] = 4
	case "whisper":
		config["language"] = "en"
	case "diffusers":
		config["scheduler_type"] = "dpms"
		config["steps"] = 20
	case "piper":
		config["voice"] = "en_US-lessac-medium"
	}

	return config
}
