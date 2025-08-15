package huggingface

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

const (
	defaultBaseURL   = "https://api-inference.huggingface.co"
	defaultUserAgent = "gopherevals/1.0"
	defaultModel     = "microsoft/DialoGPT-large"
)

// Client represents a HuggingFace Inference API client
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	tracer     trace.Tracer
	config     Config
}

// Config holds configuration for the HuggingFace client
type Config struct {
	BaseURL           string        `yaml:"base_url" json:"base_url"`
	APIKey            string        `yaml:"api_key" json:"api_key"`
	Model             string        `yaml:"model" json:"model"`
	MaxLength         int           `yaml:"max_length" json:"max_length"`
	MaxNewTokens      int           `yaml:"max_new_tokens" json:"max_new_tokens"`
	MinLength         int           `yaml:"min_length" json:"min_length"`
	DoSample          bool          `yaml:"do_sample" json:"do_sample"`
	EarlyStopping     bool          `yaml:"early_stopping" json:"early_stopping"`
	NumBeams          int           `yaml:"num_beams" json:"num_beams"`
	Temperature       float64       `yaml:"temperature" json:"temperature"`
	TopK              int           `yaml:"top_k" json:"top_k"`
	TopP              float64       `yaml:"top_p" json:"top_p"`
	TypicalP          float64       `yaml:"typical_p" json:"typical_p"`
	RepetitionPenalty float64       `yaml:"repetition_penalty" json:"repetition_penalty"`
	LengthPenalty     float64       `yaml:"length_penalty" json:"length_penalty"`
	NoRepeatNgramSize int           `yaml:"no_repeat_ngram_size" json:"no_repeat_ngram_size"`
	PadTokenID        int           `yaml:"pad_token_id" json:"pad_token_id"`
	EosTokenID        int           `yaml:"eos_token_id" json:"eos_token_id"`
	UseCache          bool          `yaml:"use_cache" json:"use_cache"`
	WaitForModel      bool          `yaml:"wait_for_model" json:"wait_for_model"`
	Seed              int           `yaml:"seed" json:"seed"`
	StopSequences     []string      `yaml:"stop_sequences" json:"stop_sequences"`
	Timeout           time.Duration `yaml:"timeout" json:"timeout"`
	MaxRetries        int           `yaml:"max_retries" json:"max_retries"`
	RetryDelay        time.Duration `yaml:"retry_delay" json:"retry_delay"`

	// Task-specific settings
	Task                      string `yaml:"task" json:"task"` // "text-generation", "conversational", "text2text-generation"
	ReturnFullText            bool   `yaml:"return_full_text" json:"return_full_text"`
	CleanUpTokenizationSpaces bool   `yaml:"clean_up_tokenization_spaces" json:"clean_up_tokenization_spaces"`
}

// TextGenerationRequest represents a text generation request
type TextGenerationRequest struct {
	Inputs     string            `json:"inputs"`
	Parameters TextGenParameters `json:"parameters,omitempty"`
	Options    RequestOptions    `json:"options,omitempty"`
}

// ConversationalRequest represents a conversational request
type ConversationalRequest struct {
	Inputs     ConversationalInputs     `json:"inputs"`
	Parameters ConversationalParameters `json:"parameters,omitempty"`
	Options    RequestOptions           `json:"options,omitempty"`
}

// Text2TextRequest represents a text-to-text generation request
type Text2TextRequest struct {
	Inputs     string              `json:"inputs"`
	Parameters Text2TextParameters `json:"parameters,omitempty"`
	Options    RequestOptions      `json:"options,omitempty"`
}

