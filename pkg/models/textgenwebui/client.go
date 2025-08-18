package textgenwebui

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
	defaultBaseURL   = "http://localhost:5000"
	defaultUserAgent = "gopherevals/1.0"
)

// Client represents a text-generation-webui API client
type Client struct {
	baseURL    string
	httpClient *http.Client
	tracer     trace.Tracer
	config     Config
}

// Config holds configuration for the text-generation-webui client
type Config struct {
	BaseURL                  string        `yaml:"base_url" json:"base_url"`
	Model                    string        `yaml:"model" json:"model"`
	MaxTokens                int           `yaml:"max_tokens" json:"max_tokens"`
	Temperature              float64       `yaml:"temperature" json:"temperature"`
	TopP                     float64       `yaml:"top_p" json:"top_p"`
	TopK                     int           `yaml:"top_k" json:"top_k"`
	TypicalP                 float64       `yaml:"typical_p" json:"typical_p"`
	MinP                     float64       `yaml:"min_p" json:"min_p"`
	RepetitionPenalty        float64       `yaml:"repetition_penalty" json:"repetition_penalty"`
	EncoderRepetitionPenalty float64       `yaml:"encoder_repetition_penalty" json:"encoder_repetition_penalty"`
	FrequencyPenalty         float64       `yaml:"frequency_penalty" json:"frequency_penalty"`
	PresencePenalty          float64       `yaml:"presence_penalty" json:"presence_penalty"`
	TfsZ                     float64       `yaml:"tfs_z" json:"tfs_z"`
	TopA                     float64       `yaml:"top_a" json:"top_a"`
	Epsilon                  float64       `yaml:"epsilon" json:"epsilon"`
	Eta                      float64       `yaml:"eta" json:"eta"`
	Guidance                 float64       `yaml:"guidance" json:"guidance"`
	PenaltyAlpha             float64       `yaml:"penalty_alpha" json:"penalty_alpha"`
	MirostatMode             int           `yaml:"mirostat_mode" json:"mirostat_mode"`
	MirostatTau              float64       `yaml:"mirostat_tau" json:"mirostat_tau"`
	MirostatEta              float64       `yaml:"mirostat_eta" json:"mirostat_eta"`
	DoSample                 bool          `yaml:"do_sample" json:"do_sample"`
	EarlyStopping            bool          `yaml:"early_stopping" json:"early_stopping"`
	Seed                     int           `yaml:"seed" json:"seed"`
	AddBosToken              bool          `yaml:"add_bos_token" json:"add_bos_token"`
	TruncationLength         int           `yaml:"truncation_length" json:"truncation_length"`
	BanEosToken              bool          `yaml:"ban_eos_token" json:"ban_eos_token"`
	SkipSpecialTokens        bool          `yaml:"skip_special_tokens" json:"skip_special_tokens"`
	StopSequences            []string      `yaml:"stop_strings" json:"stop_strings"`
	Timeout                  time.Duration `yaml:"timeout" json:"timeout"`
	MaxRetries               int           `yaml:"max_retries" json:"max_retries"`
	RetryDelay               time.Duration `yaml:"retry_delay" json:"retry_delay"`

	// Generation mode
	Mode             string `yaml:"mode" json:"mode"` // "chat", "instruct", "chat-instruct"
	InstructTemplate string `yaml:"instruct_template" json:"instruct_template"`
	CharacterName    string `yaml:"character" json:"character"`
	UserName         string `yaml:"your_name" json:"your_name"`
	Context          string `yaml:"context" json:"context"`
	GreetingMessage  string `yaml:"greeting" json:"greeting"`
}

