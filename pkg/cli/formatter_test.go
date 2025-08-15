package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewFormatter(t *testing.T) {
	var buf bytes.Buffer
	formatter := NewFormatter(&buf)

	if formatter == nil {
		t.Fatal("Expected non-nil formatter")
	}

	if formatter.writer != &buf {
		t.Error("Expected writer to be set correctly")
	}
}

func TestFormatterBasicOutput(t *testing.T) {
	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false) // Disable colors for testing

	formatter.Println("test message")

	output := buf.String()
	if !strings.Contains(output, "test message") {
		t.Errorf("Expected output to contain 'test message', got: %s", output)
	}
}

func TestFormatterIndentation(t *testing.T) {
	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false)

	formatter.Println("level 0")
	formatter.Indent()
	formatter.Println("level 1")
	formatter.Indent()
	formatter.Println("level 2")
	formatter.Outdent()
	formatter.Println("level 1 again")

	output := buf.String()
	lines := strings.Split(strings.TrimSpace(output), "\n")

	if len(lines) != 4 {
		t.Errorf("Expected 4 lines, got %d", len(lines))
	}

	// Check indentation levels
	if strings.HasPrefix(lines[0], "  ") {
		t.Error("Level 0 should not be indented")
	}
	if !strings.HasPrefix(lines[1], "  ") {
		t.Error("Level 1 should be indented")
	}
	if !strings.HasPrefix(lines[2], "    ") {
		t.Error("Level 2 should be double indented")
	}
	if !strings.HasPrefix(lines[3], "  ") {
		t.Error("Level 1 again should be indented")
	}
}

func TestFormatterKeyValue(t *testing.T) {
	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false)

	formatter.KeyValue("key", "value")

	output := buf.String()
	if !strings.Contains(output, "key: value") {
		t.Errorf("Expected 'key: value' in output, got: %s", output)
	}
}

func TestFormatterTable(t *testing.T) {
	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false)

	headers := []string{"Name", "Age", "City"}
	rows := [][]string{
		{"Alice", "25", "New York"},
		{"Bob", "30", "London"},
		{"Charlie", "35", "Tokyo"},
	}

	formatter.Table(headers, rows)

	output := buf.String()

	// Check headers are present
	for _, header := range headers {
		if !strings.Contains(output, header) {
			t.Errorf("Expected header '%s' in output", header)
		}
	}

	// Check data is present
	for _, row := range rows {
		for _, cell := range row {
			if !strings.Contains(output, cell) {
				t.Errorf("Expected cell '%s' in output", cell)
			}
		}
	}

	// Check table structure
	if !strings.Contains(output, "│") {
		t.Error("Expected table borders in output")
	}
}

func TestFormatterList(t *testing.T) {
	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false)

	items := []string{"item1", "item2", "item3"}
	formatter.List(items)

	output := buf.String()

	for _, item := range items {
		if !strings.Contains(output, item) {
			t.Errorf("Expected item '%s' in output", item)
		}
	}

	// Should have bullet points
	if !strings.Contains(output, "•") {
		t.Error("Expected bullet points in list output")
	}
}

func TestFormatterNumberedList(t *testing.T) {
	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false)

	items := []string{"first", "second", "third"}
	formatter.NumberedList(items)

	output := buf.String()

	for i, item := range items {
		if !strings.Contains(output, item) {
			t.Errorf("Expected item '%s' in output", item)
		}

		expectedNumber := string(rune('1' + i))
		if !strings.Contains(output, expectedNumber+".") {
			t.Errorf("Expected number '%s.' in output", expectedNumber)
		}
	}
}

func TestFormatterProgressBar(t *testing.T) {
	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false)

	formatter.ProgressBar(50, 100, 20)

	output := buf.String()

	// Should contain progress elements
	if !strings.Contains(output, "50.0%") {
		t.Error("Expected percentage in progress bar")
	}
	if !strings.Contains(output, "(50/100)") {
		t.Error("Expected current/total in progress bar")
	}
	if !strings.Contains(output, "[") || !strings.Contains(output, "]") {
		t.Error("Expected brackets in progress bar")
	}
}

