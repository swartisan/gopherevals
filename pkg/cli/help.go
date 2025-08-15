package cli

import (
	"fmt"
	"strings"
)

// HelpSystem provides comprehensive help and documentation
type HelpSystem struct {
	formatter *Formatter
	commands  map[string]*Command
	examples  []Example
}

// Command represents a CLI command with help information
type Command struct {
	Name        string
	Aliases     []string
	Description string
	Usage       string
	Flags       []Flag
	Examples    []Example
	SubCommands map[string]*Command
}

// Flag represents a command-line flag
type Flag struct {
	Name        string
	ShortName   string
	Description string
	Required    bool
	Default     string
	Type        string
}

// Example represents a usage example
type Example struct {
	Description string
	Command     string
	Output      string
}

// NewHelpSystem creates a new help system
func NewHelpSystem() *HelpSystem {
	return &HelpSystem{
		formatter: NewFormatter(nil),
		commands:  make(map[string]*Command),
		examples:  []Example{},
	}
}

// AddCommand adds a command to the help system
func (h *HelpSystem) AddCommand(cmd *Command) {
	h.commands[cmd.Name] = cmd
	for _, alias := range cmd.Aliases {
		h.commands[alias] = cmd
	}
}

// AddExample adds a global example
func (h *HelpSystem) AddExample(example Example) {
	h.examples = append(h.examples, example)
}

// ShowHelp displays help for a specific command or general help
func (h *HelpSystem) ShowHelp(commandName string) {
	if commandName == "" {
		h.showGeneralHelp()
	} else {
		h.showCommandHelp(commandName)
	}
}

// showGeneralHelp displays the main help screen
func (h *HelpSystem) showGeneralHelp() {
	h.formatter.Banner("GopherEvals")
	h.formatter.Println("Advanced LLM/Agent Evaluation Framework")
	h.formatter.Println("")

	h.formatter.Subtitle("DESCRIPTION")
	h.formatter.Println("GopherEvals is a state-of-the-art evaluation framework for Large Language Models")
	h.formatter.Println("and AI agents. It provides comprehensive metrics, observability, and analytics")
	h.formatter.Println("to help you assess and improve your AI systems.")
	h.formatter.Println("")

	h.formatter.Subtitle("USAGE")
	h.formatter.Code("gopherevals [COMMAND] [OPTIONS]")
	h.formatter.Println("")

	h.formatter.Subtitle("COMMANDS")
	h.showCommandList()

	h.formatter.Subtitle("GLOBAL OPTIONS")
	h.showGlobalFlags()

	h.formatter.Subtitle("EXAMPLES")
	h.showGlobalExamples()

	h.formatter.Subtitle("GETTING STARTED")
	gettingStarted := []string{
		"1. Create a configuration file: gopherevals template > config.yaml",
		"2. Edit the configuration to match your setup",
		"3. Run an evaluation: gopherevals run -c config.yaml",
		"4. View results in the output file or console",
	}
	h.formatter.NumberedList(gettingStarted)
	h.formatter.Println("")

	h.formatter.Subtitle("MORE INFORMATION")
	moreInfo := []string{
		"Documentation: https://github.com/swartisan/gopherevals/wiki",
		"Examples: https://github.com/swartisan/gopherevals/tree/main/examples",
		"Issues: https://github.com/swartisan/gopherevals/issues",
		"Community: https://discord.gg/swartisan",
	}
	h.formatter.List(moreInfo)
}

// showCommandHelp displays help for a specific command
func (h *HelpSystem) showCommandHelp(commandName string) {
	cmd, exists := h.commands[commandName]
	if !exists {
		h.formatter.Error(fmt.Sprintf("Unknown command: %s", commandName))
		h.formatter.Println("Run 'gopherevals help' to see available commands.")
		return
	}

	h.formatter.Title(fmt.Sprintf("gopherevals %s", cmd.Name))
	h.formatter.Println(cmd.Description)
	h.formatter.Println("")

	if cmd.Usage != "" {
		h.formatter.Subtitle("USAGE")
		h.formatter.Code(cmd.Usage)
		h.formatter.Println("")
	}

	if len(cmd.Aliases) > 0 {
		h.formatter.Subtitle("ALIASES")
		h.formatter.Println(strings.Join(cmd.Aliases, ", "))
		h.formatter.Println("")
	}

	if len(cmd.Flags) > 0 {
		h.formatter.Subtitle("OPTIONS")
		h.showFlags(cmd.Flags)
	}

	if len(cmd.Examples) > 0 {
		h.formatter.Subtitle("EXAMPLES")
		for _, example := range cmd.Examples {
			h.formatter.Println(h.formatter.Bold(example.Description))
			h.formatter.Code(example.Command)
			if example.Output != "" {
				h.formatter.Println("Output:")
				h.formatter.Code(example.Output)
			}
			h.formatter.Println("")
		}
	}

	if len(cmd.SubCommands) > 0 {
		h.formatter.Subtitle("SUBCOMMANDS")
		for name, subcmd := range cmd.SubCommands {
			h.formatter.Printf("  %-15s %s\n", name, subcmd.Description)
		}
		h.formatter.Println("")
	}
}