// GenerateRequest represents a text-generation-webui generate request
type GenerateRequest struct {
	Prompt                   string   `json:"prompt"`
	MaxNewTokens             int      `json:"max_new_tokens,omitempty"`
	AutoMaxNewTokens         bool     `json:"auto_max_new_tokens,omitempty"`
	MaxTokens                int      `json:"max_tokens,omitempty"`
	DoSample                 bool     `json:"do_sample,omitempty"`
	Temperature              float64  `json:"temperature,omitempty"`
	TopP                     float64  `json:"top_p,omitempty"`
	TypicalP                 float64  `json:"typical_p,omitempty"`
	Epsilon                  float64  `json:"epsilon_cutoff,omitempty"`
	Eta                      float64  `json:"eta_cutoff,omitempty"`
	Tfs                      float64  `json:"tfs,omitempty"`
	TopA                     float64  `json:"top_a,omitempty"`
	RepetitionPenalty        float64  `json:"repetition_penalty,omitempty"`
	RepetitionPenaltyRange   int      `json:"repetition_penalty_range,omitempty"`
	EncoderRepetitionPenalty float64  `json:"encoder_repetition_penalty,omitempty"`
	TopK                     int      `json:"top_k,omitempty"`
	MinLength                int      `json:"min_length,omitempty"`
	NoRepeatNgramSize        int      `json:"no_repeat_ngram_size,omitempty"`
	NumBeams                 int      `json:"num_beams,omitempty"`
	PenaltyAlpha             float64  `json:"penalty_alpha,omitempty"`
	LengthPenalty            float64  `json:"length_penalty,omitempty"`
	EarlyStopping            bool     `json:"early_stopping,omitempty"`
	MirostatMode             int      `json:"mirostat_mode,omitempty"`
	MirostatTau              float64  `json:"mirostat_tau,omitempty"`
	MirostatEta              float64  `json:"mirostat_eta,omitempty"`
	GuidanceScale            float64  `json:"guidance_scale,omitempty"`
	NegativePrompt           string   `json:"negative_prompt,omitempty"`
	Seed                     int      `json:"seed,omitempty"`
	AddBosToken              bool     `json:"add_bos_token,omitempty"`
	TruncationLength         int      `json:"truncation_length,omitempty"`
	BanEosToken              bool     `json:"ban_eos_token,omitempty"`
	CustomTokenBans          string   `json:"custom_token_bans,omitempty"`
	SkipSpecialTokens        bool     `json:"skip_special_tokens,omitempty"`
	StoppingStrings          []string `json:"stopping_strings,omitempty"`
}

// ChatRequest represents a text-generation-webui chat request
type ChatRequest struct {
	UserInput           string      `json:"user_input"`
	MaxNewTokens        int         `json:"max_new_tokens,omitempty"`
	AutoMaxNewTokens    bool        `json:"auto_max_new_tokens,omitempty"`
	History             ChatHistory `json:"history,omitempty"`
	Mode                string      `json:"mode,omitempty"`
	CharacterMenu       string      `json:"character_menu,omitempty"`
	InstructionTemplate string      `json:"instruction_template,omitempty"`
	YourName            string      `json:"your_name,omitempty"`
	RegenerateMessage   bool        `json:"regenerate,omitempty"`
	ContinueMessage     bool        `json:"_continue,omitempty"`
	StopAtNewline       bool        `json:"stop_at_newline,omitempty"`

	// Include generation parameters
	DoSample                 bool    `json:"do_sample,omitempty"`
	Temperature              float64 `json:"temperature,omitempty"`
	TopP                     float64 `json:"top_p,omitempty"`
	TypicalP                 float64 `json:"typical_p,omitempty"`
	Epsilon                  float64 `json:"epsilon_cutoff,omitempty"`
	Eta                      float64 `json:"eta_cutoff,omitempty"`
	Tfs                      float64 `json:"tfs,omitempty"`
	TopA                     float64 `json:"top_a,omitempty"`
	RepetitionPenalty        float64 `json:"repetition_penalty,omitempty"`
	EncoderRepetitionPenalty float64 `json:"encoder_repetition_penalty,omitempty"`
	TopK                     int     `json:"top_k,omitempty"`
	PenaltyAlpha             float64 `json:"penalty_alpha,omitempty"`
	MirostatMode             int     `json:"mirostat_mode,omitempty"`
	MirostatTau              float64 `json:"mirostat_tau,omitempty"`
	MirostatEta              float64 `json:"mirostat_eta,omitempty"`
	Seed                     int     `json:"seed,omitempty"`
}

