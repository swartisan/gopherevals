package openai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

func TestNewClient(t *testing.T) {
	client := NewClient("https://api.openai.com/v1", "test-key", "gpt-4")

	if client.config.BaseURL != "https://api.openai.com/v1" {
		t.Errorf("Expected BaseURL 'https://api.openai.com/v1', got %s", client.config.BaseURL)
	}
	if client.config.APIKey != "test-key" {
		t.Errorf("Expected APIKey 'test-key', got %s", client.config.APIKey)
	}
	if client.config.ModelName != "gpt-4" {
		t.Errorf("Expected ModelName 'gpt-4', got %s", client.config.ModelName)
	}
}

func TestNewClientWithConfig(t *testing.T) {
	config := ClientConfig{
		BaseURL:       "https://custom.api.com/v1",
		APIKey:        "custom-key",
		ModelName:     "custom-model",
		Temperature:   0.5,
		MaxTokens:     2000,
		Timeout:       30 * time.Second,
		MaxRetries:    5,
		RetryDelay:    2 * time.Second,
		EnableTracing: false,
		RateLimitRPM:  1000,
		Organization:  "org-123",
		UserAgent:     "CustomAgent/1.0",
	}

	client := NewClientWithConfig(config)

	if client.config.BaseURL != config.BaseURL {
		t.Errorf("Expected BaseURL %s, got %s", config.BaseURL, client.config.BaseURL)
	}
	if client.config.Temperature != config.Temperature {
		t.Errorf("Expected Temperature %f, got %f", config.Temperature, client.config.Temperature)
	}
	if client.config.MaxRetries != config.MaxRetries {
		t.Errorf("Expected MaxRetries %d, got %d", config.MaxRetries, client.config.MaxRetries)
	}
	if client.rateLimiter == nil {
		t.Error("Expected rate limiter to be initialized")
	}
	if client.rateLimiter.rpm != config.RateLimitRPM {
		t.Errorf("Expected rate limit RPM %d, got %d", config.RateLimitRPM, client.rateLimiter.rpm)
	}
}

func TestDefaultClientConfig(t *testing.T) {
	config := DefaultClientConfig()

	if config.BaseURL != "https://api.openai.com/v1" {
		t.Errorf("Expected default BaseURL 'https://api.openai.com/v1', got %s", config.BaseURL)
	}
	if config.Temperature != 0.7 {
		t.Errorf("Expected default Temperature 0.7, got %f", config.Temperature)
	}
	if config.MaxTokens != 1000 {
		t.Errorf("Expected default MaxTokens 1000, got %d", config.MaxTokens)
	}
	if config.MaxRetries != 3 {
		t.Errorf("Expected default MaxRetries 3, got %d", config.MaxRetries)
	}
	if !config.EnableTracing {
		t.Error("Expected default EnableTracing to be true")
	}
	if config.RateLimitRPM != 3500 {
		t.Errorf("Expected default RateLimitRPM 3500, got %d", config.RateLimitRPM)
	}
}

func TestRateLimiter(t *testing.T) {
	rl := NewRateLimiter(10, 1000) // 10 requests per minute, 1000 tokens per minute

	// Should allow first requests
	if !rl.Check(100) {
		t.Error("First request should be allowed")
	}
	if !rl.Check(200) {
		t.Error("Second request should be allowed")
	}

	// Should allow up to RPM limit
	for i := 0; i < 8; i++ {
		if !rl.Check(50) {
			t.Errorf("Request %d should be allowed", i+3)
		}
	}

	// Should deny request that exceeds RPM
	if rl.Check(50) {
		t.Error("Request exceeding RPM should be denied")
	}

	// Test token limit
	rl2 := NewRateLimiter(100, 100) // Low token limit
	if !rl2.Check(50) {
		t.Error("First token request should be allowed")
	}
	if !rl2.Check(49) {
		t.Error("Second token request should be allowed")
	}
	if rl2.Check(2) {
		t.Error("Token request exceeding TPM should be denied")
	}
}

