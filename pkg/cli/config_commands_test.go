package cli

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestConfigCommandsHelp(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false) // Ensure consistent output for testing
	configManager := NewConfigManager(formatter)
	configCommands := NewConfigCommands(configManager, formatter)

	err := configCommands.ShowConfigHelp()
	if err != nil {
		t.Fatalf("ShowConfigHelp failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(strings.ToUpper(output), "CONFIGURATION MANAGEMENT") {
		t.Errorf("Help output should contain 'Configuration Management', got: %s", output)
	}
	if !strings.Contains(output, "Profile Management") {
		t.Error("Help output should contain 'Profile Management'")
	}
}

func TestListProfiles(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false) // Ensure consistent output for testing
	configManager := NewConfigManager(formatter)
	configCommands := NewConfigCommands(configManager, formatter)

	// Create additional profile
	err := configManager.CreateProfile("test-profile", "Test profile")
	if err != nil {
		t.Fatalf("Failed to create test profile: %v", err)
	}

	err = configCommands.ListProfiles()
	if err != nil {
		t.Fatalf("ListProfiles failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(strings.ToUpper(output), "CONFIGURATION PROFILES") {
		t.Error("Output should contain 'Configuration Profiles'")
	}
	if !strings.Contains(output, "default") {
		t.Error("Output should contain default profile")
	}
	if !strings.Contains(output, "test-profile") {
		t.Error("Output should contain test-profile")
	}
	if !strings.Contains(output, "✓ Default") {
		t.Error("Output should show default profile marker")
	}
}

func TestShowProfile(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false) // Ensure consistent output for testing
	configManager := NewConfigManager(formatter)
	configCommands := NewConfigCommands(configManager, formatter)

	// Show default profile
	err := configCommands.ShowProfile([]string{})
	if err != nil {
		t.Fatalf("ShowProfile failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(strings.ToUpper(output), "PROFILE: DEFAULT") {
		t.Error("Output should contain 'Profile: default'")
	}
	if !strings.Contains(output, "Model Defaults") {
		t.Error("Output should contain 'Model Defaults'")
	}

	// Test non-existent profile
	buf.Reset()
	err = configCommands.ShowProfile([]string{"non-existent"})
	if err == nil {
		t.Error("Expected error for non-existent profile")
	}
}

func TestCreateProfile(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false) // Ensure consistent output for testing
	configManager := NewConfigManager(formatter)
	configCommands := NewConfigCommands(configManager, formatter)

	// Create profile
	profileName := "new-profile"
	description := "New test profile"
	err := configCommands.CreateProfile([]string{profileName, description})
	if err != nil {
		t.Fatalf("CreateProfile failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Profile 'new-profile' created successfully") {
		t.Error("Output should confirm profile creation")
	}

	// Verify profile was created
	profile, err := configManager.GetProfile(profileName)
	if err != nil {
		t.Fatalf("Profile should have been created: %v", err)
	}
	if profile.Description != description {
		t.Errorf("Expected description %s, got %s", description, profile.Description)
	}

	// Test missing name
	buf.Reset()
	err = configCommands.CreateProfile([]string{})
	if err == nil {
		t.Error("Expected error for missing profile name")
	}
}

func TestSetDefaultProfile(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false) // Ensure consistent output for testing
	configManager := NewConfigManager(formatter)
	configCommands := NewConfigCommands(configManager, formatter)

	// Create test profile
	profileName := "test-default"
	err := configManager.CreateProfile(profileName, "Test")
	if err != nil {
		t.Fatalf("Failed to create profile: %v", err)
	}

	// Set as default
	err = configCommands.SetDefaultProfile([]string{profileName})
	if err != nil {
		t.Fatalf("SetDefaultProfile failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Default profile set to 'test-default'") {
		t.Error("Output should confirm default profile change")
	}

	// Verify default was changed
	if configManager.globalConfig.DefaultProfile != profileName {
		t.Errorf("Expected default profile %s, got %s", profileName, configManager.globalConfig.DefaultProfile)
	}

	// Test missing name
	buf.Reset()
	err = configCommands.SetDefaultProfile([]string{})
	if err == nil {
		t.Error("Expected error for missing profile name")
	}
}