// ChatHistory represents the conversation history
type ChatHistory struct {
	Internal [][]string `json:"internal"`
	Visible  [][]string `json:"visible"`
}

// GenerateResponse represents a text-generation-webui generate response
type GenerateResponse struct {
	Results []GenerateResult `json:"results"`
}

// GenerateResult represents a single generation result
type GenerateResult struct {
	Text string `json:"text"`
}

// ChatResponse represents a text-generation-webui chat response
type ChatResponse struct {
	Results []ChatResult `json:"results"`
}

// ChatResult represents a single chat result
type ChatResult struct {
	History ChatHistory `json:"history"`
}

// ModelResponse represents the model info response
type ModelResponse struct {
	ModelName string `json:"model_name"`
}

// NewClient creates a new text-generation-webui client
func NewClient(config Config) (*Client, error) {
	if config.BaseURL == "" {
		config.BaseURL = defaultBaseURL
	}

	if config.MaxTokens == 0 {
		config.MaxTokens = 1000
	}

	if config.Temperature == 0 {
		config.Temperature = 0.7
	}

	if config.TopP == 0 {
		config.TopP = 0.9
	}

	if config.TopK == 0 {
		config.TopK = 40
	}

	if config.RepetitionPenalty == 0 {
		config.RepetitionPenalty = 1.1
	}

	if config.Timeout == 0 {
		config.Timeout = 60 * time.Second
	}

	if config.MaxRetries == 0 {
		config.MaxRetries = 3
	}

	if config.RetryDelay == 0 {
		config.RetryDelay = 2 * time.Second
	}

	if config.Mode == "" {
		config.Mode = "chat"
	}

	httpClient := &http.Client{
		Timeout: config.Timeout,
	}

	tracer := otel.Tracer("gopherevals.textgenwebui")

	return &Client{
		baseURL:    config.BaseURL,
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
	// Convert core messages to chat format
	if len(messages) == 0 {
		return "", fmt.Errorf("textgenwebui: no messages provided")
	}

	// Get the last message as user input
	lastMessage := messages[len(messages)-1].Content

	// Build chat history from previous messages
	var history ChatHistory
	for i, msg := range messages[:len(messages)-1] {
		if i%2 == 0 {
			// User message
			history.Internal = append(history.Internal, []string{msg.Content, ""})
			history.Visible = append(history.Visible, []string{msg.Content, ""})
		} else {
			// Assistant message - update the last entry
			if len(history.Internal) > 0 {
				history.Internal[len(history.Internal)-1][1] = msg.Content
				history.Visible[len(history.Visible)-1][1] = msg.Content
			}
		}
	}

	return c.ChatWithOptions(ctx, lastMessage, history, ChatOptions{})
}

// GetModelName implements the evaluation.Model interface
func (c *Client) GetModelName() string {
	if c.config.Model != "" {
		return c.config.Model
	}
	return "text-generation-webui"
}

// GenerateOptions holds additional options for text generation
type GenerateOptions struct {
	MaxNewTokens             int
	Temperature              float64
	TopP                     float64
	TopK                     int
	TypicalP                 float64
	MinP                     float64
	RepetitionPenalty        float64
	EncoderRepetitionPenalty float64
	TfsZ                     float64
	TopA                     float64
	Epsilon                  float64
	Eta                      float64
	MirostatMode             int
	MirostatTau              float64
	MirostatEta              float64
	DoSample                 bool
	Seed                     int
	StoppingStrings          []string
}

// ChatOptions holds additional options for chat
type ChatOptions struct {
	MaxNewTokens             int
	Temperature              float64
	TopP                     float64
	TopK                     int
	TypicalP                 float64
	RepetitionPenalty        float64
	EncoderRepetitionPenalty float64
	Mode                     string
	InstructionTemplate      string
	CharacterMenu            string
	YourName                 string
	DoSample                 bool
	Seed                     int
}

// GenerateWithOptions generates text with additional options
func (c *Client) GenerateWithOptions(ctx context.Context, prompt string, options GenerateOptions) (string, error) {
	ctx, span := c.tracer.Start(ctx, "llm.call")
	defer span.End()

	// Set span attributes for OpenInference
	span.SetAttributes(
		attribute.String("llm.vendor", "text-generation-webui"),
		attribute.String("llm.model_name", c.GetModelName()),
	)

	// Build request
	req := GenerateRequest{
		Prompt:                   prompt,
		MaxNewTokens:             c.config.MaxTokens,
		DoSample:                 c.config.DoSample,
		Temperature:              c.config.Temperature,
		TopP:                     c.config.TopP,
		TopK:                     c.config.TopK,
		TypicalP:                 c.config.TypicalP,
		RepetitionPenalty:        c.config.RepetitionPenalty,
		EncoderRepetitionPenalty: c.config.EncoderRepetitionPenalty,
		Tfs:                      c.config.TfsZ,
		TopA:                     c.config.TopA,
		Epsilon:                  c.config.Epsilon,
		Eta:                      c.config.Eta,
		PenaltyAlpha:             c.config.PenaltyAlpha,
		MirostatMode:             c.config.MirostatMode,
		MirostatTau:              c.config.MirostatTau,
		MirostatEta:              c.config.MirostatEta,
		Seed:                     c.config.Seed,
		AddBosToken:              c.config.AddBosToken,
		TruncationLength:         c.config.TruncationLength,
		BanEosToken:              c.config.BanEosToken,
		SkipSpecialTokens:        c.config.SkipSpecialTokens,
		StoppingStrings:          c.config.StopSequences,
	}

	// Apply options
	if options.MaxNewTokens > 0 {
		req.MaxNewTokens = options.MaxNewTokens
	}
	if options.Temperature > 0 {
		req.Temperature = options.Temperature
	}
	if options.TopP > 0 {
		req.TopP = options.TopP
	}
	if options.TopK > 0 {
		req.TopK = options.TopK
	}
	if options.TypicalP > 0 {
		req.TypicalP = options.TypicalP
	}
	if options.RepetitionPenalty > 0 {
		req.RepetitionPenalty = options.RepetitionPenalty
	}
	if options.EncoderRepetitionPenalty > 0 {
		req.EncoderRepetitionPenalty = options.EncoderRepetitionPenalty
	}
	if options.TfsZ > 0 {
		req.Tfs = options.TfsZ
	}
	if options.TopA > 0 {
		req.TopA = options.TopA
	}
	if options.Epsilon > 0 {
		req.Epsilon = options.Epsilon
	}
	if options.Eta > 0 {
		req.Eta = options.Eta
	}
	if options.MirostatMode > 0 {
		req.MirostatMode = options.MirostatMode
		req.MirostatTau = options.MirostatTau
		req.MirostatEta = options.MirostatEta
	}
	if options.DoSample {
		req.DoSample = options.DoSample
	}
	if options.Seed > 0 {
		req.Seed = options.Seed
	}
	if len(options.StoppingStrings) > 0 {
		req.StoppingStrings = options.StoppingStrings
	}

	// Add input messages to span
	inputMessages, _ := json.Marshal([]evaluation.Message{{Role: "user", Content: prompt}})
	span.SetAttributes(attribute.String("llm.input_messages", string(inputMessages)))

	// Make request with retries
	var responseText string
	var err error

	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		responseText, err = c.makeGenerateRequest(ctx, req)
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

	// Add output messages to span (no token usage info from text-gen-webui)
	outputMessages, _ := json.Marshal([]evaluation.Message{{Role: "assistant", Content: responseText}})
	span.SetAttributes(
		attribute.String("llm.output_messages", string(outputMessages)),
	)

	return responseText, nil
}

// ChatWithOptions generates text using the chat API
func (c *Client) ChatWithOptions(ctx context.Context, userInput string, history ChatHistory, options ChatOptions) (string, error) {
	ctx, span := c.tracer.Start(ctx, "llm.call")
	defer span.End()

	// Set span attributes for OpenInference
	span.SetAttributes(
		attribute.String("llm.vendor", "text-generation-webui"),
		attribute.String("llm.model_name", c.GetModelName()),
	)

	// Build request
	req := ChatRequest{
		UserInput:                userInput,
		MaxNewTokens:             c.config.MaxTokens,
		History:                  history,
		Mode:                     c.config.Mode,
		InstructionTemplate:      c.config.InstructTemplate,
		YourName:                 c.config.UserName,
		DoSample:                 c.config.DoSample,
		Temperature:              c.config.Temperature,
		TopP:                     c.config.TopP,
		TopK:                     c.config.TopK,
		TypicalP:                 c.config.TypicalP,
		RepetitionPenalty:        c.config.RepetitionPenalty,
		EncoderRepetitionPenalty: c.config.EncoderRepetitionPenalty,
		Tfs:                      c.config.TfsZ,
		TopA:                     c.config.TopA,
		Epsilon:                  c.config.Epsilon,
		Eta:                      c.config.Eta,
		PenaltyAlpha:             c.config.PenaltyAlpha,
		MirostatMode:             c.config.MirostatMode,
		MirostatTau:              c.config.MirostatTau,
		MirostatEta:              c.config.MirostatEta,
		Seed:                     c.config.Seed,
	}

	// Apply options
	if options.MaxNewTokens > 0 {
		req.MaxNewTokens = options.MaxNewTokens
	}
	if options.Temperature > 0 {
		req.Temperature = options.Temperature
	}
	if options.TopP > 0 {
		req.TopP = options.TopP
	}
	if options.TopK > 0 {
		req.TopK = options.TopK
	}
	if options.TypicalP > 0 {
		req.TypicalP = options.TypicalP
	}
	if options.RepetitionPenalty > 0 {
		req.RepetitionPenalty = options.RepetitionPenalty
	}
	if options.EncoderRepetitionPenalty > 0 {
		req.EncoderRepetitionPenalty = options.EncoderRepetitionPenalty
	}
	if options.Mode != "" {
		req.Mode = options.Mode
	}
	if options.InstructionTemplate != "" {
		req.InstructionTemplate = options.InstructionTemplate
	}
	if options.CharacterMenu != "" {
		req.CharacterMenu = options.CharacterMenu
	}
	if options.YourName != "" {
		req.YourName = options.YourName
	}
	if options.DoSample {
		req.DoSample = options.DoSample
	}
	if options.Seed > 0 {
		req.Seed = options.Seed
	}

	// Build input messages for tracing
	var inputMessages []evaluation.Message
	for _, pair := range history.Visible {
		if len(pair) >= 2 {
			inputMessages = append(inputMessages,
				evaluation.Message{Role: "user", Content: pair[0]},
				evaluation.Message{Role: "assistant", Content: pair[1]})
		}
	}
	inputMessages = append(inputMessages, evaluation.Message{Role: "user", Content: userInput})

	inputMessagesJSON, _ := json.Marshal(inputMessages)
	span.SetAttributes(attribute.String("llm.input_messages", string(inputMessagesJSON)))

	// Make request with retries
	var responseText string
	var err error

	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		responseText, err = c.makeChatRequest(ctx, req)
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

// makeGenerateRequest makes a single HTTP request to the generate endpoint
func (c *Client) makeGenerateRequest(ctx context.Context, req GenerateRequest) (string, error) {
	// Marshal request
	reqBody, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("textgenwebui: failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/api/v1/generate", bytes.NewBuffer(reqBody))
	if err != nil {
		return "", fmt.Errorf("textgenwebui: failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", defaultUserAgent)

	// Make request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("textgenwebui: request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("textgenwebui: failed to read response: %w", err)
	}

	// Handle error responses
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("textgenwebui: HTTP %d: %s", resp.StatusCode, string(respBody))
	}

	// Parse successful response
	var response GenerateResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return "", fmt.Errorf("textgenwebui: failed to unmarshal response: %w", err)
	}

	if len(response.Results) == 0 {
		return "", fmt.Errorf("textgenwebui: no results returned")
	}

	return response.Results[0].Text, nil
}

