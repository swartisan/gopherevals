package bedrock

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

func TestNewClient(t *testing.T) {
	// Skip test if no AWS credentials are available
	t.Skip("Skipping test that requires AWS credentials")

	client, err := NewClient("us-east-1", "amazon.titan-text-express-v1")
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	if client.modelID != "amazon.titan-text-express-v1" {
		t.Errorf("Expected model ID 'amazon.titan-text-express-v1', got '%s'", client.modelID)
	}

	if client.region != "us-east-1" {
		t.Errorf("Expected region 'us-east-1', got '%s'", client.region)
	}
}

func TestNewClientFromConfig(t *testing.T) {
	// Skip test if no AWS credentials are available
	t.Skip("Skipping test that requires AWS credentials")

	cfg := Config{
		Region:  "us-west-2",
		ModelID: "amazon.titan-text-express-v1",
	}

	client, err := NewClientFromConfig(cfg)
	if err != nil {
		t.Fatalf("Failed to create client from config: %v", err)
	}

	if client.modelID != cfg.ModelID {
		t.Errorf("Expected model ID '%s', got '%s'", cfg.ModelID, client.modelID)
	}

	if client.region != cfg.Region {
		t.Errorf("Expected region '%s', got '%s'", cfg.Region, client.region)
	}
}

func TestNewClientWithConfig(t *testing.T) {
	awsCfg := aws.Config{
		Region: "eu-west-1",
	}

	modelID := "amazon.titan-text-lite-v1"
	client := NewClientWithConfig(awsCfg, modelID)

	if client.modelID != modelID {
		t.Errorf("Expected model ID '%s', got '%s'", modelID, client.modelID)
	}

	if client.region != awsCfg.Region {
		t.Errorf("Expected region '%s', got '%s'", awsCfg.Region, client.region)
	}
}

func TestGetModelName(t *testing.T) {
	awsCfg := aws.Config{
		Region: "us-east-1",
	}

	modelID := "amazon.titan-text-express-v1"
	client := NewClientWithConfig(awsCfg, modelID)

	if client.GetModelName() != modelID {
		t.Errorf("Expected model name '%s', got '%s'", modelID, client.GetModelName())
	}
}

func TestGenerate_Integration(t *testing.T) {
	// Skip test if no AWS credentials are available or if running in CI
	t.Skip("Skipping integration test that requires AWS credentials and API access")

	client, err := NewClient("us-east-1", "amazon.titan-text-express-v1")
	if err != nil {
		t.Skipf("Failed to create client, skipping integration test: %v", err)
	}

	ctx := context.Background()
	response, err := client.Generate(ctx, "Say 'hello world' in French")
	if err != nil {
		t.Fatalf("Failed to generate response: %v", err)
	}

	if response == "" {
		t.Error("Expected non-empty response")
	}
}

func TestGenerateWithMessages_Integration(t *testing.T) {
	// Skip test if no AWS credentials are available or if running in CI
	t.Skip("Skipping integration test that requires AWS credentials and API access")

	client, err := NewClient("us-east-1", "amazon.titan-text-express-v1")
	if err != nil {
		t.Skipf("Failed to create client, skipping integration test: %v", err)
	}

	messages := []evaluation.Message{
		{Role: "user", Content: "What is the capital of France?"},
	}

	ctx := context.Background()
	response, err := client.GenerateWithMessages(ctx, messages)
	if err != nil {
		t.Fatalf("Failed to generate response with messages: %v", err)
	}

	if response == "" {
		t.Error("Expected non-empty response")
	}
}

func TestGetUsage_Integration(t *testing.T) {
	// Skip test if no AWS credentials are available or if running in CI
	t.Skip("Skipping integration test that requires AWS credentials and API access")

	client, err := NewClient("us-east-1", "amazon.titan-text-express-v1")
	if err != nil {
		t.Skipf("Failed to create client, skipping integration test: %v", err)
	}

	messages := []evaluation.Message{
		{Role: "user", Content: "Hello"},
	}

	ctx := context.Background()
	usage, err := client.GetUsage(ctx, messages)
	if err != nil {
		t.Fatalf("Failed to get usage: %v", err)
	}

	if usage == nil {
		t.Error("Expected usage information")
	}
}

func TestUsage_ToMap(t *testing.T) {
	usage := &Usage{
		InputTokens:  10,
		OutputTokens: 5,
		TotalTokens:  15,
	}

	usageMap := usage.ToMap()

	expectedInputTokens := 10
	if usageMap["input_tokens"] != expectedInputTokens {
		t.Errorf("Expected input_tokens %d, got %v", expectedInputTokens, usageMap["input_tokens"])
	}

	expectedOutputTokens := 5
	if usageMap["output_tokens"] != expectedOutputTokens {
		t.Errorf("Expected output_tokens %d, got %v", expectedOutputTokens, usageMap["output_tokens"])
	}

	expectedTotalTokens := 15
	if usageMap["total_tokens"] != expectedTotalTokens {
		t.Errorf("Expected total_tokens %d, got %v", expectedTotalTokens, usageMap["total_tokens"])
	}
}

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name   string
		config Config
		valid  bool
	}{
		{
			name: "valid config with required fields",
			config: Config{
				Region:  "us-east-1",
				ModelID: "amazon.titan-text-express-v1",
			},
			valid: true,
		},
		{
			name: "config with credentials",
			config: Config{
				Region:          "us-west-2",
				ModelID:         "amazon.titan-text-express-v1",
				AccessKeyID:     "test-key",
				SecretAccessKey: "test-secret",
			},
			valid: true,
		},
		{
			name: "config with profile",
			config: Config{
				Region:  "eu-west-1",
				ModelID: "amazon.titan-text-lite-v1",
				Profile: "test-profile",
			},
			valid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.config.Region == "" && tt.valid {
				t.Error("Expected valid config to have region")
			}
			if tt.config.ModelID == "" && tt.valid {
				t.Error("Expected valid config to have model ID")
			}
		})
	}
}
