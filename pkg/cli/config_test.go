package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewConfigManager(t *testing.T) {
	// Create temporary directory for test
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	formatter := NewFormatter(nil)
	configManager := NewConfigManager(formatter)

	if configManager == nil {
		t.Fatal("Expected non-nil config manager")
	}

	expectedConfigDir := filepath.Join(tempDir, ".gopherevals")
	if configManager.configDir != expectedConfigDir {
		t.Errorf("Expected config dir %s, got %s", expectedConfigDir, configManager.configDir)
	}

	// Check that directories were created
	if _, err := os.Stat(configManager.configDir); os.IsNotExist(err) {
		t.Error("Config directory should have been created")
	}

	if _, err := os.Stat(configManager.profilesDir); os.IsNotExist(err) {
		t.Error("Profiles directory should have been created")
	}

	// Check that default config was created
	if configManager.globalConfig == nil {
		t.Error("Global config should have been initialized")
	}

	// Check default profile exists
	defaultProfile, err := configManager.GetProfile("default")
	if err != nil {
		t.Errorf("Default profile should exist: %v", err)
	}
	if defaultProfile.Name != "default" {
		t.Errorf("Expected default profile name 'default', got %s", defaultProfile.Name)
	}
}

func TestCreateAndDeleteProfile(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	formatter := NewFormatter(nil)
	configManager := NewConfigManager(formatter)

	profileName := "test-profile"
	description := "Test profile description"

	// Create profile
	err := configManager.CreateProfile(profileName, description)
	if err != nil {
		t.Fatalf("Failed to create profile: %v", err)
	}

	// Check profile exists
	profile, err := configManager.GetProfile(profileName)
	if err != nil {
		t.Fatalf("Failed to get created profile: %v", err)
	}

	if profile.Name != profileName {
		t.Errorf("Expected profile name %s, got %s", profileName, profile.Name)
	}
	if profile.Description != description {
		t.Errorf("Expected description %s, got %s", description, profile.Description)
	}

	// Try to create duplicate profile
	err = configManager.CreateProfile(profileName, "Another description")
	if err == nil {
		t.Error("Expected error when creating duplicate profile")
	}

	// Delete profile
	err = configManager.DeleteProfile(profileName)
	if err != nil {
		t.Fatalf("Failed to delete profile: %v", err)
	}

	// Check profile no longer exists
	_, err = configManager.GetProfile(profileName)
	if err == nil {
		t.Error("Expected error when getting deleted profile")
	}
}

func TestCannotDeleteDefaultProfile(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	formatter := NewFormatter(nil)
	configManager := NewConfigManager(formatter)

	err := configManager.DeleteProfile("default")
	if err == nil {
		t.Error("Expected error when trying to delete default profile")
	}
}

func TestSetAndGetDefaultProfile(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	formatter := NewFormatter(nil)
	configManager := NewConfigManager(formatter)

	// Create test profile
	testProfileName := "test-profile"
	err := configManager.CreateProfile(testProfileName, "Test")
	if err != nil {
		t.Fatalf("Failed to create test profile: %v", err)
	}

	// Set as default
	err = configManager.SetDefaultProfile(testProfileName)
	if err != nil {
		t.Fatalf("Failed to set default profile: %v", err)
	}

	if configManager.globalConfig.DefaultProfile != testProfileName {
		t.Errorf("Expected default profile %s, got %s", testProfileName, configManager.globalConfig.DefaultProfile)
	}

	// Try to set non-existent profile as default
	err = configManager.SetDefaultProfile("non-existent")
	if err == nil {
		t.Error("Expected error when setting non-existent profile as default")
	}
}

func TestProfileVariables(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	formatter := NewFormatter(nil)
	configManager := NewConfigManager(formatter)

	profileName := "default"
	key := "test_key"
	value := "test_value"

	// Set variable
	err := configManager.SetProfileVariable(profileName, key, value)
	if err != nil {
		t.Fatalf("Failed to set profile variable: %v", err)
	}

	// Get variable
	retrievedValue, err := configManager.GetProfileVariable(profileName, key)
	if err != nil {
		t.Fatalf("Failed to get profile variable: %v", err)
	}

	if retrievedValue != value {
		t.Errorf("Expected variable value %s, got %s", value, retrievedValue)
	}

	// Try to get non-existent variable
	_, err = configManager.GetProfileVariable(profileName, "non-existent")
	if err == nil {
		t.Error("Expected error when getting non-existent variable")
	}
}

