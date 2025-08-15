package anthropic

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
	config := Config{
		APIKey:    "test-key",
		Model:     "claude-3-sonnet-20240229",
		BaseURL:   "https://api.anthropic.com",
		MaxTokens: 1000,
	}

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	if client.apiKey != "test-key" {
		t.Errorf("Expected APIKey 'test-key', got %s", client.apiKey)
	}
	if client.config.Model != "claude-3-sonnet-20240229" {
		t.Errorf("Expected Model 'claude-3-sonnet-20240229', got %s", client.config.Model)
	}
	if client.baseURL != "https://api.anthropic.com" {
		t.Errorf("Expected BaseURL 'https://api.anthropic.com', got %s", client.baseURL)
	}
}

func TestNewClientDefaults(t *testing.T) {
	config := Config{
		APIKey: "test-key",
	}

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	// Check defaults were applied
	if client.config.BaseURL != defaultBaseURL {
		t.Errorf("Expected default BaseURL %s, got %s", defaultBaseURL, client.config.BaseURL)
	}
	if client.config.Model != "claude-3-sonnet-20240229" {
		t.Errorf("Expected default Model 'claude-3-sonnet-20240229', got %s", client.config.Model)
	}
	if client.config.MaxTokens != 1000 {
		t.Errorf("Expected default MaxTokens 1000, got %d", client.config.MaxTokens)
	}
	if client.config.Timeout != 30*time.Second {
		t.Errorf("Expected default Timeout 30s, got %v", client.config.Timeout)
	}
	if client.config.MaxRetries != 3 {
		t.Errorf("Expected default MaxRetries 3, got %d", client.config.MaxRetries)
	}
	if client.config.AnthropicVersion != "2023-06-01" {
		t.Errorf("Expected default AnthropicVersion '2023-06-01', got %s", client.config.AnthropicVersion)
	}
}