// TextGenParameters holds text generation parameters
type TextGenParameters struct {
	MaxLength                 int      `json:"max_length,omitempty"`
	MaxNewTokens              int      `json:"max_new_tokens,omitempty"`
	MinLength                 int      `json:"min_length,omitempty"`
	DoSample                  bool     `json:"do_sample,omitempty"`
	EarlyStopping             bool     `json:"early_stopping,omitempty"`
	NumBeams                  int      `json:"num_beams,omitempty"`
	Temperature               float64  `json:"temperature,omitempty"`
	TopK                      int      `json:"top_k,omitempty"`
	TopP                      float64  `json:"top_p,omitempty"`
	TypicalP                  float64  `json:"typical_p,omitempty"`
	RepetitionPenalty         float64  `json:"repetition_penalty,omitempty"`
	LengthPenalty             float64  `json:"length_penalty,omitempty"`
	NoRepeatNgramSize         int      `json:"no_repeat_ngram_size,omitempty"`
	PadTokenID                int      `json:"pad_token_id,omitempty"`
	EosTokenID                int      `json:"eos_token_id,omitempty"`
	UseCache                  bool     `json:"use_cache,omitempty"`
	Seed                      int      `json:"seed,omitempty"`
	StopSequences             []string `json:"stop_sequences,omitempty"`
	ReturnFullText            bool     `json:"return_full_text,omitempty"`
	CleanUpTokenizationSpaces bool     `json:"clean_up_tokenization_spaces,omitempty"`
}

// ConversationalInputs holds conversational inputs
type ConversationalInputs struct {
	PastUserInputs     []string `json:"past_user_inputs,omitempty"`
	GeneratedResponses []string `json:"generated_responses,omitempty"`
	Text               string   `json:"text"`
}

// ConversationalParameters holds conversational parameters
type ConversationalParameters struct {
	MinLength         int     `json:"min_length,omitempty"`
	MaxLength         int     `json:"max_length,omitempty"`
	MaxNewTokens      int     `json:"max_new_tokens,omitempty"`
	DoSample          bool    `json:"do_sample,omitempty"`
	EarlyStopping     bool    `json:"early_stopping,omitempty"`
	NumBeams          int     `json:"num_beams,omitempty"`
	Temperature       float64 `json:"temperature,omitempty"`
	TopK              int     `json:"top_k,omitempty"`
	TopP              float64 `json:"top_p,omitempty"`
	RepetitionPenalty float64 `json:"repetition_penalty,omitempty"`
	LengthPenalty     float64 `json:"length_penalty,omitempty"`
	PadTokenID        int     `json:"pad_token_id,omitempty"`
	EosTokenID        int     `json:"eos_token_id,omitempty"`
	UseCache          bool    `json:"use_cache,omitempty"`
}

// Text2TextParameters holds text-to-text generation parameters
type Text2TextParameters struct {
	MaxLength         int     `json:"max_length,omitempty"`
	MaxNewTokens      int     `json:"max_new_tokens,omitempty"`
	MinLength         int     `json:"min_length,omitempty"`
	DoSample          bool    `json:"do_sample,omitempty"`
	EarlyStopping     bool    `json:"early_stopping,omitempty"`
	NumBeams          int     `json:"num_beams,omitempty"`
	Temperature       float64 `json:"temperature,omitempty"`
	TopK              int     `json:"top_k,omitempty"`
	TopP              float64 `json:"top_p,omitempty"`
	RepetitionPenalty float64 `json:"repetition_penalty,omitempty"`
	LengthPenalty     float64 `json:"length_penalty,omitempty"`
	UseCache          bool    `json:"use_cache,omitempty"`
	Seed              int     `json:"seed,omitempty"`
}

// RequestOptions holds request options
type RequestOptions struct {
	UseCache     bool `json:"use_cache,omitempty"`
	WaitForModel bool `json:"wait_for_model,omitempty"`
}

// TextGenerationResponse represents a text generation response
type TextGenerationResponse []TextGenerationResult

// TextGenerationResult represents a single text generation result
type TextGenerationResult struct {
	GeneratedText string `json:"generated_text"`
}

// ConversationalResponse represents a conversational response
type ConversationalResponse struct {
	GeneratedText string       `json:"generated_text"`
	Conversation  Conversation `json:"conversation"`
	Warnings      []string     `json:"warnings,omitempty"`
}

