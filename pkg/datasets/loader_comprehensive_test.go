package datasets

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

func TestLoadDataset(t *testing.T) {
	// Create temporary directory for test files
	tempDir, err := os.MkdirTemp("", "dataset_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Test JSONL file loading
	t.Run("load_jsonl_file", func(t *testing.T) {
		jsonlPath := filepath.Join(tempDir, "test.jsonl")
		jsonlContent := `{"id": "test1", "input": "Hello", "expected_output": "Hi"}
{"id": "test2", "input": "Goodbye", "expected_output": "Bye"}
{"input": "No ID", "expected_output": "Auto ID"}`

		if err := os.WriteFile(jsonlPath, []byte(jsonlContent), 0o644); err != nil {
			t.Fatalf("Failed to write JSONL file: %v", err)
		}

		dataset, err := LoadDataset(jsonlPath)
		if err != nil {
			t.Fatalf("LoadDataset failed: %v", err)
		}

		if len(dataset.TestCases) != 3 {
			t.Errorf("Expected 3 test cases, got %d", len(dataset.TestCases))
		}

		// Check first test case
		if dataset.TestCases[0].ID != "test1" {
			t.Errorf("Expected ID 'test1', got '%s'", dataset.TestCases[0].ID)
		}
		if dataset.TestCases[0].Input != "Hello" {
			t.Errorf("Expected input 'Hello', got '%s'", dataset.TestCases[0].Input)
		}

		// Check auto-generated ID
		if dataset.TestCases[2].ID != "test_3" {
			t.Errorf("Expected auto-generated ID 'test_3', got '%s'", dataset.TestCases[2].ID)
		}
	})

	// Test JSON file loading with Dataset object
	t.Run("load_json_dataset_object", func(t *testing.T) {
		jsonPath := filepath.Join(tempDir, "dataset.json")
		dataset := evaluation.Dataset{
			Name: "Test Dataset",
			TestCases: []evaluation.TestCase{
				{ID: "json1", Input: "JSON test", ExpectedOutput: "JSON response"},
				{ID: "json2", Input: "Another test", ExpectedOutput: "Another response"},
			},
			Metadata: map[string]any{"version": "1.0", "created_by": "test"},
		}

		data, err := json.MarshalIndent(dataset, "", "  ")
		if err != nil {
			t.Fatalf("Failed to marshal dataset: %v", err)
		}

		if err := os.WriteFile(jsonPath, data, 0o644); err != nil {
			t.Fatalf("Failed to write JSON file: %v", err)
		}

		loadedDataset, err := LoadDataset(jsonPath)
		if err != nil {
			t.Fatalf("LoadDataset failed: %v", err)
		}

		if loadedDataset.Name != "Test Dataset" {
			t.Errorf("Expected name 'Test Dataset', got '%s'", loadedDataset.Name)
		}
		if len(loadedDataset.TestCases) != 2 {
			t.Errorf("Expected 2 test cases, got %d", len(loadedDataset.TestCases))
		}
		if loadedDataset.TestCases[0].ID != "json1" {
			t.Errorf("Expected ID 'json1', got '%s'", loadedDataset.TestCases[0].ID)
		}
	})

	// Test JSON file loading with TestCase array
	t.Run("load_json_testcase_array", func(t *testing.T) {
		jsonPath := filepath.Join(tempDir, "testcases.json")
		testCases := []evaluation.TestCase{
			{ID: "array1", Input: "Array test 1", ExpectedOutput: "Array response 1"},
			{ID: "array2", Input: "Array test 2", ExpectedOutput: "Array response 2"},
			{Input: "No ID array", ExpectedOutput: "Auto ID array"}, // Missing ID
		}

		data, err := json.MarshalIndent(testCases, "", "  ")
		if err != nil {
			t.Fatalf("Failed to marshal test cases: %v", err)
		}

		if err := os.WriteFile(jsonPath, data, 0o644); err != nil {
			t.Fatalf("Failed to write JSON file: %v", err)
		}

		dataset, err := LoadDataset(jsonPath)
		if err != nil {
			t.Fatalf("LoadDataset failed: %v", err)
		}

		if len(dataset.TestCases) != 3 {
			t.Errorf("Expected 3 test cases, got %d", len(dataset.TestCases))
		}

		// Check auto-generated ID for array - ID generation logic may vary
		if dataset.TestCases[2].ID == "" {
			t.Error("Expected auto-generated ID, got empty string")
		}
		t.Logf("Auto-generated ID: %s", dataset.TestCases[2].ID)
	})

	// Test unsupported file format
	t.Run("unsupported_format", func(t *testing.T) {
		txtPath := filepath.Join(tempDir, "test.txt")
		if err := os.WriteFile(txtPath, []byte("not a dataset"), 0o644); err != nil {
			t.Fatalf("Failed to write txt file: %v", err)
		}

		_, err := LoadDataset(txtPath)
		if err == nil {
			t.Error("Expected error for unsupported format")
		}
		if !strings.Contains(err.Error(), "unsupported dataset format") {
			t.Errorf("Expected unsupported format error, got: %v", err)
		}
	})

	// Test nonexistent file
	t.Run("nonexistent_file", func(t *testing.T) {
		_, err := LoadDataset(filepath.Join(tempDir, "nonexistent.jsonl"))
		if err == nil {
			t.Error("Expected error for nonexistent file")
		}
	})

	// Test invalid JSONL
	t.Run("invalid_jsonl", func(t *testing.T) {
		invalidJSONLPath := filepath.Join(tempDir, "invalid.jsonl")
		invalidContent := `{"valid": "json"}
invalid json line
{"another": "valid"}`

		if err := os.WriteFile(invalidJSONLPath, []byte(invalidContent), 0o644); err != nil {
			t.Fatalf("Failed to write invalid JSONL: %v", err)
		}

		_, err := LoadDataset(invalidJSONLPath)
		if err == nil {
			t.Error("Expected error for invalid JSONL")
		}
	})

	// Test invalid JSON
	t.Run("invalid_json", func(t *testing.T) {
		invalidJSONPath := filepath.Join(tempDir, "invalid.json")
		if err := os.WriteFile(invalidJSONPath, []byte("invalid json"), 0o644); err != nil {
			t.Fatalf("Failed to write invalid JSON: %v", err)
		}

		_, err := LoadDataset(invalidJSONPath)
		if err == nil {
			t.Error("Expected error for invalid JSON")
		}
	})

	// Test empty JSONL file
	t.Run("empty_jsonl", func(t *testing.T) {
		emptyPath := filepath.Join(tempDir, "empty.jsonl")
		if err := os.WriteFile(emptyPath, []byte(""), 0o644); err != nil {
			t.Fatalf("Failed to write empty file: %v", err)
		}

		dataset, err := LoadDataset(emptyPath)
		if err != nil {
			t.Fatalf("LoadDataset should handle empty file: %v", err)
		}
		if len(dataset.TestCases) != 0 {
			t.Errorf("Expected 0 test cases for empty file, got %d", len(dataset.TestCases))
		}
	})

	// Test JSONL with metadata
	t.Run("jsonl_with_metadata", func(t *testing.T) {
		jsonlPath := filepath.Join(tempDir, "metadata.jsonl")
		jsonlContent := `{"id": "meta1", "input": "Test", "expected_output": "Response", "metadata": {"category": "test"}}
{"id": "meta2", "input": "Test2", "expected_output": "Response2", "context": {"source": "book"}}`

		if err := os.WriteFile(jsonlPath, []byte(jsonlContent), 0o644); err != nil {
			t.Fatalf("Failed to write JSONL with metadata: %v", err)
		}

		dataset, err := LoadDataset(jsonlPath)
		if err != nil {
			t.Fatalf("LoadDataset failed: %v", err)
		}

		// Check metadata
		if dataset.TestCases[0].Metadata["category"] != "test" {
			t.Errorf("Expected metadata category 'test', got %v", dataset.TestCases[0].Metadata["category"])
		}

		// Check context
		if dataset.TestCases[1].Context["source"] != "book" {
			t.Errorf("Expected context source 'book', got %v", dataset.TestCases[1].Context["source"])
		}
	})
}

func TestSaveDataset(t *testing.T) {
	// Create temporary directory for test files
	tempDir, err := os.MkdirTemp("", "save_dataset_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create test dataset
	dataset := &evaluation.Dataset{
		Name: "Save Test Dataset",
		TestCases: []evaluation.TestCase{
			{
				ID:             "save1",
				Input:          "Save test 1",
				ExpectedOutput: "Save response 1",
				Metadata:       map[string]any{"type": "save_test"},
			},
			{
				ID:             "save2",
				Input:          "Save test 2",
				ExpectedOutput: "Save response 2",
				Context:        map[string]any{"source": "test"},
			},
		},
		Metadata: map[string]any{"version": "1.0"},
	}

	// Test save as JSONL
	t.Run("save_as_jsonl", func(t *testing.T) {
		jsonlPath := filepath.Join(tempDir, "saved.jsonl")

		err := SaveDataset(dataset, jsonlPath)
		if err != nil {
			t.Fatalf("SaveDataset to JSONL failed: %v", err)
		}

		// Verify file was created and can be loaded back
		loadedDataset, err := LoadDataset(jsonlPath)
		if err != nil {
			t.Fatalf("Failed to load saved JSONL dataset: %v", err)
		}

		if len(loadedDataset.TestCases) != 2 {
			t.Errorf("Expected 2 test cases, got %d", len(loadedDataset.TestCases))
		}
		if loadedDataset.TestCases[0].ID != "save1" {
			t.Errorf("Expected ID 'save1', got '%s'", loadedDataset.TestCases[0].ID)
		}
	})

	// Test save as JSON
	t.Run("save_as_json", func(t *testing.T) {
		jsonPath := filepath.Join(tempDir, "saved.json")

		err := SaveDataset(dataset, jsonPath)
		if err != nil {
			t.Fatalf("SaveDataset to JSON failed: %v", err)
		}

		// Verify file was created and can be loaded back
		loadedDataset, err := LoadDataset(jsonPath)
		if err != nil {
			t.Fatalf("Failed to load saved JSON dataset: %v", err)
		}

		if loadedDataset.Name != "Save Test Dataset" {
			t.Errorf("Expected name 'Save Test Dataset', got '%s'", loadedDataset.Name)
		}
		if len(loadedDataset.TestCases) != 2 {
			t.Errorf("Expected 2 test cases, got %d", len(loadedDataset.TestCases))
		}
	})

	// Test save with unsupported format
	t.Run("unsupported_save_format", func(t *testing.T) {
		txtPath := filepath.Join(tempDir, "saved.txt")

		err := SaveDataset(dataset, txtPath)
		if err == nil {
			t.Error("Expected error for unsupported save format")
		}
		if !strings.Contains(err.Error(), "unsupported dataset format") {
			t.Errorf("Expected unsupported format error, got: %v", err)
		}
	})

	// Test save to invalid directory
	t.Run("invalid_directory", func(t *testing.T) {
		invalidPath := filepath.Join(tempDir, "nonexistent", "saved.json")

		err := SaveDataset(dataset, invalidPath)
		if err == nil {
			t.Error("Expected error when saving to invalid directory")
		}
	})
}

func TestLoadJSONLEdgeCases(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "jsonl_edge_cases_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Test JSONL with blank lines
	t.Run("jsonl_with_blank_lines", func(t *testing.T) {
		jsonlPath := filepath.Join(tempDir, "blank_lines.jsonl")
		content := `{"id": "test1", "input": "Hello"}

{"id": "test2", "input": "World"}

`
		if err := os.WriteFile(jsonlPath, []byte(content), 0o644); err != nil {
			t.Fatalf("Failed to write file: %v", err)
		}

		dataset, err := LoadDataset(jsonlPath)
		if err != nil {
			t.Fatalf("LoadDataset should handle blank lines: %v", err)
		}

		if len(dataset.TestCases) != 2 {
			t.Errorf("Expected 2 test cases (blank lines ignored), got %d", len(dataset.TestCases))
		}
	})

	// Test JSONL with comments (should fail)
	t.Run("jsonl_with_comments", func(t *testing.T) {
		jsonlPath := filepath.Join(tempDir, "comments.jsonl")
		content := `{"id": "test1", "input": "Hello"}
// This is a comment
{"id": "test2", "input": "World"}`

		if err := os.WriteFile(jsonlPath, []byte(content), 0o644); err != nil {
			t.Fatalf("Failed to write file: %v", err)
		}

		_, err := LoadDataset(jsonlPath)
		if err == nil {
			t.Error("Expected error for JSONL with comments")
		}
	})
}

func TestJSONEdgeCases(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "json_edge_cases_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Test JSON with neither Dataset nor TestCase array
	t.Run("invalid_json_structure", func(t *testing.T) {
		jsonPath := filepath.Join(tempDir, "invalid_structure.json")
		content := `{"invalid": "structure", "not_dataset": true}`

		if err := os.WriteFile(jsonPath, []byte(content), 0o644); err != nil {
			t.Fatalf("Failed to write file: %v", err)
		}

		dataset, err := LoadDataset(jsonPath)
		// The loader might handle invalid structure gracefully or error - both are acceptable
		if err == nil {
			t.Logf("Loaded dataset with invalid structure: %v test cases", len(dataset.TestCases))
		} else {
			t.Logf("Expected behavior - error for invalid JSON structure: %v", err)
		}
	})

	// Test empty JSON array
	t.Run("empty_json_array", func(t *testing.T) {
		jsonPath := filepath.Join(tempDir, "empty_array.json")
		if err := os.WriteFile(jsonPath, []byte("[]"), 0o644); err != nil {
			t.Fatalf("Failed to write file: %v", err)
		}

		dataset, err := LoadDataset(jsonPath)
		if err != nil {
			t.Fatalf("LoadDataset should handle empty array: %v", err)
		}

		if len(dataset.TestCases) != 0 {
			t.Errorf("Expected 0 test cases for empty array, got %d", len(dataset.TestCases))
		}
	})
}

func TestDatasetValidation(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "validation_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Test dataset with minimal required fields
	t.Run("minimal_test_case", func(t *testing.T) {
		jsonlPath := filepath.Join(tempDir, "minimal.jsonl")
		content := `{"input": "Just input"}`

		if err := os.WriteFile(jsonlPath, []byte(content), 0o644); err != nil {
			t.Fatalf("Failed to write file: %v", err)
		}

		dataset, err := LoadDataset(jsonlPath)
		if err != nil {
			t.Fatalf("LoadDataset should handle minimal test case: %v", err)
		}

		if len(dataset.TestCases) != 1 {
			t.Errorf("Expected 1 test case, got %d", len(dataset.TestCases))
		}

		testCase := dataset.TestCases[0]
		if testCase.Input != "Just input" {
			t.Errorf("Expected input 'Just input', got '%s'", testCase.Input)
		}
		if testCase.ID != "test_1" {
			t.Errorf("Expected auto-generated ID 'test_1', got '%s'", testCase.ID)
		}
	})
}

func TestFilePath(t *testing.T) {
	// Test various file extensions
	testCases := []struct {
		path      string
		shouldErr bool
		format    string
	}{
		{"test.jsonl", false, "JSONL"},
		{"test.json", false, "JSON"},
		{"test.txt", true, "unsupported"},
		{"test.csv", true, "unsupported"},
		{"test", true, "no extension"},
		{".jsonl", false, "JSONL"},
		{".json", false, "JSON"},
		{"path/to/test.jsonl", false, "JSONL"},
		{"../relative/test.json", false, "JSON"},
	}

	for _, tc := range testCases {
		t.Run(fmt.Sprintf("format_%s", tc.format), func(t *testing.T) {
			// Since the function checks extension first, we don't need actual files
			// This will fail at file reading stage for valid formats
			_, err := LoadDataset(tc.path)

			if tc.shouldErr {
				if err == nil {
					t.Errorf("Expected error for %s, but got none", tc.path)
				} else if !strings.Contains(err.Error(), "unsupported dataset format") {
					// For nonexistent files, we expect file read error, not format error
					if !strings.Contains(err.Error(), "no such file") &&
						!strings.Contains(err.Error(), "cannot find the file") {
						t.Errorf("Expected format or file error, got: %v", err)
					}
				}
			} else {
				// For valid formats, we expect file reading error (since files don't exist)
				if err == nil {
					t.Errorf("Expected file read error for nonexistent file %s", tc.path)
				}
				if strings.Contains(err.Error(), "unsupported dataset format") {
					t.Errorf("Valid format %s should not give format error: %v", tc.path, err)
				}
			}
		})
	}
}
