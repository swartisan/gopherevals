package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

const (
	defaultBaseURL     = "https://generativelanguage.googleapis.com"
	defaultVertexURL   = "https://us-central1-aiplatform.googleapis.com"
	defaultUserAgent   = "gopherevals/1.0"
	defaultModel       = "gemini-pro"
	defaultMaxTokens   = 1000
	defaultTemperature = 0.9
	defaultTopP        = 1.0
	defaultTopK        = 1
)

// Client represents a Google Gemini API client
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	tracer     trace.Tracer
	config     Config
	isVertex   bool
	projectID  string
	location   string
}

// Config holds configuration for the Gemini client
type Config struct {
	BaseURL       string        `yaml:"base_url" json:"base_url"`
	APIKey        string        `yaml:"api_key" json:"api_key"`
	Model         string        `yaml:"model" json:"model"`
	MaxTokens     int           `yaml:"max_tokens" json:"max_tokens"`
	Temperature   float64       `yaml:"temperature" json:"temperature"`
	TopP          float64       `yaml:"top_p" json:"top_p"`
	TopK          int           `yaml:"top_k" json:"top_k"`
	StopSequences []string      `yaml:"stop_sequences" json:"stop_sequences"`
	Timeout       time.Duration `yaml:"timeout" json:"timeout"`
	MaxRetries    int           `yaml:"max_retries" json:"max_retries"`
	RetryDelay    time.Duration `yaml:"retry_delay" json:"retry_delay"`

	// Vertex AI specific
	UseVertex bool   `yaml:"use_vertex" json:"use_vertex"`
	ProjectID string `yaml:"project_id" json:"project_id"`
	Location  string `yaml:"location" json:"location"`
}

// Request represents a Gemini API request
type Request struct {
	Contents         []Content         `json:"contents"`
	GenerationConfig *GenerationConfig `json:"generationConfig,omitempty"`
	SafetySettings   []SafetySetting   `json:"safetySettings,omitempty"`
}

// Content represents message content
type Content struct {
	Parts []Part `json:"parts"`
	Role  string `json:"role,omitempty"`
}

// Part represents a part of the message content
type Part struct {
	Text string `json:"text"`
}

// GenerationConfig holds generation parameters
type GenerationConfig struct {
	MaxOutputTokens int      `json:"maxOutputTokens,omitempty"`
	Temperature     float64  `json:"temperature,omitempty"`
	TopP            float64  `json:"topP,omitempty"`
	TopK            int      `json:"topK,omitempty"`
	StopSequences   []string `json:"stopSequences,omitempty"`
}

// SafetySetting represents a safety setting
type SafetySetting struct {
	Category  string `json:"category"`
	Threshold string `json:"threshold"`
}

// Response represents a Gemini API response
type Response struct {
	Candidates     []Candidate    `json:"candidates"`
	PromptFeedback PromptFeedback `json:"promptFeedback,omitempty"`
	UsageMetadata  UsageMetadata  `json:"usageMetadata,omitempty"`
}

// Candidate represents a response candidate
type Candidate struct {
	Content       Content        `json:"content"`
	FinishReason  string         `json:"finishReason"`
	Index         int            `json:"index"`
	SafetyRatings []SafetyRating `json:"safetyRatings,omitempty"`
}

// SafetyRating represents a safety rating
type SafetyRating struct {
	Category    string `json:"category"`
	Probability string `json:"probability"`
}

// PromptFeedback represents feedback about the prompt
type PromptFeedback struct {
	BlockReason   string         `json:"blockReason,omitempty"`
	SafetyRatings []SafetyRating `json:"safetyRatings,omitempty"`
}

// UsageMetadata represents usage information
type UsageMetadata struct {
	PromptTokenCount     int `json:"promptTokenCount"`
	CandidatesTokenCount int `json:"candidatesTokenCount"`
	TotalTokenCount      int `json:"totalTokenCount"`
}

// Error represents a Gemini API error
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Status  string `json:"status"`
}

func (e Error) Error() string {
	return fmt.Sprintf("gemini: %d %s: %s", e.Code, e.Status, e.Message)
}

// ErrorResponse represents an error response from the API
type ErrorResponse struct {
	Error Error `json:"error"`
}