// Conversation represents conversation state
type Conversation struct {
	PastUserInputs     []string `json:"past_user_inputs"`
	GeneratedResponses []string `json:"generated_responses"`
}

// Text2TextResponse represents a text-to-text response
type Text2TextResponse []Text2TextResult

// Text2TextResult represents a single text-to-text result
type Text2TextResult struct {
	GeneratedText string `json:"generated_text"`
}

// ErrorResponse represents an error response from the API
type ErrorResponse struct {
	ErrorMessage  string   `json:"error"`
	EstimatedTime float64  `json:"estimated_time,omitempty"`
	Warnings      []string `json:"warnings,omitempty"`
}

func (e ErrorResponse) Error() string {
	if e.EstimatedTime > 0 {
		return fmt.Sprintf("huggingface: %s (estimated time: %.1fs)", e.ErrorMessage, e.EstimatedTime)
	}
	return fmt.Sprintf("huggingface: %s", e.ErrorMessage)
}

// NewClient creates a new HuggingFace client
func NewClient(config Config) (*Client, error) {
	if config.APIKey == "" {
		return nil, fmt.Errorf("huggingface: API key is required")
	}

	if config.BaseURL == "" {
		config.BaseURL = defaultBaseURL
	}

	if config.Model == "" {
		config.Model = defaultModel
	}

	if config.MaxLength == 0 && config.MaxNewTokens == 0 {
		config.MaxNewTokens = 1000
	}

	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	if config.MaxRetries == 0 {
		config.MaxRetries = 3
	}

	if config.RetryDelay == 0 {
		config.RetryDelay = 2 * time.Second
	}

	if config.Task == "" {
		// Determine task based on model name
		config.Task = inferTaskFromModel(config.Model)
	}

	httpClient := &http.Client{
		Timeout: config.Timeout,
	}

	tracer := otel.Tracer("gopherevals.huggingface")

	return &Client{
		baseURL:    config.BaseURL,
		apiKey:     config.APIKey,
		httpClient: httpClient,
		tracer:     tracer,
		config:     config,
	}, nil
}

// Generate implements the evaluation.Model interface
func (c *Client) Generate(ctx context.Context, prompt string) (string, error) {
	return c.GenerateWithOptions(ctx, prompt, GenerateOptions{})
}

// GenerateWithMessages implements the evaluation.Model interface
func (c *Client) GenerateWithMessages(ctx context.Context, messages []evaluation.Message) (string, error) {
	switch c.config.Task {
	case "conversational":
		return c.generateConversational(ctx, messages)
	case "text-generation", "text2text-generation":
		// Convert messages to a single prompt
		prompt := c.messagesToPrompt(messages)
		return c.Generate(ctx, prompt)
	default:
		return "", fmt.Errorf("huggingface: task '%s' does not support message-based generation", c.config.Task)
	}
}

// GetModelName implements the evaluation.Model interface
func (c *Client) GetModelName() string {
	return c.config.Model
}

// GenerateOptions holds additional options for text generation
type GenerateOptions struct {
	MaxLength         int
	MaxNewTokens      int
	MinLength         int
	DoSample          bool
	Temperature       float64
	TopK              int
	TopP              float64
	RepetitionPenalty float64
	NumBeams          int
	Seed              int
	StopSequences     []string
	Task              string
	ReturnFullText    bool
}

// GenerateWithOptions generates text with additional options
func (c *Client) GenerateWithOptions(ctx context.Context, prompt string, options GenerateOptions) (string, error) {
	ctx, span := c.tracer.Start(ctx, "llm.call")
	defer span.End()

	// Set span attributes for OpenInference
	span.SetAttributes(
		attribute.String("llm.vendor", "huggingface"),
		attribute.String("llm.model_name", c.config.Model),
	)

	task := c.config.Task
	if options.Task != "" {
		task = options.Task
	}

	// Add input messages to span
	inputMessages, _ := json.Marshal([]evaluation.Message{{Role: "user", Content: prompt}})
	span.SetAttributes(attribute.String("llm.input_messages", string(inputMessages)))

	var responseText string
	var err error

	// Make request with retries
	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		switch task {
		case "text-generation":
			responseText, err = c.generateText(ctx, prompt, options)
		case "conversational":
			responseText, err = c.generateConversationalSingle(ctx, prompt, options)
		case "text2text-generation":
			responseText, err = c.generateText2Text(ctx, prompt, options)
		default:
			return "", fmt.Errorf("huggingface: unsupported task: %s", task)
		}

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

	// Add output messages to span
	outputMessages, _ := json.Marshal([]evaluation.Message{{Role: "assistant", Content: responseText}})
	span.SetAttributes(attribute.String("llm.output_messages", string(outputMessages)))

	return responseText, nil
}

