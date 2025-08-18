// Package models provides model factory and provider interfaces for LLM clients.
//
// This package implements a unified factory pattern for creating LLM clients
// across multiple providers (OpenAI, Google, AWS Bedrock, etc.). It provides:
//   - ModelFactory: Central factory for creating provider clients
//   - ProviderFactory: Interface for provider-specific implementations
//   - Configuration schema validation and defaults
//   - Support for 10+ LLM providers with unified APIs
//
// The factory pattern ensures consistent client creation while allowing
// provider-specific optimizations and configurations.
package models

import (
	"fmt"

	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/models/anthropic"
	"github.com/swartisan/gopherevals/pkg/models/bedrock"
	"github.com/swartisan/gopherevals/pkg/models/cohere"
	"github.com/swartisan/gopherevals/pkg/models/gemini"
	"github.com/swartisan/gopherevals/pkg/models/huggingface"
	"github.com/swartisan/gopherevals/pkg/models/lmstudio"
	"github.com/swartisan/gopherevals/pkg/models/localai"
	"github.com/swartisan/gopherevals/pkg/models/ollama"
	"github.com/swartisan/gopherevals/pkg/models/openai"
	"github.com/swartisan/gopherevals/pkg/models/textgenwebui"
	"github.com/swartisan/gopherevals/pkg/models/vllm"
)

// ModelFactory provides a unified interface for creating LLM clients across
// multiple providers. It implements the factory pattern to abstract provider
// differences while maintaining type safety and configuration validation.
//
// The factory supports both cloud providers (OpenAI, Google, AWS) and local
// inference servers (Ollama, vLLM, LocalAI) through a consistent interface.
type ModelFactory struct {
	providers map[string]ProviderFactory
}

// ProviderFactory defines the interface that all provider implementations
// must satisfy. It provides methods for client creation, configuration
// defaults, and schema validation.
//
// Implementations should handle:
//   - Client instantiation with proper error handling
//   - Provider-specific default configurations
//   - JSON schema validation for configuration parameters
type ProviderFactory interface {
	// CreateClient creates a new model client with the given configuration.
	// The config map should contain provider-specific parameters such as
	// API keys, model names, and endpoint URLs.
	CreateClient(config map[string]any) (evaluation.Model, error)

	// GetDefaultConfig returns the default configuration for this provider.
	// These defaults should be production-ready and follow provider best practices.
	GetDefaultConfig() map[string]any

	// GetConfigSchema returns the JSON schema describing valid configuration
	// parameters, including required fields, types, and validation rules.
	GetConfigSchema() ConfigSchema
}

// ConfigSchema defines the JSON schema structure for provider configuration
// validation. It follows JSON Schema Draft 7 specifications for consistent
// validation across all provider implementations.
//
// The schema enables:
//   - Runtime configuration validation
//   - Documentation generation
//   - IDE autocomplete support
//   - Configuration example generation
type ConfigSchema struct {
	// Provider identifies the provider name (e.g., "openai", "gemini")
	Provider string `json:"provider"`

	// Description provides human-readable information about the provider
	Description string `json:"description"`

	// Required lists configuration parameters that must be provided
	Required []string `json:"required"`

	// Properties maps parameter names to their schema definitions
	Properties map[string]PropertySchema `json:"properties"`

	// Examples contains valid configuration examples for documentation
	Examples []map[string]any `json:"examples"`
}

// PropertySchema defines validation rules for individual configuration
// parameters. It supports common JSON Schema validation features including
// type checking, range validation, and enumerated values.
type PropertySchema struct {
	// Type specifies the expected parameter type (string, number, boolean, etc.)
	Type string `json:"type"`

	// Description explains the parameter's purpose and usage
	Description string `json:"description"`

	// Default provides a fallback value when the parameter is not specified
	Default any `json:"default,omitempty"`

	// Enum restricts valid values to a predefined set
	Enum []string `json:"enum,omitempty"`

	// Minimum sets the lower bound for numeric parameters
	Minimum *float64 `json:"minimum,omitempty"`

	// Maximum sets the upper bound for numeric parameters
	Maximum *float64 `json:"maximum,omitempty"`
}

