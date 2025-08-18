package huggingface

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

func TestNewClient(t *testing.T) {
	config := Config{
		APIKey: "test-api-key",
		Model:  "microsoft/DialoGPT-large",
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.NotNil(t, client)
	assert.Equal(t, "test-api-key", client.config.APIKey)
	assert.Equal(t, "microsoft/DialoGPT-large", client.config.Model)
	assert.Equal(t, defaultBaseURL, client.config.BaseURL)
	assert.NotNil(t, client.httpClient)
}

func TestNewClient_DefaultValues(t *testing.T) {
	config := Config{
		APIKey: "test-api-key",
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.Equal(t, defaultModel, client.config.Model)
	assert.Equal(t, defaultBaseURL, client.config.BaseURL)
}

func TestNewClient_CustomBaseURL(t *testing.T) {
	config := Config{
		APIKey:  "test-api-key",
		BaseURL: "https://custom.huggingface.co",
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.Equal(t, "https://custom.huggingface.co", client.config.BaseURL)
}

func TestNewClient_MissingAPIKey(t *testing.T) {
	config := Config{
		Model: "test-model",
	}

	_, err := NewClient(config)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "API key is required")
}

func TestClient_GetModelName(t *testing.T) {
	config := Config{
		APIKey: "test-key",
		Model:  "test-model",
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.Equal(t, "test-model", client.GetModelName())
}

func TestClient_GetModelInfo(t *testing.T) {
	config := Config{
		APIKey:       "test-key",
		Model:        "test-model",
		MaxNewTokens: 1000,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	info := client.GetModelInfo()
	assert.Equal(t, "huggingface", info.Provider)
	assert.Equal(t, "test-model", info.Name)
	assert.Contains(t, info.Capabilities, "text-generation")
}

func TestClient_ValidateConfig(t *testing.T) {
	// Test valid configuration
	config := Config{
		APIKey:       "test-key",
		Model:        "test-model",
		MaxNewTokens: 100,
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.NoError(t, client.ValidateConfig())

	// Test missing API key - NewClient should fail
	emptyKeyConfig := Config{
		APIKey: "",
		Model:  "test-model",
	}
	_, err = NewClient(emptyKeyConfig)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "API key is required")

	// Test with invalid task (ValidateConfig validates tasks)
	invalidTaskConfig := Config{
		APIKey: "test-key",
		Model:  "test-model",
		Task:   "invalid-task",
	}
	invalidTaskClient, err := NewClient(invalidTaskConfig)
	require.NoError(t, err) // NewClient should succeed
	err = invalidTaskClient.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "task must be one of")
}

func TestClient_GenerateWithOptions(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Contains(t, r.URL.Path, "/models/")
		assert.Equal(t, "Bearer test-api-key", r.Header.Get("Authorization"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		response := []TextGenerationResult{
			{GeneratedText: "This is a test response"},
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		err := json.NewEncoder(w).Encode(response)
		require.NoError(t, err)
	}))
	defer server.Close()

	config := Config{
		APIKey:  "test-api-key",
		Model:   "test-model",
		BaseURL: server.URL,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	ctx := context.Background()
	options := GenerateOptions{
		MaxNewTokens: 100,
		Temperature:  0.7,
	}
	response, err := client.GenerateWithOptions(ctx, "Test prompt", options)
	require.NoError(t, err)
	assert.Equal(t, "This is a test response", response)
}

func TestClient_Generate_ErrorResponse(t *testing.T) {
	// Create a test server that returns an error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error": "Invalid request"}`))
	}))
	defer server.Close()

	config := Config{
		APIKey:  "test-api-key",
		Model:   "test-model",
		BaseURL: server.URL,
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	ctx := context.Background()
	_, err = client.Generate(ctx, "Test prompt")
	assert.Error(t, err)
}

func TestClient_GenerateWithMessages(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := ConversationalResponse{
			GeneratedText: "Response to conversation",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		err := json.NewEncoder(w).Encode(response)
		require.NoError(t, err)
	}))
	defer server.Close()

	config := Config{
		APIKey:  "test-api-key",
		Model:   "test-model",
		BaseURL: server.URL,
		Task:    "conversational",
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	ctx := context.Background()
	messages := []evaluation.Message{
		{Role: "user", Content: "Hello"},
		{Role: "assistant", Content: "Hi there!"},
		{Role: "user", Content: "How are you?"},
	}

	response, err := client.GenerateWithMessages(ctx, messages)
	require.NoError(t, err)
	assert.Equal(t, "Response to conversation", response)
}

func TestClient_messagesToPrompt(t *testing.T) {
	config := Config{
		APIKey: "test-key",
		Model:  "test-model",
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	messages := []evaluation.Message{
		{Role: "system", Content: "You are a helpful assistant."},
		{Role: "user", Content: "Hello"},
		{Role: "assistant", Content: "Hi there!"},
		{Role: "user", Content: "How are you?"},
	}

	prompt := client.messagesToPrompt(messages)
	expected := "System: You are a helpful assistant.\nHuman: Hello\nAssistant: Hi there!\nHuman: How are you?"
	assert.Equal(t, expected, prompt)
}

func TestInferTaskFromModel(t *testing.T) {
	// Test conversational models
	assert.Equal(t, "conversational", inferTaskFromModel("microsoft/DialoGPT-large"))
	assert.Equal(t, "conversational", inferTaskFromModel("facebook/blenderbot"))
	assert.Equal(t, "conversational", inferTaskFromModel("model-with-chat"))

	// Test text2text models  
	assert.Equal(t, "text2text-generation", inferTaskFromModel("t5-small"))
	assert.Equal(t, "text2text-generation", inferTaskFromModel("facebook/bart-large"))
	assert.Equal(t, "text2text-generation", inferTaskFromModel("google/flan-t5-base"))

	// Test default text generation
	assert.Equal(t, "text-generation", inferTaskFromModel("gpt2"))
	assert.Equal(t, "text-generation", inferTaskFromModel("some-other-model"))
}

func TestGetSupportedTasks(t *testing.T) {
	tasks := GetSupportedTasks()
	assert.NotEmpty(t, tasks)
	assert.Contains(t, tasks, "text-generation")
	assert.Contains(t, tasks, "text2text-generation")
	assert.Contains(t, tasks, "conversational")
	assert.Contains(t, tasks, "summarization")
}

func TestGetPopularModels(t *testing.T) {
	models := GetPopularModels()
	assert.NotEmpty(t, models)
	assert.Contains(t, models, "text-generation")
	assert.Contains(t, models, "conversational")
	assert.Contains(t, models, "text2text-generation")

	// Check specific models
	assert.Contains(t, models["text-generation"], "microsoft/DialoGPT-large")
	assert.Contains(t, models["conversational"], "facebook/blenderbot-400M-distill")
	assert.Contains(t, models["text2text-generation"], "t5-small")
}

func TestTextGenParameters(t *testing.T) {
	params := TextGenParameters{
		MaxNewTokens:      100,
		Temperature:       0.7,
		TopP:              0.9,
		DoSample:          true,
		ReturnFullText:    false,
		UseCache:          true,
		Seed:              12345,
		StopSequences:     []string{"</s>"},
	}

	assert.Equal(t, 100, params.MaxNewTokens)
	assert.Equal(t, 0.7, params.Temperature)
	assert.Equal(t, 0.9, params.TopP)
	assert.True(t, params.DoSample)
	assert.False(t, params.ReturnFullText)
	assert.True(t, params.UseCache)
	assert.Equal(t, 12345, params.Seed)
	assert.Len(t, params.StopSequences, 1)
}

func TestConversationalParameters(t *testing.T) {
	params := ConversationalParameters{
		MaxNewTokens:      50,
		Temperature:       0.8,
		TopP:              0.95,
		DoSample:          true,
		RepetitionPenalty: 1.1,
		UseCache:          false,
	}

	assert.Equal(t, 50, params.MaxNewTokens)
	assert.Equal(t, 0.8, params.Temperature)
	assert.Equal(t, 0.95, params.TopP)
	assert.True(t, params.DoSample)
	assert.Equal(t, 1.1, params.RepetitionPenalty)
	assert.False(t, params.UseCache)
}

func TestErrorResponse(t *testing.T) {
	// Test with estimated time
	err1 := ErrorResponse{
		ErrorMessage:  "Model loading",
		EstimatedTime: 45.5,
	}
	assert.Contains(t, err1.Error(), "Model loading")
	assert.Contains(t, err1.Error(), "45.5s")

	// Test without estimated time
	err2 := ErrorResponse{
		ErrorMessage: "Invalid input",
	}
	assert.Contains(t, err2.Error(), "Invalid input")
	assert.NotContains(t, err2.Error(), "estimated time")
}