// generateText handles text generation task
func (c *Client) generateText(ctx context.Context, prompt string, options GenerateOptions) (string, error) {
	params := c.buildTextGenParameters(options)

	req := TextGenerationRequest{
		Inputs:     prompt,
		Parameters: params,
		Options: RequestOptions{
			UseCache:     c.config.UseCache,
			WaitForModel: c.config.WaitForModel,
		},
	}

	return c.makeTextGenerationRequest(ctx, req)
}

// generateText2Text handles text-to-text generation task
func (c *Client) generateText2Text(ctx context.Context, prompt string, options GenerateOptions) (string, error) {
	params := Text2TextParameters{
		MaxLength:         c.config.MaxLength,
		MaxNewTokens:      c.config.MaxNewTokens,
		MinLength:         c.config.MinLength,
		DoSample:          c.config.DoSample,
		EarlyStopping:     c.config.EarlyStopping,
		NumBeams:          c.config.NumBeams,
		Temperature:       c.config.Temperature,
		TopK:              c.config.TopK,
		TopP:              c.config.TopP,
		RepetitionPenalty: c.config.RepetitionPenalty,
		LengthPenalty:     c.config.LengthPenalty,
		UseCache:          c.config.UseCache,
		Seed:              c.config.Seed,
	}

	// Apply options
	if options.MaxLength > 0 {
		params.MaxLength = options.MaxLength
	}
	if options.MaxNewTokens > 0 {
		params.MaxNewTokens = options.MaxNewTokens
	}
	if options.MinLength > 0 {
		params.MinLength = options.MinLength
	}
	if options.DoSample {
		params.DoSample = options.DoSample
	}
	if options.Temperature > 0 {
		params.Temperature = options.Temperature
	}
	if options.TopK > 0 {
		params.TopK = options.TopK
	}
	if options.TopP > 0 {
		params.TopP = options.TopP
	}
	if options.RepetitionPenalty > 0 {
		params.RepetitionPenalty = options.RepetitionPenalty
	}
	if options.NumBeams > 0 {
		params.NumBeams = options.NumBeams
	}
	if options.Seed > 0 {
		params.Seed = options.Seed
	}

	req := Text2TextRequest{
		Inputs:     prompt,
		Parameters: params,
		Options: RequestOptions{
			UseCache:     c.config.UseCache,
			WaitForModel: c.config.WaitForModel,
		},
	}

	return c.makeText2TextRequest(ctx, req)
}