func TestNewClientMissingAPIKey(t *testing.T) {
	config := Config{
		Model: "claude-3-sonnet-20240229",
	}

	_, err := NewClient(config)
	if err == nil {
		t.Fatal("Expected error for missing API key")
	}
	if !strings.Contains(err.Error(), "API key is required") {
		t.Errorf("Expected API key error, got: %v", err)
	}
}

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	if config.BaseURL != defaultBaseURL {
		t.Errorf("Expected BaseURL %s, got %s", defaultBaseURL, config.BaseURL)
	}
	if config.Model != "claude-3-sonnet-20240229" {
		t.Errorf("Expected Model 'claude-3-sonnet-20240229', got %s", config.Model)
	}
	if config.MaxTokens != 1000 {
		t.Errorf("Expected MaxTokens 1000, got %d", config.MaxTokens)
	}
	if config.Timeout != 60*time.Second {
		t.Errorf("Expected Timeout 60s, got %v", config.Timeout)
	}
	if config.MaxRetries != 3 {
		t.Errorf("Expected MaxRetries 3, got %d", config.MaxRetries)
	}
	if !config.EnableTracing {
		t.Error("Expected EnableTracing to be true by default")
	}
	if config.RateLimitRPM != 1000 {
		t.Errorf("Expected RateLimitRPM 1000, got %d", config.RateLimitRPM)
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
		if r.URL.Path != "/v1/messages" {
			t.Errorf("Expected path '/v1/messages', got %s", r.URL.Path)
		}

		if r.Header.Get("X-API-Key") != "test-key" {
			t.Errorf("Expected X-API-Key header 'test-key', got %s", r.Header.Get("X-API-Key"))
		}

		if r.Header.Get("Anthropic-Version") != "2023-06-01" {
			t.Errorf("Expected Anthropic-Version '2023-06-01', got %s", r.Header.Get("Anthropic-Version"))
		}

		var req Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		if req.Model != "claude-3-sonnet-20240229" {
			t.Errorf("Expected model 'claude-3-sonnet-20240229', got %s", req.Model)
		}

		response := Response{
			ID:   "msg_test",
			Type: "message",
			Role: "assistant",
			Content: []Block{
				{Type: "text", Text: "Hello! I'm an AI assistant."},
			},
			Model:      req.Model,
			StopReason: "end_turn",
			Usage: Usage{
				InputTokens:  10,
				OutputTokens: 15,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	config := DefaultConfig()
	config.BaseURL = server.URL
	config.APIKey = "test-key"
	config.EnableTracing = false

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	ctx := context.Background()
	response, err := client.Generate(ctx, "Hello there!")
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if response != "Hello! I'm an AI assistant." {
		t.Errorf("Expected response 'Hello! I'm an AI assistant.', got %s", response)
	}
}

func TestClientGenerateWithMessages(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := Response{
			Content: []Block{
				{Type: "text", Text: "I understand your conversation."},
			},
			Usage: Usage{
				InputTokens:  25,
				OutputTokens: 10,
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	config := DefaultConfig()
	config.BaseURL = server.URL
	config.APIKey = "test-key"
	config.EnableTracing = false

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	ctx := context.Background()
	messages := []evaluation.Message{
		{Role: "user", Content: "Hello!"},
		{Role: "assistant", Content: "Hi there!"},
		{Role: "user", Content: "How are you?"},
	}

	response, err := client.GenerateWithMessages(ctx, messages)
	if err != nil {
		t.Fatalf("GenerateWithMessages failed: %v", err)
	}

	// Check that the response contains expected conversation formatting
	if response == "" {
		t.Error("Expected non-empty response for conversation")
	}
}

func TestClientRetryLogic(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			// Simulate server error for first 2 attempts
			w.WriteHeader(http.StatusInternalServerError)
			errorResp := ErrorResponse{
				Error: Error{
					Type:    "api_error",
					Message: "Internal server error",
				},
			}
			json.NewEncoder(w).Encode(errorResp)
			return
		}

		// Succeed on 3rd attempt
		response := Response{
			Content: []Block{
				{Type: "text", Text: "Success after retries!"},
			},
			Usage: Usage{
				InputTokens:  5,
				OutputTokens: 5,
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	config := DefaultConfig()
	config.BaseURL = server.URL
	config.APIKey = "test-key"
	config.MaxRetries = 3
	config.RetryDelay = 10 * time.Millisecond // Fast retry for testing
	config.EnableTracing = false

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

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
			Error: Error{
				Type:    "authentication_error",
				Message: "Invalid API key",
			},
		}
		json.NewEncoder(w).Encode(errorResp)
	}))
	defer server.Close()

	config := DefaultConfig()
	config.BaseURL = server.URL
	config.APIKey = "invalid-key"
	config.EnableTracing = false

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	ctx := context.Background()
	_, err = client.Generate(ctx, "This should fail")
	if err == nil {
		t.Fatal("Expected error for invalid API key")
	}

	if !strings.Contains(err.Error(), "Invalid API key") {
		t.Errorf("Expected error message to contain 'Invalid API key', got %s", err.Error())
	}
}

func TestValidateConnection(t *testing.T) {
	// Test successful validation
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := Response{
			Content: []Block{{Type: "text", Text: "test"}},
			Usage:   Usage{InputTokens: 1, OutputTokens: 1},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	config := DefaultConfig()
	config.BaseURL = server.URL
	config.APIKey = "valid-key"
	config.EnableTracing = false

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	ctx := context.Background()
	err = client.ValidateConnection(ctx)
	if err != nil {
		t.Errorf("ValidateConnection should succeed: %v", err)
	}

	// Test authentication failure
	invalidServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer invalidServer.Close()

	config.BaseURL = invalidServer.URL
	invalidClient, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	err = invalidClient.ValidateConnection(ctx)
	if err == nil {
		t.Error("ValidateConnection should fail for invalid credentials")
	}
	if !strings.Contains(err.Error(), "authentication failed") {
		t.Errorf("Expected authentication error, got: %v", err)
	}
}

func TestValidateConfig(t *testing.T) {
	// Test valid config
	config := DefaultConfig()
	config.APIKey = "test-key"

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	err = client.ValidateConfig()
	if err != nil {
		t.Errorf("ValidateConfig should succeed for valid config: %v", err)
	}

	// Test invalid temperature
	temp := 1.5
	client.config.Temperature = &temp
	err = client.ValidateConfig()
	if err == nil {
		t.Error("ValidateConfig should fail for invalid temperature")
	}
	if !strings.Contains(err.Error(), "temperature must be between 0 and 1") {
		t.Errorf("Expected temperature error, got: %v", err)
	}

	// Test invalid top_p
	temp = 0.5
	client.config.Temperature = &temp
	topP := -0.1
	client.config.TopP = &topP
	err = client.ValidateConfig()
	if err == nil {
		t.Error("ValidateConfig should fail for invalid top_p")
	}
	if !strings.Contains(err.Error(), "top_p must be between 0 and 1") {
		t.Errorf("Expected top_p error, got: %v", err)
	}

	// Test invalid top_k
	topP = 0.9
	client.config.TopP = &topP
	topK := -5
	client.config.TopK = &topK
	err = client.ValidateConfig()
	if err == nil {
		t.Error("ValidateConfig should fail for invalid top_k")
	}
	if !strings.Contains(err.Error(), "top_k must be positive") {
		t.Errorf("Expected top_k error, got: %v", err)
	}

	// Test invalid max_tokens
	client.config.MaxTokens = 0
	err = client.ValidateConfig()
	if err == nil {
		t.Error("ValidateConfig should fail for zero max_tokens")
	}
	if !strings.Contains(err.Error(), "max_tokens must be positive") {
		t.Errorf("Expected max_tokens error, got: %v", err)
	}
}

func TestGetModelName(t *testing.T) {
	config := DefaultConfig()
	config.APIKey = "test-key"
	config.Model = "claude-3-opus-20240229"

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	modelName := client.GetModelName()
	if modelName != "claude-3-opus-20240229" {
		t.Errorf("Expected model name 'claude-3-opus-20240229', got %s", modelName)
	}
}

func TestGetModelInfo(t *testing.T) {
	config := DefaultConfig()
	config.APIKey = "test-key"
	config.Model = "claude-3-sonnet-20240229"
	config.MaxTokens = 2000

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	info := client.GetModelInfo()
	if info.Provider != "anthropic" {
		t.Errorf("Expected provider 'anthropic', got %s", info.Provider)
	}
	if info.Name != "claude-3-sonnet-20240229" {
		t.Errorf("Expected name 'claude-3-sonnet-20240229', got %s", info.Name)
	}
	if info.Type != "chat" {
		t.Errorf("Expected type 'chat', got %s", info.Type)
	}
	if info.MaxTokens != 2000 {
		t.Errorf("Expected max tokens 2000, got %d", info.MaxTokens)
	}
}

func TestEstimateTokens(t *testing.T) {
	config := DefaultConfig()
	config.APIKey = "test-key"

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	messages := []Message{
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
	config := DefaultConfig()
	config.APIKey = "test-key"

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	// Should retry on rate limits
	rateLimitErr := Error{Type: "rate_limit_error", Message: "Rate limit exceeded"}
	if !client.shouldRetry(rateLimitErr) {
		t.Error("Should retry on rate limit error")
	}

	// Should retry on API errors
	apiErr := Error{Type: "api_error", Message: "Internal server error"}
	if !client.shouldRetry(apiErr) {
		t.Error("Should retry on API error")
	}

	// Should retry on overloaded errors
	overloadedErr := Error{Type: "overloaded_error", Message: "Server overloaded"}
	if !client.shouldRetry(overloadedErr) {
		t.Error("Should retry on overloaded error")
	}

	// Should not retry on authentication errors
	authErr := Error{Type: "authentication_error", Message: "Invalid API key"}
	if client.shouldRetry(authErr) {
		t.Error("Should not retry on authentication error")
	}

	// Should retry on network errors
	networkErr := fmt.Errorf("network timeout error")
	if !client.shouldRetry(networkErr) {
		t.Error("Should retry on network timeout error")
	}
}

func TestGenerateWithOptions(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("Failed to decode request: %v", err)
		}

		// Check that options were applied
		if req.System != "You are a helpful assistant." {
			t.Errorf("Expected system prompt, got %s", req.System)
		}
		if req.MaxTokens != 500 {
			t.Errorf("Expected MaxTokens 500, got %d", req.MaxTokens)
		}

		response := Response{
			Content: []Block{
				{Type: "text", Text: "Generated with options"},
			},
			Usage: Usage{
				InputTokens:  20,
				OutputTokens: 10,
			},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	config := DefaultConfig()
	config.BaseURL = server.URL
	config.APIKey = "test-key"
	config.EnableTracing = false

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	ctx := context.Background()
	options := GenerateOptions{
		System:    "You are a helpful assistant.",
		MaxTokens: 500,
	}

	response, err := client.GenerateWithOptions(ctx, "Test with options", options)
	if err != nil {
		t.Fatalf("GenerateWithOptions failed: %v", err)
	}

	if response != "Generated with options" {
		t.Errorf("Expected response 'Generated with options', got %s", response)
	}
}

func TestStreamingSupport(t *testing.T) {
	// Mock streaming response
	streamData := `data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Hello"}}
data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":" there"}}
data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"!"}}
data: [DONE]`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req Request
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

	config := DefaultConfig()
	config.BaseURL = server.URL
	config.APIKey = "test-key"
	config.EnableTracing = false

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	ctx := context.Background()
	var collected []string
	err = client.GenerateStream(ctx, []evaluation.Message{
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

func TestClose(t *testing.T) {
	config := DefaultConfig()
	config.APIKey = "test-key"

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	err = client.Close()
	if err != nil {
		t.Errorf("Close should not return error: %v", err)
	}
}

func TestError(t *testing.T) {
	err := Error{
		Type:    "rate_limit_error",
		Message: "Rate limit exceeded",
	}

	errorString := err.Error()
	expectedString := "anthropic: rate_limit_error: Rate limit exceeded"
	if errorString != expectedString {
		t.Errorf("Expected error string '%s', got '%s'", expectedString, errorString)
	}
}