// NewModelFactory creates a new ModelFactory instance with all supported
// providers pre-registered. The factory comes ready to use with sensible
// defaults and comprehensive provider coverage.
//
// Supported providers include:
//   - Cloud APIs: OpenAI, Google Gemini, Cohere, HuggingFace, AWS Bedrock
//   - Local inference: Ollama, vLLM, LocalAI, LM Studio, text-generation-webui
//
// The factory is thread-safe and can be shared across goroutines.
// Provider instances are stateless and created per-request.
//
// Example usage:
//
//	factory := NewModelFactory()
//	client, err := factory.CreateClient("openai", map[string]any{
//	    "api_key": "sk-...",
//	    "model": "gpt-4",
//	})
func NewModelFactory() *ModelFactory {
	factory := &ModelFactory{
		providers: make(map[string]ProviderFactory),
	}

	// Cloud-based LLM providers
	factory.providers["openai"] = &OpenAIFactory{}
	factory.providers["anthropic"] = &AnthropicFactory{}
	factory.providers["gemini"] = &GeminiFactory{}
	factory.providers["vertex"] = &GeminiFactory{} // Vertex AI alias
	factory.providers["cohere"] = &CohereFactory{}
	factory.providers["huggingface"] = &HuggingFaceFactory{}
	factory.providers["bedrock"] = &BedrockFactory{}

	// Local and self-hosted inference servers
	factory.providers["ollama"] = &OllamaFactory{}
	factory.providers["vllm"] = &VLLMFactory{}
	factory.providers["localai"] = &LocalAIFactory{}
	factory.providers["lmstudio"] = &LMStudioFactory{}
	factory.providers["textgenwebui"] = &TextGenWebUIFactory{}
	factory.providers["text-generation-webui"] = &TextGenWebUIFactory{} // Alias

	return factory
}

// CreateClient creates a new model client for the specified provider using
// the given configuration. The method validates the provider exists and
// delegates client creation to the provider-specific factory.
//
// Parameters:
//   - provider: The provider identifier (e.g., "openai", "gemini", "bedrock")
//   - config: Provider-specific configuration parameters
//
// Returns:
//   - evaluation.Model: The created client implementing the Model interface
//   - error: Provider not found or client creation failure
//
// The config map should contain provider-specific parameters such as API keys,
// model names, and endpoint URLs. Use GetProviderSchema() to get the expected
// configuration structure for a provider.
func (f *ModelFactory) CreateClient(provider string, config map[string]any) (evaluation.Model, error) {
	factory, exists := f.providers[provider]
	if !exists {
		return nil, fmt.Errorf("unsupported provider: %s", provider)
	}

	return factory.CreateClient(config)
}

// GetSupportedProviders returns a slice of all supported provider identifiers.
// The returned list excludes provider aliases to avoid duplication.
//
// The list includes both cloud providers (OpenAI, Gemini, etc.) and local
// inference servers (Ollama, vLLM, etc.). Use this method for provider
// enumeration in UI components or validation logic.
func (f *ModelFactory) GetSupportedProviders() []string {
	var providers []string
	for provider := range f.providers {
		// Skip aliases to avoid duplication in listings
		if provider != "vertex" && provider != "text-generation-webui" {
			providers = append(providers, provider)
		}
	}
	return providers
}

// GetProviderInfo returns detailed information about all providers
func (f *ModelFactory) GetProviderInfo() []ProviderInfo {
	var infos []ProviderInfo
	seen := make(map[string]bool)
	
	for provider, factory := range f.providers {
		// Skip aliases
		if provider == "vertex" || provider == "text-generation-webui" {
			continue
		}
		
		// Avoid duplicates
		if seen[provider] {
			continue
		}
		seen[provider] = true
		
		schema := factory.GetConfigSchema()
		info := ProviderInfo{
			Name:        provider,
			Description: schema.Description,
			Type:        getProviderType(provider),
			Required:    schema.Required,
		}
		
		// Add example models if available
		if models, ok := schema.Properties["model"]; ok && len(models.Enum) > 0 {
			info.Models = models.Enum
		}
		
		infos = append(infos, info)
	}
	
	return infos
}

// ProviderInfo contains metadata about a provider
type ProviderInfo struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Type        string   `json:"type"` // "cloud" or "local"
	Required    []string `json:"required"`
	Models      []string `json:"models,omitempty"`
}

// getProviderType determines if a provider is cloud or local
func getProviderType(provider string) string {
	localProviders := map[string]bool{
		"ollama":       true,
		"vllm":         true,
		"localai":      true,
		"lmstudio":     true,
		"textgenwebui": true,
	}
	
	if localProviders[provider] {
		return "local"
	}
	return "cloud"
}

