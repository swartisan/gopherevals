package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// ConfigManager handles CLI configuration and profiles
type ConfigManager struct {
	formatter    *Formatter
	configDir    string
	profilesDir  string
	globalConfig *GlobalConfig
}

// GlobalConfig represents the global CLI configuration
type GlobalConfig struct {
	DefaultProfile     string              `yaml:"default_profile"`
	Profiles           map[string]*Profile `yaml:"profiles"`
	Settings           *CLISettings        `yaml:"settings"`
	RecentConfigs      []string            `yaml:"recent_configs,omitempty"`
	Aliases            map[string]string   `yaml:"aliases,omitempty"`
	EnvironmentVars    map[string]string   `yaml:"environment_vars,omitempty"`
	TelemetryEnabled   bool                `yaml:"telemetry_enabled"`
	UpdateCheckEnabled bool                `yaml:"update_check_enabled"`
}

// Profile represents a configuration profile
type Profile struct {
	Name            string            `yaml:"name"`
	Description     string            `yaml:"description,omitempty"`
	ModelDefaults   *ModelDefaults    `yaml:"model_defaults,omitempty"`
	OutputDefaults  *OutputDefaults   `yaml:"output_defaults,omitempty"`
	TracingDefaults *TracingDefaults  `yaml:"tracing_defaults,omitempty"`
	Variables       map[string]string `yaml:"variables,omitempty"`
	CreatedAt       string            `yaml:"created_at"`
	LastUsed        string            `yaml:"last_used,omitempty"`
}

// ModelDefaults contains default model configuration
type ModelDefaults struct {
	Provider string                 `yaml:"provider"`
	Name     string                 `yaml:"name"`
	Config   map[string]interface{} `yaml:"config,omitempty"`
}

// OutputDefaults contains default output configuration
type OutputDefaults struct {
	Format   string `yaml:"format"`
	Console  bool   `yaml:"console"`
	FilePath string `yaml:"file_path,omitempty"`
}

// TracingDefaults contains default tracing configuration
type TracingDefaults struct {
	Enabled      bool   `yaml:"enabled"`
	ServiceName  string `yaml:"service_name"`
	Endpoint     string `yaml:"endpoint"`
	ExporterType string `yaml:"exporter_type"`
}

// CLISettings contains CLI behavior settings
type CLISettings struct {
	UseColors      bool   `yaml:"use_colors"`
	Verbose        bool   `yaml:"verbose"`
	ProgressBars   bool   `yaml:"progress_bars"`
	AutoSave       bool   `yaml:"auto_save"`
	ConfirmActions bool   `yaml:"confirm_actions"`
	Editor         string `yaml:"editor"`
	PagerCommand   string `yaml:"pager_command"`
	DefaultDataDir string `yaml:"default_data_dir"`
}

// NewConfigManager creates a new configuration manager
func NewConfigManager(formatter *Formatter) *ConfigManager {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "."
	}

	configDir := filepath.Join(homeDir, ".gopherevals")
	profilesDir := filepath.Join(configDir, "profiles")

	manager := &ConfigManager{
		formatter:   formatter,
		configDir:   configDir,
		profilesDir: profilesDir,
	}

	// Ensure directories exist
	os.MkdirAll(configDir, 0o755)
	os.MkdirAll(profilesDir, 0o755)

	// Load global config
	if err := manager.loadGlobalConfig(); err != nil {
		// Create default config if none exists
		manager.createDefaultConfig()
	}

	return manager
}

// loadGlobalConfig loads the global configuration
func (cm *ConfigManager) loadGlobalConfig() error {
	configPath := filepath.Join(cm.configDir, "config.yaml")

	data, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}

	cm.globalConfig = &GlobalConfig{}
	return yaml.Unmarshal(data, cm.globalConfig)
}

// saveGlobalConfig saves the global configuration
func (cm *ConfigManager) saveGlobalConfig() error {
	configPath := filepath.Join(cm.configDir, "config.yaml")

	data, err := yaml.Marshal(cm.globalConfig)
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0o644)
}