// generateConversationalSingle handles single conversational input
func (c *Client) generateConversationalSingle(ctx context.Context, prompt string, options GenerateOptions) (string, error) {
	params := ConversationalParameters{
		MaxLength:         c.config.MaxLength,
		MaxNewTokens:      c.config.MaxNewTokens,
		MinLength:         c.config.MinLength,
		DoSample:          c.config.DoSample,
		EarlyStopping:     c.config.EarlyStopping,
		NumBeams:          c.config.NumBeams,
		Temperature:       c.config.Temperature,
		TopK:              c.config.TopK,
		TopP:              c.config.TopP,
		RepetitionPenalty: c.config.RepetitionPenalty,
		LengthPenalty:     c.config.LengthPenalty,
		PadTokenID:        c.config.PadTokenID,
		EosTokenID:        c.config.EosTokenID,
		UseCache:          c.config.UseCache,
	}

	// Apply options
	if options.MaxLength > 0 {
		params.MaxLength = options.MaxLength
	}
	if options.MaxNewTokens > 0 {
		params.MaxNewTokens = options.MaxNewTokens
	}
	if options.MinLength > 0 {
		params.MinLength = options.MinLength
	}
	if options.DoSample {
		params.DoSample = options.DoSample
	}
	if options.Temperature > 0 {
		params.Temperature = options.Temperature
	}
	if options.TopK > 0 {
		params.TopK = options.TopK
	}
	if options.TopP > 0 {
		params.TopP = options.TopP
	}
	if options.RepetitionPenalty > 0 {
		params.RepetitionPenalty = options.RepetitionPenalty
	}
	if options.NumBeams > 0 {
		params.NumBeams = options.NumBeams
	}

	req := ConversationalRequest{
		Inputs: ConversationalInputs{
			Text: prompt,
		},
		Parameters: params,
		Options: RequestOptions{
			UseCache:     c.config.UseCache,
			WaitForModel: c.config.WaitForModel,
		},
	}

	return c.makeConversationalRequest(ctx, req)
}

// generateConversational handles conversational generation with message history
func (c *Client) generateConversational(ctx context.Context, messages []evaluation.Message) (string, error) {
	if len(messages) == 0 {
		return "", fmt.Errorf("huggingface: no messages provided")
	}

	var pastUserInputs, generatedResponses []string
	currentText := ""

	for i, msg := range messages {
		if i == len(messages)-1 {
			// Last message becomes current input
			currentText = msg.Content
		} else if msg.Role == "user" {
			pastUserInputs = append(pastUserInputs, msg.Content)
		} else if msg.Role == "assistant" && len(pastUserInputs) > len(generatedResponses) {
			generatedResponses = append(generatedResponses, msg.Content)
		}
	}

	params := ConversationalParameters{
		MaxLength:         c.config.MaxLength,
		MaxNewTokens:      c.config.MaxNewTokens,
		MinLength:         c.config.MinLength,
		DoSample:          c.config.DoSample,
		EarlyStopping:     c.config.EarlyStopping,
		NumBeams:          c.config.NumBeams,
		Temperature:       c.config.Temperature,
		TopK:              c.config.TopK,
		TopP:              c.config.TopP,
		RepetitionPenalty: c.config.RepetitionPenalty,
		LengthPenalty:     c.config.LengthPenalty,
		PadTokenID:        c.config.PadTokenID,
		EosTokenID:        c.config.EosTokenID,
		UseCache:          c.config.UseCache,
	}

	req := ConversationalRequest{
		Inputs: ConversationalInputs{
			PastUserInputs:     pastUserInputs,
			GeneratedResponses: generatedResponses,
			Text:               currentText,
		},
		Parameters: params,
		Options: RequestOptions{
			UseCache:     c.config.UseCache,
			WaitForModel: c.config.WaitForModel,
		},
	}

	return c.makeConversationalRequest(ctx, req)
}

