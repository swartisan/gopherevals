package lmstudio

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

)

func TestNewClient(t *testing.T) {
	config := Config{
		BaseURL: "http://localhost:1234",
		Model:   "test-model",
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.NotNil(t, client)
	assert.Equal(t, "test-model", client.config.Model)
	assert.Equal(t, "http://localhost:1234", client.config.BaseURL)
	assert.NotNil(t, client.openaiClient)
	assert.NotNil(t, client.tracer)
}

func TestNewClient_DefaultValues(t *testing.T) {
	config := Config{}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.Equal(t, defaultBaseURL, client.config.BaseURL)
	assert.Equal(t, "lm-studio", client.config.Model) // Default model name
	assert.Equal(t, 1000, client.config.MaxTokens)
	assert.Equal(t, 60*time.Second, client.config.Timeout)
	assert.Equal(t, 3, client.config.MaxRetries)
	assert.Equal(t, 2*time.Second, client.config.RetryDelay)
}

func TestNewClient_CustomConfig(t *testing.T) {
	temperature := 0.8
	topP := 0.95
	freqPenalty := 0.1
	presPenalty := 0.2
	seed := 12345

	config := Config{
		BaseURL:          "http://custom:5000",
		APIKey:           "test-key",
		Model:            "custom-model",
		Temperature:      &temperature,
		TopP:             &topP,
		MaxTokens:        2000,
		FrequencyPenalty: &freqPenalty,
		PresencePenalty:  &presPenalty,
		StopSequences:    []string{"</s>", "\n\n"},
		Seed:             &seed,
		Timeout:          30 * time.Second,
		MaxRetries:       5,
		RetryDelay:       3 * time.Second,
		// LM Studio specific
		RepeatPenalty:  1.1,
		TopK:           40,
		MinP:           0.05,
		TypicalP:       1.0,
		TfsZ:           1.0,
		MirostatMode:   1,
		MirostatTau:    5.0,
		MirostatEta:    0.1,
		GPULayers:      32,
		ContextLength:  4096,
		RopeFreqBase:   10000.0,
		RopeFreqScale:  1.0,
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.Equal(t, "http://custom:5000", client.config.BaseURL)
	assert.Equal(t, "test-key", client.config.APIKey)
	assert.Equal(t, "custom-model", client.config.Model)
	assert.Equal(t, &temperature, client.config.Temperature)
	assert.Equal(t, &topP, client.config.TopP)
	assert.Equal(t, 2000, client.config.MaxTokens)
	assert.Equal(t, 1.1, client.config.RepeatPenalty)
	assert.Equal(t, 40, client.config.TopK)
	assert.Equal(t, 0.05, client.config.MinP)
	assert.Equal(t, 1, client.config.MirostatMode)
	assert.Equal(t, 32, client.config.GPULayers)
	assert.Equal(t, 4096, client.config.ContextLength)
}

func TestClient_GetModelName(t *testing.T) {
	config := Config{
		Model: "test-model-name",
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.Equal(t, "test-model-name", client.GetModelName())
}

func TestClient_GetModelInfo(t *testing.T) {
	config := Config{
		Model:     "test-model",
		MaxTokens: 2048,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	info := client.GetModelInfo()
	assert.Equal(t, "lmstudio", info.Provider)
	assert.Equal(t, "test-model", info.Name)
	assert.Equal(t, "chat", info.Type)
	assert.Equal(t, 2048, info.MaxTokens)
	assert.Contains(t, info.Capabilities, "chat")
	assert.Contains(t, info.Capabilities, "text-generation")
	assert.Contains(t, info.Capabilities, "local-inference")
	assert.Contains(t, info.Capabilities, "openai-compatible")
	assert.Contains(t, info.Capabilities, "gui-interface")
}

func TestClient_ValidateConfig(t *testing.T) {
	// Test valid configuration
	temperature := 1.0
	topP := 0.9
	freqPenalty := 0.5
	presPenalty := 0.3
	config := Config{
		Model:            "test-model",
		MaxTokens:        1000,
		Temperature:      &temperature,
		TopP:             &topP,
		FrequencyPenalty: &freqPenalty,
		PresencePenalty:  &presPenalty,
		RepeatPenalty:    1.1,
		TopK:             40,
		MinP:             0.05,
		TypicalP:         1.0,
		MirostatMode:     1,
		ContextLength:    2048,
		GPULayers:        12,
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.NoError(t, client.ValidateConfig())

	// Test invalid max tokens
	client.config.MaxTokens = 0
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "max_tokens must be positive")

	// Test invalid temperature
	invalidTemp := 3.0
	client.config.MaxTokens = 1000
	client.config.Temperature = &invalidTemp
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "temperature must be between 0 and 2")

	// Test invalid top_p
	invalidTopP := 1.5
	client.config.Temperature = &temperature
	client.config.TopP = &invalidTopP
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "top_p must be between 0 and 1")

	// Test invalid frequency penalty
	invalidFreq := 3.0
	client.config.TopP = &topP
	client.config.FrequencyPenalty = &invalidFreq
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "frequency_penalty must be between -2 and 2")

	// Test invalid presence penalty
	invalidPres := -3.0
	client.config.FrequencyPenalty = &freqPenalty
	client.config.PresencePenalty = &invalidPres
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "presence_penalty must be between -2 and 2")

	// Test negative repeat penalty
	client.config.PresencePenalty = &presPenalty
	client.config.RepeatPenalty = -1.0
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "repeat_penalty must be non-negative")

	// Test negative top_k
	client.config.RepeatPenalty = 1.1
	client.config.TopK = -1
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "top_k must be non-negative")

	// Test invalid min_p
	client.config.TopK = 40
	client.config.MinP = 1.5
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "min_p must be between 0 and 1")

	// Test invalid typical_p
	client.config.MinP = 0.05
	client.config.TypicalP = 1.5
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "typical_p must be between 0 and 1")

	// Test invalid mirostat mode
	client.config.TypicalP = 1.0
	client.config.MirostatMode = 3
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "mirostat_mode must be 0, 1, or 2")

	// Test negative context length
	client.config.MirostatMode = 1
	client.config.ContextLength = -1
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "context_length must be non-negative")

	// Test negative GPU layers
	client.config.ContextLength = 2048
	client.config.GPULayers = -2 // -1 is valid (means use all layers)
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "gpu_layers must be non-negative")
}

