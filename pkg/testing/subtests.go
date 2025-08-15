// Package testing provides subtest utilities for organizing complex LLM evaluations
// using Go's native t.Run() subtest functionality.
package testing

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

// SubtestConfig configures subtest execution behavior.
type SubtestConfig struct {
	FailFast         bool `json:"fail_fast"`         // Stop on first failure
	Parallel         bool `json:"parallel"`          // Run subtests in parallel
	ReportIndividual bool `json:"report_individual"` // Report individual results
}

// DefaultSubtestConfig returns sensible defaults for subtest execution.
func DefaultSubtestConfig() SubtestConfig {
	return SubtestConfig{
		FailFast:         false,
		Parallel:         true,
		ReportIndividual: true,
	}
}

// SubtestSuite organizes related test cases into a hierarchical test structure.
type SubtestSuite struct {
	Name      string
	TestCases []TestCase
	Metrics   []Metric
	Config    SubtestConfig
	Groups    map[string][]TestCase // Organized test case groups
}

// NewSubtestSuite creates a new subtest suite.
func NewSubtestSuite(name string) *SubtestSuite {
	return &SubtestSuite{
		Name:      name,
		TestCases: make([]TestCase, 0),
		Metrics:   make([]Metric, 0),
		Config:    DefaultSubtestConfig(),
		Groups:    make(map[string][]TestCase),
	}
}

// AddTestCase adds a test case to the suite.
func (ss *SubtestSuite) AddTestCase(testCase TestCase) *SubtestSuite {
	ss.TestCases = append(ss.TestCases, testCase)
	return ss
}

// AddMetric adds a metric to evaluate.
func (ss *SubtestSuite) AddMetric(metric Metric) *SubtestSuite {
	ss.Metrics = append(ss.Metrics, metric)
	return ss
}

// GroupBy organizes test cases by a metadata field for structured testing.
func (ss *SubtestSuite) GroupBy(field string) *SubtestSuite {
	ss.Groups = make(map[string][]TestCase)

	for _, testCase := range ss.TestCases {
		groupValue := "default"
		if testCase.Metadata != nil {
			if val, ok := testCase.Metadata[field]; ok {
				groupValue = fmt.Sprintf("%v", val)
			}
		}

		ss.Groups[groupValue] = append(ss.Groups[groupValue], testCase)
	}

	return ss
}

// SetConfig configures subtest behavior.
func (ss *SubtestSuite) SetConfig(config SubtestConfig) *SubtestSuite {
	ss.Config = config
	return ss
}

// RunSubtests executes the suite as organized subtests.
func (ss *SubtestSuite) RunSubtests(t TestingT) {
	t.Helper()

	if len(ss.TestCases) == 0 {
		t.Errorf("No test cases in subtest suite '%s'", ss.Name)
		return
	}

	if len(ss.Metrics) == 0 {
		t.Errorf("No metrics in subtest suite '%s'", ss.Name)
		return
	}

	// If we have groups, run by groups, otherwise run all test cases
	if len(ss.Groups) > 0 {
		ss.runGroupedSubtests(t)
	} else {
		ss.runFlatSubtests(t)
	}
}

func (ss *SubtestSuite) runGroupedSubtests(t TestingT) {
	t.Helper()

	for groupName, testCases := range ss.Groups {
		groupName := sanitizeTestName(groupName)

		// Create subtest for each group
		if runner, ok := t.(*testRunner); ok {
			runner.Run(groupName, func(t TestingT) {
				t.Helper()

				ss.runTestCasesWithMetrics(t, testCases)
			})
		} else {
			// Fallback for testing interfaces that don't support Run
			t.Logf("Running group: %s", groupName)
			ss.runTestCasesWithMetrics(t, testCases)
		}

		if ss.Config.FailFast {
			// Check if there were failures in this group
			// Note: This is a simplified check - in real implementation
			// you'd want to track failures more precisely
			break
		}
	}
}

func (ss *SubtestSuite) runFlatSubtests(t TestingT) {
	t.Helper()

	ss.runTestCasesWithMetrics(t, ss.TestCases)
}

func (ss *SubtestSuite) runTestCasesWithMetrics(t TestingT, testCases []TestCase) {
	t.Helper()

	for _, metric := range ss.Metrics {
		metricName := sanitizeTestName(metric.Name())

		if runner, ok := t.(*testRunner); ok {
			runner.Run(metricName, func(t TestingT) {
				t.Helper()

				if ss.Config.Parallel {
					if parallelRunner, ok := t.(*testRunner); ok {
						parallelRunner.Parallel()
					}
				}

				ss.runMetricAgainstTestCases(t, metric, testCases)
			})
		} else {
			// Fallback
			t.Logf("Running metric: %s", metricName)
			ss.runMetricAgainstTestCases(t, metric, testCases)
		}

		if ss.Config.FailFast {
			break
		}
	}
}