func TestAliases(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	formatter := NewFormatter(nil)
	configManager := NewConfigManager(formatter)

	alias := "test-alias"
	command := "run -c config.yaml"

	// Set alias
	err := configManager.SetAlias(alias, command)
	if err != nil {
		t.Fatalf("Failed to set alias: %v", err)
	}

	// Get alias
	retrievedCommand, exists := configManager.GetAlias(alias)
	if !exists {
		t.Error("Alias should exist")
	}
	if retrievedCommand != command {
		t.Errorf("Expected alias command %s, got %s", command, retrievedCommand)
	}

	// Delete alias
	err = configManager.DeleteAlias(alias)
	if err != nil {
		t.Fatalf("Failed to delete alias: %v", err)
	}

	// Check alias no longer exists
	_, exists = configManager.GetAlias(alias)
	if exists {
		t.Error("Alias should no longer exist")
	}

	// Try to delete non-existent alias
	err = configManager.DeleteAlias("non-existent")
	if err == nil {
		t.Error("Expected error when deleting non-existent alias")
	}
}

func TestRecentConfigs(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	formatter := NewFormatter(nil)
	configManager := NewConfigManager(formatter)

	configs := []string{
		"/path/to/config1.yaml",
		"/path/to/config2.yaml",
		"/path/to/config3.yaml",
	}

	// Add configs
	for _, config := range configs {
		err := configManager.AddRecentConfig(config)
		if err != nil {
			t.Fatalf("Failed to add recent config: %v", err)
		}
	}

	// Get recent configs
	recent := configManager.GetRecentConfigs()
	if len(recent) != len(configs) {
		t.Errorf("Expected %d recent configs, got %d", len(configs), len(recent))
	}

	// Configs should be in reverse order (most recent first)
	if recent[0] != configs[len(configs)-1] {
		t.Errorf("Expected most recent config %s, got %s", configs[len(configs)-1], recent[0])
	}

	// Add duplicate config
	err := configManager.AddRecentConfig(configs[0])
	if err != nil {
		t.Fatalf("Failed to add duplicate config: %v", err)
	}

	recent = configManager.GetRecentConfigs()
	if recent[0] != configs[0] {
		t.Error("Duplicate config should be moved to front")
	}

	// Should still have same number of unique configs
	if len(recent) != len(configs) {
		t.Errorf("Expected %d recent configs after duplicate, got %d", len(configs), len(recent))
	}
}

func TestSettingsManagement(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	formatter := NewFormatter(nil)
	configManager := NewConfigManager(formatter)

	// Get initial settings
	settings := configManager.GetSettings()
	if settings == nil {
		t.Fatal("Settings should not be nil")
	}

	// Modify settings
	newSettings := &CLISettings{
		UseColors:      false,
		Verbose:        true,
		ProgressBars:   false,
		AutoSave:       false,
		ConfirmActions: false,
		Editor:         "vim",
		PagerCommand:   "more",
		DefaultDataDir: "/custom/data",
	}

	err := configManager.UpdateSettings(newSettings)
	if err != nil {
		t.Fatalf("Failed to update settings: %v", err)
	}

	// Verify settings were updated
	updatedSettings := configManager.GetSettings()
	if updatedSettings.UseColors != newSettings.UseColors {
		t.Errorf("UseColors not updated correctly")
	}
	if updatedSettings.Verbose != newSettings.Verbose {
		t.Errorf("Verbose not updated correctly")
	}
	if updatedSettings.Editor != newSettings.Editor {
		t.Errorf("Editor not updated correctly")
	}
}

