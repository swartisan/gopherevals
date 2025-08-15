package gophereval

import (
	"context"
	"fmt"
	"sync"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// MockModel provides a mock LLM implementation for testing
type MockModel struct {
	responses []string
	index     int
	mu        sync.Mutex
	modelName string
}

// NewMockModel creates a new mock model with predefined responses
func NewMockModel(responses ...string) *MockModel {
	return &MockModel{
		responses: responses,
		modelName: "mock-model",
	}
}

// Generate returns the next response in the sequence
func (m *MockModel) Generate(ctx context.Context, prompt string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if len(m.responses) == 0 {
		return "", fmt.Errorf("no responses configured for mock model")
	}
	
	// Return responses in round-robin fashion
	response := m.responses[m.index%len(m.responses)]
	m.index++
	
	return response, nil
}

// GenerateWithMessages returns the next response for message-based generation
func (m *MockModel) GenerateWithMessages(ctx context.Context, messages []evaluation.Message) (string, error) {
	// For simplicity, just use the last message as the prompt
	if len(messages) > 0 {
		return m.Generate(ctx, messages[len(messages)-1].Content)
	}
	return m.Generate(ctx, "")
}

// GetModelName returns the model name
func (m *MockModel) GetModelName() string {
	return m.modelName
}

// SetModelName sets a custom model name
func (m *MockModel) SetModelName(name string) *MockModel {
	m.modelName = name
	return m
}

// Reset resets the response index to start from the beginning
func (m *MockModel) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.index = 0
}

// AddResponse adds a new response to the mock model
func (m *MockModel) AddResponse(response string) *MockModel {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.responses = append(m.responses, response)
	return m
}

// ConfigurableModel provides a mock model with configurable behavior
type ConfigurableModel struct {
	generateFunc         func(ctx context.Context, prompt string) (string, error)
	generateMessagesFunc func(ctx context.Context, messages []evaluation.Message) (string, error)
	modelName           string
}

// NewConfigurableModel creates a new configurable mock model
func NewConfigurableModel(name string) *ConfigurableModel {
	return &ConfigurableModel{
		modelName: name,
		generateFunc: func(ctx context.Context, prompt string) (string, error) {
			return fmt.Sprintf("Response to: %s", prompt), nil
		},
		generateMessagesFunc: func(ctx context.Context, messages []evaluation.Message) (string, error) {
			if len(messages) > 0 {
				return fmt.Sprintf("Response to: %s", messages[len(messages)-1].Content), nil
			}
			return "No messages provided", nil
		},
	}
}

// Generate calls the configured generate function
func (m *ConfigurableModel) Generate(ctx context.Context, prompt string) (string, error) {
	if m.generateFunc != nil {
		return m.generateFunc(ctx, prompt)
	}
	return "", fmt.Errorf("generate function not configured")
}

// GenerateWithMessages calls the configured message generation function
func (m *ConfigurableModel) GenerateWithMessages(ctx context.Context, messages []evaluation.Message) (string, error) {
	if m.generateMessagesFunc != nil {
		return m.generateMessagesFunc(ctx, messages)
	}
	return "", fmt.Errorf("generate messages function not configured")
}

// GetModelName returns the model name
func (m *ConfigurableModel) GetModelName() string {
	return m.modelName
}

// OnGenerate sets the generate function
func (m *ConfigurableModel) OnGenerate(fn func(ctx context.Context, prompt string) (string, error)) *ConfigurableModel {
	m.generateFunc = fn
	return m
}

// OnGenerateMessages sets the message generation function
func (m *ConfigurableModel) OnGenerateMessages(fn func(ctx context.Context, messages []evaluation.Message) (string, error)) *ConfigurableModel {
	m.generateMessagesFunc = fn
	return m
}

// ErrorModel always returns an error for testing error handling
type ErrorModel struct {
	err       error
	modelName string
}

// NewErrorModel creates a model that always returns an error
func NewErrorModel(err error) *ErrorModel {
	return &ErrorModel{
		err:       err,
		modelName: "error-model",
	}
}

// Generate always returns an error
func (m *ErrorModel) Generate(ctx context.Context, prompt string) (string, error) {
	return "", m.err
}

// GenerateWithMessages always returns an error
func (m *ErrorModel) GenerateWithMessages(ctx context.Context, messages []evaluation.Message) (string, error) {
	return "", m.err
}

// GetModelName returns the model name
func (m *ErrorModel) GetModelName() string {
	return m.modelName
}