// createDefaultConfig creates a default configuration
func (cm *ConfigManager) createDefaultConfig() {
	cm.globalConfig = &GlobalConfig{
		DefaultProfile: "default",
		Profiles:       make(map[string]*Profile),
		Settings: &CLISettings{
			UseColors:      true,
			Verbose:        false,
			ProgressBars:   true,
			AutoSave:       true,
			ConfirmActions: true,
			Editor:         getDefaultEditor(),
			PagerCommand:   getDefaultPager(),
			DefaultDataDir: filepath.Join(cm.configDir, "data"),
		},
		RecentConfigs:      []string{},
		Aliases:            make(map[string]string),
		EnvironmentVars:    make(map[string]string),
		TelemetryEnabled:   false,
		UpdateCheckEnabled: true,
	}

	// Create default profile
	defaultProfile := &Profile{
		Name:        "default",
		Description: "Default configuration profile",
		ModelDefaults: &ModelDefaults{
			Provider: "openai",
			Name:     "gpt-3.5-turbo",
			Config: map[string]interface{}{
				"temperature": 0.7,
				"max_tokens":  2000,
			},
		},
		OutputDefaults: &OutputDefaults{
			Format:  "json",
			Console: true,
		},
		TracingDefaults: &TracingDefaults{
			Enabled:      false,
			ServiceName:  "gopherevals",
			Endpoint:     "localhost:4317",
			ExporterType: "otlp",
		},
		Variables: make(map[string]string),
		CreatedAt: getCurrentTimestamp(),
	}

	cm.globalConfig.Profiles["default"] = defaultProfile
	cm.saveGlobalConfig()
}

// GetProfile returns a profile by name
func (cm *ConfigManager) GetProfile(name string) (*Profile, error) {
	if name == "" {
		name = cm.globalConfig.DefaultProfile
	}

	profile, exists := cm.globalConfig.Profiles[name]
	if !exists {
		return nil, fmt.Errorf("profile '%s' not found", name)
	}

	return profile, nil
}

// CreateProfile creates a new profile
func (cm *ConfigManager) CreateProfile(name, description string) error {
	if _, exists := cm.globalConfig.Profiles[name]; exists {
		return fmt.Errorf("profile '%s' already exists", name)
	}

	profile := &Profile{
		Name:        name,
		Description: description,
		ModelDefaults: &ModelDefaults{
			Provider: "openai",
			Name:     "gpt-3.5-turbo",
		},
		OutputDefaults: &OutputDefaults{
			Format:  "json",
			Console: true,
		},
		TracingDefaults: &TracingDefaults{
			Enabled:      false,
			ServiceName:  "gopherevals",
			Endpoint:     "localhost:4317",
			ExporterType: "otlp",
		},
		Variables: make(map[string]string),
		CreatedAt: getCurrentTimestamp(),
	}

	cm.globalConfig.Profiles[name] = profile
	return cm.saveGlobalConfig()
}

// DeleteProfile deletes a profile
func (cm *ConfigManager) DeleteProfile(name string) error {
	if name == "default" {
		return fmt.Errorf("cannot delete default profile")
	}

	if _, exists := cm.globalConfig.Profiles[name]; !exists {
		return fmt.Errorf("profile '%s' not found", name)
	}

	delete(cm.globalConfig.Profiles, name)

	// Update default profile if it was deleted
	if cm.globalConfig.DefaultProfile == name {
		cm.globalConfig.DefaultProfile = "default"
	}

	return cm.saveGlobalConfig()
}

// ListProfiles returns all available profiles
func (cm *ConfigManager) ListProfiles() []*Profile {
	profiles := make([]*Profile, 0, len(cm.globalConfig.Profiles))
	for _, profile := range cm.globalConfig.Profiles {
		profiles = append(profiles, profile)
	}
	return profiles
}

// SetDefaultProfile sets the default profile
func (cm *ConfigManager) SetDefaultProfile(name string) error {
	if _, exists := cm.globalConfig.Profiles[name]; !exists {
		return fmt.Errorf("profile '%s' not found", name)
	}

	cm.globalConfig.DefaultProfile = name
	return cm.saveGlobalConfig()
}

// UpdateProfileModelDefaults updates model defaults for a profile
func (cm *ConfigManager) UpdateProfileModelDefaults(profileName string, provider, modelName string, config map[string]interface{}) error {
	profile, err := cm.GetProfile(profileName)
	if err != nil {
		return err
	}

	if profile.ModelDefaults == nil {
		profile.ModelDefaults = &ModelDefaults{}
	}

	profile.ModelDefaults.Provider = provider
	profile.ModelDefaults.Name = modelName
	profile.ModelDefaults.Config = config

	return cm.saveGlobalConfig()
}

