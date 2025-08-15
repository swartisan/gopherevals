package cohere

import (
	"context"
	"encoding/json"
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
		Model:     "command",
		MaxTokens: 1000,
	}

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	if client == nil {
		t.Fatal("Expected non-nil client")
	}

	if client.apiKey != config.APIKey {
		t.Errorf("Expected API key '%s', got '%s'", config.APIKey, client.apiKey)
	}

	if client.config.Model != config.Model {
		t.Errorf("Expected model '%s', got '%s'", config.Model, client.config.Model)
	}
}

func TestNewClientWithDefaults(t *testing.T) {
	config := Config{
		APIKey: "test-key",
	}

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	if client.baseURL != defaultBaseURL {
		t.Errorf("Expected base URL '%s', got '%s'", defaultBaseURL, client.baseURL)
	}

	if client.config.Model != defaultModel {
		t.Errorf("Expected model '%s', got '%s'", defaultModel, client.config.Model)
	}

	if client.config.MaxTokens != defaultMaxTokens {
		t.Errorf("Expected max tokens %d, got %d", defaultMaxTokens, client.config.MaxTokens)
	}
}

func TestClient_Generate(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request method and path
		if r.Method != "POST" {
			t.Errorf("Expected POST request, got %s", r.Method)
		}

		if r.URL.Path != "/v1/generate" {
			t.Errorf("Expected path '/v1/generate', got '%s'", r.URL.Path)
		}

		// Verify Authorization header
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer test-key") {
			t.Errorf("Expected Authorization header with Bearer token, got '%s'", authHeader)
		}

		// Return mock response
		response := GenerateResponse{
			Generations: []Generation{
				{
					Text: "This is a test response from Cohere",
				},
			},
			ID: "test-id",
			Meta: Meta{
				APIVersion: APIVersion{
					Version: "1.0",
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("Failed to encode response: %v", err)
		}
	}))
	defer server.Close()

	config := Config{
		BaseURL:   server.URL,
		APIKey:    "test-key",
		Model:     "command",
		MaxTokens: 100,
	}

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	ctx := context.Background()

	response, err := client.Generate(ctx, "Hello, how are you?")
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	expectedResponse := "This is a test response from Cohere"
	if response != expectedResponse {
		t.Errorf("Expected response '%s', got '%s'", expectedResponse, response)
	}
}

func TestClient_GenerateWithMessages(t *testing.T) {
	// Create a test server that returns a mock response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := ChatResponse{
			Text:         "This is a chat response",
			GenerationID: "chat-test-id",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Errorf("Failed to encode response: %v", err)
		}
	}))
	defer server.Close()

	config := Config{
		BaseURL:   server.URL,
		APIKey:    "test-key",
		Model:     "command",
		MaxTokens: 100,
	}

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	ctx := context.Background()

	messages := []evaluation.Message{
		{Role: "user", Content: "Hello"},
		{Role: "assistant", Content: "Hi there!"},
		{Role: "user", Content: "How are you?"},
	}

	response, err := client.GenerateWithMessages(ctx, messages)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	expectedResponse := "This is a chat response"
	if response != expectedResponse {
		t.Errorf("Expected response '%s', got '%s'", expectedResponse, response)
	}
}

func TestClient_GetModelName(t *testing.T) {
	config := Config{
		APIKey: "test-key",
		Model:  "command-xlarge",
	}

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	modelName := client.GetModelName()

	if modelName != config.Model {
		t.Errorf("Expected model name '%s', got '%s'", config.Model, modelName)
	}
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: Config{
				APIKey:    "test-key",
				Model:     "command",
				MaxTokens: 1000,
			},
			wantErr: false,
		},
		{
			name: "missing API key",
			config: Config{
				Model:     "command",
				MaxTokens: 1000,
			},
			wantErr: true,
		},
		{
			name: "negative max tokens",
			config: Config{
				APIKey:    "test-key",
				Model:     "command",
				MaxTokens: -1,
			},
			wantErr: true,
		},
		{
			name: "invalid temperature",
			config: Config{
				APIKey:      "test-key",
				Model:       "command",
				MaxTokens:   1000,
				Temperature: 2.5, // Should be between 0 and 2
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.config)
			if (err != nil) != tt.wantErr {
				if client != nil {
					err = client.ValidateConfig()
					if (err != nil) != tt.wantErr {
						t.Errorf("Config.Validate() error = %v, wantErr %v", err, tt.wantErr)
					}
				} else {
					t.Errorf("Config.Validate() error = %v, wantErr %v", err, tt.wantErr)
				}
			}
		})
	}
}

func TestClient_HandleError(t *testing.T) {
	// Create a test server that returns an error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		errorResponse := ErrorResponse{
			Message: "API key is invalid",
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)

		if err := json.NewEncoder(w).Encode(errorResponse); err != nil {
			t.Errorf("Failed to encode error response: %v", err)
		}
	}))
	defer server.Close()

	config := Config{
		BaseURL:   server.URL,
		APIKey:    "invalid-key",
		Model:     "command",
		MaxTokens: 100,
	}

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	ctx := context.Background()

	_, err = client.Generate(ctx, "Test prompt")
	if err == nil {
		t.Error("Expected error for invalid API key")
	}

	if !strings.Contains(err.Error(), "API key is invalid") {
		t.Errorf("Expected error message to contain 'API key is invalid', got: %v", err)
	}
}

func TestClient_Timeout(t *testing.T) {
	// Create a test server that delays response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond) // Delay longer than client timeout

		response := GenerateResponse{
			Generations: []Generation{
				{Text: "This should timeout"},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	config := Config{
		BaseURL:   server.URL,
		APIKey:    "test-key",
		Model:     "command",
		MaxTokens: 100,
		Timeout:   100 * time.Millisecond, // Short timeout
	}

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()

	_, err = client.Generate(ctx, "Test prompt")
	if err == nil {
		t.Error("Expected timeout error")
	}

	if !strings.Contains(err.Error(), "context deadline exceeded") {
		t.Errorf("Expected error message to contain 'context deadline exceeded', got: %v", err)
	}
}

// BenchmarkClient_Generate benchmarks the Generate method
func BenchmarkClient_Generate(b *testing.B) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := GenerateResponse{
			Generations: []Generation{
				{Text: "Benchmark response"},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	config := Config{
		BaseURL:   server.URL,
		APIKey:    "test-key",
		Model:     "command",
		MaxTokens: 100,
	}

	client, err := NewClient(config)
	if err != nil {
		b.Fatalf("NewClient() error = %v", err)
	}
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := client.Generate(ctx, "Benchmark prompt")
		if err != nil {
			b.Fatalf("Generate failed: %v", err)
		}
	}
}
