package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// ConfigCommands provides configuration management commands for the CLI
type ConfigCommands struct {
	configManager *ConfigManager
	formatter     *Formatter
}

// NewConfigCommands creates a new config commands handler
func NewConfigCommands(configManager *ConfigManager, formatter *Formatter) *ConfigCommands {
	return &ConfigCommands{
		configManager: configManager,
		formatter:     formatter,
	}
}

// HandleConfigCommand handles the main config command
func (cc *ConfigCommands) HandleConfigCommand(args []string) error {
	if len(args) == 0 {
		return cc.ShowConfigHelp()
	}

	subcommand := args[0]
	subArgs := args[1:]

	switch subcommand {
	case "list", "ls":
		return cc.ListProfiles()
	case "show":
		return cc.ShowProfile(subArgs)
	case "create":
		return cc.CreateProfile(subArgs)
	case "delete", "rm":
		return cc.DeleteProfile(subArgs)
	case "set-default":
		return cc.SetDefaultProfile(subArgs)
	case "edit":
		return cc.EditProfile(subArgs)
	case "validate":
		return cc.ValidateProfile(subArgs)
	case "export":
		return cc.ExportProfile(subArgs)
	case "import":
		return cc.ImportProfile(subArgs)
	case "recent":
		return cc.ShowRecentConfigs()
	case "settings":
		return cc.HandleSettingsCommand(subArgs)
	case "alias":
		return cc.HandleAliasCommand(subArgs)
	case "vars", "variables":
		return cc.HandleVariablesCommand(subArgs)
	default:
		cc.formatter.Error(fmt.Sprintf("Unknown config subcommand: %s", subcommand))
		return cc.ShowConfigHelp()
	}
}

// ShowConfigHelp shows help for config commands
func (cc *ConfigCommands) ShowConfigHelp() error {
	cc.formatter.Header("Configuration Management")

	cc.formatter.Println("Manage GopherEvals configuration profiles, settings, and aliases.")
	cc.formatter.Println("")

	cc.formatter.Subtitle("Profile Management:")
	commands := [][]string{
		{"gopherevals config list", "List all configuration profiles"},
		{"gopherevals config show [profile]", "Show profile details (default profile if none specified)"},
		{"gopherevals config create <name> [description]", "Create a new profile"},
		{"gopherevals config delete <name>", "Delete a profile"},
		{"gopherevals config set-default <name>", "Set default profile"},
		{"gopherevals config edit <name>", "Edit a profile interactively"},
		{"gopherevals config validate [profile]", "Validate profile configuration"},
		{"gopherevals config export <name> <file>", "Export profile to file"},
		{"gopherevals config import <file> <name>", "Import profile from file"},
	}

	cc.formatter.Table([]string{"Command", "Description"}, commands)

	cc.formatter.Subtitle("Settings Management:")
	settingsCommands := [][]string{
		{"gopherevals config settings", "Show current CLI settings"},
		{"gopherevals config settings set <key> <value>", "Set a CLI setting"},
		{"gopherevals config settings reset", "Reset settings to defaults"},
	}

	cc.formatter.Table([]string{"Command", "Description"}, settingsCommands)

	cc.formatter.Subtitle("Alias Management:")
	aliasCommands := [][]string{
		{"gopherevals config alias list", "List all aliases"},
		{"gopherevals config alias set <name> <command>", "Create or update an alias"},
		{"gopherevals config alias delete <name>", "Delete an alias"},
	}

	cc.formatter.Table([]string{"Command", "Description"}, aliasCommands)

	cc.formatter.Subtitle("Other Commands:")
	otherCommands := [][]string{
		{"gopherevals config recent", "Show recently used config files"},
		{"gopherevals config vars <profile>", "Manage profile variables"},
	}

	cc.formatter.Table([]string{"Command", "Description"}, otherCommands)

	return nil
}

// ListProfiles lists all available profiles
func (cc *ConfigCommands) ListProfiles() error {
	profiles := cc.configManager.ListProfiles()

	cc.formatter.Header("Configuration Profiles")

	if len(profiles) == 0 {
		cc.formatter.Warning("No profiles found")
		return nil
	}

	defaultProfile := cc.configManager.globalConfig.DefaultProfile

	rows := make([][]string, 0, len(profiles))
	for _, profile := range profiles {
		status := ""
		if profile.Name == defaultProfile {
			status = "✓ Default"
		}

		provider := "Not set"
		if profile.ModelDefaults != nil && profile.ModelDefaults.Provider != "" {
			provider = profile.ModelDefaults.Provider
		}

		rows = append(rows, []string{
			profile.Name,
			profile.Description,
			provider,
			status,
			profile.CreatedAt,
		})
	}

	cc.formatter.Table(
		[]string{"Name", "Description", "Provider", "Status", "Created"},
		rows,
	)

	cc.formatter.Println("")
	cc.formatter.Info(fmt.Sprintf("Total profiles: %d", len(profiles)))

	return nil
}