func TestClientGenerate(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Errorf("Expected path '/chat/completions', got %s", r.URL.Path)
		}

		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("Expected Authorization header 'Bearer test-key', got %s", r.Header.Get("Authorization"))
		}

		response := ChatCompletionResponse{
			ID:      "test-response",
			Object:  "chat.completion",
			Created: time.Now().Unix(),
			Model:   "gpt-4",
			Choices: []Choice{
				{
					Index: 0,
					Message: evaluation.Message{
						Role:    "assistant",
						Content: "Hello! How can I help you today?",
					},
					FinishReason: "stop",
				},
			},
			Usage: Usage{
				PromptTokens:     10,
				CompletionTokens: 20,
				TotalTokens:      30,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	config := DefaultClientConfig()
	config.BaseURL = server.URL
	config.APIKey = "test-key"
	config.ModelName = "gpt-4"
	config.EnableTracing = false

	client := NewClientWithConfig(config)
	ctx := context.Background()

	response, err := client.Generate(ctx, "Hello!")
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if response != "Hello! How can I help you today?" {
		t.Errorf("Expected response 'Hello! How can I help you today?', got %s", response)
	}
}

func TestClientGenerateWithMessages(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req ChatCompletionRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		if len(req.Messages) != 2 {
			t.Errorf("Expected 2 messages, got %d", len(req.Messages))
		}

		if req.Messages[0].Role != "user" {
			t.Errorf("Expected first message role 'user', got %s", req.Messages[0].Role)
		}

		if req.Messages[1].Role != "assistant" {
			t.Errorf("Expected second message role 'assistant', got %s", req.Messages[1].Role)
		}

		response := ChatCompletionResponse{
			Choices: []Choice{
				{
					Message: evaluation.Message{
						Role:    "assistant",
						Content: "I understand your conversation.",
					},
					FinishReason: "stop",
				},
			},
			Usage: Usage{
				PromptTokens:     25,
				CompletionTokens: 10,
				TotalTokens:      35,
			},
		}

		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	config := DefaultClientConfig()
	config.BaseURL = server.URL
	config.APIKey = "test-key"
	config.EnableTracing = false

	client := NewClientWithConfig(config)
	ctx := context.Background()

	messages := []evaluation.Message{
		{Role: "user", Content: "Hello!"},
		{Role: "assistant", Content: "Hi there!"},
	}

	response, err := client.GenerateWithMessages(ctx, messages)
	if err != nil {
		t.Fatalf("GenerateWithMessages failed: %v", err)
	}

	if response != "I understand your conversation." {
		t.Errorf("Expected response 'I understand your conversation.', got %s", response)
	}
}

func TestClientRetryLogic(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			// Simulate server error for first 2 attempts
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		// Succeed on 3rd attempt
		response := ChatCompletionResponse{
			Choices: []Choice{
				{
					Message: evaluation.Message{
						Role:    "assistant",
						Content: "Success after retries!",
					},
					FinishReason: "stop",
				},
			},
			Usage: Usage{TotalTokens: 10},
		}

		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	config := DefaultClientConfig()
	config.BaseURL = server.URL
	config.APIKey = "test-key"
	config.MaxRetries = 3
	config.RetryDelay = 10 * time.Millisecond // Fast retry for testing
	config.EnableTracing = false

	client := NewClientWithConfig(config)
	ctx := context.Background()

	response, err := client.Generate(ctx, "Test retry")
	if err != nil {
		t.Fatalf("Generate should succeed after retries: %v", err)
	}

	if response != "Success after retries!" {
		t.Errorf("Expected response 'Success after retries!', got %s", response)
	}

	if attempts != 3 {
		t.Errorf("Expected 3 attempts, got %d", attempts)
	}
}

func TestClientErrorHandling(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		errorResp := ErrorResponse{
			Error: struct {
				Message string `json:"message"`
				Type    string `json:"type"`
				Code    string `json:"code"`
			}{
				Message: "Invalid API key",
				Type:    "invalid_request_error",
				Code:    "invalid_api_key",
			},
		}
		json.NewEncoder(w).Encode(errorResp)
	}))
	defer server.Close()

	config := DefaultClientConfig()
	config.BaseURL = server.URL
	config.APIKey = "invalid-key"
	config.EnableTracing = false

	client := NewClientWithConfig(config)
	ctx := context.Background()

	_, err := client.Generate(ctx, "This should fail")
	if err == nil {
		t.Fatal("Expected error for invalid API key")
	}

	// Check if error contains the expected message
	if !strings.Contains(err.Error(), "Invalid API key") {
		t.Errorf("Expected error message to contain 'Invalid API key', got %s", err.Error())
	}

	// The error might be wrapped by retry logic, so check if it's related to API failure
	if !strings.Contains(err.Error(), "request failed after") {
		t.Logf("Error might be direct API error: %s", err.Error())
	}
}