// UpdateProfileOutputDefaults updates output defaults for a profile
func (cm *ConfigManager) UpdateProfileOutputDefaults(profileName, format string, console bool, filePath string) error {
	profile, err := cm.GetProfile(profileName)
	if err != nil {
		return err
	}

	if profile.OutputDefaults == nil {
		profile.OutputDefaults = &OutputDefaults{}
	}

	profile.OutputDefaults.Format = format
	profile.OutputDefaults.Console = console
	profile.OutputDefaults.FilePath = filePath

	return cm.saveGlobalConfig()
}

// SetProfileVariable sets a variable in a profile
func (cm *ConfigManager) SetProfileVariable(profileName, key, value string) error {
	profile, err := cm.GetProfile(profileName)
	if err != nil {
		return err
	}

	if profile.Variables == nil {
		profile.Variables = make(map[string]string)
	}

	profile.Variables[key] = value
	return cm.saveGlobalConfig()
}

// GetProfileVariable gets a variable from a profile
func (cm *ConfigManager) GetProfileVariable(profileName, key string) (string, error) {
	profile, err := cm.GetProfile(profileName)
	if err != nil {
		return "", err
	}

	if profile.Variables == nil {
		return "", fmt.Errorf("variable '%s' not found", key)
	}

	value, exists := profile.Variables[key]
	if !exists {
		return "", fmt.Errorf("variable '%s' not found", key)
	}

	return value, nil
}

// SetAlias sets a command alias
func (cm *ConfigManager) SetAlias(alias, command string) error {
	if cm.globalConfig.Aliases == nil {
		cm.globalConfig.Aliases = make(map[string]string)
	}

	cm.globalConfig.Aliases[alias] = command
	return cm.saveGlobalConfig()
}

// GetAlias gets a command alias
func (cm *ConfigManager) GetAlias(alias string) (string, bool) {
	if cm.globalConfig.Aliases == nil {
		return "", false
	}

	command, exists := cm.globalConfig.Aliases[alias]
	return command, exists
}

// DeleteAlias deletes a command alias
func (cm *ConfigManager) DeleteAlias(alias string) error {
	if cm.globalConfig.Aliases == nil {
		return fmt.Errorf("alias '%s' not found", alias)
	}

	if _, exists := cm.globalConfig.Aliases[alias]; !exists {
		return fmt.Errorf("alias '%s' not found", alias)
	}

	delete(cm.globalConfig.Aliases, alias)
	return cm.saveGlobalConfig()
}

// AddRecentConfig adds a config file to recent configs
func (cm *ConfigManager) AddRecentConfig(configPath string) error {
	// Remove if already exists
	for i, recent := range cm.globalConfig.RecentConfigs {
		if recent == configPath {
			cm.globalConfig.RecentConfigs = append(
				cm.globalConfig.RecentConfigs[:i],
				cm.globalConfig.RecentConfigs[i+1:]...,
			)
			break
		}
	}

	// Add to beginning
	cm.globalConfig.RecentConfigs = append([]string{configPath}, cm.globalConfig.RecentConfigs...)

	// Keep only last 10
	if len(cm.globalConfig.RecentConfigs) > 10 {
		cm.globalConfig.RecentConfigs = cm.globalConfig.RecentConfigs[:10]
	}

	return cm.saveGlobalConfig()
}

// GetRecentConfigs returns recent config files
func (cm *ConfigManager) GetRecentConfigs() []string {
	return cm.globalConfig.RecentConfigs
}

// GetSettings returns CLI settings
func (cm *ConfigManager) GetSettings() *CLISettings {
	return cm.globalConfig.Settings
}

// UpdateSettings updates CLI settings
func (cm *ConfigManager) UpdateSettings(settings *CLISettings) error {
	cm.globalConfig.Settings = settings
	return cm.saveGlobalConfig()
}

// GenerateConfigFromProfile generates a full config file from a profile
func (cm *ConfigManager) GenerateConfigFromProfile(profileName string) (*evaluation.Config, error) {
	profile, err := cm.GetProfile(profileName)
	if err != nil {
		return nil, err
	}

	config := &evaluation.Config{}

	// Model configuration
	if profile.ModelDefaults != nil {
		config.Model = evaluation.ModelConfig{
			Provider: profile.ModelDefaults.Provider,
			Name:     profile.ModelDefaults.Name,
			Config:   profile.ModelDefaults.Config,
		}
	}

	// Output configuration
	if profile.OutputDefaults != nil {
		config.Output = evaluation.OutputConfig{
			Format:  profile.OutputDefaults.Format,
			Console: profile.OutputDefaults.Console,
			File:    profile.OutputDefaults.FilePath,
		}
	}

	// Tracing configuration
	if profile.TracingDefaults != nil {
		config.Tracing = evaluation.TracingConfig{
			Enabled:      profile.TracingDefaults.Enabled,
			ServiceName:  profile.TracingDefaults.ServiceName,
			Endpoint:     profile.TracingDefaults.Endpoint,
			ExporterType: profile.TracingDefaults.ExporterType,
		}
	}

	// Add profile variables to config
	if len(profile.Variables) > 0 {
		if config.Variables == nil {
			config.Variables = make(map[string]string)
		}
		for k, v := range profile.Variables {
			config.Variables[k] = v
		}
	}

	return config, nil
}