// ShowProfile shows details of a specific profile
func (cc *ConfigCommands) ShowProfile(args []string) error {
	profileName := ""
	if len(args) > 0 {
		profileName = args[0]
	}

	profile, err := cc.configManager.GetProfile(profileName)
	if err != nil {
		cc.formatter.Error(err.Error())
		return err
	}

	cc.formatter.Header(fmt.Sprintf("Profile: %s", profile.Name))

	if profile.Description != "" {
		cc.formatter.KeyValue("Description", profile.Description)
	}

	cc.formatter.KeyValue("Created", profile.CreatedAt)
	if profile.LastUsed != "" {
		cc.formatter.KeyValue("Last Used", profile.LastUsed)
	}

	// Model defaults
	if profile.ModelDefaults != nil {
		cc.formatter.Subheader("Model Defaults")
		cc.formatter.KeyValue("Provider", profile.ModelDefaults.Provider)
		cc.formatter.KeyValue("Name", profile.ModelDefaults.Name)

		if len(profile.ModelDefaults.Config) > 0 {
			cc.formatter.Println("Config:")
			cc.formatter.Indent()
			for key, value := range profile.ModelDefaults.Config {
				cc.formatter.KeyValue(key, fmt.Sprintf("%v", value))
			}
			cc.formatter.Outdent()
		}
	}

	// Output defaults
	if profile.OutputDefaults != nil {
		cc.formatter.Subheader("Output Defaults")
		cc.formatter.KeyValue("Format", profile.OutputDefaults.Format)
		cc.formatter.KeyValue("Console", fmt.Sprintf("%t", profile.OutputDefaults.Console))
		if profile.OutputDefaults.FilePath != "" {
			cc.formatter.KeyValue("File Path", profile.OutputDefaults.FilePath)
		}
	}

	// Tracing defaults
	if profile.TracingDefaults != nil {
		cc.formatter.Subheader("Tracing Defaults")
		cc.formatter.KeyValue("Enabled", fmt.Sprintf("%t", profile.TracingDefaults.Enabled))
		cc.formatter.KeyValue("Service Name", profile.TracingDefaults.ServiceName)
		cc.formatter.KeyValue("Endpoint", profile.TracingDefaults.Endpoint)
		cc.formatter.KeyValue("Exporter Type", profile.TracingDefaults.ExporterType)
	}

	// Variables
	if len(profile.Variables) > 0 {
		cc.formatter.Subheader("Variables")
		for key, value := range profile.Variables {
			cc.formatter.KeyValue(key, value)
		}
	}

	return nil
}

// CreateProfile creates a new configuration profile
func (cc *ConfigCommands) CreateProfile(args []string) error {
	if len(args) == 0 {
		cc.formatter.Error("Profile name is required")
		return fmt.Errorf("profile name is required")
	}

	name := args[0]
	description := ""
	if len(args) > 1 {
		description = strings.Join(args[1:], " ")
	}

	if err := cc.configManager.CreateProfile(name, description); err != nil {
		cc.formatter.Error(err.Error())
		return err
	}

	cc.formatter.Success(fmt.Sprintf("Profile '%s' created successfully", name))

	cc.formatter.Info("Use 'gopherevals config edit " + name + "' to configure the profile")

	return nil
}

// DeleteProfile deletes a configuration profile
func (cc *ConfigCommands) DeleteProfile(args []string) error {
	if len(args) == 0 {
		cc.formatter.Error("Profile name is required")
		return fmt.Errorf("profile name is required")
	}

	name := args[0]

	// Confirm deletion unless it's default
	if name != "default" {
		cc.formatter.Warning(fmt.Sprintf("Are you sure you want to delete profile '%s'? (y/N)", name))
		// In a real implementation, you'd wait for user input here
		cc.formatter.Info("Deletion cancelled (user confirmation not implemented)")
		return nil
	}

	if err := cc.configManager.DeleteProfile(name); err != nil {
		cc.formatter.Error(err.Error())
		return err
	}

	cc.formatter.Success(fmt.Sprintf("Profile '%s' deleted successfully", name))
	return nil
}