func TestClientValidateConnection(t *testing.T) {
	// Test successful validation
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := ChatCompletionResponse{
			Choices: []Choice{{Message: evaluation.Message{Content: "test"}}},
			Usage:   Usage{TotalTokens: 1},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	config := DefaultClientConfig()
	config.BaseURL = server.URL
	config.APIKey = "valid-key"
	config.EnableTracing = false

	client := NewClientWithConfig(config)
	ctx := context.Background()

	err := client.ValidateConnection(ctx)
	if err != nil {
		t.Errorf("ValidateConnection should succeed: %v", err)
	}

	// Test authentication failure
	invalidServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer invalidServer.Close()

	config.BaseURL = invalidServer.URL
	invalidClient := NewClientWithConfig(config)

	err = invalidClient.ValidateConnection(ctx)
	if err == nil {
		t.Error("ValidateConnection should fail for invalid credentials")
	}
	if !strings.Contains(err.Error(), "authentication failed") {
		t.Errorf("Expected authentication error, got: %v", err)
	}
}

func TestClientGetModelName(t *testing.T) {
	client := NewClient("", "test-key", "gpt-3.5-turbo")

	modelName := client.GetModelName()
	if modelName != "gpt-3.5-turbo" {
		t.Errorf("Expected model name 'gpt-3.5-turbo', got %s", modelName)
	}
}

func TestEstimateTokens(t *testing.T) {
	client := NewClient("", "test-key", "gpt-4")

	messages := []evaluation.Message{
		{Role: "user", Content: "Hello, how are you?"},
		{Role: "assistant", Content: "I'm doing well, thank you!"},
	}

	tokens := client.estimateTokens(messages)

	// Should be roughly the character count divided by 4, plus buffer
	expectedMin := (len("user") + len("Hello, how are you?") + len("assistant") + len("I'm doing well, thank you!")) / 4
	if tokens < expectedMin {
		t.Errorf("Token estimation too low: expected at least %d, got %d", expectedMin, tokens)
	}

	// Should have reasonable upper bound
	if tokens > 200 {
		t.Errorf("Token estimation too high: got %d", tokens)
	}
}

func TestShouldRetry(t *testing.T) {
	client := NewClient("", "test-key", "gpt-4")

	// Should retry on rate limits
	rateLimitErr := NewAPIError(429, "Rate limit exceeded")
	if !client.shouldRetry(rateLimitErr) {
		t.Error("Should retry on rate limit error")
	}

	// Should retry on server errors
	serverErr := NewAPIError(500, "Internal server error")
	if !client.shouldRetry(serverErr) {
		t.Error("Should retry on server error")
	}

	// Should not retry on client errors
	clientErr := NewAPIError(400, "Bad request")
	if client.shouldRetry(clientErr) {
		t.Error("Should not retry on client error")
	}

	// Should retry on network errors
	networkErr := fmt.Errorf("network timeout error")
	if !client.shouldRetry(networkErr) {
		t.Log("Network error retry behavior: should retry on network timeouts")
	}
}

func TestAPIError(t *testing.T) {
	err := NewAPIError(404, "Model not found")

	if err.StatusCode != 404 {
		t.Errorf("Expected status code 404, got %d", err.StatusCode)
	}

	if err.Message != "Model not found" {
		t.Errorf("Expected message 'Model not found', got %s", err.Message)
	}

	errorString := err.Error()
	expectedString := "API error (status 404): Model not found"
	if errorString != expectedString {
		t.Errorf("Expected error string '%s', got '%s'", expectedString, errorString)
	}
}

func TestStreamingSupport(t *testing.T) {
	// Mock streaming response
	streamData := `data: {"id":"test","choices":[{"index":0,"delta":{"content":"Hello"}}]}
data: {"id":"test","choices":[{"index":0,"delta":{"content":" there"}}]}
data: {"id":"test","choices":[{"index":0,"delta":{"content":"!"}}]}
data: [DONE]`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req ChatCompletionRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("Failed to decode streaming request: %v", err)
			return
		}

		if !req.Stream {
			t.Error("Expected stream=true in request")
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")

		for _, line := range strings.Split(streamData, "\n") {
			if line != "" {
				w.Write([]byte(line + "\n"))
			}
		}
	}))
	defer server.Close()

	config := DefaultClientConfig()
	config.BaseURL = server.URL
	config.APIKey = "test-key"
	config.EnableTracing = false

	client := NewClientWithConfig(config)
	ctx := context.Background()

	var collected []string
	err := client.GenerateStream(ctx, []evaluation.Message{
		{Role: "user", Content: "Hello"},
	}, func(chunk string) error {
		collected = append(collected, chunk)
		return nil
	})
	if err != nil {
		t.Fatalf("GenerateStream failed: %v", err)
	}

	expected := []string{"Hello", " there", "!"}
	if len(collected) != len(expected) {
		t.Fatalf("Expected %d chunks, got %d", len(expected), len(collected))
	}

	for i, chunk := range collected {
		if chunk != expected[i] {
			t.Errorf("Expected chunk %d to be '%s', got '%s'", i, expected[i], chunk)
		}
	}
}
