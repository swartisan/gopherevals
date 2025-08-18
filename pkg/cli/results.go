package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var (
	resultsVerbose bool
)

// resultsCmd represents the results command
var resultsCmd = &cobra.Command{
	Use:   "results [subcommand]",
	Short: "Manage evaluation results",
	Long: `Manage and analyze evaluation results including viewing,
comparing, and listing saved results from previous runs.`,
	Example: `  # Show specific results
  gopherevals results show results.json

  # Compare multiple results
  gopherevals results compare run1.json run2.json

  # List all saved results
  gopherevals results list`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return app.handleResultsCobra(args)
	},
}

func init() {
	resultsCmd.Flags().BoolVarP(&resultsVerbose, "verbose", "v", false, "Show detailed results")
}

// handleResultsCobra handles the results subcommand using Cobra
func (app *App) handleResultsCobra(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("results subcommand required\nAvailable: show, compare, list")
	}

	subcommand := args[0]
	subArgs := args[1:]

	switch subcommand {
	case "show":
		return app.showResultsCobra(subArgs)
	case "compare":
		return app.compareResultsCobra(subArgs)
	case "list":
		return app.listResultsCobra(subArgs)
	default:
		return fmt.Errorf("unknown results subcommand: %s\nAvailable: show, compare, list", subcommand)
	}
}

// showResultsCobra shows evaluation results using Cobra
func (app *App) showResultsCobra(args []string) error {
	if app.resultsManager == nil {
		return fmt.Errorf("results manager not initialized")
	}

	if len(args) == 0 {
		return fmt.Errorf("result file path required\nUsage: gopherevals results show <path>")
	}

	path := args[0]

	// Load the result
	run, err := app.resultsManager.LoadRunResult(path)
	if err != nil {
		app.formatter.Error(fmt.Sprintf("Failed to load results: %v", err))
		return err
	}

	// Display the results
	app.formatter.Header("Evaluation Results")
	app.formatter.KeyValue("Run ID", run.ID)
	app.formatter.KeyValue("Model", run.ModelName)
	app.formatter.KeyValue("Dataset", run.DatasetName)
	app.formatter.KeyValue("Start Time", run.StartTime.Format("2006-01-02 15:04:05"))
	app.formatter.KeyValue("Duration", run.EndTime.Sub(run.StartTime).String())

	app.formatter.Subheader("Summary")
	passRate := float64(run.Summary.PassedTestCases) / float64(run.Summary.TotalTestCases) * 100
	app.formatter.Success(fmt.Sprintf("Passed: %d/%d (%.1f%%)", run.Summary.PassedTestCases, run.Summary.TotalTestCases, passRate))
	app.formatter.Error(fmt.Sprintf("Failed: %d", run.Summary.FailedTestCases))

	if len(run.Summary.AverageScores) > 0 {
		app.formatter.Subheader("Average Scores")
		for evaluator, score := range run.Summary.AverageScores {
			app.formatter.KeyValue(evaluator, fmt.Sprintf("%.3f", score))
		}
	}

	if resultsVerbose && len(run.Results) > 0 {
		app.formatter.Subheader("Detailed Results (first 10)")
		maxShow := 10
		if len(run.Results) < maxShow {
			maxShow = len(run.Results)
		}

		for i := 0; i < maxShow; i++ {
			result := run.Results[i]
			app.formatter.Printf("\nTest Case %d (%s):\n", i+1, result.TestCaseID)
			for evaluator, score := range result.EvaluatorScores {
				status := "PASS"
				if !score.Passed {
					status = "FAIL"
				}
				app.formatter.Printf("  %s: %.3f [%s]\n", evaluator, score.Score, status)
			}
		}
	}

	return nil
}

// compareResultsCobra compares evaluation results using Cobra
func (app *App) compareResultsCobra(args []string) error {
	if app.resultsManager == nil {
		return fmt.Errorf("results manager not initialized")
	}

	if len(args) < 2 {
		return fmt.Errorf("at least 2 result files required for comparison\nUsage: gopherevals results compare <path1> <path2> [path3...]")
	}

	// Compare the runs
	comparison, err := app.resultsManager.CompareRuns(context.Background(), args)
	if err != nil {
		app.formatter.Error(fmt.Sprintf("Failed to compare results: %v", err))
		return err
	}

	// Display comparison
	app.formatter.Header("Run Comparison Report")
	app.formatter.KeyValue("Runs Compared", fmt.Sprintf("%d", len(comparison.RunIDs)))
	app.formatter.KeyValue("Models", strings.Join(comparison.Models, ", "))
	app.formatter.KeyValue("Datasets", strings.Join(comparison.Datasets, ", "))

	app.formatter.Subheader("Metric Comparison")
	for metric, mc := range comparison.Metrics {
		app.formatter.Printf("\n%s:\n", metric)
		for i, runID := range comparison.RunIDs {
			app.formatter.Printf("  %s: %.3f\n", runID[:8], mc.Values[i])
		}
		app.formatter.Printf("  Mean: %.3f, StdDev: %.3f\n", mc.Mean, mc.StdDev)
		app.formatter.Printf("  Range: [%.3f, %.3f]\n", mc.Min, mc.Max)
	}

	app.formatter.Println("")
	app.formatter.KeyValue("Best Run", comparison.BestRun[:8])
	app.formatter.Info(comparison.Summary)

	return nil
}

// listResultsCobra lists evaluation results using Cobra
func (app *App) listResultsCobra(args []string) error {
	if app.resultsManager == nil {
		return fmt.Errorf("results manager not initialized")
	}

	// List all results
	resultsList, err := app.resultsManager.ListResults()
	if err != nil {
		app.formatter.Error(fmt.Sprintf("Failed to list results: %v", err))
		return err
	}

	if len(resultsList) == 0 {
		app.formatter.Info("No saved results found")
		return nil
	}

	app.formatter.Header("Saved Evaluation Results")
	app.formatter.Printf("Found %d results\n\n", len(resultsList))

	// Create table data
	tableData := make([][]string, 0, len(resultsList))
	for _, r := range resultsList {
		tableData = append(tableData, []string{
			r.RunID[:8],
			r.ModelName,
			r.Dataset,
			fmt.Sprintf("%d", r.TestCases),
			fmt.Sprintf("%.1f%%", r.PassRate*100),
			r.Timestamp.Format("2006-01-02 15:04"),
			r.Filename,
		})
	}

	app.formatter.Table(
		[]string{"Run ID", "Model", "Dataset", "Tests", "Pass Rate", "Timestamp", "File"},
		tableData,
	)

	app.formatter.Println("")
	app.formatter.Info("Use 'gopherevals results show <file>' to view details")

	return nil
}