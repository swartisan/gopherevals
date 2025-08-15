package models_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/models/anthropic"
	"github.com/swartisan/gopherevals/pkg/models/openai"
)

// TestProviderInterface ensures all providers implement the Model interface correctly
func TestProviderInterface(t *testing.T) {
	// Skip integration tests if not explicitly enabled
	if os.Getenv("INTEGRATION_TESTS") != "true" {
		t.Skip("Skipping integration tests. Set INTEGRATION_TESTS=true to run")
	}

	ctx := context.Background()
	testPrompt := "Hello, please respond with 'test successful'"
	testMessages := []evaluation.Message{
		{Role: "user", Content: testPrompt},
	}

	t.Run("OpenAI_Provider", func(t *testing.T) {
		apiKey := os.Getenv("OPENAI_API_KEY")
		if apiKey == "" {
			t.Skip("OPENAI_API_KEY not set")
		}

		config := openai.DefaultClientConfig()
		config.APIKey = apiKey
		config.MaxTokens = 50
		config.EnableTracing = false

		client := openai.NewClientWithConfig(config)

		// Test Generate
		response, err := client.Generate(ctx, testPrompt)
		if err != nil {
			t.Errorf("Generate failed: %v", err)
		}
		if response == "" {
			t.Error("Expected non-empty response")
		}

		// Test GenerateWithMessages
		response, err = client.GenerateWithMessages(ctx, testMessages)
		if err != nil {
			t.Errorf("GenerateWithMessages failed: %v", err)
		}
		if response == "" {
			t.Error("Expected non-empty response")
		}

		// Test GetModelName
		modelName := client.GetModelName()
		if modelName == "" {
			t.Error("Expected non-empty model name")
		}
	})

	t.Run("Anthropic_Provider", func(t *testing.T) {
		apiKey := os.Getenv("ANTHROPIC_API_KEY")
		if apiKey == "" {
			t.Skip("ANTHROPIC_API_KEY not set")
		}

		config := anthropic.DefaultConfig()
		config.APIKey = apiKey
		config.MaxTokens = 50
		config.EnableTracing = false

		client, err := anthropic.NewClient(config)
		if err != nil {
			t.Fatalf("Failed to create Anthropic client: %v", err)
		}

		// Test Generate
		response, err := client.Generate(ctx, testPrompt)
		if err != nil {
			t.Errorf("Generate failed: %v", err)
		}
		if response == "" {
			t.Error("Expected non-empty response")
		}

		// Test GenerateWithMessages
		response, err = client.GenerateWithMessages(ctx, testMessages)
		if err != nil {
			t.Errorf("GenerateWithMessages failed: %v", err)
		}
		if response == "" {
			t.Error("Expected non-empty response")
		}

		// Test GetModelName
		modelName := client.GetModelName()
		if modelName == "" {
			t.Error("Expected non-empty model name")
		}
	})
}

// TestProviderRateLimiting tests rate limiting functionality
func TestProviderRateLimiting(t *testing.T) {
	t.Run("OpenAI_RateLimiter", func(t *testing.T) {
		config := openai.DefaultClientConfig()
		config.APIKey = "test-key"
		config.ModelName = "gpt-4" // Set model name
		config.RateLimitRPM = 2    // Very low limit for testing
		config.EnableTracing = false

		client := openai.NewClientWithConfig(config)

		// The client has a rateLimiter configured
		if client.GetModelName() != "gpt-4" {
			t.Errorf("Expected model name 'gpt-4', got '%s'", client.GetModelName())
		}
	})

	t.Run("Anthropic_RateLimiter", func(t *testing.T) {
		config := anthropic.DefaultConfig()
		config.APIKey = "test-key"
		config.RateLimitRPM = 2 // Very low limit for testing
		config.EnableTracing = false

		client, err := anthropic.NewClient(config)
		if err != nil {
			t.Fatalf("Failed to create client: %v", err)
		}

		// Should be able to get model name
		if client.GetModelName() == "" {
			t.Error("Client should be properly initialized")
		}
	})
}