// ExportProfile exports a profile to a file
func (cm *ConfigManager) ExportProfile(profileName, filePath string) error {
	profile, err := cm.GetProfile(profileName)
	if err != nil {
		return err
	}

	data, err := yaml.Marshal(profile)
	if err != nil {
		return err
	}

	return os.WriteFile(filePath, data, 0o644)
}

// ImportProfile imports a profile from a file
func (cm *ConfigManager) ImportProfile(filePath, profileName string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	profile := &Profile{}
	if err := yaml.Unmarshal(data, profile); err != nil {
		return err
	}

	profile.Name = profileName
	profile.CreatedAt = getCurrentTimestamp()

	cm.globalConfig.Profiles[profileName] = profile
	return cm.saveGlobalConfig()
}

// GetConfigDir returns the configuration directory
func (cm *ConfigManager) GetConfigDir() string {
	return cm.configDir
}

// Helper functions

func getDefaultEditor() string {
	if editor := os.Getenv("EDITOR"); editor != "" {
		return editor
	}
	if editor := os.Getenv("VISUAL"); editor != "" {
		return editor
	}
	return "nano" // fallback
}

func getDefaultPager() string {
	if pager := os.Getenv("PAGER"); pager != "" {
		return pager
	}
	return "less" // fallback
}

func getCurrentTimestamp() string {
	return fmt.Sprintf("%d", os.Getpid()) // Simple timestamp for demo
}

// ResolveConfigPath resolves a config path, checking recent configs and profiles
func (cm *ConfigManager) ResolveConfigPath(path string) (string, error) {
	// If it's a full path and exists, return it
	if filepath.IsAbs(path) {
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
		return "", fmt.Errorf("config file not found: %s", path)
	}

	// Check if it's a profile name
	if profile, err := cm.GetProfile(path); err == nil {
		// Generate temporary config from profile
		tempDir := filepath.Join(cm.configDir, "temp")
		os.MkdirAll(tempDir, 0o755)

		tempPath := filepath.Join(tempDir, fmt.Sprintf("profile_%s.yaml", profile.Name))
		config, err := cm.GenerateConfigFromProfile(path)
		if err != nil {
			return "", err
		}

		data, err := yaml.Marshal(config)
		if err != nil {
			return "", err
		}

		if err := os.WriteFile(tempPath, data, 0o644); err != nil {
			return "", err
		}

		return tempPath, nil
	}

	// Check recent configs
	for _, recent := range cm.globalConfig.RecentConfigs {
		if strings.HasSuffix(recent, path) {
			if _, err := os.Stat(recent); err == nil {
				return recent, nil
			}
		}
	}

	// Check current directory
	currentPath := filepath.Join(".", path)
	if _, err := os.Stat(currentPath); err == nil {
		abs, _ := filepath.Abs(currentPath)
		return abs, nil
	}

	return "", fmt.Errorf("config not found: %s (checked profiles, recent configs, and current directory)", path)
}

// ValidateProfile validates a profile configuration
func (cm *ConfigManager) ValidateProfile(profileName string) error {
	profile, err := cm.GetProfile(profileName)
	if err != nil {
		return err
	}

	// Validate model defaults
	if profile.ModelDefaults != nil {
		if profile.ModelDefaults.Provider == "" {
			return fmt.Errorf("profile '%s': model provider is required", profileName)
		}
		if profile.ModelDefaults.Name == "" {
			return fmt.Errorf("profile '%s': model name is required", profileName)
		}
	}

	// Validate output defaults
	if profile.OutputDefaults != nil {
		validFormats := []string{"json", "yaml", "table"}
		if profile.OutputDefaults.Format != "" {
			found := false
			for _, format := range validFormats {
				if profile.OutputDefaults.Format == format {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("profile '%s': invalid output format '%s' (valid: %s)",
					profileName, profile.OutputDefaults.Format, strings.Join(validFormats, ", "))
			}
		}
	}

	return nil
}
