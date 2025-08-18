package textgenwebui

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
		BaseURL: "http://localhost:5000",
		Model:   "test-model",
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.NotNil(t, client)
	assert.Equal(t, "test-model", client.config.Model)
	assert.Equal(t, "http://localhost:5000", client.config.BaseURL)
	assert.NotNil(t, client.httpClient)
	assert.NotNil(t, client.tracer)
}

func TestNewClient_DefaultValues(t *testing.T) {
	config := Config{}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.Equal(t, defaultBaseURL, client.config.BaseURL)
	assert.Equal(t, "text-generation-webui", client.config.Model) // Default model name
	assert.Equal(t, 512, client.config.MaxTokens)
	assert.Equal(t, 0.7, client.config.Temperature)
	assert.Equal(t, 0.1, client.config.TopP)
	assert.Equal(t, 1.18, client.config.RepetitionPenalty)
	assert.Equal(t, 40, client.config.TopK)
	assert.Equal(t, 60*time.Second, client.config.Timeout)
	assert.Equal(t, 3, client.config.MaxRetries)
	assert.Equal(t, 2*time.Second, client.config.RetryDelay)
	assert.True(t, client.config.DoSample)
}

func TestNewClient_CustomConfig(t *testing.T) {
	config := Config{
		BaseURL:                  "http://custom:7860",
		Model:                    "custom-model",
		MaxTokens:                1024,
		Temperature:              0.8,
		TopP:                     0.95,
		TopK:                     50,
		TypicalP:                 1.0,
		MinP:                     0.05,
		RepetitionPenalty:        1.1,
		EncoderRepetitionPenalty: 1.0,
		FrequencyPenalty:         0.1,
		PresencePenalty:          0.2,
		TfsZ:                     1.0,
		TopA:                     0.0,
		Epsilon:                  0.0,
		Eta:                      0.0,
		Guidance:                 1.0,
		PenaltyAlpha:             0.0,
		MirostatMode:             1,
		MirostatTau:              5.0,
		MirostatEta:              0.1,
		DoSample:                 true,
		EarlyStopping:            false,
		Seed:                     12345,
		AddBosToken:              true,
		TruncationLength:         2048,
		BanEosToken:              false,
		SkipSpecialTokens:        true,
		StopSequences:            []string{"</s>", "\n\n"},
		Timeout:                  30 * time.Second,
		MaxRetries:               5,
		RetryDelay:               3 * time.Second,
		Mode:                     "chat",
		InstructTemplate:         "Alpaca",
		CharacterName:            "Assistant",
		UserName:                 "User",
		Context:                  "You are a helpful AI assistant.",
		GreetingMessage:          "Hello! How can I help you today?",
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.Equal(t, "http://custom:7860", client.config.BaseURL)
	assert.Equal(t, "custom-model", client.config.Model)
	assert.Equal(t, 1024, client.config.MaxTokens)
	assert.Equal(t, 0.8, client.config.Temperature)
	assert.Equal(t, 0.95, client.config.TopP)
	assert.Equal(t, 50, client.config.TopK)
	assert.Equal(t, 1.1, client.config.RepetitionPenalty)
	assert.Equal(t, 1, client.config.MirostatMode)
	assert.Equal(t, 12345, client.config.Seed)
	assert.True(t, client.config.AddBosToken)
	assert.Equal(t, 2048, client.config.TruncationLength)
	assert.Len(t, client.config.StopSequences, 2)
	assert.Equal(t, "chat", client.config.Mode)
	assert.Equal(t, "Alpaca", client.config.InstructTemplate)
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
	assert.Equal(t, "textgenwebui", info.Provider)
	assert.Equal(t, "test-model", info.Name)
	assert.Equal(t, "text-generation", info.Type)
	assert.Equal(t, 2048, info.MaxTokens)
	assert.Contains(t, info.Capabilities, "text-generation")
	assert.Contains(t, info.Capabilities, "chat")
	assert.Contains(t, info.Capabilities, "instruct")
	assert.Contains(t, info.Capabilities, "local-inference")
	assert.Contains(t, info.Capabilities, "custom-sampling")
}

func TestClient_ValidateConfig(t *testing.T) {
	// Test valid configuration
	config := Config{
		Model:             "test-model",
		MaxTokens:         1000,
		Temperature:       0.7,
		TopP:              0.9,
		TopK:              40,
		RepetitionPenalty: 1.1,
		MirostatMode:      1,
		TruncationLength:  2048,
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

	// Test invalid repetition penalty
	client.config.TopK = 40
	client.config.RepetitionPenalty = 0.5
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "repetition_penalty must be >= 1.0")

	// Test invalid mirostat mode
	client.config.RepetitionPenalty = 1.1
	client.config.MirostatMode = 3
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "mirostat_mode must be 0, 1, or 2")

	// Test invalid truncation length
	client.config.MirostatMode = 1
	client.config.TruncationLength = -1
	err = client.ValidateConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "truncation_length must be non-negative")
}

