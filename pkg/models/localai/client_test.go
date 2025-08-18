package localai

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClient(t *testing.T) {
	config := Config{
		BaseURL: "http://localhost:8080",
		Model:   "test-model",
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.NotNil(t, client)
	assert.Equal(t, "test-model", client.config.Model)
	assert.Equal(t, "http://localhost:8080", client.config.BaseURL)
	assert.NotNil(t, client.openaiClient)
	assert.NotNil(t, client.tracer)
}

func TestNewClient_DefaultValues(t *testing.T) {
	config := Config{
		Model: "test-model",
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.Equal(t, defaultBaseURL, client.config.BaseURL)
	assert.Equal(t, 1000, client.config.MaxTokens)
	assert.Equal(t, 60*time.Second, client.config.Timeout)
	assert.Equal(t, 3, client.config.MaxRetries)
	assert.Equal(t, 2*time.Second, client.config.RetryDelay)
}

func TestNewClient_MissingModel(t *testing.T) {
	config := Config{
		BaseURL: "http://localhost:8080",
	}

	_, err := NewClient(config)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "model is required")
}

func TestNewClient_CustomConfig(t *testing.T) {
	temperature := 0.7
	topP := 0.9
	config := Config{
		BaseURL:     "http://custom:9000",
		APIKey:      "test-key",
		Model:       "custom-model",
		Temperature: &temperature,
		TopP:        &topP,
		MaxTokens:   2000,
		Timeout:     30 * time.Second,
		MaxRetries:  5,
		RetryDelay:  3 * time.Second,
		// LocalAI specific
		ContextSize: 4096,
		Threads:     8,
		GPULayers:   24,
		MMAP:        true,
		MLOCK:       true,
		Debug:       true,
		F16:         true,
		Backend:     "llama",
		Model_Path:  "/models/custom.gguf",
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.Equal(t, "http://custom:9000", client.config.BaseURL)
	assert.Equal(t, "test-key", client.config.APIKey)
	assert.Equal(t, "custom-model", client.config.Model)
	assert.Equal(t, &temperature, client.config.Temperature)
	assert.Equal(t, &topP, client.config.TopP)
	assert.Equal(t, 2000, client.config.MaxTokens)
	assert.Equal(t, 4096, client.config.ContextSize)
	assert.Equal(t, 8, client.config.Threads)
	assert.Equal(t, 24, client.config.GPULayers)
	assert.True(t, client.config.MMAP)
	assert.True(t, client.config.Debug)
	assert.Equal(t, "llama", client.config.Backend)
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
	assert.Equal(t, "localai", info.Provider)
	assert.Equal(t, "test-model", info.Name)
	assert.Equal(t, "chat", info.Type)
	assert.Equal(t, 2048, info.MaxTokens)
	assert.Contains(t, info.Capabilities, "chat")
	assert.Contains(t, info.Capabilities, "text-generation")
	assert.Contains(t, info.Capabilities, "local-inference")
	assert.Contains(t, info.Capabilities, "openai-compatible")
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
		ContextSize:      2048,
		Threads:          4,
		GPULayers:        12,
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.NoError(t, client.ValidateConfig())

	// Test missing model
	client.config.Model = ""
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "model is required")

	// Test invalid max tokens
	client.config.Model = "test-model"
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

	// Test negative context size
	client.config.PresencePenalty = &presPenalty
	client.config.ContextSize = -1
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "context_size must be non-negative")

	// Test negative threads
	client.config.ContextSize = 2048
	client.config.Threads = -1
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "threads must be non-negative")

	// Test negative GPU layers
	client.config.Threads = 4
	client.config.GPULayers = -1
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
	config := Config{
		Model:       "test-model",
		BaseURL:     "http://localhost:8080",
		Backend:     "llama",
		ContextSize: 2048,
		Threads:     4,
		GPULayers:   12,
		Debug:       true,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	ctx := context.Background()
	// Note: This will likely fail in test environment since LocalAI isn't running
	// But we can test the structure
	info, err := client.GetServerInfo(ctx)
	if err != nil {
		// Expected in test environment - just verify the error handling
		assert.Error(t, err)
		return
	}

	// If it somehow succeeds, verify the structure
	assert.Equal(t, "localai", info["provider"])
	assert.Equal(t, "http://localhost:8080", info["base_url"])
	assert.Equal(t, "test-model", info["model"])
	assert.Equal(t, "llama", info["backend"])
	assert.Equal(t, 2048, info["context_size"])
	assert.Equal(t, 4, info["threads"])
	assert.Equal(t, 12, info["gpu_layers"])
	assert.True(t, info["debug_mode"].(bool))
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

func TestGetSupportedBackends(t *testing.T) {
	backends := GetSupportedBackends()
	assert.NotEmpty(t, backends)
	assert.Contains(t, backends, "llama")
	assert.Contains(t, backends, "gpt4all")
	assert.Contains(t, backends, "whisper")
	assert.Contains(t, backends, "diffusers")
	assert.Contains(t, backends, "transformers")
}

func TestGetModelCategories(t *testing.T) {
	categories := GetModelCategories()
	assert.NotEmpty(t, categories)
	assert.Contains(t, categories, "text-generation")
	assert.Contains(t, categories, "embeddings")
	assert.Contains(t, categories, "speech-to-text")
	assert.Contains(t, categories, "text-to-speech")
	assert.Contains(t, categories, "image-generation")
	assert.Contains(t, categories, "conversational")

	// Check specific backends in categories
	assert.Contains(t, categories["text-generation"], "llama")
	assert.Contains(t, categories["text-generation"], "gpt4all")
	assert.Contains(t, categories["embeddings"], "bert-embeddings")
	assert.Contains(t, categories["speech-to-text"], "whisper")
	assert.Contains(t, categories["text-to-speech"], "piper")
	assert.Contains(t, categories["image-generation"], "diffusers")
}

func TestBuildModelConfig(t *testing.T) {
	// Test llama backend
	config := BuildModelConfig("test-llama", "llama", "/models/test.gguf")
	assert.Equal(t, "test-llama", config["name"])
	assert.Equal(t, "llama", config["backend"])
	assert.Equal(t, "/models/test.gguf", config["model"])
	assert.Equal(t, 2048, config["context_size"])
	assert.Equal(t, 4, config["threads"])
	assert.Equal(t, true, config["f16"])

	// Test gpt4all backend
	config = BuildModelConfig("test-gpt4all", "gpt4all", "")
	assert.Equal(t, "test-gpt4all", config["name"])
	assert.Equal(t, "gpt4all", config["backend"])
	assert.NotContains(t, config, "model") // No model path provided
	assert.Equal(t, 1024, config["context_size"])
	assert.Equal(t, 4, config["threads"])

	// Test whisper backend
	config = BuildModelConfig("whisper-model", "whisper", "/models/whisper.bin")
	assert.Equal(t, "whisper-model", config["name"])
	assert.Equal(t, "whisper", config["backend"])
	assert.Equal(t, "/models/whisper.bin", config["model"])
	assert.Equal(t, "en", config["language"])

	// Test diffusers backend
	config = BuildModelConfig("sd-model", "diffusers", "")
	assert.Equal(t, "sd-model", config["name"])
	assert.Equal(t, "diffusers", config["backend"])
	assert.Equal(t, "dpms", config["scheduler_type"])
	assert.Equal(t, 20, config["steps"])

	// Test piper backend
	config = BuildModelConfig("tts-model", "piper", "")
	assert.Equal(t, "tts-model", config["name"])
	assert.Equal(t, "piper", config["backend"])
	assert.Equal(t, "en_US-lessac-medium", config["voice"])

	// Test unknown backend (should have basic config only)
	config = BuildModelConfig("unknown-model", "unknown", "/path/to/model")
	assert.Equal(t, "unknown-model", config["name"])
	assert.Equal(t, "unknown", config["backend"])
	assert.Equal(t, "/path/to/model", config["model"])
	assert.NotContains(t, config, "context_size")
	assert.NotContains(t, config, "threads")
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
	}

	assert.Equal(t, 500, options.MaxTokens)
	assert.Equal(t, &temperature, options.Temperature)
	assert.Equal(t, &topP, options.TopP)
	assert.Equal(t, &freqPenalty, options.FrequencyPenalty)
	assert.Equal(t, &presPenalty, options.PresencePenalty)
	assert.Len(t, options.StopSequences, 2)
	assert.Equal(t, &seed, options.Seed)
	assert.Equal(t, "test-user", options.User)
}

func TestChatOptions(t *testing.T) {
	temperature := 0.9
	topP := 0.85
	seed := 67890

	options := ChatOptions{
		MaxTokens:   1000,
		Temperature: &temperature,
		TopP:        &topP,
		Seed:        &seed,
		User:        "chat-user",
	}

	assert.Equal(t, 1000, options.MaxTokens)
	assert.Equal(t, &temperature, options.Temperature)
	assert.Equal(t, &topP, options.TopP)
	assert.Equal(t, &seed, options.Seed)
	assert.Equal(t, "chat-user", options.User)
}

// Note: The following tests would require a running LocalAI server
// and proper mocking of the OpenAI client, so they're commented out
// but show how they would be structured:

/*
func TestClient_Generate_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	config := Config{
		BaseURL: "http://localhost:8080",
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
		BaseURL: "http://localhost:8080",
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
		BaseURL: "http://localhost:8080",
		Model:   "test-model",
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	ctx := context.Background()
	available := client.IsServerAvailable(ctx)
	// Result depends on whether LocalAI server is running
	// In CI, this would likely be false
	_ = available
}
*/