// showCommandList displays all available commands
func (h *HelpSystem) showCommandList() {
	commandsDisplayed := make(map[string]bool)

	for _, cmd := range h.commands {
		if commandsDisplayed[cmd.Name] {
			continue
		}
		commandsDisplayed[cmd.Name] = true

		aliases := ""
		if len(cmd.Aliases) > 0 {
			aliases = fmt.Sprintf(" (%s)", strings.Join(cmd.Aliases, ", "))
		}

		h.formatter.Printf("  %-15s %s%s\n", cmd.Name, cmd.Description, aliases)
	}
	h.formatter.Println("")
	h.formatter.Println("Use 'gopherevals help [COMMAND]' for detailed information about a command.")
	h.formatter.Println("")
}

// showFlags displays command flags
func (h *HelpSystem) showFlags(flags []Flag) {
	for _, flag := range flags {
		flagName := "--" + flag.Name
		if flag.ShortName != "" {
			flagName = fmt.Sprintf("-%s, %s", flag.ShortName, flagName)
		}

		description := flag.Description
		if flag.Required {
			description += " " + h.formatter.Highlight("(required)")
		}
		if flag.Default != "" {
			description += fmt.Sprintf(" (default: %s)", flag.Default)
		}

		h.formatter.Printf("  %-20s %s\n", flagName, description)
	}
	h.formatter.Println("")
}

// showGlobalFlags displays global command flags
func (h *HelpSystem) showGlobalFlags() {
	globalFlags := []Flag{
		{
			Name:        "help",
			ShortName:   "h",
			Description: "Show help information",
			Type:        "bool",
		},
		{
			Name:        "version",
			ShortName:   "v",
			Description: "Show version information",
			Type:        "bool",
		},
		{
			Name:        "verbose",
			Description: "Enable verbose output",
			Type:        "bool",
		},
		{
			Name:        "no-color",
			Description: "Disable colored output",
			Type:        "bool",
		},
		{
			Name:        "config",
			ShortName:   "c",
			Description: "Configuration file path",
			Type:        "string",
		},
	}

	h.showFlags(globalFlags)
}

// showGlobalExamples displays global usage examples
func (h *HelpSystem) showGlobalExamples() {
	examples := []Example{
		{
			Description: "Run a basic evaluation",
			Command:     "gopherevals run -c config.yaml",
		},
		{
			Description: "Generate a configuration template",
			Command:     "gopherevals template",
		},
		{
			Description: "Validate a configuration file",
			Command:     "gopherevals validate -c config.yaml",
		},
		{
			Description: "List available evaluators",
			Command:     "gopherevals list evaluators",
		},
		{
			Description: "View evaluation results",
			Command:     "gopherevals results show latest",
		},
	}

	for _, example := range examples {
		h.formatter.Println(h.formatter.Bold(example.Description))
		h.formatter.Code(example.Command)
		h.formatter.Println("")
	}
}

// GetCommandHelp returns help text for a specific command
func (h *HelpSystem) GetCommandHelp(commandName string) string {
	// This would return formatted help text for integration
	// with other systems or for testing
	return fmt.Sprintf("Help for command: %s", commandName)
}

