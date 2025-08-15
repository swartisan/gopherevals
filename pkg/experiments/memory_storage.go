package experiments

import (
	"context"
	"fmt"
	"sort"
	"sync"
)

// MemoryStorage provides an in-memory implementation of the Storage interface
// for development and testing purposes
type MemoryStorage struct {
	mu          sync.RWMutex
	experiments map[string]*Experiment
	runs        map[string]map[string]*ExperimentRun // experimentID -> runID -> run
}

// NewMemoryStorage creates a new in-memory storage instance
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		experiments: make(map[string]*Experiment),
		runs:        make(map[string]map[string]*ExperimentRun),
	}
}

// SaveExperiment stores an experiment in memory
func (ms *MemoryStorage) SaveExperiment(ctx context.Context, experiment *Experiment) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	// Create a copy to avoid external modifications
	exp := *experiment
	ms.experiments[exp.ID] = &exp

	// Initialize runs map for this experiment if needed
	if ms.runs[exp.ID] == nil {
		ms.runs[exp.ID] = make(map[string]*ExperimentRun)
	}

	return nil
}

// GetExperiment retrieves an experiment by ID
func (ms *MemoryStorage) GetExperiment(ctx context.Context, id string) (*Experiment, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	experiment, exists := ms.experiments[id]
	if !exists {
		return nil, fmt.Errorf("experiment not found: %s", id)
	}

	// Create a copy to avoid external modifications
	exp := *experiment
	exp.RunCount = len(ms.runs[id])

	return &exp, nil
}

// ListExperiments retrieves experiments with optional filters
func (ms *MemoryStorage) ListExperiments(ctx context.Context, filters ExperimentFilters) ([]*Experiment, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	var results []*Experiment

	for _, experiment := range ms.experiments {
		if ms.matchesExperimentFilters(experiment, filters) {
			exp := *experiment
			exp.RunCount = len(ms.runs[exp.ID])
			results = append(results, &exp)
		}
	}

	// Sort by creation date (most recent first)
	sort.Slice(results, func(i, j int) bool {
		return results[i].CreatedAt.After(results[j].CreatedAt)
	})

	return results, nil
}

// SaveRun stores an experiment run in memory
func (ms *MemoryStorage) SaveRun(ctx context.Context, run *ExperimentRun) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	// Ensure experiment exists
	if _, exists := ms.experiments[run.ExperimentID]; !exists {
		return fmt.Errorf("experiment not found: %s", run.ExperimentID)
	}

	// Initialize runs map for this experiment if needed
	if ms.runs[run.ExperimentID] == nil {
		ms.runs[run.ExperimentID] = make(map[string]*ExperimentRun)
	}

	// Create a copy to avoid external modifications
	r := *run
	ms.runs[run.ExperimentID][r.ID] = &r

	return nil
}

// GetRun retrieves a run by experiment and run ID
func (ms *MemoryStorage) GetRun(ctx context.Context, experimentID, runID string) (*ExperimentRun, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	experimentRuns, exists := ms.runs[experimentID]
	if !exists {
		return nil, fmt.Errorf("experiment not found: %s", experimentID)
	}

	run, exists := experimentRuns[runID]
	if !exists {
		return nil, fmt.Errorf("run not found: %s", runID)
	}

	// Create a copy to avoid external modifications
	r := *run
	return &r, nil
}

// ListRuns retrieves runs for an experiment with optional filters
func (ms *MemoryStorage) ListRuns(ctx context.Context, experimentID string, filters RunFilters) ([]*ExperimentRun, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	experimentRuns, exists := ms.runs[experimentID]
	if !exists {
		return nil, fmt.Errorf("experiment not found: %s", experimentID)
	}

	var results []*ExperimentRun

	for _, run := range experimentRuns {
		if ms.matchesRunFilters(run, filters) {
			r := *run
			results = append(results, &r)
		}
	}

	// Sort by start time (most recent first)
	sort.Slice(results, func(i, j int) bool {
		return results[i].StartTime.After(results[j].StartTime)
	})

	return results, nil
}

// UpdateRunStatus updates the status of a specific run
func (ms *MemoryStorage) UpdateRunStatus(ctx context.Context, experimentID, runID string, status RunStatus) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	experimentRuns, exists := ms.runs[experimentID]
	if !exists {
		return fmt.Errorf("experiment not found: %s", experimentID)
	}

	run, exists := experimentRuns[runID]
	if !exists {
		return fmt.Errorf("run not found: %s", runID)
	}

	run.Status = status
	return nil
}

// Close cleans up resources (no-op for memory storage)
func (ms *MemoryStorage) Close() error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	// Clear all data
	ms.experiments = make(map[string]*Experiment)
	ms.runs = make(map[string]map[string]*ExperimentRun)

	return nil
}

// Helper methods for filtering

func (ms *MemoryStorage) matchesExperimentFilters(experiment *Experiment, filters ExperimentFilters) bool {
	// Filter by project name
	if filters.ProjectName != "" && experiment.ProjectName != filters.ProjectName {
		return false
	}

	// Filter by status
	if len(filters.Status) > 0 {
		found := false
		for _, status := range filters.Status {
			if experiment.Status == status {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	// Filter by created by
	if filters.CreatedBy != "" && experiment.CreatedBy != filters.CreatedBy {
		return false
	}

	// Filter by tags
	if len(filters.Tags) > 0 {
		for _, filterTag := range filters.Tags {
			found := false
			for _, experimentTag := range experiment.Tags {
				if experimentTag == filterTag {
					found = true
					break
				}
			}
			if !found {
				return false
			}
		}
	}

	// Filter by date range
	if filters.DateRange != nil {
		if experiment.CreatedAt.Before(filters.DateRange.Start) ||
			experiment.CreatedAt.After(filters.DateRange.End) {
			return false
		}
	}

	return true
}

func (ms *MemoryStorage) matchesRunFilters(run *ExperimentRun, filters RunFilters) bool {
	// Filter by status
	if len(filters.Status) > 0 {
		found := false
		for _, status := range filters.Status {
			if run.Status == status {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	// Filter by model name
	if filters.ModelName != "" && run.ModelName != filters.ModelName {
		return false
	}

	// Filter by date range
	if filters.DateRange != nil {
		if run.StartTime.Before(filters.DateRange.Start) ||
			run.StartTime.After(filters.DateRange.End) {
			return false
		}
	}

	// Filter by score range (check if any metric falls in range)
	if filters.MinScore != nil || filters.MaxScore != nil {
		hasMatchingScore := false
		for _, score := range run.Metrics {
			if filters.MinScore != nil && score < *filters.MinScore {
				continue
			}
			if filters.MaxScore != nil && score > *filters.MaxScore {
				continue
			}
			hasMatchingScore = true
			break
		}
		if !hasMatchingScore {
			return false
		}
	}

	return true
}

// GetExperimentStats returns statistics about the storage contents
func (ms *MemoryStorage) GetExperimentStats() map[string]interface{} {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	totalRuns := 0
	statusCounts := make(map[ExperimentStatus]int)

	for _, experiment := range ms.experiments {
		statusCounts[experiment.Status]++
		if runs, exists := ms.runs[experiment.ID]; exists {
			totalRuns += len(runs)
		}
	}

	return map[string]interface{}{
		"total_experiments": len(ms.experiments),
		"total_runs":        totalRuns,
		"status_counts":     statusCounts,
	}
}