// SetDefaultProfile sets the default profile
func (cc *ConfigCommands) SetDefaultProfile(args []string) error {
	if len(args) == 0 {
		cc.formatter.Error("Profile name is required")
		return fmt.Errorf("profile name is required")
	}

	name := args[0]

	if err := cc.configManager.SetDefaultProfile(name); err != nil {
		cc.formatter.Error(err.Error())
		return err
	}

	cc.formatter.Success(fmt.Sprintf("Default profile set to '%s'", name))
	return nil
}

// EditProfile provides interactive editing of a profile
func (cc *ConfigCommands) EditProfile(args []string) error {
	if len(args) == 0 {
		cc.formatter.Error("Profile name is required")
		return fmt.Errorf("profile name is required")
	}

	name := args[0]

	profile, err := cc.configManager.GetProfile(name)
	if err != nil {
		cc.formatter.Error(err.Error())
		return err
	}

	cc.formatter.Header(fmt.Sprintf("Editing Profile: %s", name))

	// Create temporary file with profile data
	tempDir := filepath.Join(cc.configManager.GetConfigDir(), "temp")
	os.MkdirAll(tempDir, 0o755)

	tempFile := filepath.Join(tempDir, fmt.Sprintf("edit_%s_%d.yaml", name, time.Now().Unix()))

	data, err := yaml.Marshal(profile)
	if err != nil {
		cc.formatter.Error(fmt.Sprintf("Failed to serialize profile: %v", err))
		return err
	}

	if err := os.WriteFile(tempFile, data, 0o644); err != nil {
		cc.formatter.Error(fmt.Sprintf("Failed to create temp file: %v", err))
		return err
	}

	cc.formatter.Info(fmt.Sprintf("Profile exported to: %s", tempFile))
	cc.formatter.Info("Edit the file and use 'gopherevals config import' to update the profile")

	// In a real implementation, you'd launch the user's editor here
	editor := cc.configManager.GetSettings().Editor
	cc.formatter.Info(fmt.Sprintf("To edit manually, run: %s %s", editor, tempFile))

	return nil
}

// ValidateProfile validates a profile configuration
func (cc *ConfigCommands) ValidateProfile(args []string) error {
	profileName := ""
	if len(args) > 0 {
		profileName = args[0]
	}

	if err := cc.configManager.ValidateProfile(profileName); err != nil {
		cc.formatter.Error(fmt.Sprintf("Validation failed: %v", err))
		return err
	}

	profile, _ := cc.configManager.GetProfile(profileName)
	cc.formatter.Success(fmt.Sprintf("Profile '%s' is valid", profile.Name))
	return nil
}

// ExportProfile exports a profile to a file
func (cc *ConfigCommands) ExportProfile(args []string) error {
	if len(args) < 2 {
		cc.formatter.Error("Usage: gopherevals config export <profile> <file>")
		return fmt.Errorf("insufficient arguments")
	}

	profileName := args[0]
	filePath := args[1]

	if err := cc.configManager.ExportProfile(profileName, filePath); err != nil {
		cc.formatter.Error(fmt.Sprintf("Export failed: %v", err))
		return err
	}

	cc.formatter.Success(fmt.Sprintf("Profile '%s' exported to '%s'", profileName, filePath))
	return nil
}

// ImportProfile imports a profile from a file
func (cc *ConfigCommands) ImportProfile(args []string) error {
	if len(args) < 2 {
		cc.formatter.Error("Usage: gopherevals config import <file> <profile>")
		return fmt.Errorf("insufficient arguments")
	}

	filePath := args[0]
	profileName := args[1]

	if err := cc.configManager.ImportProfile(filePath, profileName); err != nil {
		cc.formatter.Error(fmt.Sprintf("Import failed: %v", err))
		return err
	}

	cc.formatter.Success(fmt.Sprintf("Profile '%s' imported from '%s'", profileName, filePath))
	return nil
}

// ShowRecentConfigs shows recently used configuration files
func (cc *ConfigCommands) ShowRecentConfigs() error {
	recent := cc.configManager.GetRecentConfigs()

	cc.formatter.Header("Recent Configuration Files")

	if len(recent) == 0 {
		cc.formatter.Info("No recent configuration files")
		return nil
	}

	for i, config := range recent {
		cc.formatter.Printf("%d. %s\n", i+1, config)
	}

	return nil
}

// HandleSettingsCommand handles settings management
func (cc *ConfigCommands) HandleSettingsCommand(args []string) error {
	if len(args) == 0 {
		return cc.ShowSettings()
	}

	subcommand := args[0]
	subArgs := args[1:]

	switch subcommand {
	case "set":
		return cc.SetSetting(subArgs)
	case "reset":
		return cc.ResetSettings()
	default:
		return cc.ShowSettings()
	}
}