func TestFormatterWrap(t *testing.T) {
	formatter := NewFormatter(nil)

	text := "This is a very long line that should be wrapped at the specified width"
	wrapped := formatter.Wrap(text, 20)

	if len(wrapped) <= 1 {
		t.Error("Expected text to be wrapped into multiple lines")
	}

	for _, line := range wrapped {
		if len(line) > 20 {
			t.Errorf("Line too long: %d characters (max 20)", len(line))
		}
	}

	// Test with zero width
	wrapped = formatter.Wrap(text, 0)
	if len(wrapped) != 1 || wrapped[0] != text {
		t.Error("Zero width should return original text")
	}
}

func TestFormatterSize(t *testing.T) {
	formatter := NewFormatter(nil)

	testCases := []struct {
		bytes    int64
		expected string
	}{
		{500, "500 B"},
		{1536, "1.5 KB"},
		{1048576, "1.0 MB"},
		{1073741824, "1.0 GB"},
	}

	for _, tc := range testCases {
		result := formatter.Size(tc.bytes)
		if !strings.Contains(result, strings.Fields(tc.expected)[0]) {
			t.Errorf("Size %d: expected %s, got %s", tc.bytes, tc.expected, result)
		}
	}
}

func TestFormatterDuration(t *testing.T) {
	formatter := NewFormatter(nil)

	// Test milliseconds
	result := formatter.Duration(500000000) // 500ms
	if !strings.Contains(result, "ms") {
		t.Errorf("Expected milliseconds format, got: %s", result)
	}

	// Test seconds
	result = formatter.Duration(2500000000) // 2.5s
	if !strings.Contains(result, "s") || strings.Contains(result, "ms") {
		t.Errorf("Expected seconds format, got: %s", result)
	}

	// Test minutes
	result = formatter.Duration(90000000000) // 1.5m
	if !strings.Contains(result, "m") {
		t.Errorf("Expected minutes format, got: %s", result)
	}
}

func TestFormatterCode(t *testing.T) {
	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false)

	code := "func main() {\n    fmt.Println(\"Hello\")\n}"
	formatter.Code(code)

	output := buf.String()
	if !strings.Contains(output, "func main()") {
		t.Error("Expected code content in output")
	}

	// Should be indented (check non-empty lines)
	lines := strings.Split(strings.TrimSpace(output), "\n")
	foundIndentedLine := false
	for _, line := range lines {
		if strings.TrimSpace(line) != "" { // Skip empty lines
			if strings.HasPrefix(line, "  ") {
				foundIndentedLine = true
			}
		}
	}
	if !foundIndentedLine {
		t.Error("Expected at least one indented code line")
	}
}

func TestFormatterBanner(t *testing.T) {
	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false)

	formatter.Banner("test")

	output := buf.String()
	if len(output) < 100 { // Banner should be substantial
		t.Error("Expected banner to be substantial in size")
	}
}

func TestFormatterEmptyTable(t *testing.T) {
	var buf bytes.Buffer
	formatter := NewFormatter(&buf)

	// Empty headers and rows should not crash
	formatter.Table([]string{}, [][]string{})

	output := buf.String()
	if output != "" {
		t.Error("Expected no output for empty table")
	}

	// Empty rows with headers
	formatter.Table([]string{"Header"}, [][]string{})
	output = buf.String()
	if output != "" {
		t.Error("Expected no output for table with no rows")
	}
}

func BenchmarkFormatterPrintln(b *testing.B) {
	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		formatter.Println("test message")
	}
}

func BenchmarkFormatterTable(b *testing.B) {
	var buf bytes.Buffer
	formatter := NewFormatter(&buf)
	formatter.SetUseColors(false)

	headers := []string{"Name", "Age", "City"}
	rows := [][]string{
		{"Alice", "25", "New York"},
		{"Bob", "30", "London"},
		{"Charlie", "35", "Tokyo"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.Reset()
		formatter.Table(headers, rows)
	}
}
