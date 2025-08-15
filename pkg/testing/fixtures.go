// Package testing provides test fixtures and helpers for LLM evaluation testing.
package testing

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// FixtureManager manages test fixtures for LLM evaluations.
type FixtureManager struct {
	baseDir  string
	fixtures map[string]interface{}
	datasets map[string]*Dataset
	models   map[string]evaluation.Model
	metrics  map[string]Metric
}

// NewFixtureManager creates a new fixture manager.
func NewFixtureManager(baseDir string) *FixtureManager {
	return &FixtureManager{
		baseDir:  baseDir,
		fixtures: make(map[string]interface{}),
		datasets: make(map[string]*Dataset),
		models:   make(map[string]evaluation.Model),
		metrics:  make(map[string]Metric),
	}
}

// LoadFixtures loads all fixtures from the base directory.
func (fm *FixtureManager) LoadFixtures() error {
	if _, err := os.Stat(fm.baseDir); os.IsNotExist(err) {
		if err := os.MkdirAll(fm.baseDir, 0o755); err != nil {
			return fmt.Errorf("failed to create fixtures directory: %w", err)
		}
	}

	// Load datasets
	datasetsDir := filepath.Join(fm.baseDir, "datasets")
	if err := fm.loadDatasets(datasetsDir); err != nil {
		return fmt.Errorf("failed to load datasets: %w", err)
	}

	// Load test cases
	testCasesDir := filepath.Join(fm.baseDir, "testcases")
	if err := fm.loadTestCases(testCasesDir); err != nil {
		return fmt.Errorf("failed to load test cases: %w", err)
	}

	// Load expected outputs
	outputsDir := filepath.Join(fm.baseDir, "expected")
	if err := fm.loadExpectedOutputs(outputsDir); err != nil {
		return fmt.Errorf("failed to load expected outputs: %w", err)
	}

	return nil
}

// RegisterDataset registers a dataset fixture.
func (fm *FixtureManager) RegisterDataset(name string, dataset *Dataset) {
	fm.datasets[name] = dataset
}

// RegisterModel registers a model fixture.
func (fm *FixtureManager) RegisterModel(name string, model evaluation.Model) {
	fm.models[name] = model
}

// RegisterMetric registers a metric fixture.
func (fm *FixtureManager) RegisterMetric(name string, metric Metric) {
	fm.metrics[name] = metric
}

// GetDataset retrieves a dataset fixture.
func (fm *FixtureManager) GetDataset(name string) (*Dataset, bool) {
	dataset, exists := fm.datasets[name]
	return dataset, exists
}

// GetModel retrieves a model fixture.
func (fm *FixtureManager) GetModel(name string) (evaluation.Model, bool) {
	model, exists := fm.models[name]
	return model, exists
}

// GetMetric retrieves a metric fixture.
func (fm *FixtureManager) GetMetric(name string) (Metric, bool) {
	metric, exists := fm.metrics[name]
	return metric, exists
}

// GetFixture retrieves a generic fixture.
func (fm *FixtureManager) GetFixture(name string) (interface{}, bool) {
	fixture, exists := fm.fixtures[name]
	return fixture, exists
}

// SetFixture sets a generic fixture.
func (fm *FixtureManager) SetFixture(name string, value interface{}) {
	fm.fixtures[name] = value
}

func (fm *FixtureManager) loadDatasets(dir string) error {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return nil // Optional directory
	}

	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && strings.HasSuffix(path, ".jsonl") {
			name := strings.TrimSuffix(info.Name(), ".jsonl")
			dataset, err := fm.loadDatasetFromFile(path)
			if err != nil {
				return fmt.Errorf("failed to load dataset %s: %w", name, err)
			}
			fm.datasets[name] = dataset
		}

		return nil
	})
}

func (fm *FixtureManager) loadDatasetFromFile(path string) (*Dataset, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	dataset := NewDataset(filepath.Base(path))
	decoder := json.NewDecoder(file)

	for {
		var testCase TestCase
		if err := decoder.Decode(&testCase); err == io.EOF {
			break
		} else if err != nil {
			return nil, fmt.Errorf("failed to decode test case: %w", err)
		}

		dataset.AddTestCase(testCase)
	}

	return dataset, nil
}

func (fm *FixtureManager) loadTestCases(dir string) error {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return nil // Optional directory
	}

	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && strings.HasSuffix(path, ".json") {
			name := strings.TrimSuffix(info.Name(), ".json")

			data, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("failed to read test case file %s: %w", path, err)
			}

			var testCase TestCase
			if err := json.Unmarshal(data, &testCase); err != nil {
				return fmt.Errorf("failed to unmarshal test case %s: %w", name, err)
			}

			fm.fixtures[name] = testCase
		}

		return nil
	})
}

func (fm *FixtureManager) loadExpectedOutputs(dir string) error {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return nil // Optional directory
	}

	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && strings.HasSuffix(path, ".txt") {
			name := strings.TrimSuffix(info.Name(), ".txt")

			content, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("failed to read expected output %s: %w", path, err)
			}

			fm.fixtures[name+"_expected"] = string(content)
		}

		return nil
	})
}

