package ollama

import (
	"strings"
	"testing"
)

func TestNewClient_Simple(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid config",
			config: Config{
				BaseURL: "http://localhost:11434",
				Model:   "llama2",
			},
			wantErr: false,
		},
		{
			name: "empty model uses default",
			config: Config{
				BaseURL: "http://localhost:11434",
				Model:   "",
			},
			wantErr: false,
		},
		{
			name: "defaults applied",
			config: Config{
				Model: "llama2",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.config)
			if tt.wantErr {
				if err == nil {
					t.Errorf("NewClient() expected error but got nil")
				}
				if !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("NewClient() error = %v, want error containing %v", err, tt.errMsg)
				}
				return
			}
			if err != nil {
				t.Errorf("NewClient() unexpected error = %v", err)
				return
			}
			if client == nil {
				t.Errorf("NewClient() returned nil client")
				return
			}

			// Check defaults were applied
			if client.config.BaseURL == "" {
				t.Errorf("NewClient() did not apply default BaseURL")
			}
			if client.config.Timeout == 0 {
				t.Errorf("NewClient() did not apply default Timeout")
			}
		})
	}
}

func TestClient_GetModelName_Simple(t *testing.T) {
	config := Config{
		BaseURL: "http://localhost:11434",
		Model:   "llama2",
	}
	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	modelName := client.GetModelName()
	if modelName != "llama2" {
		t.Errorf("GetModelName() = %v, want %v", modelName, "llama2")
	}
}

func TestClient_ValidateConfig_Simple(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid config",
			config: Config{
				BaseURL:     "http://localhost:11434",
				Model:       "llama2",
				Temperature: 0.7,
				TopP:        0.9,
			},
			wantErr: false,
		},
		{
			name: "temperature out of range",
			config: Config{
				BaseURL:     "http://localhost:11434",
				Model:       "llama2",
				Temperature: 3.0,
			},
			wantErr: true,
			errMsg:  "ollama: temperature must be between 0 and 2",
		},
		{
			name: "top_p out of range",
			config: Config{
				BaseURL: "http://localhost:11434",
				Model:   "llama2",
				TopP:    1.5,
			},
			wantErr: true,
			errMsg:  "ollama: top_p must be between 0 and 1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &Client{
				config: tt.config,
			}

			err := client.ValidateConfig()
			if tt.wantErr {
				if err == nil {
					t.Errorf("ValidateConfig() expected error but got nil")
				}
				if !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("ValidateConfig() error = %v, want error containing %v", err, tt.errMsg)
				}
				return
			}
			if err != nil {
				t.Errorf("ValidateConfig() unexpected error = %v", err)
			}
		})
	}
}

func TestClient_GetModelInfo_Simple(t *testing.T) {
	config := Config{
		BaseURL: "http://localhost:11434",
		Model:   "mistral:7b",
	}
	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	info := client.GetModelInfo()

	if info.Provider != "ollama" {
		t.Errorf("GetModelInfo() Provider = %v, want ollama", info.Provider)
	}
	if info.Name != "mistral:7b" {
		t.Errorf("GetModelInfo() Name = %v, want mistral:7b", info.Name)
	}
	if info.Type != "chat" {
		t.Errorf("GetModelInfo() Type = %v, want chat", info.Type)
	}

	// Check capabilities
	hasChat := false
	hasLocalInference := false
	for _, cap := range info.Capabilities {
		if cap == "chat" {
			hasChat = true
		}
		if cap == "local-inference" {
			hasLocalInference = true
		}
	}
	if !hasChat {
		t.Errorf("GetModelInfo() missing 'chat' capability")
	}
	if !hasLocalInference {
		t.Errorf("GetModelInfo() missing 'local-inference' capability")
	}
}

func TestClient_Close_Simple(t *testing.T) {
	config := Config{
		BaseURL: "http://localhost:11434",
		Model:   "llama2",
	}
	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	err = client.Close()
	if err != nil {
		t.Errorf("Close() error = %v", err)
	}
}