// GetProviderSchema returns the JSON schema for a provider's configuration
// parameters. The schema describes required fields, parameter types, and
// validation rules.
//
// This method is useful for:
//   - Configuration validation
//   - Documentation generation
//   - IDE autocomplete support
//   - UI form generation
//
// Returns an error if the provider is not supported.
func (f *ModelFactory) GetProviderSchema(provider string) (*ConfigSchema, error) {
	factory, exists := f.providers[provider]
	if !exists {
		return nil, fmt.Errorf("unsupported provider: %s", provider)
	}

	schema := factory.GetConfigSchema()
	return &schema, nil
}

// GetProviderDefaults returns the default configuration values for a provider.
// These defaults represent production-ready settings that follow provider
// best practices.
//
// The returned configuration can be used as a starting point for customization
// or as fallback values when required parameters are missing.
//
// Returns an error if the provider is not supported.
func (f *ModelFactory) GetProviderDefaults(provider string) (map[string]any, error) {
	factory, exists := f.providers[provider]
	if !exists {
		return nil, fmt.Errorf("unsupported provider: %s", provider)
	}

	return factory.GetDefaultConfig(), nil
}

// OpenAIFactory creates OpenAI clients
type OpenAIFactory struct{}

func (f *OpenAIFactory) CreateClient(config map[string]interface{}) (evaluation.Model, error) {
	baseURL, _ := config["base_url"].(string)
	apiKey, _ := config["api_key"].(string)
	model, _ := config["model"].(string)

	if apiKey == "" {
		return nil, fmt.Errorf("openai: api_key is required")
	}
	if model == "" {
		return nil, fmt.Errorf("openai: model is required")
	}

	return openai.NewClient(baseURL, apiKey, model), nil
}

func (f *OpenAIFactory) GetDefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"base_url":    "https://api.openai.com/v1",
		"model":       "gpt-3.5-turbo",
		"temperature": 0.7,
		"max_tokens":  1000,
	}
}

func (f *OpenAIFactory) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Provider:    "openai",
		Description: "OpenAI GPT models and compatible APIs",
		Required:    []string{"api_key", "model"},
		Properties: map[string]PropertySchema{
			"base_url": {
				Type:        "string",
				Description: "Base URL for the API",
				Default:     "https://api.openai.com/v1",
			},
			"api_key": {
				Type:        "string",
				Description: "OpenAI API key",
			},
			"model": {
				Type:        "string",
				Description: "Model name to use",
				Enum:        []string{"gpt-4", "gpt-4-turbo", "gpt-3.5-turbo", "gpt-3.5-turbo-16k"},
			},
		},
		Examples: []map[string]interface{}{
			{
				"provider": "openai",
				"api_key":  "your-api-key-here",
				"model":    "gpt-4",
			},
		},
	}
}

// AnthropicFactory creates Anthropic clients
type AnthropicFactory struct{}

func (f *AnthropicFactory) CreateClient(config map[string]interface{}) (evaluation.Model, error) {
	baseURL, _ := config["base_url"].(string)
	apiKey, _ := config["api_key"].(string)
	model, _ := config["model"].(string)
	
	// Default values
	if baseURL == "" {
		baseURL = "https://api.anthropic.com"
	}
	if model == "" {
		model = "claude-3-opus-20240229"
	}
	
	anthropicConfig := anthropic.Config{
		BaseURL: baseURL,
		APIKey:  apiKey,
		Model:   model,
		MaxTokens: 1000,
	}
	
	return anthropic.NewClient(anthropicConfig)
}

func (f *AnthropicFactory) GetDefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"base_url": "https://api.anthropic.com",
		"model":    "claude-3-opus-20240229",
		"api_key":  "",
	}
}

func (f *AnthropicFactory) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Provider:    "anthropic",
		Description: "Anthropic models",
		Required:    []string{"api_key"},
		Properties: map[string]PropertySchema{
			"base_url": {
				Type:        "string",
				Description: "Base URL for the API",
				Default:     "https://api.anthropic.com",
			},
			"api_key": {
				Type:        "string",
				Description: "Anthropic API key",
			},
			"model": {
				Type:        "string",
				Description: "Model name to use",
				Enum:        []string{"claude-3-opus-20240229", "claude-3-sonnet-20240229", "claude-3-haiku-20240307"},
				Default:     "claude-3-opus-20240229",
			},
		},
		Examples: []map[string]interface{}{
			{
				"provider": "anthropic",
				"api_key":  "your-api-key-here",
				"model":    "claude-3-opus-20240229",
			},
		},
	}
}

// BedrockFactory creates Bedrock clients
type BedrockFactory struct{}

