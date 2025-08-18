package vllm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

func TestNewClient(t *testing.T) {
	config := Config{
		BaseURL: "http://localhost:8000",
		Model:   "test-model",
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.NotNil(t, client)
	assert.Equal(t, "test-model", client.config.Model)
	assert.Equal(t, "http://localhost:8000", client.config.BaseURL)
	assert.NotNil(t, client.httpClient)
	assert.NotNil(t, client.tracer)
}

func TestNewClient_DefaultValues(t *testing.T) {
	config := Config{}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.Equal(t, defaultBaseURL, client.config.BaseURL)
	assert.Equal(t, "vllm", client.config.Model) // Default model name
	assert.Equal(t, 512, client.config.MaxTokens)
	assert.Equal(t, 0.7, client.config.Temperature)
	assert.Equal(t, 0.9, client.config.TopP)
	assert.Equal(t, 1, client.config.N)
	assert.Equal(t, 60*time.Second, client.config.Timeout)
	assert.Equal(t, 3, client.config.MaxRetries)
	assert.Equal(t, 2*time.Second, client.config.RetryDelay)
}

func TestNewClient_MissingModel(t *testing.T) {
	config := Config{
		BaseURL: "http://localhost:8000",
		Model:   "", // This should use default
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.Equal(t, "vllm", client.config.Model) // Should use default
}

func TestNewClient_CustomConfig(t *testing.T) {
	config := Config{
		BaseURL:              "http://custom:9999",
		APIKey:               "test-key",
		Model:                "custom-model",
		Temperature:          0.8,
		TopP:                 0.95,
		TopK:                 50,
		MaxTokens:            1024,
		FrequencyPenalty:     0.1,
		PresencePenalty:      0.2,
		RepetitionPenalty:    1.1,
		StopSequences:        []string{"</s>", "\n\n"},
		Seed:                 12345,
		BestOf:               3,
		UseBeamSearch:        true,
		N:                    2,
		Timeout:              30 * time.Second,
		MaxRetries:           5,
		RetryDelay:           3 * time.Second,
		TrustRemoteCode:      true,
		TensorParallelSize:   4,
		GPUMemoryUtilization: 0.85,
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.Equal(t, "http://custom:9999", client.config.BaseURL)
	assert.Equal(t, "test-key", client.config.APIKey)
	assert.Equal(t, "custom-model", client.config.Model)
	assert.Equal(t, 0.8, client.config.Temperature)
	assert.Equal(t, 0.95, client.config.TopP)
	assert.Equal(t, 50, client.config.TopK)
	assert.Equal(t, 1024, client.config.MaxTokens)
	assert.Equal(t, 1.1, client.config.RepetitionPenalty)
	assert.True(t, client.config.UseBeamSearch)
	assert.Equal(t, 4, client.config.TensorParallelSize)
	assert.Equal(t, 0.85, client.config.GPUMemoryUtilization)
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
	assert.Equal(t, "vllm", info.Provider)
	assert.Equal(t, "test-model", info.Name)
	assert.Equal(t, "chat", info.Type)
	assert.Equal(t, 2048, info.MaxTokens)
	assert.Contains(t, info.Capabilities, "chat")
	assert.Contains(t, info.Capabilities, "text-generation")
	assert.Contains(t, info.Capabilities, "batch-inference")
	assert.Contains(t, info.Capabilities, "openai-compatible")
	assert.Contains(t, info.Capabilities, "streaming")
}

func TestClient_ValidateConfig(t *testing.T) {
	// Test valid configuration
	config := Config{
		Model:                "test-model",
		MaxTokens:            1000,
		Temperature:          0.7,
		TopP:                 0.9,
		TopK:                 40,
		TensorParallelSize:   2,
		GPUMemoryUtilization: 0.8,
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
	client.config.MaxTokens = 1000
	client.config.Temperature = -1.0
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "temperature must be non-negative")

	// Test invalid top_p
	client.config.Temperature = 0.7
	client.config.TopP = 1.5
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "top_p must be between 0 and 1")

	// Test invalid top_k
	client.config.TopP = 0.9
	client.config.TopK = -1
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "top_k must be non-negative")

	// Test invalid tensor parallel size
	client.config.TopK = 40
	client.config.TensorParallelSize = 0
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "tensor_parallel_size must be positive")

	// Test invalid GPU memory utilization
	client.config.TensorParallelSize = 2
	client.config.GPUMemoryUtilization = 1.5
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "gpu_memory_utilization must be between 0 and 1")
}