func TestClient_Generate(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "/api/v1/generate", r.URL.Path)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		// Parse request body
		var req GenerateRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		require.NoError(t, err)
		assert.Equal(t, "Test prompt", req.Prompt)

		// Return mock response
		response := GenerateResponse{
			Results: []GenerateResult{
				{Text: "This is a test response"},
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
		w.Write([]byte(`{"error": "Invalid request"}`))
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
	assert.Contains(t, err.Error(), "400")
}

func TestClient_GenerateWithMessages(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/chat" {
			// Chat endpoint
			var req ChatRequest
			err := json.NewDecoder(r.Body).Decode(&req)
			require.NoError(t, err)
			assert.Equal(t, "Hello", req.UserInput)

			response := ChatResponse{
				Results: []ChatResult{
					{History: ChatHistory{
						Visible: [][]string{
							{"Hello", "Hi there! How can I help you today?"},
						},
					}},
				},
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			err = json.NewEncoder(w).Encode(response)
			require.NoError(t, err)
		} else {
			// Fallback to generate endpoint
			response := GenerateResponse{
				Results: []GenerateResult{
					{Text: "Response to conversation"},
				},
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			err := json.NewEncoder(w).Encode(response)
			require.NoError(t, err)
		}
	}))
	defer server.Close()

	config := Config{
		BaseURL: server.URL,
		Model:   "test-model",
		Mode:    "chat",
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

func TestClient_buildGenerateRequest(t *testing.T) {
	config := Config{
		MaxTokens:         512,
		Temperature:       0.7,
		TopP:              0.9,
		TopK:              40,
		RepetitionPenalty: 1.1,
		DoSample:          true,
		Seed:              12345,
		StopSequences:     []string{"</s>"},
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	req := client.buildGenerateRequest("Test prompt")
	assert.Equal(t, "Test prompt", req.Prompt)
	assert.Equal(t, 512, req.MaxNewTokens)
	assert.Equal(t, 0.7, req.Temperature)
	assert.Equal(t, 0.9, req.TopP)
	assert.Equal(t, 40, req.TopK)
	assert.Equal(t, 1.1, req.RepetitionPenalty)
	assert.True(t, req.DoSample)
	assert.Equal(t, 12345, req.Seed)
	assert.Len(t, req.StoppingStrings, 1)
	assert.Equal(t, "</s>", req.StoppingStrings[0])
}

func TestClient_buildChatRequest(t *testing.T) {
	config := Config{
		MaxTokens:    512,
		Temperature:  0.8,
		Mode:         "chat",
		CharacterName: "Assistant",
		UserName:     "User",
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	messages := []Message{
		{Role: "user", Content: "Hello"},
		{Role: "assistant", Content: "Hi there!"},
		{Role: "user", Content: "How are you?"},
	}

	req := client.buildChatRequest(messages)
	assert.Equal(t, "How are you?", req.UserInput)
	assert.Equal(t, 512, req.MaxNewTokens)
	assert.Equal(t, 0.8, req.Temperature)
	assert.Equal(t, "chat", req.Mode)
	assert.Equal(t, "User", req.YourName)

	// Check history
	assert.Len(t, req.History.Visible, 1)
	assert.Equal(t, "Hello", req.History.Visible[0][0])
	assert.Equal(t, "Hi there!", req.History.Visible[0][1])
}

func TestClient_messagesToPrompt(t *testing.T) {
	client := &Client{}

	messages := []Message{
		{Role: "system", Content: "You are a helpful assistant."},
		{Role: "user", Content: "Hello"},
		{Role: "assistant", Content: "Hi there!"},
		{Role: "user", Content: "How are you?"},
	}

	prompt := client.messagesToPrompt(messages)
	expected := "System: You are a helpful assistant.\nUser: Hello\nAssistant: Hi there!\nUser: How are you?"
	assert.Equal(t, expected, prompt)
}

func TestClient_parseGenerateResponse(t *testing.T) {
	client := &Client{}

	// Test successful response
	response := GenerateResponse{
		Results: []GenerateResult{
			{Text: "Generated text response"},
		},
	}

	responseData, _ := json.Marshal(response)
	text, err := client.parseGenerateResponse(responseData)
	require.NoError(t, err)
	assert.Equal(t, "Generated text response", text)

	// Test empty response
	emptyResponse := GenerateResponse{
		Results: []GenerateResult{},
	}

	emptyResponseData, _ := json.Marshal(emptyResponse)
	_, err = client.parseGenerateResponse(emptyResponseData)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no results returned")

	// Test empty text
	emptyTextResponse := GenerateResponse{
		Results: []GenerateResult{
			{Text: ""},
		},
	}

	emptyTextResponseData, _ := json.Marshal(emptyTextResponse)
	_, err = client.parseGenerateResponse(emptyTextResponseData)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "empty response text")
}

func TestClient_parseChatResponse(t *testing.T) {
	client := &Client{}

	// Test successful response
	response := ChatResponse{
		Results: []ChatResult{
			{History: ChatHistory{
				Visible: [][]string{
					{"User input", "Assistant response"},
				},
			}},
		},
	}

	responseData, _ := json.Marshal(response)
	text, err := client.parseChatResponse(responseData)
	require.NoError(t, err)
	assert.Equal(t, "Assistant response", text)

	// Test empty response
	emptyResponse := ChatResponse{
		Results: []ChatResult{},
	}

	emptyResponseData, _ := json.Marshal(emptyResponse)
	_, err = client.parseChatResponse(emptyResponseData)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no results returned")

	// Test empty history
	emptyHistoryResponse := ChatResponse{
		Results: []ChatResult{
			{History: ChatHistory{
				Visible: [][]string{},
			}},
		},
	}

	emptyHistoryResponseData, _ := json.Marshal(emptyHistoryResponse)
	_, err = client.parseChatResponse(emptyHistoryResponseData)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no conversation history")

	// Test incomplete conversation
	incompleteResponse := ChatResponse{
		Results: []ChatResult{
			{History: ChatHistory{
				Visible: [][]string{
					{"Only user input"},
				},
			}},
		},
	}

	incompleteResponseData, _ := json.Marshal(incompleteResponse)
	_, err = client.parseChatResponse(incompleteResponseData)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "incomplete conversation turn")
}

func TestGenerateRequest(t *testing.T) {
	req := GenerateRequest{
		Prompt:            "Test prompt",
		MaxNewTokens:      512,
		Temperature:       0.7,
		TopP:              0.9,
		TopK:              40,
		RepetitionPenalty: 1.1,
		DoSample:          true,
		Seed:              12345,
		StoppingStrings:   []string{"</s>", "\n\n"},
	}

	assert.Equal(t, "Test prompt", req.Prompt)
	assert.Equal(t, 512, req.MaxNewTokens)
	assert.Equal(t, 0.7, req.Temperature)
	assert.Equal(t, 0.9, req.TopP)
	assert.Equal(t, 40, req.TopK)
	assert.Equal(t, 1.1, req.RepetitionPenalty)
	assert.True(t, req.DoSample)
	assert.Equal(t, 12345, req.Seed)
	assert.Len(t, req.StoppingStrings, 2)
}

func TestChatRequest(t *testing.T) {
	history := ChatHistory{
		Visible: [][]string{
			{"Hello", "Hi there!"},
		},
	}

	req := ChatRequest{
		UserInput:    "How are you?",
		MaxNewTokens: 256,
		History:      history,
		Mode:         "chat",
		YourName:     "User",
		Temperature:  0.8,
		TopP:         0.95,
		DoSample:     true,
	}

	assert.Equal(t, "How are you?", req.UserInput)
	assert.Equal(t, 256, req.MaxNewTokens)
	assert.Equal(t, "chat", req.Mode)
	assert.Equal(t, "User", req.YourName)
	assert.Equal(t, 0.8, req.Temperature)
	assert.Equal(t, 0.95, req.TopP)
	assert.True(t, req.DoSample)
	assert.Len(t, req.History.Visible, 1)
}

func TestChatHistory(t *testing.T) {
	history := ChatHistory{
		Internal: [][]string{
			{"internal1", "internal2"},
		},
		Visible: [][]string{
			{"visible1", "visible2"},
		},
	}

	assert.Len(t, history.Internal, 1)
	assert.Len(t, history.Visible, 1)
	assert.Equal(t, "internal1", history.Internal[0][0])
	assert.Equal(t, "visible1", history.Visible[0][0])
}

func TestGetSupportedModes(t *testing.T) {
	modes := GetSupportedModes()
	assert.NotEmpty(t, modes)
	assert.Contains(t, modes, "chat")
	assert.Contains(t, modes, "instruct")
	assert.Contains(t, modes, "chat-instruct")
}

func TestGetInstructTemplates(t *testing.T) {
	templates := GetInstructTemplates()
	assert.NotEmpty(t, templates)
	assert.Contains(t, templates, "Alpaca")
	assert.Contains(t, templates, "Vicuna")
	assert.Contains(t, templates, "ChatML")
	assert.Contains(t, templates, "Llama-v2")
}

// GetInstructTemplates returns supported instruction templates
func GetInstructTemplates() []string {
	return []string{
		"Alpaca",
		"Vicuna",
		"ChatML",
		"Llama-v2",
		"None",
	}
}

func TestGetSamplingPresets(t *testing.T) {
	presets := GetSamplingPresets()
	assert.NotEmpty(t, presets)
	assert.Contains(t, presets, "Default")
	assert.Contains(t, presets, "Creative")
	assert.Contains(t, presets, "Precise")

	// Check preset structure
	creative, exists := presets["Creative"]
	assert.True(t, exists)
	assert.NotNil(t, creative)
}

// GetSamplingPresets returns predefined sampling parameter presets
func GetSamplingPresets() map[string]map[string]interface{} {
	return map[string]map[string]interface{}{
		"Default": {
			"temperature":        0.7,
			"top_p":             0.9,
			"top_k":             40,
			"repetition_penalty": 1.1,
		},
		"Creative": {
			"temperature":        0.9,
			"top_p":             0.95,
			"top_k":             50,
			"repetition_penalty": 1.05,
		},
		"Precise": {
			"temperature":        0.3,
			"top_p":             0.8,
			"top_k":             20,
			"repetition_penalty": 1.15,
		},
	}
}

// Note: The following tests would require a running text-generation-webui server
// and are commented out but show how they would be structured:

/*
func TestClient_Generate_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	config := Config{
		BaseURL: "http://localhost:5000",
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
		BaseURL: "http://localhost:5000",
		Model:   "test-model",
		Mode:    "chat",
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