func (f *BedrockFactory) CreateClient(config map[string]interface{}) (evaluation.Model, error) {
	bedrockConfig := bedrock.Config{}

	if region, ok := config["region"].(string); ok {
		bedrockConfig.Region = region
	}
	if model, ok := config["model"].(string); ok {
		bedrockConfig.ModelID = model
	}
	if maxTokens, ok := config["max_tokens"].(int); ok {
		bedrockConfig.MaxTokens = maxTokens
	}

	return bedrock.NewClientFromConfig(bedrockConfig)
}

func (f *BedrockFactory) GetDefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"region":     "us-east-1",
		"model":      "amazon.titan-text-express-v1",
		"max_tokens": 1000,
	}
}

func (f *BedrockFactory) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Provider:    "bedrock",
		Description: "Amazon Bedrock managed LLM service",
		Required:    []string{"region", "model"},
		Properties: map[string]PropertySchema{
			"region": {
				Type:        "string",
				Description: "AWS region",
				Default:     "us-east-1",
			},
			"model": {
				Type:        "string",
				Description: "Bedrock model ID",
				Enum:        []string{"amazon.titan-text-express-v1", "amazon.titan-text-lite-v1", "cohere.command-text-v14"},
			},
		},
	}
}

// Add remaining factories with similar patterns...

// OllamaFactory creates Ollama clients
type OllamaFactory struct{}

func (f *OllamaFactory) CreateClient(config map[string]interface{}) (evaluation.Model, error) {
	ollamaConfig := ollama.Config{}

	if baseURL, ok := config["base_url"].(string); ok {
		ollamaConfig.BaseURL = baseURL
	}
	if model, ok := config["model"].(string); ok {
		ollamaConfig.Model = model
	}
	if temp, ok := config["temperature"].(float64); ok {
		ollamaConfig.Temperature = temp
	}
	if topP, ok := config["top_p"].(float64); ok {
		ollamaConfig.TopP = topP
	}

	return ollama.NewClient(ollamaConfig)
}

func (f *OllamaFactory) GetDefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"base_url":    "http://localhost:11434",
		"model":       "llama2",
		"temperature": 0.7,
	}
}

func (f *OllamaFactory) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Provider:    "ollama",
		Description: "Ollama local LLM server",
		Required:    []string{"model"},
		Properties: map[string]PropertySchema{
			"base_url": {
				Type:        "string",
				Description: "Ollama server URL",
				Default:     "http://localhost:11434",
			},
			"model": {
				Type:        "string",
				Description: "Model name (must be pulled in Ollama)",
			},
		},
	}
}

// Add simplified factories for remaining providers...
type GeminiFactory struct{}

func (f *GeminiFactory) CreateClient(config map[string]interface{}) (evaluation.Model, error) {
	geminiConfig := gemini.Config{}

	if apiKey, ok := config["api_key"].(string); ok {
		geminiConfig.APIKey = apiKey
	}
	if model, ok := config["model"].(string); ok {
		geminiConfig.Model = model
	}
	if useVertex, ok := config["use_vertex"].(bool); ok && useVertex {
		geminiConfig.UseVertex = true
		if projectID, ok := config["project_id"].(string); ok {
			geminiConfig.ProjectID = projectID
		}
	}

	return gemini.NewClient(geminiConfig)
}

func (f *GeminiFactory) GetDefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"model": "gemini-pro",
	}
}

func (f *GeminiFactory) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Provider:    "gemini",
		Description: "Google Gemini models",
		Required:    []string{},
		Properties: map[string]PropertySchema{
			"api_key": {
				Type:        "string",
				Description: "Google API key (for Gemini API)",
			},
			"use_vertex": {
				Type:        "boolean",
				Description: "Use Vertex AI instead of Gemini API",
				Default:     false,
			},
		},
	}
}

type CohereFactory struct{}

func (f *CohereFactory) CreateClient(config map[string]interface{}) (evaluation.Model, error) {
	cohereConfig := cohere.Config{}

	if apiKey, ok := config["api_key"].(string); ok {
		cohereConfig.APIKey = apiKey
	}
	if model, ok := config["model"].(string); ok {
		cohereConfig.Model = model
	}

	return cohere.NewClient(cohereConfig)
}

func (f *CohereFactory) GetDefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"model": "command",
	}
}

func (f *CohereFactory) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Provider:    "cohere",
		Description: "Cohere language models",
		Required:    []string{"api_key"},
		Properties: map[string]PropertySchema{
			"api_key": {
				Type:        "string",
				Description: "Cohere API key",
			},
		},
	}
}

