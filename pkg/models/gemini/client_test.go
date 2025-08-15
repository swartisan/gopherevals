package gemini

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
		APIKey:      "test-key",
		Model:       "gemini-pro",
		MaxTokens:   1000,
		Temperature: 0.9,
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

		// Verify API key in query parameter
		apiKey := r.URL.Query().Get("key")
		if apiKey != "test-key" {
			t.Errorf("Expected API key 'test-key', got '%s'", apiKey)
		}

		// Return mock response
		response := Response{
			Candidates: []Candidate{
				{
					Content: Content{
						Parts: []Part{
							{Text: "This is a test response from Gemini"},
						},
					},
					FinishReason: "STOP",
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
		Model:     "gemini-pro",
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

	expectedResponse := "This is a test response from Gemini"
	if response != expectedResponse {
		t.Errorf("Expected response '%s', got '%s'", expectedResponse, response)
	}
}

func TestClient_GenerateWithMessages(t *testing.T) {
	// Create a test server that returns a mock response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := Response{
			Candidates: []Candidate{
				{
					Content: Content{
						Parts: []Part{
							{Text: "This is a chat response"},
						},
					},
					FinishReason: "STOP",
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
		Model:     "gemini-pro",
		MaxTokens: 100,
	}

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	ctx := context.Background()

	messages := []evaluation.Message{
		{Role: "user", Content: "Hello"},
		{Role: "model", Content: "Hi there!"}, // Gemini uses 'model' instead of 'assistant'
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
		Model:  "gemini-pro-vision",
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
				APIKey:      "test-key",
				Model:       "gemini-pro",
				MaxTokens:   1000,
				Temperature: 0.9,
			},
			wantErr: false,
		},
		{
			name: "missing API key",
			config: Config{
				Model:     "gemini-pro",
				MaxTokens: 1000,
			},
			wantErr: true,
		},
		{
			name: "negative max tokens",
			config: Config{
				APIKey:    "test-key",
				Model:     "gemini-pro",
				MaxTokens: -1,
			},
			wantErr: true,
		},
		{
			name: "invalid temperature",
			config: Config{
				APIKey:      "test-key",
				Model:       "gemini-pro",
				MaxTokens:   1000,
				Temperature: 2.5, // Should be between 0 and 1
			},
			wantErr: true,
		},
		{
			name: "valid vertex config",
			config: Config{
				UseVertex:   true,
				ProjectID:   "test-project",
				Location:    "us-central1",
				Model:       "gemini-pro",
				MaxTokens:   1000,
				Temperature: 0.9,
			},
			wantErr: false,
		},
		{
			name: "missing project ID",
			config: Config{
				UseVertex: true,
				Location:  "us-central1",
				Model:     "gemini-pro",
				MaxTokens: 1000,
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
			Error: Error{
				Code:    400,
				Message: "Invalid request",
				Status:  "INVALID_ARGUMENT",
			},
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)

		if err := json.NewEncoder(w).Encode(errorResponse); err != nil {
			t.Errorf("Failed to encode error response: %v", err)
		}
	}))
	defer server.Close()

	config := Config{
		BaseURL:   server.URL,
		APIKey:    "test-key",
		Model:     "gemini-pro",
		MaxTokens: 100,
	}

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	ctx := context.Background()

	_, err = client.Generate(ctx, "Test prompt")
	if err == nil {
		t.Error("Expected error for bad request")
	}

	if !strings.Contains(err.Error(), "Invalid request") {
		t.Errorf("Expected error message to contain 'Invalid request', got: %v", err)
	}
}

func TestClient_Timeout(t *testing.T) {
	// Create a test server that delays response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond) // Delay longer than client timeout

		response := Response{
			Candidates: []Candidate{
				{
					Content: Content{
						Parts: []Part{
							{Text: "This should timeout"},
						},
					},
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	config := Config{
		BaseURL:   server.URL,
		APIKey:    "test-key",
		Model:     "gemini-pro",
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