// TestFixture provides a base structure for test fixtures.
type TestFixture struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	TestCases   []TestCase             `json:"test_cases"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// LoadTestFixture loads a test fixture from a JSON file.
func LoadTestFixture(path string) (*TestFixture, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read fixture file: %w", err)
	}

	var fixture TestFixture
	if err := json.Unmarshal(data, &fixture); err != nil {
		return nil, fmt.Errorf("failed to unmarshal fixture: %w", err)
	}

	return &fixture, nil
}

// SaveTestFixture saves a test fixture to a JSON file.
func SaveTestFixture(fixture *TestFixture, path string) error {
	data, err := json.MarshalIndent(fixture, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal fixture: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("failed to write fixture file: %w", err)
	}

	return nil
}

// GoldenFile manages golden file testing for LLM outputs.
type GoldenFile struct {
	path   string
	update bool
}

// NewGoldenFile creates a new golden file manager.
func NewGoldenFile(path string, update bool) *GoldenFile {
	return &GoldenFile{
		path:   path,
		update: update,
	}
}

// Compare compares actual output with golden file content.
func (gf *GoldenFile) Compare(t TestingT, actual string) {
	t.Helper()

	if gf.update {
		gf.Update(actual)
		t.Logf("Updated golden file: %s", gf.path)
		return
	}

	expected, err := gf.Read()
	if err != nil {
		if os.IsNotExist(err) {
			t.Errorf("Golden file %s does not exist. Run with -update flag to create it.", gf.path)
		} else {
			t.Errorf("Failed to read golden file %s: %v", gf.path, err)
		}
		return
	}

	if actual != expected {
		t.Errorf("Output differs from golden file %s:\nExpected:\n%s\n\nActual:\n%s",
			gf.path, expected, actual)
	}
}

// Read reads the content of the golden file.
func (gf *GoldenFile) Read() (string, error) {
	data, err := os.ReadFile(gf.path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// Update updates the golden file with new content.
func (gf *GoldenFile) Update(content string) error {
	if err := os.MkdirAll(filepath.Dir(gf.path), 0o755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	if err := os.WriteFile(gf.path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("failed to write golden file: %w", err)
	}

	return nil
}

// TableDrivenTest facilitates table-driven testing patterns.
type TableDrivenTest struct {
	Name     string
	TestFunc func(t TestingT, tc TableTestCase)
	Cases    []TableTestCase
}

// TableTestCase represents a single test case in a table-driven test.
type TableTestCase struct {
	Name           string
	Input          string
	ExpectedOutput string
	ExpectedPassed bool
	ExpectedScore  *float64 // nil means don't check score
	Metadata       map[string]interface{}
}

// NewTableDrivenTest creates a new table-driven test.
func NewTableDrivenTest(name string, testFunc func(TestingT, TableTestCase)) *TableDrivenTest {
	return &TableDrivenTest{
		Name:     name,
		TestFunc: testFunc,
		Cases:    make([]TableTestCase, 0),
	}
}

// AddCase adds a test case to the table.
func (tdt *TableDrivenTest) AddCase(tc TableTestCase) *TableDrivenTest {
	tdt.Cases = append(tdt.Cases, tc)
	return tdt
}

// Run executes all test cases in the table.
func (tdt *TableDrivenTest) Run(t TestingT) {
	t.Helper()

	for _, tc := range tdt.Cases {
		testName := tc.Name
		if testName == "" {
			testName = fmt.Sprintf("case_%d", len(tdt.Cases))
		}

		if runner, ok := t.(*testRunner); ok {
			runner.Run(testName, func(t TestingT) {
				t.Helper()
				tdt.TestFunc(t, tc)
			})
		} else {
			t.Logf("Running table test case: %s", testName)
			tdt.TestFunc(t, tc)
		}
	}
}

// TestHelper provides common testing utilities.
type TestHelper struct {
	fixtures *FixtureManager
}

// NewTestHelper creates a new test helper.
func NewTestHelper(fixturesDir string) *TestHelper {
	return &TestHelper{
		fixtures: NewFixtureManager(fixturesDir),
	}
}

// SetupTest performs common test setup.
func (th *TestHelper) SetupTest(t TestingT) {
	t.Helper()

	if err := th.fixtures.LoadFixtures(); err != nil {
		t.Errorf("Failed to load fixtures: %v", err)
	}
}

// TeardownTest performs common test cleanup.
func (th *TestHelper) TeardownTest(t TestingT) {
	t.Helper()
	// Add any cleanup logic here
}

// GetFixtures returns the fixture manager.
func (th *TestHelper) GetFixtures() *FixtureManager {
	return th.fixtures
}

// SkipIfShort skips a test if running in short mode.
func SkipIfShort(t TestingT, reason string) {
	if testing.Short() {
		if skipper, ok := t.(interface{ Skip(...interface{}) }); ok {
			skipper.Skip("skipping test in short mode:", reason)
		} else {
			t.Logf("Skipping test in short mode: %s", reason)
		}
	}
}

// RequireEnv skips a test if required environment variables are not set.
func RequireEnv(t TestingT, envVars ...string) {
	t.Helper()

	missing := make([]string, 0)
	for _, envVar := range envVars {
		if os.Getenv(envVar) == "" {
			missing = append(missing, envVar)
		}
	}

	if len(missing) > 0 {
		if skipper, ok := t.(interface{ Skip(...interface{}) }); ok {
			skipper.Skip("Missing required environment variables:", strings.Join(missing, ", "))
		} else {
			t.Logf("Skipping test due to missing environment variables: %s", strings.Join(missing, ", "))
		}
	}
}

// TempDir creates a temporary directory for testing.
func TempDir(t TestingT, pattern string) string {
	t.Helper()

	dir, err := os.MkdirTemp("", pattern)
	if err != nil {
		t.Errorf("Failed to create temp directory: %v", err)
		return ""
	}

	// Clean up the directory when the test completes
	if cleaner, ok := t.(interface{ Cleanup(func()) }); ok {
		cleaner.Cleanup(func() {
			os.RemoveAll(dir)
		})
	}

	return dir
}