// NewClient creates a new Gemini client
func NewClient(config Config) (*Client, error) {
	if config.UseVertex {
		if config.ProjectID == "" {
			return nil, fmt.Errorf("gemini: project_id is required for Vertex AI")
		}
		if config.Location == "" {
			config.Location = "us-central1"
		}
	} else {
		if config.APIKey == "" {
			return nil, fmt.Errorf("gemini: API key is required")
		}
	}

	if config.BaseURL == "" {
		if config.UseVertex {
			config.BaseURL = defaultVertexURL
		} else {
			config.BaseURL = defaultBaseURL
		}
	}

	if config.Model == "" {
		config.Model = defaultModel
	}

	if config.MaxTokens == 0 {
		config.MaxTokens = defaultMaxTokens
	}

	if config.Temperature == 0 {
		config.Temperature = defaultTemperature
	}

	if config.TopP == 0 {
		config.TopP = defaultTopP
	}

	if config.TopK == 0 {
		config.TopK = defaultTopK
	}

	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	if config.MaxRetries == 0 {
		config.MaxRetries = 3
	}

	if config.RetryDelay == 0 {
		config.RetryDelay = time.Second
	}

	httpClient := &http.Client{
		Timeout: config.Timeout,
	}

	tracer := otel.Tracer("gopherevals.gemini")

	return &Client{
		baseURL:    config.BaseURL,
		apiKey:     config.APIKey,
		httpClient: httpClient,
		tracer:     tracer,
		config:     config,
		isVertex:   config.UseVertex,
		projectID:  config.ProjectID,
		location:   config.Location,
	}, nil
}

// Generate implements the evaluation.Model interface
func (c *Client) Generate(ctx context.Context, prompt string) (string, error) {
	return c.GenerateWithOptions(ctx, prompt, GenerateOptions{})
}

// GenerateWithMessages implements the evaluation.Model interface
func (c *Client) GenerateWithMessages(ctx context.Context, messages []evaluation.Message) (string, error) {
	// Convert evaluation.Message to Gemini Content format
	var contents []Content

	for _, msg := range messages {
		role := msg.Role
		if role == "assistant" {
			role = "model"
		}

		content := Content{
			Parts: []Part{{Text: msg.Content}},
			Role:  role,
		}
		contents = append(contents, content)
	}

	return c.generateFromContents(ctx, contents, GenerateOptions{})
}

// GetModelName implements the evaluation.Model interface
func (c *Client) GetModelName() string {
	return c.config.Model
}

// GenerateOptions holds additional options for text generation
type GenerateOptions struct {
	MaxTokens      int
	Temperature    float64
	TopP           float64
	TopK           int
	StopSequences  []string
	SafetySettings []SafetySetting
}

// GenerateWithOptions generates text with additional options
func (c *Client) GenerateWithOptions(ctx context.Context, prompt string, options GenerateOptions) (string, error) {
	contents := []Content{
		{
			Parts: []Part{{Text: prompt}},
		},
	}

	return c.generateFromContents(ctx, contents, options)
}

// generateFromContents generates text from content array
func (c *Client) generateFromContents(ctx context.Context, contents []Content, options GenerateOptions) (string, error) {
	ctx, span := c.tracer.Start(ctx, "llm.call")
	defer span.End()

	// Set span attributes for OpenInference
	span.SetAttributes(
		attribute.String("llm.vendor", "google"),
		attribute.String("llm.model_name", c.config.Model),
	)

	// Build request
	req := Request{
		Contents: contents,
		GenerationConfig: &GenerationConfig{
			MaxOutputTokens: c.config.MaxTokens,
			Temperature:     c.config.Temperature,
			TopP:            c.config.TopP,
			TopK:            c.config.TopK,
			StopSequences:   c.config.StopSequences,
		},
	}

	// Apply options
	if options.MaxTokens > 0 {
		req.GenerationConfig.MaxOutputTokens = options.MaxTokens
	}
	if options.Temperature > 0 {
		req.GenerationConfig.Temperature = options.Temperature
	}
	if options.TopP > 0 {
		req.GenerationConfig.TopP = options.TopP
	}
	if options.TopK > 0 {
		req.GenerationConfig.TopK = options.TopK
	}
	if len(options.StopSequences) > 0 {
		req.GenerationConfig.StopSequences = options.StopSequences
	}
	if len(options.SafetySettings) > 0 {
		req.SafetySettings = options.SafetySettings
	}

	// Add input messages to span
	inputMessages, _ := json.Marshal(contents)
	span.SetAttributes(attribute.String("llm.input_messages", string(inputMessages)))

	// Make request with retries
	var response *Response
	var err error

	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		response, err = c.makeRequest(ctx, req)
		if err == nil {
			break
		}

		if attempt < c.config.MaxRetries {
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(c.config.RetryDelay * time.Duration(attempt+1)):
				// Exponential backoff
			}
		}
	}

	if err != nil {
		span.RecordError(err)
		return "", err
	}

	// Extract response text
	var responseText string
	if len(response.Candidates) > 0 && len(response.Candidates[0].Content.Parts) > 0 {
		responseText = response.Candidates[0].Content.Parts[0].Text
	}

	// Add output messages and usage to span
	outputMessages, _ := json.Marshal([]Content{{Parts: []Part{{Text: responseText}}, Role: "model"}})
	span.SetAttributes(
		attribute.String("llm.output_messages", string(outputMessages)),
		attribute.Int("llm.usage.prompt_tokens", response.UsageMetadata.PromptTokenCount),
		attribute.Int("llm.usage.completion_tokens", response.UsageMetadata.CandidatesTokenCount),
		attribute.Int("llm.usage.total_tokens", response.UsageMetadata.TotalTokenCount),
	)

	return responseText, nil
}

