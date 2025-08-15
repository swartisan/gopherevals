package models

import (
	"context"
	"testing"

	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/models/gemini"
	"github.com/swartisan/gopherevals/pkg/models/openai"
)

// TestProviderModelNames ensures providers return correct model names
func TestProviderModelNames(t *testing.T) {
	testCases := []struct {
		name          string
		setupProvider func() (evaluation.Model, error)
		expectedModel string
	}{
		{
			name: "OpenAI_GPT4",
			setupProvider: func() (evaluation.Model, error) {
				config := openai.DefaultClientConfig()
				config.APIKey = "test-key"
				config.ModelName = "gpt-4"
				config.EnableTracing = false
				return openai.NewClientWithConfig(config), nil
			},
			expectedModel: "gpt-4",
		},
		{
			name: "OpenAI_GPT35Turbo",
			setupProvider: func() (evaluation.Model, error) {
				config := openai.DefaultClientConfig()
				config.APIKey = "test-key"
				config.ModelName = "gpt-3.5-turbo"
				config.EnableTracing = false
				return openai.NewClientWithConfig(config), nil
			},
			expectedModel: "gpt-3.5-turbo",
		},
		{
			name: "Gemini_GeminiPro",
			setupProvider: func() (evaluation.Model, error) {
				config := gemini.Config{}
				config.APIKey = "test-key"
				config.Model = "gemini-pro"
				return gemini.NewClient(config)
			},
			expectedModel: "gemini-pro",
		},
		{
			name: "Gemini_GeminiProVision",
			setupProvider: func() (evaluation.Model, error) {
				config := gemini.Config{}
				config.APIKey = "test-key"
				config.Model = "gemini-pro-vision"
				return gemini.NewClient(config)
			},
			expectedModel: "gemini-pro-vision",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			provider, err := tc.setupProvider()
			if err != nil {
				t.Fatalf("Failed to setup provider: %v", err)
			}

			modelName := provider.GetModelName()
			if modelName != tc.expectedModel {
				t.Errorf("Expected model name %s, got %s", tc.expectedModel, modelName)
			}
		})
	}
}

// TestProviderCancellation tests context cancellation handling
func TestProviderCancellation(t *testing.T) {
	// Create a context that's already cancelled
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	t.Run("OpenAI_CancelledContext", func(t *testing.T) {
		config := openai.DefaultClientConfig()
		config.APIKey = "test-key"
		config.EnableTracing = false
		config.MaxRetries = 0

		client := openai.NewClientWithConfig(config)

		_, err := client.Generate(ctx, "test")
		if err == nil {
			t.Error("Expected error for cancelled context")
		}
		if err != context.Canceled {
			t.Logf("Error might be wrapped: %v", err)
		}
	})

	t.Run("Gemini_CancelledContext", func(t *testing.T) {
		config := gemini.Config{}
		config.APIKey = "test-key"
		config.MaxRetries = 0

		client, err := gemini.NewClient(config)
		if err != nil {
			t.Fatalf("Failed to create client: %v", err)
		}

		_, err = client.Generate(ctx, "test")
		if err == nil {
			t.Error("Expected error for cancelled context")
		}
		if err != context.Canceled {
			t.Logf("Error might be wrapped: %v", err)
		}
	})
}