func TestClient_Generate(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "/v1/completions", r.URL.Path)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		// Parse request body
		var req CompletionsRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		require.NoError(t, err)
		assert.Equal(t, "Test prompt", req.Prompt)
		assert.Equal(t, "test-model", req.Model)

		// Return mock response
		response := CompletionsResponse{
			ID:      "cmpl-test",
			Object:  "text_completion",
			Created: time.Now().Unix(),
			Model:   "test-model",
			Choices: []Choice{
				{
					Index:        0,
					Text:         "This is a test response",
					FinishReason: "stop",
				},
			},
			Usage: Usage{
				PromptTokens:     5,
				CompletionTokens: 6,
				TotalTokens:      11,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		err = json.NewEncoder(w).Encode(response)
		require.NoError(t, err)
	}))
	defer server.Close()

	config := Config{
		BaseURL: server.URL,
		Model:   "test-model",
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	ctx := context.Background()
	response, err := client.Generate(ctx, "Test prompt")
	require.NoError(t, err)
	assert.Equal(t, "This is a test response", response)
}

func TestClient_Generate_ErrorResponse(t *testing.T) {
	// Create a test server that returns an error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		errorResp := ErrorResponse{
			Error: Error{
				Message: "Invalid request",
				Type:    "invalid_request_error",
			},
		}
		json.NewEncoder(w).Encode(errorResp)
	}))
	defer server.Close()

	config := Config{
		BaseURL: server.URL,
		Model:   "test-model",
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	ctx := context.Background()
	_, err = client.Generate(ctx, "Test prompt")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Invalid request")
}

func TestClient_GenerateWithMessages(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "/v1/chat/completions", r.URL.Path)

		// Parse request body
		var req ChatCompletionsRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		require.NoError(t, err)
		assert.Len(t, req.Messages, 1)
		assert.Equal(t, "user", req.Messages[0].Role)
		assert.Equal(t, "Hello", req.Messages[0].Content)

		// Return mock response
		response := ChatCompletionsResponse{
			ID:      "chatcmpl-test",
			Object:  "chat.completion",
			Created: time.Now().Unix(),
			Model:   "test-model",
			Choices: []ChatChoice{
				{
					Index: 0,
					Message: Message{
						Role:    "assistant",
						Content: "Hi there! How can I help you today?",
					},
					FinishReason: "stop",
				},
			},
			Usage: Usage{
				PromptTokens:     10,
				CompletionTokens: 12,
				TotalTokens:      22,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		err = json.NewEncoder(w).Encode(response)
		require.NoError(t, err)
	}))
	defer server.Close()

	config := Config{
		BaseURL: server.URL,
		Model:   "test-model",
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	ctx := context.Background()
	messages := []evaluation.Message{
		{Role: "user", Content: "Hello"},
	}

	response, err := client.GenerateWithMessages(ctx, messages)
	require.NoError(t, err)
	assert.Equal(t, "Hi there! How can I help you today?", response)
}

func TestClient_ListModels(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "/v1/models", r.URL.Path)

		// Return mock response
		response := ModelsResponse{
			Object: "list",
			Data: []Model{
				{
					ID:      "model-1",
					Object:  "model",
					OwnedBy: "vllm",
				},
				{
					ID:      "model-2",
					Object:  "model",
					OwnedBy: "vllm",
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		err := json.NewEncoder(w).Encode(response)
		require.NoError(t, err)
	}))
	defer server.Close()

	config := Config{
		BaseURL: server.URL,
		Model:   "test-model",
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	ctx := context.Background()
	models, err := client.ListModels(ctx)
	require.NoError(t, err)
	assert.Len(t, models.Data, 2)
	assert.Equal(t, "model-1", models.Data[0].ID)
	assert.Equal(t, "model-2", models.Data[1].ID)
}