// SetupDefaultCommands configures the default command set
func (h *HelpSystem) SetupDefaultCommands() {
	// Run command
	runCmd := &Command{
		Name:        "run",
		Aliases:     []string{"execute", "eval"},
		Description: "Execute an evaluation based on configuration",
		Usage:       "gopherevals run [OPTIONS]",
		Flags: []Flag{
			{
				Name:        "config",
				ShortName:   "c",
				Description: "Path to configuration file",
				Required:    true,
				Type:        "string",
			},
			{
				Name:        "output",
				ShortName:   "o",
				Description: "Output file path",
				Type:        "string",
			},
			{
				Name:        "format",
				ShortName:   "f",
				Description: "Output format (json, yaml, table)",
				Default:     "json",
				Type:        "string",
			},
			{
				Name:        "verbose",
				ShortName:   "v",
				Description: "Enable verbose output",
				Type:        "bool",
			},
			{
				Name:        "parallel",
				ShortName:   "p",
				Description: "Enable parallel execution",
				Type:        "bool",
			},
			{
				Name:        "dry-run",
				Description: "Validate configuration without executing",
				Type:        "bool",
			},
		},
		Examples: []Example{
			{
				Description: "Run evaluation with basic configuration",
				Command:     "gopherevals run -c config.yaml",
			},
			{
				Description: "Run with custom output file",
				Command:     "gopherevals run -c config.yaml -o results.json",
			},
			{
				Description: "Run with verbose output",
				Command:     "gopherevals run -c config.yaml -v",
			},
			{
				Description: "Run in parallel mode",
				Command:     "gopherevals run -c config.yaml -p",
			},
		},
	}
	h.AddCommand(runCmd)

	// Template command
	templateCmd := &Command{
		Name:        "template",
		Aliases:     []string{"init", "scaffold"},
		Description: "Generate configuration templates",
		Usage:       "gopherevals template [TYPE] [OPTIONS]",
		Examples: []Example{
			{
				Description: "Generate basic configuration template",
				Command:     "gopherevals template > config.yaml",
			},
			{
				Description: "Generate OpenAI provider template",
				Command:     "gopherevals template openai > openai-config.yaml",
			},
			{
				Description: "Generate comprehensive template",
				Command:     "gopherevals template full > full-config.yaml",
			},
		},
	}
	h.AddCommand(templateCmd)

	// List command
	listCmd := &Command{
		Name:        "list",
		Aliases:     []string{"ls"},
		Description: "List available components",
		Usage:       "gopherevals list [COMPONENT]",
		Examples: []Example{
			{
				Description: "List all available evaluators",
				Command:     "gopherevals list evaluators",
			},
			{
				Description: "List supported model providers",
				Command:     "gopherevals list providers",
			},
		},
	}
	h.AddCommand(listCmd)

	// Validate command
	validateCmd := &Command{
		Name:        "validate",
		Aliases:     []string{"check"},
		Description: "Validate configuration files",
		Usage:       "gopherevals validate [OPTIONS]",
		Flags: []Flag{
			{
				Name:        "config",
				ShortName:   "c",
				Description: "Configuration file to validate",
				Required:    true,
				Type:        "string",
			},
			{
				Name:        "strict",
				Description: "Enable strict validation mode",
				Type:        "bool",
			},
		},
		Examples: []Example{
			{
				Description: "Validate configuration file",
				Command:     "gopherevals validate -c config.yaml",
			},
			{
				Description: "Strict validation with detailed output",
				Command:     "gopherevals validate -c config.yaml --strict",
			},
		},
	}
	h.AddCommand(validateCmd)

	// Results command
	resultsCmd := &Command{
		Name:        "results",
		Description: "View and analyze evaluation results",
		Usage:       "gopherevals results [SUBCOMMAND]",
		SubCommands: map[string]*Command{
			"show": {
				Name:        "show",
				Description: "Display evaluation results",
				Usage:       "gopherevals results show [ID|latest]",
			},
			"compare": {
				Name:        "compare",
				Description: "Compare multiple evaluation runs",
				Usage:       "gopherevals results compare [ID1] [ID2]",
			},
			"list": {
				Name:        "list",
				Description: "List recent evaluation runs",
				Usage:       "gopherevals results list",
			},
		},
		Examples: []Example{
			{
				Description: "Show latest evaluation results",
				Command:     "gopherevals results show latest",
			},
			{
				Description: "Compare two evaluation runs",
				Command:     "gopherevals results compare run1 run2",
			},
		},
	}
	h.AddCommand(resultsCmd)

	// Config command
	configCmd := &Command{
		Name:        "config",
		Description: "Manage configuration profiles and settings",
		Usage:       "gopherevals config [SUBCOMMAND]",
		SubCommands: map[string]*Command{
			"list": {
				Name:        "list",
				Description: "List all configuration profiles",
				Usage:       "gopherevals config list",
			},
			"show": {
				Name:        "show",
				Description: "Show profile details",
				Usage:       "gopherevals config show [PROFILE]",
			},
			"create": {
				Name:        "create",
				Description: "Create a new profile",
				Usage:       "gopherevals config create <NAME> [DESCRIPTION]",
			},
			"delete": {
				Name:        "delete",
				Description: "Delete a profile",
				Usage:       "gopherevals config delete <NAME>",
			},
			"edit": {
				Name:        "edit",
				Description: "Edit a profile interactively",
				Usage:       "gopherevals config edit <NAME>",
			},
			"settings": {
				Name:        "settings",
				Description: "Manage CLI settings",
				Usage:       "gopherevals config settings [set <KEY> <VALUE>|reset]",
			},
			"alias": {
				Name:        "alias",
				Description: "Manage command aliases",
				Usage:       "gopherevals config alias [list|set <NAME> <COMMAND>|delete <NAME>]",
			},
		},
		Examples: []Example{
			{
				Description: "List all profiles",
				Command:     "gopherevals config list",
			},
			{
				Description: "Create a new profile",
				Command:     "gopherevals config create production 'Production settings'",
			},
			{
				Description: "Show profile details",
				Command:     "gopherevals config show production",
			},
			{
				Description: "Set a CLI setting",
				Command:     "gopherevals config settings set verbose true",
			},
			{
				Description: "Create a command alias",
				Command:     "gopherevals config alias set test 'run -c test-config.yaml'",
			},
		},
	}
	h.AddCommand(configCmd)

	// Serve command for analytics dashboard
	serveCmd := &Command{
		Name:        "serve",
		Aliases:     []string{"dashboard", "web"},
		Description: "Start analytics dashboard web server",
		Usage:       "gopherevals serve [OPTIONS]",
		Flags: []Flag{
			{
				Name:        "port",
				ShortName:   "p",
				Description: "Port to serve on",
				Default:     "8080",
				Type:        "int",
			},
			{
				Name:        "host",
				Description: "Host to bind to",
				Default:     "localhost",
				Type:        "string",
			},
		},
		Examples: []Example{
			{
				Description: "Start dashboard on default port",
				Command:     "gopherevals serve",
			},
			{
				Description: "Start dashboard on custom port",
				Command:     "gopherevals serve -p 9000",
			},
		},
	}
	h.AddCommand(serveCmd)
}