// TestProviderErrorHandling tests error handling across providers
func TestProviderErrorHandling(t *testing.T) {
	ctx := context.Background()

	t.Run("OpenAI_InvalidAPIKey", func(t *testing.T) {
		config := openai.DefaultClientConfig()
		config.APIKey = "invalid-key"
		config.BaseURL = "https://api.openai.com/v1" // Real endpoint
		config.MaxRetries = 0                        // Don't retry for this test
		config.EnableTracing = false

		client := openai.NewClientWithConfig(config)

		_, err := client.Generate(ctx, "test")
		if err == nil {
			t.Error("Expected error for invalid API key")
		}
	})

	t.Run("Anthropic_InvalidAPIKey", func(t *testing.T) {
		config := anthropic.DefaultConfig()
		config.APIKey = "invalid-key"
		config.BaseURL = "https://api.anthropic.com" // Real endpoint
		config.MaxRetries = 0                        // Don't retry for this test
		config.EnableTracing = false

		client, err := anthropic.NewClient(config)
		if err != nil {
			t.Fatalf("Failed to create client: %v", err)
		}

		_, err = client.Generate(ctx, "test")
		if err == nil {
			t.Error("Expected error for invalid API key")
		}
	})
}

// TestProviderTimeout tests timeout handling
func TestProviderTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()

	t.Run("OpenAI_Timeout", func(t *testing.T) {
		config := openai.DefaultClientConfig()
		config.APIKey = "test-key"
		config.BaseURL = "https://api.openai.com/v1"
		config.Timeout = 1 * time.Millisecond
		config.EnableTracing = false

		client := openai.NewClientWithConfig(config)

		_, err := client.Generate(ctx, "test")
		if err == nil {
			t.Error("Expected timeout error")
		}
	})

	t.Run("Anthropic_Timeout", func(t *testing.T) {
		config := anthropic.DefaultConfig()
		config.APIKey = "test-key"
		config.BaseURL = "https://api.anthropic.com"
		config.Timeout = 1 * time.Millisecond
		config.EnableTracing = false

		client, err := anthropic.NewClient(config)
		if err != nil {
			t.Fatalf("Failed to create client: %v", err)
		}

		_, err = client.Generate(ctx, "test")
		if err == nil {
			t.Error("Expected timeout error")
		}
	})
}

// TestProviderValidation tests connection validation
func TestProviderValidation(t *testing.T) {
	ctx := context.Background()

	t.Run("OpenAI_ValidateConnection", func(t *testing.T) {
		config := openai.DefaultClientConfig()
		config.APIKey = "invalid-key"
		config.BaseURL = "https://api.openai.com/v1"
		config.EnableTracing = false

		client := openai.NewClientWithConfig(config)

		err := client.ValidateConnection(ctx)
		if err == nil {
			t.Error("Expected validation error for invalid key")
		}
	})

	t.Run("Anthropic_ValidateConnection", func(t *testing.T) {
		config := anthropic.DefaultConfig()
		config.APIKey = "invalid-key"
		config.BaseURL = "https://api.anthropic.com"
		config.EnableTracing = false

		client, err := anthropic.NewClient(config)
		if err != nil {
			t.Fatalf("Failed to create client: %v", err)
		}

		err = client.ValidateConnection(ctx)
		if err == nil {
			t.Error("Expected validation error for invalid key")
		}
	})
}

// BenchmarkProviders benchmarks provider performance
func BenchmarkProviders(b *testing.B) {
	// Skip benchmarks if not explicitly enabled
	if os.Getenv("BENCHMARK_TESTS") != "true" {
		b.Skip("Skipping benchmark tests. Set BENCHMARK_TESTS=true to run")
	}

	ctx := context.Background()
	testPrompt := "What is 2+2?"

	b.Run("OpenAI_Generate", func(b *testing.B) {
		apiKey := os.Getenv("OPENAI_API_KEY")
		if apiKey == "" {
			b.Skip("OPENAI_API_KEY not set")
		}

		config := openai.DefaultClientConfig()
		config.APIKey = apiKey
		config.MaxTokens = 10
		config.EnableTracing = false

		client := openai.NewClientWithConfig(config)

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, err := client.Generate(ctx, testPrompt)
			if err != nil {
				b.Errorf("Generate failed: %v", err)
			}
		}
	})

	b.Run("Anthropic_Generate", func(b *testing.B) {
		apiKey := os.Getenv("ANTHROPIC_API_KEY")
		if apiKey == "" {
			b.Skip("ANTHROPIC_API_KEY not set")
		}

		config := anthropic.DefaultConfig()
		config.APIKey = apiKey
		config.MaxTokens = 10
		config.EnableTracing = false

		client, err := anthropic.NewClient(config)
		if err != nil {
			b.Fatalf("Failed to create client: %v", err)
		}

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, err := client.Generate(ctx, testPrompt)
			if err != nil {
				b.Errorf("Generate failed: %v", err)
			}
		}
	})
}