func TestClient_buildCompletionsRequest(t *testing.T) {
	config := Config{
		Model:             "test-model",
		MaxTokens:         512,
		Temperature:       0.7,
		TopP:              0.9,
		TopK:              40,
		FrequencyPenalty:  0.1,
		PresencePenalty:   0.2,
		RepetitionPenalty: 1.1,
		Seed:              12345,
		StopSequences:     []string{"</s>"},
		N:                 1,
		BestOf:            2,
		UseBeamSearch:     true,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	req := client.buildCompletionsRequest("Test prompt")
	assert.Equal(t, "test-model", req.Model)
	assert.Equal(t, "Test prompt", req.Prompt)
	assert.Equal(t, 512, req.MaxTokens)
	assert.Equal(t, 0.7, req.Temperature)
	assert.Equal(t, 0.9, req.TopP)
	assert.Equal(t, 40, req.TopK)
	assert.Equal(t, 0.1, req.FrequencyPenalty)
	assert.Equal(t, 0.2, req.PresencePenalty)
	assert.Equal(t, 1.1, req.RepetitionPenalty)
	assert.Equal(t, 12345, req.Seed)
	assert.Equal(t, 1, req.N)
	assert.Equal(t, 2, req.BestOf)
	assert.True(t, req.UseBeamSearch)
	assert.Len(t, req.Stop, 1)
	assert.Equal(t, "</s>", req.Stop[0])
}

func TestClient_buildChatRequest(t *testing.T) {
	config := Config{
		Model:       "test-model",
		MaxTokens:   256,
		Temperature: 0.8,
		TopP:        0.95,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	messages := []Message{
		{Role: "system", Content: "You are a helpful assistant."},
		{Role: "user", Content: "Hello"},
		{Role: "assistant", Content: "Hi there!"},
		{Role: "user", Content: "How are you?"},
	}

	req := client.buildChatRequest(messages)
	assert.Equal(t, "test-model", req.Model)
	assert.Equal(t, 256, req.MaxTokens)
	assert.Equal(t, 0.8, req.Temperature)
	assert.Equal(t, 0.95, req.TopP)

	// Check messages conversion
	assert.Len(t, req.Messages, 4)
	assert.Equal(t, "system", req.Messages[0].Role)
	assert.Equal(t, "You are a helpful assistant.", req.Messages[0].Content)
	assert.Equal(t, "user", req.Messages[1].Role)
	assert.Equal(t, "Hello", req.Messages[1].Content)
	assert.Equal(t, "assistant", req.Messages[2].Role)
	assert.Equal(t, "Hi there!", req.Messages[2].Content)
	assert.Equal(t, "user", req.Messages[3].Role)
	assert.Equal(t, "How are you?", req.Messages[3].Content)
}

func TestError_Error(t *testing.T) {
	err := Error{
		Message: "Test error message",
		Type:    "test_error",
	}

	assert.Equal(t, "vllm: Test error message", err.Error())
}

func TestCompletionsRequest(t *testing.T) {
	req := CompletionsRequest{
		Model:             "test-model",
		Prompt:            "Test prompt",
		MaxTokens:         512,
		Temperature:       0.7,
		TopP:              0.9,
		TopK:              40,
		N:                 1,
		Stop:              []string{"</s>"},
		FrequencyPenalty:  0.1,
		PresencePenalty:   0.2,
		Seed:              12345,
		BestOf:            2,
		UseBeamSearch:     true,
		RepetitionPenalty: 1.1,
		IgnoreEos:         false,
		User:              "test-user",
	}

	assert.Equal(t, "test-model", req.Model)
	assert.Equal(t, "Test prompt", req.Prompt)
	assert.Equal(t, 512, req.MaxTokens)
	assert.Equal(t, 0.7, req.Temperature)
	assert.Equal(t, 0.9, req.TopP)
	assert.Equal(t, 40, req.TopK)
	assert.Equal(t, 1, req.N)
	assert.Len(t, req.Stop, 1)
	assert.Equal(t, 0.1, req.FrequencyPenalty)
	assert.Equal(t, 1.1, req.RepetitionPenalty)
	assert.True(t, req.UseBeamSearch)
	assert.Equal(t, "test-user", req.User)
}

func TestChatCompletionsRequest(t *testing.T) {
	messages := []Message{
		{Role: "user", Content: "Hello"},
	}

	req := ChatCompletionsRequest{
		Model:             "test-model",
		Messages:          messages,
		MaxTokens:         256,
		Temperature:       0.8,
		TopP:              0.95,
		N:                 1,
		Stop:              []string{"\n"},
		FrequencyPenalty:  0.0,
		PresencePenalty:   0.0,
		Seed:              67890,
		User:              "chat-user",
		RepetitionPenalty: 1.0,
		BestOf:            1,
		UseBeamSearch:     false,
		IgnoreEos:         true,
	}

	assert.Equal(t, "test-model", req.Model)
	assert.Len(t, req.Messages, 1)
	assert.Equal(t, "user", req.Messages[0].Role)
	assert.Equal(t, "Hello", req.Messages[0].Content)
	assert.Equal(t, 256, req.MaxTokens)
	assert.Equal(t, 0.8, req.Temperature)
	assert.Equal(t, 0.95, req.TopP)
	assert.Equal(t, 67890, req.Seed)
	assert.Equal(t, "chat-user", req.User)
	assert.True(t, req.IgnoreEos)
}

func TestMessage(t *testing.T) {
	msg := Message{
		Role:    "assistant",
		Content: "Hello, how can I help you?",
	}

	assert.Equal(t, "assistant", msg.Role)
	assert.Equal(t, "Hello, how can I help you?", msg.Content)
}

func TestUsage(t *testing.T) {
	usage := Usage{
		PromptTokens:     100,
		CompletionTokens: 50,
		TotalTokens:      150,
	}

	assert.Equal(t, 100, usage.PromptTokens)
	assert.Equal(t, 50, usage.CompletionTokens)
	assert.Equal(t, 150, usage.TotalTokens)
}

func TestChoice(t *testing.T) {
	choice := Choice{
		Index:        0,
		Text:         "Generated text",
		FinishReason: "stop",
		Logprobs:     nil,
	}

	assert.Equal(t, 0, choice.Index)
	assert.Equal(t, "Generated text", choice.Text)
	assert.Equal(t, "stop", choice.FinishReason)
	assert.Nil(t, choice.Logprobs)
}

func TestChatChoice(t *testing.T) {
	msg := Message{
		Role:    "assistant",
		Content: "Response message",
	}

	choice := ChatChoice{
		Index: 0,
		Message: msg,
		FinishReason: "stop",
		Logprobs: nil,
	}

	assert.Equal(t, 0, choice.Index)
	assert.Equal(t, "assistant", choice.Message.Role)
	assert.Equal(t, "Response message", choice.Message.Content)
	assert.Equal(t, "stop", choice.FinishReason)
	assert.Nil(t, choice.Logprobs)
}

func TestModel(t *testing.T) {
	permission := Permission{
		ID:                 "perm-123",
		Object:             "model_permission",
		Created:            1234567890,
		AllowCreateEngine:  true,
		AllowSampling:      true,
		AllowLogprobs:      true,
		AllowSearchIndices: false,
		AllowView:          true,
		AllowFineTuning:    false,
		Organization:       "vllm",
		Group:              nil,
		IsBlocking:         false,
	}

	model := Model{
		ID:         "test-model",
		Object:     "model",
		OwnedBy:    "vllm",
		Permission: []Permission{permission},
	}

	assert.Equal(t, "test-model", model.ID)
	assert.Equal(t, "model", model.Object)
	assert.Equal(t, "vllm", model.OwnedBy)
	assert.Len(t, model.Permission, 1)
	assert.Equal(t, "perm-123", model.Permission[0].ID)
	assert.True(t, model.Permission[0].AllowSampling)
}

func TestGetSupportedModels(t *testing.T) {
	models := GetSupportedModels()
	assert.NotEmpty(t, models)
	assert.Contains(t, models, "huggingface")
	assert.Contains(t, models, "meta-llama")
	assert.Contains(t, models, "mistralai")
	assert.Contains(t, models, "microsoft")

	// Check specific models in categories
	assert.Contains(t, models["meta-llama"], "Llama-2-7b-hf")
	assert.Contains(t, models["mistralai"], "Mistral-7B-v0.1")
}

func TestGetOptimizationSettings(t *testing.T) {
	settings := GetOptimizationSettings()
	assert.NotEmpty(t, settings)
	assert.Contains(t, settings, "high_throughput")
	assert.Contains(t, settings, "low_latency")
	assert.Contains(t, settings, "balanced")

	// Check setting structure
	highThroughput, exists := settings["high_throughput"]
	assert.True(t, exists)
	assert.NotNil(t, highThroughput)
}

// Note: The following tests would require a running vLLM server
// and are commented out but show how they would be structured:

/*
func TestClient_Generate_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	config := Config{
		BaseURL: "http://localhost:8000",
		Model:   "test-model",
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	ctx := context.Background()
	response, err := client.Generate(ctx, "Hello, world!")
	require.NoError(t, err)
	assert.NotEmpty(t, response)
}

func TestClient_Chat_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	config := Config{
		BaseURL: "http://localhost:8000",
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
*/