// makeChatRequest makes a single HTTP request to the chat endpoint
func (c *Client) makeChatRequest(ctx context.Context, req ChatRequest) (string, error) {
	// Marshal request
	reqBody, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("textgenwebui: failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/api/v1/chat", bytes.NewBuffer(reqBody))
	if err != nil {
		return "", fmt.Errorf("textgenwebui: failed to create request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", defaultUserAgent)

	// Make request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("textgenwebui: request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("textgenwebui: failed to read response: %w", err)
	}

	// Handle error responses
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("textgenwebui: HTTP %d: %s", resp.StatusCode, string(respBody))
	}

	// Parse successful response
	var response ChatResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return "", fmt.Errorf("textgenwebui: failed to unmarshal response: %w", err)
	}

	if len(response.Results) == 0 {
		return "", fmt.Errorf("textgenwebui: no results returned")
	}

	// Extract the assistant's response from the last exchange
	history := response.Results[0].History
	if len(history.Visible) == 0 {
		return "", fmt.Errorf("textgenwebui: no chat history returned")
	}

	lastExchange := history.Visible[len(history.Visible)-1]
	if len(lastExchange) < 2 {
		return "", fmt.Errorf("textgenwebui: incomplete chat exchange")
	}

	return lastExchange[1], nil
}

