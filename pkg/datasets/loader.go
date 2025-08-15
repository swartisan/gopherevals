// Package dataset provides functionality for loading and saving evaluation
// datasets in various formats. It supports JSONL (JSON Lines) and JSON
// formats for storing test cases used in LLM evaluation workflows.
//
// The package handles dataset serialization/deserialization and provides
// utilities for working with test case collections, including automatic
// ID generation for test cases that don't have explicit identifiers.
//
// Supported formats:
//   - JSONL: Each line contains a JSON object representing a test case
//   - JSON: Single JSON document containing dataset metadata and test cases
package datasets

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// LoadDataset loads an evaluation dataset from the specified file path.
// Supported formats include JSONL (.jsonl) and JSON (.json) files.
//
// For JSONL files, each line must contain a valid JSON object representing
// a test case. For JSON files, the content can be either a Dataset object
// or an array of TestCase objects.
//
// The function automatically generates IDs for test cases that don't have them,
// using the format "test_{n}" where n is the line number (JSONL) or index (JSON).
//
// Returns an error if the file format is unsupported, the file cannot be read,
// or the content cannot be parsed as valid JSON.
func LoadDataset(path string) (*evaluation.Dataset, error) {
	ext := filepath.Ext(path)

	switch ext {
	case ".jsonl":
		return loadJSONL(path)
	case ".json":
		return loadJSON(path)
	default:
		return nil, fmt.Errorf("unsupported dataset format: %s", ext)
	}
}

// loadJSONL loads a dataset from a JSONL file
func loadJSONL(path string) (*evaluation.Dataset, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	dataset := &evaluation.Dataset{
		Name:      filepath.Base(path),
		TestCases: make([]evaluation.TestCase, 0, 100), // Pre-allocate with reasonable capacity
	}

	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Bytes()

		// Skip empty lines
		if len(line) == 0 {
			continue
		}

		var testCase evaluation.TestCase
		if err := json.Unmarshal(line, &testCase); err != nil {
			return nil, fmt.Errorf("failed to parse line %d: %w", lineNum, err)
		}

		// Generate ID if not provided
		if testCase.ID == "" {
			testCase.ID = fmt.Sprintf("test_%d", lineNum)
		}

		dataset.TestCases = append(dataset.TestCases, testCase)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	return dataset, nil
}

// loadJSON loads a dataset from a JSON file
func loadJSON(path string) (*evaluation.Dataset, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var dataset evaluation.Dataset
	if err := json.Unmarshal(data, &dataset); err != nil {
		// Try to parse as array of test cases
		var testCases []evaluation.TestCase
		if err := json.Unmarshal(data, &testCases); err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %w", err)
		}

		dataset = evaluation.Dataset{
			Name:      filepath.Base(path),
			TestCases: testCases,
		}
	}

	// Generate IDs for test cases without them
	for i := range dataset.TestCases {
		if dataset.TestCases[i].ID == "" {
			dataset.TestCases[i].ID = fmt.Sprintf("test_%d", i+1)
		}
	}

	return &dataset, nil
}

// SaveDataset saves a dataset to a file
func SaveDataset(dataset *evaluation.Dataset, path string) error {
	ext := filepath.Ext(path)

	switch ext {
	case ".jsonl":
		return saveJSONL(dataset, path)
	case ".json":
		return saveJSON(dataset, path)
	default:
		return fmt.Errorf("unsupported dataset format: %s", ext)
	}
}

// saveJSONL saves a dataset to a JSONL file
func saveJSONL(dataset *evaluation.Dataset, path string) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	for _, testCase := range dataset.TestCases {
		data, err := json.Marshal(testCase)
		if err != nil {
			return fmt.Errorf("failed to marshal test case: %w", err)
		}

		if _, err := writer.Write(data); err != nil {
			return fmt.Errorf("failed to write data: %w", err)
		}

		if _, err := writer.WriteString("\n"); err != nil {
			return fmt.Errorf("failed to write newline: %w", err)
		}
	}

	return nil
}

// saveJSON saves a dataset to a JSON file
func saveJSON(dataset *evaluation.Dataset, path string) error {
	data, err := json.MarshalIndent(dataset, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal dataset: %w", err)
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}