func TestValidateProfileCommand(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false) // Ensure consistent output for testing
	configManager := NewConfigManager(formatter)
	configCommands := NewConfigCommands(configManager, formatter)

	// Validate default profile (should be valid)
	err := configCommands.ValidateProfile([]string{})
	if err != nil {
		t.Fatalf("ValidateProfile failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Profile 'default' is valid") {
		t.Error("Output should confirm profile validity")
	}
}

func TestShowSettings(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false) // Ensure consistent output for testing
	configManager := NewConfigManager(formatter)
	configCommands := NewConfigCommands(configManager, formatter)

	err := configCommands.ShowSettings()
	if err != nil {
		t.Fatalf("ShowSettings failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(strings.ToUpper(output), "CLI SETTINGS") {
		t.Error("Output should contain 'CLI Settings'")
	}
	if !strings.Contains(output, "Use Colors") {
		t.Error("Output should contain settings fields")
	}
}

func TestSetSetting(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false) // Ensure consistent output for testing
	configManager := NewConfigManager(formatter)
	configCommands := NewConfigCommands(configManager, formatter)

	// Set a boolean setting
	err := configCommands.SetSetting([]string{"verbose", "true"})
	if err != nil {
		t.Fatalf("SetSetting failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Setting 'verbose' updated to 'true'") {
		t.Error("Output should confirm setting update")
	}

	// Verify setting was changed
	settings := configManager.GetSettings()
	if !settings.Verbose {
		t.Error("Verbose setting should be true")
	}

	// Test invalid setting
	buf.Reset()
	err = configCommands.SetSetting([]string{"invalid-setting", "value"})
	if err == nil {
		t.Error("Expected error for invalid setting")
	}

	// Test missing arguments
	buf.Reset()
	err = configCommands.SetSetting([]string{"verbose"})
	if err == nil {
		t.Error("Expected error for missing value")
	}
}

func TestListAliases(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false) // Ensure consistent output for testing
	configManager := NewConfigManager(formatter)
	configCommands := NewConfigCommands(configManager, formatter)

	// Initially no aliases
	err := configCommands.ListAliases()
	if err != nil {
		t.Fatalf("ListAliases failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "No aliases configured") {
		t.Error("Should show no aliases message")
	}

	// Add alias
	err = configManager.SetAlias("test-alias", "run -c config.yaml")
	if err != nil {
		t.Fatalf("Failed to set alias: %v", err)
	}

	buf.Reset()
	err = configCommands.ListAliases()
	if err != nil {
		t.Fatalf("ListAliases failed: %v", err)
	}

	output = buf.String()
	if !strings.Contains(output, "test-alias") {
		t.Error("Should show test-alias")
	}
	if !strings.Contains(output, "run -c config.yaml") {
		t.Error("Should show alias command")
	}
}

func TestSetAlias(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false) // Ensure consistent output for testing
	configManager := NewConfigManager(formatter)
	configCommands := NewConfigCommands(configManager, formatter)

	// Set alias
	aliasName := "test-alias"
	command := "run -c config.yaml"
	err := configCommands.SetAlias([]string{aliasName, command})
	if err != nil {
		t.Fatalf("SetAlias failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Alias 'test-alias' set to 'run -c config.yaml'") {
		t.Error("Output should confirm alias creation")
	}

	// Verify alias was set
	retrievedCommand, exists := configManager.GetAlias(aliasName)
	if !exists {
		t.Error("Alias should exist")
	}
	if retrievedCommand != command {
		t.Errorf("Expected command %s, got %s", command, retrievedCommand)
	}

	// Test missing arguments
	buf.Reset()
	err = configCommands.SetAlias([]string{"alias-name"})
	if err == nil {
		t.Error("Expected error for missing command")
	}
}