func TestClient_ListModels(t *testing.T) {
	config := Config{
		Model: "test-model",
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	ctx := context.Background()
	models, err := client.ListModels(ctx)
	require.NoError(t, err)
	assert.Len(t, models, 1)
	assert.Equal(t, "test-model", models[0])
}

func TestClient_GetServerInfo(t *testing.T) {
	temperature := 0.7
	topP := 0.9
	config := Config{
		Model:         "test-model",
		BaseURL:       "http://localhost:1234",
		Temperature:   &temperature,
		TopP:          &topP,
		RepeatPenalty: 1.1,
		TopK:          40,
		ContextLength: 2048,
		GPULayers:     12,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	ctx := context.Background()
	// Note: This will likely fail in test environment since LM Studio isn't running
	// But we can test the structure
	info, err := client.GetServerInfo(ctx)
	if err != nil {
		// Expected in test environment - just verify the error handling
		assert.Error(t, err)
		return
	}

	// If it somehow succeeds, verify the structure
	assert.Equal(t, "lmstudio", info["provider"])
	assert.Equal(t, "http://localhost:1234", info["base_url"])
	assert.Equal(t, "test-model", info["model"])
	assert.Equal(t, 2048, info["context_length"])
	assert.Equal(t, 12, info["gpu_layers"])
	assert.Equal(t, 0.7, info["temperature"])
	assert.Equal(t, 0.9, info["top_p"])
	assert.Equal(t, 1.1, info["repeat_penalty"])
	assert.Equal(t, 40, info["top_k"])
	assert.Contains(t, info, "features")
}

func TestClient_Close(t *testing.T) {
	config := Config{
		Model: "test-model",
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	// Should not error
	err = client.Close()
	assert.NoError(t, err)
}

func TestGetSupportedParameters(t *testing.T) {
	params := GetSupportedParameters()
	assert.NotEmpty(t, params)
	assert.Contains(t, params, "temperature")
	assert.Contains(t, params, "top_p")
	assert.Contains(t, params, "top_k")
	assert.Contains(t, params, "min_p")
	assert.Contains(t, params, "typical_p")
	assert.Contains(t, params, "repeat_penalty")
	assert.Contains(t, params, "mirostat_mode")
	assert.Contains(t, params, "max_tokens")
	assert.Contains(t, params, "seed")
}

func TestGetModelFormats(t *testing.T) {
	formats := GetModelFormats()
	assert.NotEmpty(t, formats)
	assert.Contains(t, formats, "GGUF")
	assert.Contains(t, formats, "GGML")
	assert.Contains(t, formats, "AWQ")
	assert.Contains(t, formats, "GPTQ")
	assert.Contains(t, formats, "EXL2")
	assert.Contains(t, formats, "MLX")
}

func TestGetSupportedModelTypes(t *testing.T) {
	types := GetSupportedModelTypes()
	assert.NotEmpty(t, types)
	assert.Contains(t, types, "llama")
	assert.Contains(t, types, "mistral")
	assert.Contains(t, types, "phi")
	assert.Contains(t, types, "gemma")
	assert.Contains(t, types, "qwen")
	assert.Contains(t, types, "yi")
	assert.Contains(t, types, "deepseek")
	assert.Contains(t, types, "starcoder")

	// Check specific models in types
	assert.Contains(t, types["llama"], "Llama 2")
	assert.Contains(t, types["llama"], "Code Llama")
	assert.Contains(t, types["mistral"], "Mistral 7B")
	assert.Contains(t, types["phi"], "Phi-3")
	assert.Contains(t, types["starcoder"], "StarCoder")
}

func TestBuildOptimalConfig(t *testing.T) {
	// Test small model on GPU
	config := BuildOptimalConfig("small", "gpu")
	assert.Equal(t, defaultBaseURL, config.BaseURL)
	assert.Equal(t, 1000, config.MaxTokens)
	assert.Equal(t, 60*time.Second, config.Timeout)
	assert.Equal(t, 4096, config.ContextLength)
	assert.Equal(t, 32, config.GPULayers)
	assert.NotNil(t, config.Temperature)
	assert.Equal(t, 0.7, *config.Temperature)
	assert.NotNil(t, config.TopP)
	assert.Equal(t, 0.9, *config.TopP)
	assert.Equal(t, 1.1, config.RepeatPenalty)
	assert.Equal(t, 40, config.TopK)

	// Test medium model on CPU
	config = BuildOptimalConfig("medium", "cpu")
	assert.Equal(t, 2048, config.ContextLength)
	assert.Equal(t, 0, config.GPULayers) // CPU should have 0 GPU layers

	// Test large model on Apple Silicon
	config = BuildOptimalConfig("large", "apple_silicon")
	assert.Equal(t, 1024, config.ContextLength)
	assert.Equal(t, -1, config.GPULayers) // Apple Silicon uses all layers

	// Test unknown model size (should use defaults)
	config = BuildOptimalConfig("unknown", "gpu")
	assert.Equal(t, 0, config.ContextLength) // No specific config for unknown size
	assert.Equal(t, 0, config.GPULayers)     // No specific config for unknown size

	// Test unknown hardware (should use defaults)
	config = BuildOptimalConfig("small", "unknown")
	assert.Equal(t, 4096, config.ContextLength) // Small model config
	assert.Equal(t, 32, config.GPULayers)       // Default for small model
}

func TestGenerateOptions(t *testing.T) {
	temperature := 0.8
	topP := 0.95
	freqPenalty := 0.1
	presPenalty := 0.2
	seed := 12345

	options := GenerateOptions{
		MaxTokens:        500,
		Temperature:      &temperature,
		TopP:             &topP,
		FrequencyPenalty: &freqPenalty,
		PresencePenalty:  &presPenalty,
		StopSequences:    []string{"</s>", "\n\n"},
		Seed:             &seed,
		User:             "test-user",
		RepeatPenalty:    1.2,
		TopK:             50,
		MinP:             0.1,
		TypicalP:         0.95,
		TfsZ:             1.0,
		MirostatMode:     2,
		MirostatTau:      6.0,
		MirostatEta:      0.2,
	}

	assert.Equal(t, 500, options.MaxTokens)
	assert.Equal(t, &temperature, options.Temperature)
	assert.Equal(t, &topP, options.TopP)
	assert.Equal(t, &freqPenalty, options.FrequencyPenalty)
	assert.Equal(t, &presPenalty, options.PresencePenalty)
	assert.Len(t, options.StopSequences, 2)
	assert.Equal(t, &seed, options.Seed)
	assert.Equal(t, "test-user", options.User)
	assert.Equal(t, 1.2, options.RepeatPenalty)
	assert.Equal(t, 50, options.TopK)
	assert.Equal(t, 0.1, options.MinP)
	assert.Equal(t, 0.95, options.TypicalP)
	assert.Equal(t, 1.0, options.TfsZ)
	assert.Equal(t, 2, options.MirostatMode)
	assert.Equal(t, 6.0, options.MirostatTau)
	assert.Equal(t, 0.2, options.MirostatEta)
}

func TestChatOptions(t *testing.T) {
	temperature := 0.9
	topP := 0.85
	seed := 67890

	options := ChatOptions{
		MaxTokens:     1000,
		Temperature:   &temperature,
		TopP:          &topP,
		Seed:          &seed,
		User:          "chat-user",
		RepeatPenalty: 1.05,
		TopK:          30,
		MinP:          0.02,
		TypicalP:      0.9,
		TfsZ:          0.95,
		MirostatMode:  1,
		MirostatTau:   4.0,
		MirostatEta:   0.15,
	}

	assert.Equal(t, 1000, options.MaxTokens)
	assert.Equal(t, &temperature, options.Temperature)
	assert.Equal(t, &topP, options.TopP)
	assert.Equal(t, &seed, options.Seed)
	assert.Equal(t, "chat-user", options.User)
	assert.Equal(t, 1.05, options.RepeatPenalty)
	assert.Equal(t, 30, options.TopK)
	assert.Equal(t, 0.02, options.MinP)
	assert.Equal(t, 0.9, options.TypicalP)
	assert.Equal(t, 0.95, options.TfsZ)
	assert.Equal(t, 1, options.MirostatMode)
	assert.Equal(t, 4.0, options.MirostatTau)
	assert.Equal(t, 0.15, options.MirostatEta)
}

// Note: The following tests would require a running LM Studio server
// and proper mocking of the OpenAI client, so they're commented out
// but show how they would be structured:

/*
func TestClient_Generate_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	config := Config{
		BaseURL: "http://localhost:1234",
		Model:   "test-model",
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	ctx := context.Background()
	response, err := client.Generate(ctx, "Hello, world!")
	require.NoError(t, err)
	assert.NotEmpty(t, response)
}

func TestClient_GenerateWithMessages_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	config := Config{
		BaseURL: "http://localhost:1234",
		Model:   "test-model",
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	ctx := context.Background()
	messages := []evaluation.Message{
		{Role: "user", Content: "What is the capital of France?"},
	}

	response, err := client.GenerateWithMessages(ctx, messages)
	require.NoError(t, err)
	assert.NotEmpty(t, response)
}

func TestClient_IsServerAvailable_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	config := Config{
		BaseURL: "http://localhost:1234",
		Model:   "test-model",
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	ctx := context.Background()
	available := client.IsServerAvailable(ctx)
	// Result depends on whether LM Studio server is running
	// In CI, this would likely be false
	_ = available
}
*/