// ShowSettings shows current CLI settings
func (cc *ConfigCommands) ShowSettings() error {
	settings := cc.configManager.GetSettings()

	cc.formatter.Header("CLI Settings")

	cc.formatter.KeyValue("Use Colors", fmt.Sprintf("%t", settings.UseColors))
	cc.formatter.KeyValue("Verbose", fmt.Sprintf("%t", settings.Verbose))
	cc.formatter.KeyValue("Progress Bars", fmt.Sprintf("%t", settings.ProgressBars))
	cc.formatter.KeyValue("Auto Save", fmt.Sprintf("%t", settings.AutoSave))
	cc.formatter.KeyValue("Confirm Actions", fmt.Sprintf("%t", settings.ConfirmActions))
	cc.formatter.KeyValue("Editor", settings.Editor)
	cc.formatter.KeyValue("Pager Command", settings.PagerCommand)
	cc.formatter.KeyValue("Default Data Dir", settings.DefaultDataDir)

	return nil
}

// SetSetting sets a CLI setting
func (cc *ConfigCommands) SetSetting(args []string) error {
	if len(args) < 2 {
		cc.formatter.Error("Usage: gopherevals config settings set <key> <value>")
		return fmt.Errorf("insufficient arguments")
	}

	key := args[0]
	value := args[1]

	settings := cc.configManager.GetSettings()

	switch strings.ToLower(key) {
	case "use_colors", "colors":
		settings.UseColors = parseBool(value)
	case "verbose":
		settings.Verbose = parseBool(value)
	case "progress_bars", "progress":
		settings.ProgressBars = parseBool(value)
	case "auto_save":
		settings.AutoSave = parseBool(value)
	case "confirm_actions", "confirm":
		settings.ConfirmActions = parseBool(value)
	case "editor":
		settings.Editor = value
	case "pager", "pager_command":
		settings.PagerCommand = value
	case "data_dir", "default_data_dir":
		settings.DefaultDataDir = value
	default:
		cc.formatter.Error(fmt.Sprintf("Unknown setting: %s", key))
		return fmt.Errorf("unknown setting: %s", key)
	}

	if err := cc.configManager.UpdateSettings(settings); err != nil {
		cc.formatter.Error(fmt.Sprintf("Failed to update settings: %v", err))
		return err
	}

	cc.formatter.Success(fmt.Sprintf("Setting '%s' updated to '%s'", key, value))
	return nil
}

// ResetSettings resets settings to defaults
func (cc *ConfigCommands) ResetSettings() error {
	defaultSettings := &CLISettings{
		UseColors:      true,
		Verbose:        false,
		ProgressBars:   true,
		AutoSave:       true,
		ConfirmActions: true,
		Editor:         getDefaultEditor(),
		PagerCommand:   getDefaultPager(),
		DefaultDataDir: filepath.Join(cc.configManager.GetConfigDir(), "data"),
	}

	if err := cc.configManager.UpdateSettings(defaultSettings); err != nil {
		cc.formatter.Error(fmt.Sprintf("Failed to reset settings: %v", err))
		return err
	}

	cc.formatter.Success("Settings reset to defaults")
	return nil
}

// HandleAliasCommand handles alias management
func (cc *ConfigCommands) HandleAliasCommand(args []string) error {
	if len(args) == 0 {
		return cc.ListAliases()
	}

	subcommand := args[0]
	subArgs := args[1:]

	switch subcommand {
	case "list", "ls":
		return cc.ListAliases()
	case "set":
		return cc.SetAlias(subArgs)
	case "delete", "rm":
		return cc.DeleteAlias(subArgs)
	default:
		return cc.ListAliases()
	}
}

// ListAliases lists all command aliases
func (cc *ConfigCommands) ListAliases() error {
	cc.formatter.Header("Command Aliases")

	if len(cc.configManager.globalConfig.Aliases) == 0 {
		cc.formatter.Info("No aliases configured")
		return nil
	}

	rows := make([][]string, 0, len(cc.configManager.globalConfig.Aliases))
	for alias, command := range cc.configManager.globalConfig.Aliases {
		rows = append(rows, []string{alias, command})
	}

	cc.formatter.Table([]string{"Alias", "Command"}, rows)
	return nil
}

// SetAlias sets a command alias
func (cc *ConfigCommands) SetAlias(args []string) error {
	if len(args) < 2 {
		cc.formatter.Error("Usage: gopherevals config alias set <name> <command>")
		return fmt.Errorf("insufficient arguments")
	}

	alias := args[0]
	command := strings.Join(args[1:], " ")

	if err := cc.configManager.SetAlias(alias, command); err != nil {
		cc.formatter.Error(err.Error())
		return err
	}

	cc.formatter.Success(fmt.Sprintf("Alias '%s' set to '%s'", alias, command))
	return nil
}