func TestDeleteAlias(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false) // Ensure consistent output for testing
	configManager := NewConfigManager(formatter)
	configCommands := NewConfigCommands(configManager, formatter)

	// Create alias first
	aliasName := "test-alias"
	err := configManager.SetAlias(aliasName, "run -c config.yaml")
	if err != nil {
		t.Fatalf("Failed to create alias: %v", err)
	}

	// Delete alias
	err = configCommands.DeleteAlias([]string{aliasName})
	if err != nil {
		t.Fatalf("DeleteAlias failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Alias 'test-alias' deleted") {
		t.Error("Output should confirm alias deletion")
	}

	// Verify alias was deleted
	_, exists := configManager.GetAlias(aliasName)
	if exists {
		t.Error("Alias should no longer exist")
	}

	// Test missing name
	buf.Reset()
	err = configCommands.DeleteAlias([]string{})
	if err == nil {
		t.Error("Expected error for missing alias name")
	}
}

func TestSetProfileVariable(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false) // Ensure consistent output for testing
	configManager := NewConfigManager(formatter)
	configCommands := NewConfigCommands(configManager, formatter)

	profileName := "default"
	key := "test_var"
	value := "test_value"

	// Set variable
	err := configCommands.SetVariable(profileName, []string{key, value})
	if err != nil {
		t.Fatalf("SetVariable failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Variable 'test_var' set to 'test_value'") {
		t.Error("Output should confirm variable setting")
	}

	// Verify variable was set
	retrievedValue, err := configManager.GetProfileVariable(profileName, key)
	if err != nil {
		t.Fatalf("Failed to get variable: %v", err)
	}
	if retrievedValue != value {
		t.Errorf("Expected value %s, got %s", value, retrievedValue)
	}
}

func TestGetProfileVariable(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false) // Ensure consistent output for testing
	configManager := NewConfigManager(formatter)
	configCommands := NewConfigCommands(configManager, formatter)

	profileName := "default"
	key := "test_var"
	value := "test_value"

	// Set variable first
	err := configManager.SetProfileVariable(profileName, key, value)
	if err != nil {
		t.Fatalf("Failed to set variable: %v", err)
	}

	// Get variable
	err = configCommands.GetVariable(profileName, []string{key})
	if err != nil {
		t.Fatalf("GetVariable failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "test_var: test_value") {
		t.Error("Output should show variable and value")
	}

	// Test non-existent variable
	buf.Reset()
	err = configCommands.GetVariable(profileName, []string{"non-existent"})
	if err == nil {
		t.Error("Expected error for non-existent variable")
	}
}

func TestShowRecentConfigs(t *testing.T) {
	tempDir := t.TempDir()
	originalHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHome)

	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false) // Ensure consistent output for testing
	configManager := NewConfigManager(formatter)
	configCommands := NewConfigCommands(configManager, formatter)

	// Initially no recent configs
	err := configCommands.ShowRecentConfigs()
	if err != nil {
		t.Fatalf("ShowRecentConfigs failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "No recent configuration files") {
		t.Error("Should show no recent configs message")
	}

	// Add recent config
	configPath := "/path/to/config.yaml"
	err = configManager.AddRecentConfig(configPath)
	if err != nil {
		t.Fatalf("Failed to add recent config: %v", err)
	}

	buf.Reset()
	err = configCommands.ShowRecentConfigs()
	if err != nil {
		t.Fatalf("ShowRecentConfigs failed: %v", err)
	}

	output = buf.String()
	if !strings.Contains(output, configPath) {
		t.Error("Should show recent config path")
	}
}

func TestParseBool(t *testing.T) {
	testCases := []struct {
		input    string
		expected bool
	}{
		{"true", true},
		{"True", true},
		{"TRUE", true},
		{"yes", true},
		{"Yes", true},
		{"1", true},
		{"on", true},
		{"enabled", true},
		{"false", false},
		{"False", false},
		{"no", false},
		{"0", false},
		{"off", false},
		{"disabled", false},
		{"anything else", false},
	}

	for _, tc := range testCases {
		result := parseBool(tc.input)
		if result != tc.expected {
			t.Errorf("parseBool(%q) = %t, expected %t", tc.input, result, tc.expected)
		}
	}
}
