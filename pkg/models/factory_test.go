package models

import (
	"testing"
)

func TestModelFactory_GetSupportedProviders(t *testing.T) {
	factory := NewModelFactory()
	providers := factory.GetSupportedProviders()

	expectedProviders := []string{
		"openai",
		"anthropic",
		"gemini",
		"cohere",
		"ollama",
		"vllm",
		"localai",
		"lmstudio",
		"textgenwebui",
		"huggingface",
		"bedrock",
	}

	if len(providers) != len(expectedProviders) {
		t.Errorf("Expected %d providers, got %d", len(expectedProviders), len(providers))
	}

	providerMap := make(map[string]bool)
	for _, provider := range providers {
		providerMap[provider] = true
	}

	for _, expected := range expectedProviders {
		if !providerMap[expected] {
			t.Errorf("Expected provider '%s' not found in supported providers", expected)
		}
	}
}

func TestModelFactory_GetProviderSchema(t *testing.T) {
	factory := NewModelFactory()

	tests := []struct {
		provider string
		wantErr  bool
	}{
		{"openai", false},
		{"gemini", false},
		{"cohere", false},
		{"ollama", false},
		{"vllm", false},
		{"localai", false},
		{"lmstudio", false},
		{"textgenwebui", false},
		{"huggingface", false},
		{"bedrock", false},
		{"unsupported", true},
	}

	for _, tt := range tests {
		t.Run(tt.provider, func(t *testing.T) {
			schema, err := factory.GetProviderSchema(tt.provider)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetProviderSchema() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && schema == nil {
				t.Errorf("GetProviderSchema() returned nil schema for valid provider")
			}
			if !tt.wantErr && schema.Provider != tt.provider {
				t.Errorf("GetProviderSchema() provider = %v, want %v", schema.Provider, tt.provider)
			}
		})
	}
}

func TestModelFactory_GetProviderDefaults(t *testing.T) {
	factory := NewModelFactory()

	tests := []struct {
		provider string
		wantErr  bool
	}{
		{"openai", false},
		{"gemini", false},
		{"cohere", false},
		{"ollama", false},
		{"vllm", false},
		{"localai", false},
		{"lmstudio", false},
		{"textgenwebui", false},
		{"huggingface", false},
		{"bedrock", false},
		{"unsupported", true},
	}

	for _, tt := range tests {
		t.Run(tt.provider, func(t *testing.T) {
			defaults, err := factory.GetProviderDefaults(tt.provider)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetProviderDefaults() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && defaults == nil {
				t.Errorf("GetProviderDefaults() returned nil defaults for valid provider")
			}
		})
	}
}

func TestOpenAIFactory_CreateClient(t *testing.T) {
	factory := &OpenAIFactory{}

	tests := []struct {
		name    string
		config  map[string]interface{}
		wantErr bool
	}{
		{
			name: "valid config",
			config: map[string]interface{}{
				"api_key": "test-key",
				"model":   "gpt-3.5-turbo",
			},
			wantErr: false,
		},
		{
			name: "missing api_key",
			config: map[string]interface{}{
				"model": "gpt-3.5-turbo",
			},
			wantErr: true,
		},
		{
			name: "missing model",
			config: map[string]interface{}{
				"api_key": "test-key",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := factory.CreateClient(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateClient() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && client == nil {
				t.Errorf("CreateClient() returned nil client for valid config")
			}
		})
	}
}

func TestOllamaFactory_CreateClient(t *testing.T) {
	factory := &OllamaFactory{}

	config := map[string]interface{}{
		"base_url":    "http://localhost:11434",
		"model":       "llama2",
		"temperature": 0.7,
	}

	client, err := factory.CreateClient(config)
	if err != nil {
		t.Errorf("CreateClient() error = %v", err)
		return
	}
	if client == nil {
		t.Errorf("CreateClient() returned nil client")
	}
}

func TestConfigSchemaValidation(t *testing.T) {
	factory := NewModelFactory()

	// Test that all providers return valid schemas
	for _, provider := range factory.GetSupportedProviders() {
		t.Run(provider, func(t *testing.T) {
			schema, err := factory.GetProviderSchema(provider)
			if err != nil {
				t.Errorf("GetProviderSchema() error = %v", err)
				return
			}

			// Validate schema structure
			if schema.Provider == "" {
				t.Errorf("Schema missing provider name")
			}
			if schema.Description == "" {
				t.Errorf("Schema missing description")
			}
			if schema.Properties == nil {
				t.Errorf("Schema missing properties")
			}

			// Validate that required fields are defined in properties
			for _, req := range schema.Required {
				if _, exists := schema.Properties[req]; !exists {
					t.Errorf("Required field '%s' not defined in properties", req)
				}
			}
		})
	}
}

func TestProviderAliases(t *testing.T) {
	factory := NewModelFactory()

	// Test that vertex alias works for gemini
	vertexSchema, err := factory.GetProviderSchema("vertex")
	if err != nil {
		t.Errorf("Vertex alias not working: %v", err)
	}

	geminiSchema, err := factory.GetProviderSchema("gemini")
	if err != nil {
		t.Errorf("Gemini provider not found: %v", err)
	}

	if vertexSchema.Provider != geminiSchema.Provider {
		t.Errorf("Vertex alias should return same provider as gemini")
	}

	// Test text-generation-webui alias
	_, err = factory.GetProviderSchema("text-generation-webui")
	if err != nil {
		t.Errorf("text-generation-webui alias not working: %v", err)
	}
}

func TestFactoryDefaults(t *testing.T) {
	factory := NewModelFactory()

	// Test that defaults contain reasonable values
	providers := []string{"openai", "ollama"}

	for _, provider := range providers {
		t.Run(provider, func(t *testing.T) {
			defaults, err := factory.GetProviderDefaults(provider)
			if err != nil {
				t.Errorf("GetProviderDefaults() error = %v", err)
				return
			}

			// Check that defaults are not empty
			if len(defaults) == 0 {
				t.Errorf("Defaults should not be empty for provider %s", provider)
			}

			// Provider-specific checks
			switch provider {
			case "openai":
				if baseURL, ok := defaults["base_url"].(string); !ok || baseURL == "" {
					t.Errorf("OpenAI defaults should include base_url")
				}
				if model, ok := defaults["model"].(string); !ok || model == "" {
					t.Errorf("OpenAI defaults should include model")
				}
			case "ollama":
				if baseURL, ok := defaults["base_url"].(string); !ok || baseURL == "" {
					t.Errorf("Ollama defaults should include base_url")
				}
			}
		})
	}
}