type VLLMFactory struct{}

func (f *VLLMFactory) CreateClient(config map[string]interface{}) (evaluation.Model, error) {
	vllmConfig := vllm.Config{}

	if baseURL, ok := config["base_url"].(string); ok {
		vllmConfig.BaseURL = baseURL
	}
	if model, ok := config["model"].(string); ok {
		vllmConfig.Model = model
	}

	return vllm.NewClient(vllmConfig)
}

func (f *VLLMFactory) GetDefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"base_url": "http://localhost:8000",
	}
}

func (f *VLLMFactory) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Provider:    "vllm",
		Description: "vLLM inference server",
		Required:    []string{},
		Properties: map[string]PropertySchema{
			"base_url": {
				Type:        "string",
				Description: "vLLM server URL",
				Default:     "http://localhost:8000",
			},
		},
	}
}

type LocalAIFactory struct{}

func (f *LocalAIFactory) CreateClient(config map[string]interface{}) (evaluation.Model, error) {
	localAIConfig := localai.Config{}

	if baseURL, ok := config["base_url"].(string); ok {
		localAIConfig.BaseURL = baseURL
	}
	if model, ok := config["model"].(string); ok {
		localAIConfig.Model = model
	}

	return localai.NewClient(localAIConfig)
}

func (f *LocalAIFactory) GetDefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"base_url": "http://localhost:8080",
	}
}

func (f *LocalAIFactory) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Provider:    "localai",
		Description: "LocalAI inference server",
		Required:    []string{"model"},
		Properties: map[string]PropertySchema{
			"model": {
				Type:        "string",
				Description: "Model name",
			},
		},
	}
}

type LMStudioFactory struct{}

func (f *LMStudioFactory) CreateClient(config map[string]interface{}) (evaluation.Model, error) {
	lmstudioConfig := lmstudio.Config{}

	if baseURL, ok := config["base_url"].(string); ok {
		lmstudioConfig.BaseURL = baseURL
	}
	if model, ok := config["model"].(string); ok {
		lmstudioConfig.Model = model
	}

	return lmstudio.NewClient(lmstudioConfig)
}

func (f *LMStudioFactory) GetDefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"base_url": "http://localhost:1234",
	}
}

func (f *LMStudioFactory) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Provider:    "lmstudio",
		Description: "LM Studio inference server",
		Required:    []string{},
		Properties: map[string]PropertySchema{
			"base_url": {
				Type:        "string",
				Description: "LM Studio server URL",
				Default:     "http://localhost:1234",
			},
		},
	}
}

type TextGenWebUIFactory struct{}

func (f *TextGenWebUIFactory) CreateClient(config map[string]interface{}) (evaluation.Model, error) {
	textgenConfig := textgenwebui.Config{}

	if baseURL, ok := config["base_url"].(string); ok {
		textgenConfig.BaseURL = baseURL
	}
	if model, ok := config["model"].(string); ok {
		textgenConfig.Model = model
	}

	return textgenwebui.NewClient(textgenConfig)
}

func (f *TextGenWebUIFactory) GetDefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"base_url": "http://localhost:5000",
	}
}

func (f *TextGenWebUIFactory) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Provider:    "textgenwebui",
		Description: "text-generation-webui inference server",
		Required:    []string{},
		Properties: map[string]PropertySchema{
			"base_url": {
				Type:        "string",
				Description: "text-generation-webui server URL",
				Default:     "http://localhost:5000",
			},
		},
	}
}

type HuggingFaceFactory struct{}

func (f *HuggingFaceFactory) CreateClient(config map[string]interface{}) (evaluation.Model, error) {
	hfConfig := huggingface.Config{}

	if apiKey, ok := config["api_key"].(string); ok {
		hfConfig.APIKey = apiKey
	}
	if model, ok := config["model"].(string); ok {
		hfConfig.Model = model
	}

	return huggingface.NewClient(hfConfig)
}

func (f *HuggingFaceFactory) GetDefaultConfig() map[string]interface{} {
	return map[string]interface{}{
		"model": "microsoft/DialoGPT-large",
	}
}

func (f *HuggingFaceFactory) GetConfigSchema() ConfigSchema {
	return ConfigSchema{
		Provider:    "huggingface",
		Description: "HuggingFace Inference API",
		Required:    []string{"api_key"},
		Properties: map[string]PropertySchema{
			"api_key": {
				Type:        "string",
				Description: "HuggingFace API key",
			},
		},
	}
}