// GetModelInfo returns information about the configured model
func (c *Client) GetModelInfo() evaluation.ModelInfo {
	return evaluation.ModelInfo{
		Provider:  "text-generation-webui",
		Name:      c.GetModelName(),
		Type:      "chat",
		MaxTokens: c.config.MaxTokens,
		Capabilities: []string{
			"chat",
			"text-generation",
			"local-inference",
			"character-chat",
			"instruct-mode",
			"advanced-sampling",
		},
	}
}

// ValidateConfig validates the client configuration
func (c *Client) ValidateConfig() error {
	if c.config.MaxTokens <= 0 {
		return fmt.Errorf("textgenwebui: max_tokens must be positive")
	}

	if c.config.Temperature < 0 || c.config.Temperature > 5 {
		return fmt.Errorf("textgenwebui: temperature must be between 0 and 5")
	}

	if c.config.TopP < 0 || c.config.TopP > 1 {
		return fmt.Errorf("textgenwebui: top_p must be between 0 and 1")
	}

	if c.config.TopK < 0 {
		return fmt.Errorf("textgenwebui: top_k must be non-negative")
	}

	validModes := []string{"chat", "instruct", "chat-instruct"}
	validMode := false
	for _, mode := range validModes {
		if c.config.Mode == mode {
			validMode = true
			break
		}
	}
	if !validMode {
		return fmt.Errorf("textgenwebui: mode must be one of: %v", validModes)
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

// IsServerAvailable checks if the text-generation-webui server is running
func (c *Client) IsServerAvailable(ctx context.Context) bool {
	// Simple health check using the model endpoint
	httpReq, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/api/v1/model", nil)
	if err != nil {
		return false
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}

// GetCurrentModel returns the currently loaded model
func (c *Client) GetCurrentModel(ctx context.Context) (string, error) {
	httpReq, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/api/v1/model", nil)
	if err != nil {
		return "", fmt.Errorf("textgenwebui: failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("textgenwebui: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("textgenwebui: HTTP %d", resp.StatusCode)
	}

	var modelResp ModelResponse
	if err := json.NewDecoder(resp.Body).Decode(&modelResp); err != nil {
		return "", fmt.Errorf("textgenwebui: failed to decode response: %w", err)
	}

	return modelResp.ModelName, nil
}

// GetSupportedModes returns the modes supported by text-generation-webui
func GetSupportedModes() []string {
	return []string{
		"chat",
		"instruct",
		"chat-instruct",
	}
}

// GetAdvancedSamplingParameters returns the advanced sampling parameters
func GetAdvancedSamplingParameters() []string {
	return []string{
		"temperature",
		"top_p",
		"top_k",
		"typical_p",
		"min_p",
		"repetition_penalty",
		"encoder_repetition_penalty",
		"frequency_penalty",
		"presence_penalty",
		"tfs_z",
		"top_a",
		"epsilon_cutoff",
		"eta_cutoff",
		"guidance_scale",
		"penalty_alpha",
		"mirostat_mode",
		"mirostat_tau",
		"mirostat_eta",
	}
}

// buildGenerateRequest builds a generate request
func (c *Client) buildGenerateRequest(prompt string) GenerateRequest {
	return GenerateRequest{
		Prompt:                   prompt,
		MaxTokens:                c.config.MaxTokens,
		Temperature:              c.config.Temperature,
		TopP:                     c.config.TopP,
		TopK:                     c.config.TopK,
		TypicalP:                 c.config.TypicalP,
		RepetitionPenalty:        c.config.RepetitionPenalty,
		EncoderRepetitionPenalty: c.config.EncoderRepetitionPenalty,
		Tfs:                      c.config.TfsZ,
		TopA:                     c.config.TopA,
		Epsilon:                  c.config.Epsilon,
		Eta:                      c.config.Eta,
		StoppingStrings:          c.config.StopSequences,
		BanEosToken:              c.config.BanEosToken,
	}
}

// Message represents a chat message
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// buildChatRequest builds a chat request
func (c *Client) buildChatRequest(messages []Message) ChatRequest {
	// Convert last message to user input
	var userInput string
	if len(messages) > 0 {
		userInput = messages[len(messages)-1].Content
	}
	
	return ChatRequest{
		UserInput:           userInput,
		MaxNewTokens:        c.config.MaxTokens,
		Mode:                c.config.Mode,
		YourName:            c.config.UserName,
		RegenerateMessage:   false,
		ContinueMessage:     false,
	}
}

// messagesToPrompt converts messages to a prompt format
func (c *Client) messagesToPrompt(messages []Message) string {
	var prompt string
	for _, msg := range messages {
		switch msg.Role {
		case "system":
			prompt += fmt.Sprintf("System: %s\n", msg.Content)
		case "user":
			prompt += fmt.Sprintf("User: %s\n", msg.Content)
		case "assistant":
			prompt += fmt.Sprintf("Assistant: %s\n", msg.Content)
		default:
			prompt += fmt.Sprintf("%s: %s\n", msg.Role, msg.Content)
		}
	}
	return prompt + "Assistant:"
}

// parseGenerateResponse parses a generate response
func (c *Client) parseGenerateResponse(data []byte) (string, error) {
	var response GenerateResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return "", fmt.Errorf("textgenwebui: failed to parse generate response: %w", err)
	}
	if len(response.Results) == 0 {
		return "", fmt.Errorf("textgenwebui: no results returned")
	}
	if response.Results[0].Text == "" {
		return "", fmt.Errorf("textgenwebui: empty response text")
	}
	return response.Results[0].Text, nil
}

// parseChatResponse parses a chat response
func (c *Client) parseChatResponse(data []byte) (string, error) {
	var response ChatResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return "", fmt.Errorf("textgenwebui: failed to parse chat response: %w", err)
	}
	if len(response.Results) == 0 {
		return "", fmt.Errorf("textgenwebui: no results returned")
	}
	if len(response.Results[0].History.Visible) == 0 {
		return "", fmt.Errorf("textgenwebui: no conversation history")
	}
	lastExchange := response.Results[0].History.Visible[len(response.Results[0].History.Visible)-1]
	if len(lastExchange) < 2 {
		return "", fmt.Errorf("textgenwebui: incomplete conversation turn")
	}
	return lastExchange[1], nil
}