// buildTextGenParameters builds text generation parameters
func (c *Client) buildTextGenParameters(options GenerateOptions) TextGenParameters {
	params := TextGenParameters{
		MaxLength:                 c.config.MaxLength,
		MaxNewTokens:              c.config.MaxNewTokens,
		MinLength:                 c.config.MinLength,
		DoSample:                  c.config.DoSample,
		EarlyStopping:             c.config.EarlyStopping,
		NumBeams:                  c.config.NumBeams,
		Temperature:               c.config.Temperature,
		TopK:                      c.config.TopK,
		TopP:                      c.config.TopP,
		TypicalP:                  c.config.TypicalP,
		RepetitionPenalty:         c.config.RepetitionPenalty,
		LengthPenalty:             c.config.LengthPenalty,
		NoRepeatNgramSize:         c.config.NoRepeatNgramSize,
		PadTokenID:                c.config.PadTokenID,
		EosTokenID:                c.config.EosTokenID,
		UseCache:                  c.config.UseCache,
		Seed:                      c.config.Seed,
		StopSequences:             c.config.StopSequences,
		ReturnFullText:            c.config.ReturnFullText,
		CleanUpTokenizationSpaces: c.config.CleanUpTokenizationSpaces,
	}

	// Apply options
	if options.MaxLength > 0 {
		params.MaxLength = options.MaxLength
	}
	if options.MaxNewTokens > 0 {
		params.MaxNewTokens = options.MaxNewTokens
	}
	if options.MinLength > 0 {
		params.MinLength = options.MinLength
	}
	if options.DoSample {
		params.DoSample = options.DoSample
	}
	if options.Temperature > 0 {
		params.Temperature = options.Temperature
	}
	if options.TopK > 0 {
		params.TopK = options.TopK
	}
	if options.TopP > 0 {
		params.TopP = options.TopP
	}
	if options.RepetitionPenalty > 0 {
		params.RepetitionPenalty = options.RepetitionPenalty
	}
	if options.NumBeams > 0 {
		params.NumBeams = options.NumBeams
	}
	if options.Seed > 0 {
		params.Seed = options.Seed
	}
	if len(options.StopSequences) > 0 {
		params.StopSequences = options.StopSequences
	}
	if options.ReturnFullText {
		params.ReturnFullText = options.ReturnFullText
	}

	return params
}