// DeleteAlias deletes a command alias
func (cc *ConfigCommands) DeleteAlias(args []string) error {
	if len(args) == 0 {
		cc.formatter.Error("Alias name is required")
		return fmt.Errorf("alias name is required")
	}

	alias := args[0]

	if err := cc.configManager.DeleteAlias(alias); err != nil {
		cc.formatter.Error(err.Error())
		return err
	}

	cc.formatter.Success(fmt.Sprintf("Alias '%s' deleted", alias))
	return nil
}

// HandleVariablesCommand handles profile variable management
func (cc *ConfigCommands) HandleVariablesCommand(args []string) error {
	if len(args) == 0 {
		cc.formatter.Error("Profile name is required")
		return fmt.Errorf("profile name is required")
	}

	profileName := args[0]
	subArgs := args[1:]

	if len(subArgs) == 0 {
		return cc.ListVariables(profileName)
	}

	subcommand := subArgs[0]
	subSubArgs := subArgs[1:]

	switch subcommand {
	case "set":
		return cc.SetVariable(profileName, subSubArgs)
	case "get":
		return cc.GetVariable(profileName, subSubArgs)
	case "delete", "rm":
		return cc.DeleteVariable(profileName, subSubArgs)
	default:
		return cc.ListVariables(profileName)
	}
}

// ListVariables lists all variables in a profile
func (cc *ConfigCommands) ListVariables(profileName string) error {
	profile, err := cc.configManager.GetProfile(profileName)
	if err != nil {
		cc.formatter.Error(err.Error())
		return err
	}

	cc.formatter.Header(fmt.Sprintf("Variables for Profile: %s", profileName))

	if len(profile.Variables) == 0 {
		cc.formatter.Info("No variables configured")
		return nil
	}

	rows := make([][]string, 0, len(profile.Variables))
	for key, value := range profile.Variables {
		rows = append(rows, []string{key, value})
	}

	cc.formatter.Table([]string{"Variable", "Value"}, rows)
	return nil
}

// SetVariable sets a profile variable
func (cc *ConfigCommands) SetVariable(profileName string, args []string) error {
	if len(args) < 2 {
		cc.formatter.Error("Usage: gopherevals config vars <profile> set <key> <value>")
		return fmt.Errorf("insufficient arguments")
	}

	key := args[0]
	value := strings.Join(args[1:], " ")

	if err := cc.configManager.SetProfileVariable(profileName, key, value); err != nil {
		cc.formatter.Error(err.Error())
		return err
	}

	cc.formatter.Success(fmt.Sprintf("Variable '%s' set to '%s' in profile '%s'", key, value, profileName))
	return nil
}

// GetVariable gets a profile variable
func (cc *ConfigCommands) GetVariable(profileName string, args []string) error {
	if len(args) == 0 {
		cc.formatter.Error("Variable name is required")
		return fmt.Errorf("variable name is required")
	}

	key := args[0]

	value, err := cc.configManager.GetProfileVariable(profileName, key)
	if err != nil {
		cc.formatter.Error(err.Error())
		return err
	}

	cc.formatter.KeyValue(key, value)
	return nil
}

// DeleteVariable deletes a profile variable
func (cc *ConfigCommands) DeleteVariable(profileName string, args []string) error {
	if len(args) == 0 {
		cc.formatter.Error("Variable name is required")
		return fmt.Errorf("variable name is required")
	}

	key := args[0]

	profile, err := cc.configManager.GetProfile(profileName)
	if err != nil {
		cc.formatter.Error(err.Error())
		return err
	}

	if profile.Variables == nil {
		cc.formatter.Error(fmt.Sprintf("Variable '%s' not found", key))
		return fmt.Errorf("variable not found")
	}

	if _, exists := profile.Variables[key]; !exists {
		cc.formatter.Error(fmt.Sprintf("Variable '%s' not found", key))
		return fmt.Errorf("variable not found")
	}

	delete(profile.Variables, key)

	if err := cc.configManager.saveGlobalConfig(); err != nil {
		cc.formatter.Error(fmt.Sprintf("Failed to save config: %v", err))
		return err
	}

	cc.formatter.Success(fmt.Sprintf("Variable '%s' deleted from profile '%s'", key, profileName))
	return nil
}

// Helper function to parse boolean values
func parseBool(value string) bool {
	switch strings.ToLower(value) {
	case "true", "yes", "1", "on", "enabled":
		return true
	default:
		return false
	}
}
