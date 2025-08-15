// Package cli provides enhanced command-line interface utilities with rich formatting,
// progress indicators, and improved user experience for the GopherEvals framework.
package cli

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/fatih/color"
)

// Formatter provides rich console output formatting with colors and styles
type Formatter struct {
	writer       io.Writer
	useColors    bool
	indentLevel  int
	indentString string
}

// NewFormatter creates a new formatter with default settings
func NewFormatter(writer io.Writer) *Formatter {
	if writer == nil {
		writer = os.Stdout
	}

	return &Formatter{
		writer:       writer,
		useColors:    shouldUseColors(),
		indentLevel:  0,
		indentString: "  ",
	}
}

// shouldUseColors determines if colors should be used based on terminal support
func shouldUseColors() bool {
	// Check if output is a terminal and colors are supported
	return color.NoColor == false && isTerminal()
}

// isTerminal checks if the output is a terminal (simplified version)
func isTerminal() bool {
	// Basic terminal detection - in a production version, would use
	// more sophisticated terminal detection
	if os.Getenv("TERM") == "dumb" {
		return false
	}
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	return true
}

// SetUseColors enables or disables color output
func (f *Formatter) SetUseColors(useColors bool) {
	f.useColors = useColors
}

// SetIndentLevel sets the current indentation level
func (f *Formatter) SetIndentLevel(level int) {
	f.indentLevel = level
}

// Indent increases the indentation level
func (f *Formatter) Indent() {
	f.indentLevel++
}

// Outdent decreases the indentation level
func (f *Formatter) Outdent() {
	if f.indentLevel > 0 {
		f.indentLevel--
	}
}

// Print outputs text with current formatting
func (f *Formatter) Print(text string) {
	fmt.Fprint(f.writer, f.indent()+text)
}

// Println outputs text with current formatting and newline
func (f *Formatter) Println(text string) {
	fmt.Fprintln(f.writer, f.indent()+text)
}

// Printf outputs formatted text with current formatting
func (f *Formatter) Printf(format string, args ...interface{}) {
	fmt.Fprint(f.writer, f.indent()+fmt.Sprintf(format, args...))
}

// Title outputs a prominent title with formatting
func (f *Formatter) Title(text string) {
	if f.useColors {
		title := color.New(color.FgCyan, color.Bold).Sprint(text)
		f.Println(title)
	} else {
		f.Println(strings.ToUpper(text))
	}
}

// Subtitle outputs a subtitle with formatting
func (f *Formatter) Subtitle(text string) {
	if f.useColors {
		subtitle := color.New(color.FgBlue, color.Bold).Sprint(text)
		f.Println(subtitle)
	} else {
		f.Println(text)
	}
}

// Success outputs success message with green formatting
func (f *Formatter) Success(text string) {
	if f.useColors {
		success := color.New(color.FgGreen).Sprint("✓ " + text)
		f.Println(success)
	} else {
		f.Println("[✓] " + text)
	}
}

// Warning outputs warning message with yellow formatting
func (f *Formatter) Warning(text string) {
	if f.useColors {
		warning := color.New(color.FgYellow).Sprint("⚠ " + text)
		f.Println(warning)
	} else {
		f.Println("[!] " + text)
	}
}

// Error outputs error message with red formatting
func (f *Formatter) Error(text string) {
	if f.useColors {
		err := color.New(color.FgRed, color.Bold).Sprint("✗ " + text)
		f.Println(err)
	} else {
		f.Println("[✗] " + text)
	}
}

// Info outputs info message with blue formatting
func (f *Formatter) Info(text string) {
	if f.useColors {
		info := color.New(color.FgBlue).Sprint("ℹ " + text)
		f.Println(info)
	} else {
		f.Println("[i] " + text)
	}
}

// Header outputs a section header with separator
func (f *Formatter) Header(text string) {
	separator := strings.Repeat("=", len(text))
	f.Println("")
	f.Title(text)
	if f.useColors {
		colored := color.New(color.FgCyan).Sprint(separator)
		f.Println(colored)
	} else {
		f.Println(separator)
	}
}

// Subheader outputs a subsection header
func (f *Formatter) Subheader(text string) {
	f.Println("")
	f.Subtitle(text)
	separator := strings.Repeat("-", len(text))
	if f.useColors {
		colored := color.New(color.FgBlue).Sprint(separator)
		f.Println(colored)
	} else {
		f.Println(separator)
	}
}

// Table outputs data in table format
func (f *Formatter) Table(headers []string, rows [][]string) {
	if len(headers) == 0 || len(rows) == 0 {
		return
	}

	// Calculate column widths
	colWidths := make([]int, len(headers))
	for i, header := range headers {
		colWidths[i] = len(header)
	}

	for _, row := range rows {
		for i, cell := range row {
			if i < len(colWidths) && len(cell) > colWidths[i] {
				colWidths[i] = len(cell)
			}
		}
	}

	// Print headers
	f.Print("│")
	for i, header := range headers {
		f.Printf(" %-*s │", colWidths[i], header)
	}
	f.Println("")

	// Print separator
	f.Print("├")
	for i, width := range colWidths {
		f.Print(strings.Repeat("─", width+2))
		if i < len(colWidths)-1 {
			f.Print("┼")
		}
	}
	f.Println("┤")

	// Print rows
	for _, row := range rows {
		f.Print("│")
		for i, cell := range row {
			if i < len(colWidths) {
				f.Printf(" %-*s │", colWidths[i], cell)
			}
		}
		f.Println("")
	}

	// Print bottom border
	f.Print("└")
	for i, width := range colWidths {
		f.Print(strings.Repeat("─", width+2))
		if i < len(colWidths)-1 {
			f.Print("┴")
		}
	}
	f.Println("┘")
}

