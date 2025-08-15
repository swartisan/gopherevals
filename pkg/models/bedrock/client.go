// Package bedrock provides AWS Bedrock client implementation for the
// GopherEvals framework. It integrates with AWS Bedrock's foundation models
// using the Converse API for standardized message-based interactions.
//
// The client implements the evaluation.Model interface and handles AWS credential
// management, region configuration, and automatic request/response formatting
// for various Bedrock foundation models.
//
// Supported models include Anthropic, Amazon Titan, Cohere Command,
// and other foundation models available in AWS Bedrock.
//
// Example usage:
//
//	client, err := bedrock.NewClient("us-east-1", "amazon.titan-text-express-v1")
//	if err != nil {
//		log.Fatal(err)
//	}
//	response, err := client.Generate(ctx, "Explain quantum computing")
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Println(response)
package bedrock

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// Config holds configuration for the Bedrock client
type Config struct {
	Region          string `yaml:"region" json:"region"`
	ModelID         string `yaml:"model" json:"model"`
	MaxTokens       int    `yaml:"max_tokens" json:"max_tokens"`
	Profile         string `yaml:"profile,omitempty" json:"profile,omitempty"`
	AccessKeyID     string `yaml:"access_key_id,omitempty" json:"access_key_id,omitempty"`
	SecretAccessKey string `yaml:"secret_access_key,omitempty" json:"secret_access_key,omitempty"`
	SessionToken    string `yaml:"session_token,omitempty" json:"session_token,omitempty"`
}

// Client implements the Model interface for AWS Bedrock
type Client struct {
	client  *bedrockruntime.Client
	modelID string
	region  string
}

// NewClient creates a new Bedrock client
func NewClient(region, modelID string) (*Client, error) {
	cfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithRegion(region),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	client := bedrockruntime.NewFromConfig(cfg)

	return &Client{
		client:  client,
		modelID: modelID,
		region:  region,
	}, nil
}

// NewClientFromConfig creates a new Bedrock client from a Config struct
func NewClientFromConfig(cfg Config) (*Client, error) {
	awsConfigOpts := []func(*config.LoadOptions) error{
		config.WithRegion(cfg.Region),
	}

	// Add profile if specified
	if cfg.Profile != "" {
		awsConfigOpts = append(awsConfigOpts, config.WithSharedConfigProfile(cfg.Profile))
	}

	// Load AWS configuration
	awsCfg, err := config.LoadDefaultConfig(context.Background(), awsConfigOpts...)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	// Override credentials if provided explicitly
	if cfg.AccessKeyID != "" && cfg.SecretAccessKey != "" {
		awsCfg.Credentials = aws.CredentialsProviderFunc(func(ctx context.Context) (aws.Credentials, error) {
			return aws.Credentials{
				AccessKeyID:     cfg.AccessKeyID,
				SecretAccessKey: cfg.SecretAccessKey,
				SessionToken:    cfg.SessionToken,
			}, nil
		})
	}

	return NewClientWithConfig(awsCfg, cfg.ModelID), nil
}

// NewClientWithConfig creates a new Bedrock client with custom AWS config
func NewClientWithConfig(cfg aws.Config, modelID string) *Client {
	client := bedrockruntime.NewFromConfig(cfg)

	return &Client{
		client:  client,
		modelID: modelID,
		region:  cfg.Region,
	}
}

// Generate implements the Model interface
func (c *Client) Generate(ctx context.Context, prompt string) (string, error) {
	messages := []evaluation.Message{
		{Role: "user", Content: prompt},
	}
	return c.GenerateWithMessages(ctx, messages)
}

// GenerateWithMessages implements the Model interface for message-based interactions
func (c *Client) GenerateWithMessages(ctx context.Context, messages []evaluation.Message) (string, error) {
	// Convert messages to Bedrock format
	bedrockMessages := make([]types.Message, 0, len(messages))

	for _, msg := range messages {
		// Map roles appropriately
		role := types.ConversationRole(msg.Role)
		if msg.Role == "system" {
			// Handle system messages as user messages with a prefix
			// since Bedrock Converse API doesn't have a system role
			role = types.ConversationRoleUser
			msg.Content = fmt.Sprintf("[System]: %s", msg.Content)
		}

		bedrockMsg := types.Message{
			Role: role,
			Content: []types.ContentBlock{
				&types.ContentBlockMemberText{
					Value: msg.Content,
				},
			},
		}
		bedrockMessages = append(bedrockMessages, bedrockMsg)
	}

	// Create the Converse API request
	input := &bedrockruntime.ConverseInput{
		ModelId:  aws.String(c.modelID),
		Messages: bedrockMessages,
	}

	// Call the Converse API
	output, err := c.client.Converse(ctx, input)
	if err != nil {
		return "", fmt.Errorf("bedrock converse API call failed: %w", err)
	}

	// Extract the response content
	if output.Output == nil {
		return "", fmt.Errorf("no output returned from Bedrock")
	}

	// Type assert to get the message output
	messageOutput, ok := output.Output.(*types.ConverseOutputMemberMessage)
	if !ok {
		return "", fmt.Errorf("unexpected output type from Bedrock")
	}

	// Extract text from content blocks
	var responseText string
	for _, content := range messageOutput.Value.Content {
		if textContent, ok := content.(*types.ContentBlockMemberText); ok {
			responseText += textContent.Value
		}
	}

	if responseText == "" {
		return "", fmt.Errorf("no text content in Bedrock response")
	}

	return responseText, nil
}

// GetModelName returns the name of the model
func (c *Client) GetModelName() string {
	return c.modelID
}

// GetUsage returns token usage from the last API call
func (c *Client) GetUsage(ctx context.Context, messages []evaluation.Message) (*Usage, error) {
	// Convert messages to Bedrock format
	bedrockMessages := make([]types.Message, 0, len(messages))

	for _, msg := range messages {
		role := types.ConversationRole(msg.Role)
		if msg.Role == "system" {
			role = types.ConversationRoleUser
			msg.Content = fmt.Sprintf("[System]: %s", msg.Content)
		}

		bedrockMsg := types.Message{
			Role: role,
			Content: []types.ContentBlock{
				&types.ContentBlockMemberText{
					Value: msg.Content,
				},
			},
		}
		bedrockMessages = append(bedrockMessages, bedrockMsg)
	}

	// Create the Converse API request
	input := &bedrockruntime.ConverseInput{
		ModelId:  aws.String(c.modelID),
		Messages: bedrockMessages,
	}

	// Call the Converse API
	output, err := c.client.Converse(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("bedrock converse API call failed: %w", err)
	}

	// Extract usage information
	if output.Usage == nil {
		return &Usage{}, nil
	}

	usage := &Usage{
		InputTokens:  int(aws.ToInt32(output.Usage.InputTokens)),
		OutputTokens: int(aws.ToInt32(output.Usage.OutputTokens)),
		TotalTokens:  int(aws.ToInt32(output.Usage.TotalTokens)),
	}

	return usage, nil
}

// Usage represents token usage information for Bedrock
type Usage struct {
	InputTokens  int
	OutputTokens int
	TotalTokens  int
}

// ToMap converts usage statistics to a map suitable for tracing and logging
func (u *Usage) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"input_tokens":  u.InputTokens,
		"output_tokens": u.OutputTokens,
		"total_tokens":  u.TotalTokens,
	}
}
