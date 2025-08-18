// Package config provides simple configuration management for GopherEvals
package config

import (
	"fmt"
	"os"
	"strings"
)

// SimpleConfigValidator provides basic configuration validation
type SimpleConfigValidator struct{}

// NewSimpleValidator creates a new simple configuration validator
func NewSimpleValidator() *SimpleConfigValidator {
	return &SimpleConfigValidator{}
}

// ValidateEnvironment validates that required environment variables are set
func (v *SimpleConfigValidator) ValidateEnvironment(provider string) error {
	var requiredVars []string
	
	switch strings.ToLower(provider) {
	case "openai":
		requiredVars = []string{"OPENAI_API_KEY"}
	case "anthropic":
		requiredVars = []string{"ANTHROPIC_API_KEY"}
	case "cohere":
		requiredVars = []string{"COHERE_API_KEY"}
	case "bedrock":
		requiredVars = []string{"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY"}
	default:
		// No validation for unknown providers
		return nil
	}
	
	var missing []string
	for _, envVar := range requiredVars {
		if os.Getenv(envVar) == "" {
			missing = append(missing, envVar)
		}
	}
	
	if len(missing) > 0 {
		return fmt.Errorf("missing required environment variables for %s: %s", 
			provider, strings.Join(missing, ", "))
	}
	
	return nil
}

// ValidateBasicConfig validates basic configuration requirements
func (v *SimpleConfigValidator) ValidateBasicConfig(modelProvider, datasetPath string) error {
	if modelProvider == "" {
		return fmt.Errorf("model provider cannot be empty")
	}
	
	if datasetPath == "" {
		return fmt.Errorf("dataset path cannot be empty")
	}
	
	if _, err := os.Stat(datasetPath); os.IsNotExist(err) {
		return fmt.Errorf("dataset file does not exist: %s", datasetPath)
	}
	
	return nil
}

// GetDefaultProviderConfig returns default configuration for a provider
func GetDefaultProviderConfig(provider string) map[string]interface{} {
	switch strings.ToLower(provider) {
	case "openai":
		return map[string]interface{}{
			"model":       "gpt-3.5-turbo",
			"temperature": 0.0,
			"max_tokens":  1000,
		}
	case "anthropic":
		return map[string]interface{}{
			"model":       "claude-3-sonnet-20240229",
			"temperature": 0.0,
			"max_tokens":  1000,
		}
	case "cohere":
		return map[string]interface{}{
			"model":       "command-r",
			"temperature": 0.0,
			"max_tokens":  1000,
		}
	case "bedrock":
		return map[string]interface{}{
			"model":       "anthropic.claude-3-sonnet-20240229-v1:0",
			"region":      "us-east-1",
			"temperature": 0.0,
			"max_tokens":  1000,
		}
	default:
		return map[string]interface{}{
			"temperature": 0.0,
			"max_tokens":  1000,
		}
	}
}