// makeTextGenerationRequest makes an HTTP request for text generation
func (c *Client) makeTextGenerationRequest(ctx context.Context, req TextGenerationRequest) (string, error) {
	url := fmt.Sprintf("%s/models/%s", c.baseURL, c.config.Model)

	reqBody, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("huggingface: failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(reqBody))
	if err != nil {
		return "", fmt.Errorf("huggingface: failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("User-Agent", defaultUserAgent)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("huggingface: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("huggingface: failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errorResp ErrorResponse
		if err := json.Unmarshal(respBody, &errorResp); err != nil {
			return "", fmt.Errorf("huggingface: HTTP %d: %s", resp.StatusCode, string(respBody))
		}
		return "", errorResp
	}

	var response TextGenerationResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return "", fmt.Errorf("huggingface: failed to unmarshal response: %w", err)
	}

	if len(response) == 0 {
		return "", fmt.Errorf("huggingface: no results returned")
	}

	return response[0].GeneratedText, nil
}

// makeConversationalRequest makes an HTTP request for conversational generation
func (c *Client) makeConversationalRequest(ctx context.Context, req ConversationalRequest) (string, error) {
	url := fmt.Sprintf("%s/models/%s", c.baseURL, c.config.Model)

	reqBody, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("huggingface: failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(reqBody))
	if err != nil {
		return "", fmt.Errorf("huggingface: failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("User-Agent", defaultUserAgent)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("huggingface: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("huggingface: failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errorResp ErrorResponse
		if err := json.Unmarshal(respBody, &errorResp); err != nil {
			return "", fmt.Errorf("huggingface: HTTP %d: %s", resp.StatusCode, string(respBody))
		}
		return "", errorResp
	}

	var response ConversationalResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return "", fmt.Errorf("huggingface: failed to unmarshal response: %w", err)
	}

	return response.GeneratedText, nil
}

// makeText2TextRequest makes an HTTP request for text-to-text generation
func (c *Client) makeText2TextRequest(ctx context.Context, req Text2TextRequest) (string, error) {
	url := fmt.Sprintf("%s/models/%s", c.baseURL, c.config.Model)

	reqBody, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("huggingface: failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(reqBody))
	if err != nil {
		return "", fmt.Errorf("huggingface: failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("User-Agent", defaultUserAgent)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("huggingface: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("huggingface: failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errorResp ErrorResponse
		if err := json.Unmarshal(respBody, &errorResp); err != nil {
			return "", fmt.Errorf("huggingface: HTTP %d: %s", resp.StatusCode, string(respBody))
		}
		return "", errorResp
	}

	var response Text2TextResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return "", fmt.Errorf("huggingface: failed to unmarshal response: %w", err)
	}

	if len(response) == 0 {
		return "", fmt.Errorf("huggingface: no results returned")
	}

	return response[0].GeneratedText, nil
}

// messagesToPrompt converts core messages to a single prompt
func (c *Client) messagesToPrompt(messages []evaluation.Message) string {
	var parts []string

	for _, msg := range messages {
		switch msg.Role {
		case "system":
			parts = append(parts, fmt.Sprintf("System: %s", msg.Content))
		case "user":
			parts = append(parts, fmt.Sprintf("Human: %s", msg.Content))
		case "assistant":
			parts = append(parts, fmt.Sprintf("Assistant: %s", msg.Content))
		default:
			parts = append(parts, msg.Content)
		}
	}

	return strings.Join(parts, "\n")
}

// inferTaskFromModel infers the task type from the model name
func inferTaskFromModel(model string) string {
	model = strings.ToLower(model)

	if strings.Contains(model, "dialog") || strings.Contains(model, "conversational") ||
		strings.Contains(model, "chat") || strings.Contains(model, "blender") {
		return "conversational"
	}

	if strings.Contains(model, "t5") || strings.Contains(model, "bart") ||
		strings.Contains(model, "pegasus") || strings.Contains(model, "flan") {
		return "text2text-generation"
	}

	return "text-generation"
}

// GetModelInfo returns information about the configured model
func (c *Client) GetModelInfo() evaluation.ModelInfo {
	return evaluation.ModelInfo{
		Provider:  "huggingface",
		Name:      c.config.Model,
		Type:      c.config.Task,
		MaxTokens: c.config.MaxLength,
		Capabilities: []string{
			"text-generation",
			"conversational",
			"text2text-generation",
			"multilingual",
			"hosted-inference",
		},
	}
}

// ValidateConfig validates the client configuration
func (c *Client) ValidateConfig() error {
	if c.apiKey == "" {
		return fmt.Errorf("huggingface: API key is required")
	}

	if c.config.Model == "" {
		return fmt.Errorf("huggingface: model is required")
	}

	validTasks := []string{"text-generation", "conversational", "text2text-generation"}
	validTask := false
	for _, task := range validTasks {
		if c.config.Task == task {
			validTask = true
			break
		}
	}
	if !validTask {
		return fmt.Errorf("huggingface: task must be one of: %v", validTasks)
	}

	if c.config.MaxLength <= 0 && c.config.MaxNewTokens <= 0 {
		return fmt.Errorf("huggingface: either max_length or max_new_tokens must be positive")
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

// GetSupportedTasks returns the tasks supported by HuggingFace Inference API
func GetSupportedTasks() []string {
	return []string{
		"text-generation",
		"text2text-generation",
		"conversational",
		"summarization",
		"translation",
		"question-answering",
		"sentiment-analysis",
		"text-classification",
		"token-classification",
		"fill-mask",
		"feature-extraction",
	}
}

// GetPopularModels returns popular models for each task
func GetPopularModels() map[string][]string {
	return map[string][]string{
		"text-generation": {
			"microsoft/DialoGPT-large",
			"gpt2",
			"microsoft/DialoGPT-medium",
			"EleutherAI/gpt-j-6B",
			"EleutherAI/gpt-neo-2.7B",
		},
		"conversational": {
			"microsoft/DialoGPT-large",
			"microsoft/DialoGPT-medium",
			"facebook/blenderbot-400M-distill",
			"facebook/blenderbot_small-90M",
		},
		"text2text-generation": {
			"t5-small",
			"t5-base",
			"t5-large",
			"google/flan-t5-small",
			"google/flan-t5-base",
			"facebook/bart-large-cnn",
		},
		"summarization": {
			"facebook/bart-large-cnn",
			"t5-small",
			"google/pegasus-xsum",
		},
		"translation": {
			"t5-small",
			"Helsinki-NLP/opus-mt-en-fr",
			"Helsinki-NLP/opus-mt-en-de",
		},
	}
}
