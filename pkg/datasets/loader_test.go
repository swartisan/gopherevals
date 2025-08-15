package datasets

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

func TestLoadJSONL(t *testing.T) {
	// Create temporary JSONL file
	tmpDir := t.TempDir()
	jsonlPath := filepath.Join(tmpDir, "test.jsonl")

	content := `{"id": "1", "input": "test input 1", "expected_output": "output 1"}
{"id": "2", "input": "test input 2", "expected_output": "output 2"}
{"input": "test input 3"}`

	if err := os.WriteFile(jsonlPath, []byte(content), 0o644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Load dataset
	dataset, err := LoadDataset(jsonlPath)
	if err != nil {
		t.Fatalf("Failed to load dataset: %v", err)
	}

	// Verify dataset
	if dataset.Name != "test.jsonl" {
		t.Errorf("Expected dataset name 'test.jsonl', got '%s'", dataset.Name)
	}

	if len(dataset.TestCases) != 3 {
		t.Errorf("Expected 3 test cases, got %d", len(dataset.TestCases))
	}

	// Check first test case
	if dataset.TestCases[0].ID != "1" {
		t.Errorf("Expected ID '1', got '%s'", dataset.TestCases[0].ID)
	}

	if dataset.TestCases[0].Input != "test input 1" {
		t.Errorf("Expected input 'test input 1', got '%s'", dataset.TestCases[0].Input)
	}

	// Check auto-generated ID
	if dataset.TestCases[2].ID != "test_3" {
		t.Errorf("Expected auto-generated ID 'test_3', got '%s'", dataset.TestCases[2].ID)
	}
}

func TestLoadJSON(t *testing.T) {
	// Create temporary JSON file
	tmpDir := t.TempDir()
	jsonPath := filepath.Join(tmpDir, "test.json")

	content := `{
		"name": "test_dataset",
		"test_cases": [
			{"id": "1", "input": "test input 1", "expected_output": "output 1"},
			{"id": "2", "input": "test input 2", "expected_output": "output 2"}
		]
	}`

	if err := os.WriteFile(jsonPath, []byte(content), 0o644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Load dataset
	dataset, err := LoadDataset(jsonPath)
	if err != nil {
		t.Fatalf("Failed to load dataset: %v", err)
	}

	// Verify dataset
	if dataset.Name != "test_dataset" {
		t.Errorf("Expected dataset name 'test_dataset', got '%s'", dataset.Name)
	}

	if len(dataset.TestCases) != 2 {
		t.Errorf("Expected 2 test cases, got %d", len(dataset.TestCases))
	}
}

func TestSaveJSONL(t *testing.T) {
	dataset := &evaluation.Dataset{
		Name: "test_dataset",
		TestCases: []evaluation.TestCase{
			{ID: "1", Input: "input1", ExpectedOutput: "output1"},
			{ID: "2", Input: "input2", ExpectedOutput: "output2"},
		},
	}

	tmpDir := t.TempDir()
	jsonlPath := filepath.Join(tmpDir, "output.jsonl")

	// Save dataset
	if err := SaveDataset(dataset, jsonlPath); err != nil {
		t.Fatalf("Failed to save dataset: %v", err)
	}

	// Load it back
	loaded, err := LoadDataset(jsonlPath)
	if err != nil {
		t.Fatalf("Failed to load saved dataset: %v", err)
	}

	// Verify
	if len(loaded.TestCases) != len(dataset.TestCases) {
		t.Errorf("Expected %d test cases, got %d", len(dataset.TestCases), len(loaded.TestCases))
	}

	for i, tc := range loaded.TestCases {
		if tc.ID != dataset.TestCases[i].ID {
			t.Errorf("TestCase %d: expected ID '%s', got '%s'", i, dataset.TestCases[i].ID, tc.ID)
		}
		if tc.Input != dataset.TestCases[i].Input {
			t.Errorf("TestCase %d: expected input '%s', got '%s'", i, dataset.TestCases[i].Input, tc.Input)
		}
	}
}

func TestLoadInvalidFormat(t *testing.T) {
	tmpDir := t.TempDir()
	txtPath := filepath.Join(tmpDir, "test.txt")

	if err := os.WriteFile(txtPath, []byte("test content"), 0o644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	_, err := LoadDataset(txtPath)
	if err == nil {
		t.Error("Expected error for unsupported format, got nil")
	}
}

func TestLoadMalformedJSONL(t *testing.T) {
	tmpDir := t.TempDir()
	jsonlPath := filepath.Join(tmpDir, "malformed.jsonl")

	content := `{"id": "1", "input": "test"}
{invalid json}
{"id": "3", "input": "test3"}`

	if err := os.WriteFile(jsonlPath, []byte(content), 0o644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	_, err := LoadDataset(jsonlPath)
	if err == nil {
		t.Error("Expected error for malformed JSONL, got nil")
	}
}