func (ss *SubtestSuite) runMetricAgainstTestCases(t TestingT, metric Metric, testCases []TestCase) {
	t.Helper()

	var failures []string
	successCount := 0

	for i, testCase := range testCases {
		testName := fmt.Sprintf("case_%d", i)
		if len(testCase.Input) > 20 {
			sanitized := sanitizeTestName(testCase.Input[:20])
			testName = fmt.Sprintf("case_%d_%s", i, sanitized)
		}

		if runner, ok := t.(*testRunner); ok {
			runner.Run(testName, func(t TestingT) {
				t.Helper()

				result, err := metric.Evaluate(context.Background(), testCase)
				if err != nil {
					t.Errorf("Metric %s failed for test case %d: %v", metric.Name(), i, err)
					return
				}

				if ss.Config.ReportIndividual {
					t.Logf("Test case %d: Score=%.3f, Passed=%v", i, result.Score, result.Passed)
					if result.Explanation != "" {
						t.Logf("  Explanation: %s", result.Explanation)
					}
				}

				if !result.Passed {
					t.Errorf("Test case %d failed %s (score: %.3f, threshold: %.3f): %s",
						i, metric.Name(), result.Score, metric.Threshold(), result.Explanation)
				}
			})
		} else {
			// Fallback for non-subtest runners
			result, err := metric.Evaluate(context.Background(), testCase)
			if err != nil {
				failures = append(failures, fmt.Sprintf("case_%d: %v", i, err))
				continue
			}

			if ss.Config.ReportIndividual {
				t.Logf("Test case %d: Score=%.3f, Passed=%v", i, result.Score, result.Passed)
			}

			if result.Passed {
				successCount++
			} else {
				failures = append(failures, fmt.Sprintf("case_%d: score %.3f < threshold %.3f",
					i, result.Score, metric.Threshold()))
			}
		}

		if ss.Config.FailFast && len(failures) > 0 {
			break
		}
	}

	// Report summary for non-subtest runners
	if _, ok := t.(*testRunner); !ok && len(failures) > 0 {
		t.Errorf("Metric %s failed %d/%d test cases:\n%s",
			metric.Name(), len(failures), len(testCases), strings.Join(failures, "\n"))
	}
}

// testRunner wraps testing.T to provide subtest functionality.
type testRunner struct {
	t interface {
		Run(name string, f func(t *testing.T)) bool
		Parallel()
		Helper()
		Errorf(format string, args ...interface{})
		Logf(format string, args ...interface{})
	}
}

// Run executes a subtest.
func (tr *testRunner) Run(name string, f func(TestingT)) bool {
	return tr.t.Run(name, func(t *testing.T) {
		f(&testRunner{t: t})
	})
}

// Parallel marks the test for parallel execution.
func (tr *testRunner) Parallel() {
	tr.t.Parallel()
}

// Helper marks the calling function as a helper.
func (tr *testRunner) Helper() {
	tr.t.Helper()
}

// Errorf logs an error.
func (tr *testRunner) Errorf(format string, args ...interface{}) {
	tr.t.Errorf(format, args...)
}

// FailNow fails the test immediately.
func (tr *testRunner) FailNow() {
	// Note: testing.T doesn't expose FailNow in the interface we use
	// This is a limitation of the current design
	tr.t.Errorf("Test failed (FailNow called)")
}

// Logf logs a message.
func (tr *testRunner) Logf(format string, args ...interface{}) {
	tr.t.Logf(format, args...)
}

// WrapTestingT wraps a *testing.T to support subtest functionality.
func WrapTestingT(t *testing.T) TestingT {
	return &testRunner{t: t}
}

// RunSubtestsWithT is a convenience function for running subtests with *testing.T.
func RunSubtestsWithT(t *testing.T, suite *SubtestSuite) {
	t.Helper()

	wrappedT := WrapTestingT(t)
	suite.RunSubtests(wrappedT)
}

// sanitizeTestName cleans a string for use as a Go test name.
func sanitizeTestName(name string) string {
	// Replace invalid characters with underscores
	result := strings.Builder{}
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			result.WriteRune(r)
		} else {
			result.WriteRune('_')
		}
	}

	sanitized := result.String()

	// Ensure it doesn't start with a number
	if len(sanitized) > 0 && sanitized[0] >= '0' && sanitized[0] <= '9' {
		sanitized = "t_" + sanitized
	}

	// Truncate if too long
	if len(sanitized) > 100 {
		sanitized = sanitized[:100]
	}

	return sanitized
}

// ParameterizedTest runs the same test logic with different parameters.
type ParameterizedTest struct {
	Name       string
	Parameters []map[string]interface{}
	TestFunc   func(t TestingT, params map[string]interface{})
}

// NewParameterizedTest creates a new parameterized test.
func NewParameterizedTest(name string, testFunc func(TestingT, map[string]interface{})) *ParameterizedTest {
	return &ParameterizedTest{
		Name:       name,
		Parameters: make([]map[string]interface{}, 0),
		TestFunc:   testFunc,
	}
}

// AddParameters adds a parameter set to the test.
func (pt *ParameterizedTest) AddParameters(params map[string]interface{}) *ParameterizedTest {
	pt.Parameters = append(pt.Parameters, params)
	return pt
}

// Run executes the parameterized test with all parameter sets.
func (pt *ParameterizedTest) Run(t TestingT) {
	t.Helper()

	if len(pt.Parameters) == 0 {
		t.Errorf("No parameters provided for parameterized test '%s'", pt.Name)
		return
	}

	for i, params := range pt.Parameters {
		paramName := fmt.Sprintf("params_%d", i)

		// Try to create a more descriptive name from parameters
		if name, ok := params["name"].(string); ok {
			paramName = sanitizeTestName(name)
		} else if len(params) > 0 {
			// Use first parameter for naming
			for key, value := range params {
				paramName = fmt.Sprintf("%s_%v", sanitizeTestName(key), value)
				break
			}
		}

		if runner, ok := t.(*testRunner); ok {
			runner.Run(paramName, func(t TestingT) {
				t.Helper()
				pt.TestFunc(t, params)
			})
		} else {
			t.Logf("Running parameterized test: %s", paramName)
			pt.TestFunc(t, params)
		}
	}
}