// makeRequest makes a single HTTP request to the Gemini API
func (c *Client) makeRequest(ctx context.Context, req Request) (*Response, error) {
	// Marshal request
	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("gemini: failed to marshal request: %w", err)
	}

	// Build URL
	var url string
	if c.isVertex {
		url = fmt.Sprintf("%s/v1/projects/%s/locations/%s/publishers/google/models/%s:generateContent",
			c.baseURL, c.projectID, c.location, c.config.Model)
	} else {
		url = fmt.Sprintf("%s/v1beta/models/%s:generateContent", c.baseURL, c.config.Model)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("gemini: failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", defaultUserAgent)

	if c.isVertex {
		// For Vertex AI, authentication would typically use OAuth2 or service account keys
		// This is a simplified implementation - in production, use proper Google Cloud auth
		if c.apiKey != "" {
			httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
		}
	} else {
		// For Gemini API, add API key to URL
		q := httpReq.URL.Query()
		q.Add("key", c.apiKey)
		httpReq.URL.RawQuery = q.Encode()
	}

	// Make request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("gemini: request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("gemini: failed to read response: %w", err)
	}

	// Handle error responses
	if resp.StatusCode != http.StatusOK {
		var errorResp ErrorResponse
		if err := json.Unmarshal(respBody, &errorResp); err != nil {
			return nil, fmt.Errorf("gemini: HTTP %d: %s", resp.StatusCode, string(respBody))
		}
		return nil, errorResp.Error
	}

	// Parse successful response
	var response Response
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("gemini: failed to unmarshal response: %w", err)
	}

	// Check for blocked content
	if len(response.Candidates) == 0 {
		return nil, fmt.Errorf("gemini: no candidates returned, possibly due to safety filters")
	}

	if response.Candidates[0].FinishReason == "SAFETY" {
		return nil, fmt.Errorf("gemini: content blocked by safety filters")
	}

	return &response, nil
}

// GetModelInfo returns information about the configured model
func (c *Client) GetModelInfo() evaluation.ModelInfo {
	provider := "google"
	if c.isVertex {
		provider = "vertex"
	}

	return evaluation.ModelInfo{
		Provider:     provider,
		Name:         c.config.Model,
		Type:         "chat",
		MaxTokens:    c.config.MaxTokens,
		Capabilities: []string{"chat", "text-generation", "safety-filtering"},
	}
}

// ValidateConfig validates the client configuration
func (c *Client) ValidateConfig() error {
	if c.isVertex {
		if c.projectID == "" {
			return fmt.Errorf("gemini: project_id is required for Vertex AI")
		}
	} else {
		if c.apiKey == "" {
			return fmt.Errorf("gemini: API key is required")
		}
	}

	if c.config.MaxTokens <= 0 {
		return fmt.Errorf("gemini: max_tokens must be positive")
	}

	if c.config.Temperature < 0 || c.config.Temperature > 1 {
		return fmt.Errorf("gemini: temperature must be between 0 and 1")
	}

	if c.config.TopP < 0 || c.config.TopP > 1 {
		return fmt.Errorf("gemini: top_p must be between 0 and 1")
	}

	if c.config.TopK <= 0 {
		return fmt.Errorf("gemini: top_k must be positive")
	}

	return nil
}

// Close cleans up the client resources
func (c *Client) Close() error {
	// Close HTTP client connections
	if transport, ok := c.httpClient.Transport.(*http.Transport); ok {
		transport.CloseIdleConnections()
	}
	return nil
}

// GetSupportedModels returns a list of supported Gemini models
func GetSupportedModels() []string {
	return []string{
		"gemini-pro",
		"gemini-pro-vision",
		"gemini-ultra",
		"gemini-1.0-pro",
		"gemini-1.0-pro-vision",
		"gemini-1.5-pro",
		"gemini-1.5-flash",
	}
}

// CreateDefaultSafetySettings returns default safety settings
func CreateDefaultSafetySettings() []SafetySetting {
	return []SafetySetting{
		{Category: "HARM_CATEGORY_HATE_SPEECH", Threshold: "BLOCK_MEDIUM_AND_ABOVE"},
		{Category: "HARM_CATEGORY_DANGEROUS_CONTENT", Threshold: "BLOCK_MEDIUM_AND_ABOVE"},
		{Category: "HARM_CATEGORY_SEXUALLY_EXPLICIT", Threshold: "BLOCK_MEDIUM_AND_ABOVE"},
		{Category: "HARM_CATEGORY_HARASSMENT", Threshold: "BLOCK_MEDIUM_AND_ABOVE"},
	}
}