func TestValidateProfile(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	formatter := NewFormatter(nil)
	configManager := NewConfigManager(formatter)

	// Default profile should be valid
	err := configManager.ValidateProfile("default")
	if err != nil {
		t.Errorf("Default profile should be valid: %v", err)
	}

	// Create profile with invalid output format
	profileName := "invalid-profile"
	err = configManager.CreateProfile(profileName, "Invalid profile")
	if err != nil {
		t.Fatalf("Failed to create profile: %v", err)
	}

	err = configManager.UpdateProfileOutputDefaults(profileName, "invalid-format", true, "")
	if err != nil {
		t.Fatalf("Failed to update profile output defaults: %v", err)
	}

	// Validation should fail
	err = configManager.ValidateProfile(profileName)
	if err == nil {
		t.Error("Expected validation error for invalid output format")
	}
}

func TestExportImportProfile(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	formatter := NewFormatter(nil)
	configManager := NewConfigManager(formatter)

	// Create test profile
	profileName := "export-test"
	description := "Profile for export test"
	err := configManager.CreateProfile(profileName, description)
	if err != nil {
		t.Fatalf("Failed to create profile: %v", err)
	}

	// Add some configuration
	err = configManager.UpdateProfileModelDefaults(profileName, "openai", "gpt-4", map[string]interface{}{
		"temperature": 0.5,
		"max_tokens":  1000,
	})
	if err != nil {
		t.Fatalf("Failed to update model defaults: %v", err)
	}

	// Export profile
	exportPath := filepath.Join(tempDir, "exported-profile.yaml")
	err = configManager.ExportProfile(profileName, exportPath)
	if err != nil {
		t.Fatalf("Failed to export profile: %v", err)
	}

	// Check export file exists
	if _, err := os.Stat(exportPath); os.IsNotExist(err) {
		t.Error("Export file should exist")
	}

	// Delete original profile
	err = configManager.DeleteProfile(profileName)
	if err != nil {
		t.Fatalf("Failed to delete profile: %v", err)
	}

	// Import profile with new name
	importedName := "imported-profile"
	err = configManager.ImportProfile(exportPath, importedName)
	if err != nil {
		t.Fatalf("Failed to import profile: %v", err)
	}

	// Verify imported profile
	importedProfile, err := configManager.GetProfile(importedName)
	if err != nil {
		t.Fatalf("Failed to get imported profile: %v", err)
	}

	if importedProfile.Name != importedName {
		t.Errorf("Expected imported profile name %s, got %s", importedName, importedProfile.Name)
	}

	if importedProfile.ModelDefaults == nil {
		t.Error("Model defaults should be imported")
	} else {
		if importedProfile.ModelDefaults.Provider != "openai" {
			t.Errorf("Expected provider openai, got %s", importedProfile.ModelDefaults.Provider)
		}
		if importedProfile.ModelDefaults.Name != "gpt-4" {
			t.Errorf("Expected model gpt-4, got %s", importedProfile.ModelDefaults.Name)
		}
	}
}

func TestResolveConfigPath(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	formatter := NewFormatter(nil)
	configManager := NewConfigManager(formatter)

	// Test resolving profile name
	resolvedPath, err := configManager.ResolveConfigPath("default")
	if err != nil {
		t.Fatalf("Failed to resolve default profile: %v", err)
	}

	// Should generate a temporary config file
	if _, err := os.Stat(resolvedPath); os.IsNotExist(err) {
		t.Error("Resolved config file should exist")
	}

	// Test resolving absolute path
	configPath := filepath.Join(tempDir, "test-config.yaml")
	configContent := `
model:
  provider: openai
  name: gpt-3.5-turbo
dataset:
  path: test.jsonl
evaluators:
  - name: JSONValidity
output:
  format: json
  console: true
`
	err = os.WriteFile(configPath, []byte(configContent), 0o644)
	if err != nil {
		t.Fatalf("Failed to create test config file: %v", err)
	}

	resolvedPath, err = configManager.ResolveConfigPath(configPath)
	if err != nil {
		t.Fatalf("Failed to resolve absolute path: %v", err)
	}

	if resolvedPath != configPath {
		t.Errorf("Expected resolved path %s, got %s", configPath, resolvedPath)
	}

	// Test resolving non-existent path
	_, err = configManager.ResolveConfigPath("non-existent.yaml")
	if err == nil {
		t.Error("Expected error when resolving non-existent path")
	}
}