// KeyValue outputs key-value pairs with formatting
func (f *Formatter) KeyValue(key, value string) {
	if f.useColors {
		coloredKey := color.New(color.FgCyan).Sprint(key)
		f.Printf("%s: %s\n", coloredKey, value)
	} else {
		f.Printf("%s: %s\n", key, value)
	}
}

// List outputs a bulleted list
func (f *Formatter) List(items []string) {
	for _, item := range items {
		if f.useColors {
			bullet := color.New(color.FgYellow).Sprint("•")
			f.Printf("%s %s\n", bullet, item)
		} else {
			f.Printf("• %s\n", item)
		}
	}
}

// NumberedList outputs a numbered list
func (f *Formatter) NumberedList(items []string) {
	for i, item := range items {
		if f.useColors {
			number := color.New(color.FgCyan).Sprintf("%d.", i+1)
			f.Printf("%s %s\n", number, item)
		} else {
			f.Printf("%d. %s\n", i+1, item)
		}
	}
}

// Code outputs code with monospace formatting
func (f *Formatter) Code(code string) {
	lines := strings.Split(code, "\n")
	for _, line := range lines {
		if f.useColors {
			formatted := color.New(color.BgHiBlack, color.FgWhite).Sprint(line)
			f.Printf("  %s  \n", formatted)
		} else {
			f.Printf("  %s\n", line)
		}
	}
}

// Separator outputs a visual separator
func (f *Formatter) Separator() {
	separator := strings.Repeat("─", 60)
	if f.useColors {
		colored := color.New(color.FgHiBlack).Sprint(separator)
		f.Println(colored)
	} else {
		f.Println(separator)
	}
}

// Bold outputs bold text
func (f *Formatter) Bold(text string) string {
	if f.useColors {
		return color.New(color.Bold).Sprint(text)
	}
	return text
}

// Italic outputs italic text (limited terminal support)
func (f *Formatter) Italic(text string) string {
	if f.useColors {
		return color.New(color.Italic).Sprint(text)
	}
	return text
}

// Highlight outputs highlighted text
func (f *Formatter) Highlight(text string) string {
	if f.useColors {
		return color.New(color.BgYellow, color.FgBlack).Sprint(text)
	}
	return fmt.Sprintf("[%s]", text)
}

// Dim outputs dimmed text
func (f *Formatter) Dim(text string) string {
	if f.useColors {
		return color.New(color.Faint).Sprint(text)
	}
	return text
}

// Banner outputs an ASCII banner
func (f *Formatter) Banner(text string) {
	banner := `
  ╔══════════════════════════════════════╗
  ║            GOPHER EVALS              ║
  ║   LLM/Agent Evaluation Framework     ║
  ╚══════════════════════════════════════╝
`
	if f.useColors {
		colored := color.New(color.FgCyan, color.Bold).Sprint(banner)
		f.Print(colored)
	} else {
		f.Print(banner)
	}
}

// ProgressBar outputs a simple progress bar
func (f *Formatter) ProgressBar(current, total int, width int) {
	if width <= 0 {
		width = 40
	}

	percent := float64(current) / float64(total)
	filled := int(percent * float64(width))

	bar := "[" + strings.Repeat("█", filled) + strings.Repeat("░", width-filled) + "]"

	if f.useColors {
		coloredBar := color.New(color.FgGreen).Sprint(bar)
		f.Printf("\r%s %.1f%% (%d/%d)", coloredBar, percent*100, current, total)
	} else {
		f.Printf("\r%s %.1f%% (%d/%d)", bar, percent*100, current, total)
	}
}

// Timestamp outputs a formatted timestamp
func (f *Formatter) Timestamp() string {
	now := time.Now()
	if f.useColors {
		return color.New(color.FgHiBlack).Sprintf("[%s]", now.Format("15:04:05"))
	}
	return fmt.Sprintf("[%s]", now.Format("15:04:05"))
}

// Duration outputs a formatted duration
func (f *Formatter) Duration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%.0fms", float64(d.Nanoseconds())/1e6)
	} else if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	} else {
		return fmt.Sprintf("%.1fm", d.Minutes())
	}
}

// Size outputs a formatted byte size
func (f *Formatter) Size(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// Wrap wraps text to specified width
func (f *Formatter) Wrap(text string, width int) []string {
	if width <= 0 {
		return []string{text}
	}

	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{}
	}

	var lines []string
	var currentLine string

	for _, word := range words {
		testLine := currentLine
		if testLine != "" {
			testLine += " "
		}
		testLine += word

		if len(testLine) <= width {
			currentLine = testLine
		} else {
			if currentLine != "" {
				lines = append(lines, currentLine)
			}
			currentLine = word
		}
	}

	if currentLine != "" {
		lines = append(lines, currentLine)
	}

	return lines
}

// indent returns the current indentation string
func (f *Formatter) indent() string {
	return strings.Repeat(f.indentString, f.indentLevel)
}