// ShowQuickStart displays a quick start guide
func (h *HelpSystem) ShowQuickStart() {
	h.formatter.Header("GopherEvals Quick Start")

	steps := []string{
		"Install GopherEvals: go install github.com/swartisan/gopherevals/cmd/gopherevals@latest",
		"Generate a configuration template: gopherevals template > config.yaml",
		"Edit config.yaml with your model settings and dataset path",
		"Prepare your dataset in JSONL format",
		"Run your first evaluation: gopherevals run -c config.yaml",
		"View results in the console or output file",
		"Start the dashboard: gopherevals serve",
	}

	h.formatter.Subtitle("Follow these steps to get started:")
	h.formatter.NumberedList(steps)
	h.formatter.Println("")

	h.formatter.Subtitle("Configuration Template:")
	configExample := `model:
  provider: openai
  name: gpt-4
  config:
    api_key: your-api-key-here

dataset:
  path: dataset.jsonl

evaluators:
  - name: faithfulness
  - name: answer_relevancy
  - name: toxicity

output:
  format: json
  file: results.json
  console: true`

	h.formatter.Code(configExample)
	h.formatter.Println("")

	h.formatter.Subtitle("Dataset Format:")
	datasetExample := `{"input": "What is the capital of France?", "expected_output": "Paris"}
{"input": "Explain machine learning", "expected_output": "Machine learning is..."}
{"input": "Write a poem about nature", "context": "Focus on forests and rivers"}`

	h.formatter.Code(datasetExample)
	h.formatter.Println("")

	h.formatter.Info("For more examples, visit: https://github.com/swartisan/gopherevals/tree/main/examples")
}

// ShowTroubleshooting displays common troubleshooting information
func (h *HelpSystem) ShowTroubleshooting() {
	h.formatter.Header("Troubleshooting")

	issues := []struct {
		Problem  string
		Solution string
	}{
		{
			Problem:  "Configuration file not found",
			Solution: "Ensure the path is correct and the file exists. Use absolute paths if needed.",
		},
		{
			Problem:  "API key authentication failed",
			Solution: "Check your API key is correct and has proper permissions. Set environment variables if needed.",
		},
		{
			Problem:  "Dataset loading errors",
			Solution: "Verify JSONL format is correct. Each line should be valid JSON with required fields.",
		},
		{
			Problem:  "Evaluation taking too long",
			Solution: "Enable parallel execution with -p flag or reduce dataset size for testing.",
		},
		{
			Problem:  "Memory issues with large datasets",
			Solution: "Process datasets in batches or increase system memory allocation.",
		},
		{
			Problem:  "Tracing not working",
			Solution: "Check OpenTelemetry endpoint is accessible and credentials are correct.",
		},
	}

	for i, issue := range issues {
		h.formatter.Subtitle(fmt.Sprintf("%d. %s", i+1, issue.Problem))
		h.formatter.Println(issue.Solution)
		h.formatter.Println("")
	}

	h.formatter.Subtitle("Getting Help:")
	help := []string{
		"Check verbose output: gopherevals run -c config.yaml -v",
		"Validate configuration: gopherevals validate -c config.yaml",
		"View logs for detailed error messages",
		"Report issues: https://github.com/swartisan/gopherevals/issues",
	}
	h.formatter.List(help)
}
