// Package evaluators provides agent-specific evaluation metrics for the GopherEvals
// framework. These evaluators are designed to assess multi-step agentic systems
// by measuring tool usage, reasoning quality, and task completion effectiveness.
//
// Agent evaluators include:
//   - TrajectoryMatchEvaluator: Compares agent action sequences against reference
//   - ToolUsageAccuracyEvaluator: Measures correctness of tool selection and usage
//   - TaskCompletionEvaluator: Evaluates overall task completion success
//   - ReasoningQualityEvaluator: Assesses quality of agent reasoning steps
//   - PlanExecutionEvaluator: Measures plan creation and execution effectiveness
//
// These evaluators support various matching modes and evaluation strategies
// tailored for complex multi-step agent workflows.
package metrics

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strings"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// ToolCall represents a single tool invocation in an agent trajectory
type ToolCall struct {
	ToolName  string                 `json:"tool_name"`
	Arguments map[string]interface{} `json:"arguments"`
	Result    interface{}            `json:"result,omitempty"`
	StepIndex int                    `json:"step_index"`
}

// AgentTrajectory represents a sequence of agent actions and reasoning
type AgentTrajectory struct {
	Steps       []AgentStep `json:"steps"`
	ToolCalls   []ToolCall  `json:"tool_calls"`
	FinalAnswer string      `json:"final_answer"`
}

// AgentStep represents a single reasoning step in an agent's trajectory
type AgentStep struct {
	StepIndex   int       `json:"step_index"`
	Reasoning   string    `json:"reasoning"`
	Action      string    `json:"action"`
	Observation string    `json:"observation"`
	ToolCall    *ToolCall `json:"tool_call,omitempty"`
}

// TrajectoryMatchMode defines different trajectory comparison strategies
type TrajectoryMatchMode string

const (
	StrictMatch    TrajectoryMatchMode = "strict"    // Exact match required
	SupersetMatch  TrajectoryMatchMode = "superset"  // Allows additional tool calls
	UnorderedMatch TrajectoryMatchMode = "unordered" // Order doesn't matter
	SubsetMatch    TrajectoryMatchMode = "subset"    // Reference can be subset
	SemanticMatch  TrajectoryMatchMode = "semantic"  // LLM-based semantic matching
)

// TrajectoryMatchEvaluator compares agent trajectories against reference trajectories
type TrajectoryMatchEvaluator struct {
	BaseEvaluator
	matchMode     TrajectoryMatchMode
	semanticJudge evaluation.Model
	ignoredTools  map[string]bool
	toolWeights   map[string]float64
}

// NewTrajectoryMatchEvaluator creates a new trajectory matching evaluator
func NewTrajectoryMatchEvaluator(matchMode TrajectoryMatchMode, semanticJudge evaluation.Model) *TrajectoryMatchEvaluator {
	return &TrajectoryMatchEvaluator{
		BaseEvaluator: BaseEvaluator{
			name:      "TrajectoryMatch",
			threshold: 0.8,
		},
		matchMode:     matchMode,
		semanticJudge: semanticJudge,
		ignoredTools:  make(map[string]bool),
		toolWeights:   make(map[string]float64),
	}
}

// SetIgnoredTools sets which tools to ignore during trajectory comparison
func (e *TrajectoryMatchEvaluator) SetIgnoredTools(tools []string) {
	e.ignoredTools = make(map[string]bool)
	for _, tool := range tools {
		e.ignoredTools[tool] = true
	}
}

// SetToolWeights sets importance weights for different tools
func (e *TrajectoryMatchEvaluator) SetToolWeights(weights map[string]float64) {
	e.toolWeights = weights
}

// Evaluate compares agent trajectory against reference trajectory
func (e *TrajectoryMatchEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	// Parse reference trajectory from expected output
	var referenceTrajectory AgentTrajectory
	if expected != "" {
		if err := json.Unmarshal([]byte(expected), &referenceTrajectory); err != nil {
			return evaluation.EvaluationResult{}, fmt.Errorf("failed to parse reference trajectory: %w", err)
		}
	}

	// Parse actual trajectory from output or contextData
	var actualTrajectory AgentTrajectory
	if trajectoryData, ok := contextData["trajectory"]; ok {
		if trajectoryStr, ok := trajectoryData.(string); ok {
			if err := json.Unmarshal([]byte(trajectoryStr), &actualTrajectory); err != nil {
				return evaluation.EvaluationResult{}, fmt.Errorf("failed to parse actual trajectory: %w", err)
			}
		} else if trajectoryObj, ok := trajectoryData.(AgentTrajectory); ok {
			actualTrajectory = trajectoryObj
		}
	} else {
		// Try to parse from output
		if err := json.Unmarshal([]byte(output), &actualTrajectory); err != nil {
			return evaluation.EvaluationResult{}, fmt.Errorf("failed to parse actual trajectory from output: %w", err)
		}
	}

	score, explanation, metadata := e.compareTrajectories(ctx, referenceTrajectory, actualTrajectory)

	return evaluation.EvaluationResult{
		Score:       score,
		Passed:      score >= e.threshold,
		Explanation: explanation,
		Metadata:    metadata,
	}, nil
}

func (e *TrajectoryMatchEvaluator) compareTrajectories(ctx context.Context, reference, actual AgentTrajectory) (float64, string, map[string]interface{}) {
	metadata := map[string]interface{}{
		"reference_tool_calls": len(reference.ToolCalls),
		"actual_tool_calls":    len(actual.ToolCalls),
		"match_mode":           string(e.matchMode),
	}

	// Filter ignored tools
	refCalls := e.filterToolCalls(reference.ToolCalls)
	actualCalls := e.filterToolCalls(actual.ToolCalls)

	var score float64
	var explanation string

	switch e.matchMode {
	case StrictMatch:
		score, explanation = e.strictMatch(refCalls, actualCalls)
	case SupersetMatch:
		score, explanation = e.supersetMatch(refCalls, actualCalls)
	case UnorderedMatch:
		score, explanation = e.unorderedMatch(refCalls, actualCalls)
	case SubsetMatch:
		score, explanation = e.subsetMatch(refCalls, actualCalls)
	case SemanticMatch:
		if e.semanticJudge != nil {
			score, explanation = e.semanticMatch(ctx, reference, actual)
		} else {
			score, explanation = e.strictMatch(refCalls, actualCalls)
			explanation = "Semantic judge not available, using strict match: " + explanation
		}
	default:
		score, explanation = e.strictMatch(refCalls, actualCalls)
	}

	metadata["filtered_reference_calls"] = len(refCalls)
	metadata["filtered_actual_calls"] = len(actualCalls)

	return score, explanation, metadata
}

func (e *TrajectoryMatchEvaluator) filterToolCalls(calls []ToolCall) []ToolCall {
	filtered := []ToolCall{}
	for _, call := range calls {
		if !e.ignoredTools[call.ToolName] {
			filtered = append(filtered, call)
		}
	}
	return filtered
}

func (e *TrajectoryMatchEvaluator) strictMatch(reference, actual []ToolCall) (float64, string) {
	if len(reference) != len(actual) {
		return 0.0, fmt.Sprintf("Tool call count mismatch: expected %d, got %d", len(reference), len(actual))
	}

	matches := 0
	for i, refCall := range reference {
		if i < len(actual) && e.toolCallsMatch(refCall, actual[i]) {
			matches++
		}
	}

	score := float64(matches) / float64(len(reference))
	explanation := fmt.Sprintf("Strict match: %d/%d tool calls matched", matches, len(reference))

	return score, explanation
}

func (e *TrajectoryMatchEvaluator) supersetMatch(reference, actual []ToolCall) (float64, string) {
	if len(actual) < len(reference) {
		return 0.0, fmt.Sprintf("Insufficient tool calls: expected at least %d, got %d", len(reference), len(actual))
	}

	matches := 0
	used := make(map[int]bool)

	for _, refCall := range reference {
		found := false
		for j, actualCall := range actual {
			if !used[j] && e.toolCallsMatch(refCall, actualCall) {
				matches++
				used[j] = true
				found = true
				break
			}
		}
		if !found {
			break
		}
	}

	score := float64(matches) / float64(len(reference))
	explanation := fmt.Sprintf("Superset match: %d/%d required tool calls found", matches, len(reference))

	return score, explanation
}

func (e *TrajectoryMatchEvaluator) unorderedMatch(reference, actual []ToolCall) (float64, string) {
	if len(reference) != len(actual) {
		// Penalize for different counts but don't fail completely
		countPenalty := math.Abs(float64(len(reference)-len(actual))) / float64(max(len(reference), len(actual)))
		score, explanation := e.unorderedMatchCore(reference, actual)
		score = score * (1.0 - countPenalty*0.5) // 50% penalty for count mismatch
		return score, fmt.Sprintf("Count mismatch penalty applied: %s", explanation)
	}

	return e.unorderedMatchCore(reference, actual)
}

func (e *TrajectoryMatchEvaluator) unorderedMatchCore(reference, actual []ToolCall) (float64, string) {
	matches := 0
	used := make(map[int]bool)

	for _, refCall := range reference {
		for j, actualCall := range actual {
			if !used[j] && e.toolCallsMatch(refCall, actualCall) {
				matches++
				used[j] = true
				break
			}
		}
	}

	score := float64(matches) / float64(len(reference))
	explanation := fmt.Sprintf("Unordered match: %d/%d tool calls matched", matches, len(reference))

	return score, explanation
}

func (e *TrajectoryMatchEvaluator) subsetMatch(reference, actual []ToolCall) (float64, string) {
	if len(reference) == 0 {
		return 1.0, "Empty reference trajectory matches any actual trajectory"
	}

	matches := 0
	used := make(map[int]bool)

	for _, refCall := range reference {
		for j, actualCall := range actual {
			if !used[j] && e.toolCallsMatch(refCall, actualCall) {
				matches++
				used[j] = true
				break
			}
		}
	}

	score := float64(matches) / float64(len(reference))
	explanation := fmt.Sprintf("Subset match: %d/%d reference tool calls found", matches, len(reference))

	return score, explanation
}

func (e *TrajectoryMatchEvaluator) semanticMatch(ctx context.Context, reference, actual AgentTrajectory) (float64, string) {
	prompt := fmt.Sprintf(`You are evaluating the semantic similarity between two agent trajectories.

Reference Trajectory:
%s

Actual Trajectory:
%s

Compare these trajectories based on:
1. Overall goal achievement
2. Logical flow of reasoning
3. Tool usage appropriateness
4. Problem-solving approach

Even if the exact tool calls differ, consider whether both trajectories would achieve similar outcomes through reasonable approaches.

Score on a scale of 1-5:
- 1: Completely different approaches, unlikely to achieve same outcome
- 2: Different approaches with questionable effectiveness
- 3: Different but potentially valid approaches
- 4: Similar approaches with minor variations
- 5: Semantically equivalent approaches

Provide your response in JSON format:
{
  "score": <1-5>,
  "explanation": "<your detailed explanation>"
}`, e.trajectoryToString(reference), e.trajectoryToString(actual))

	response, err := e.semanticJudge.Generate(ctx, prompt)
	if err != nil {
		return 0.0, fmt.Sprintf("Semantic evaluation failed: %v", err)
	}

	// Parse response
	var result struct {
		Score       int    `json:"score"`
		Explanation string `json:"explanation"`
	}

	if err := json.Unmarshal([]byte(response), &result); err != nil {
		// Fallback to simple parsing if JSON fails
		return 0.5, fmt.Sprintf("Semantic evaluation completed but parsing failed: %s", response)
	}

	normalizedScore := float64(result.Score-1) / 4.0 // Convert 1-5 to 0-1
	return normalizedScore, result.Explanation
}

func (e *TrajectoryMatchEvaluator) toolCallsMatch(ref, actual ToolCall) bool {
	if ref.ToolName != actual.ToolName {
		return false
	}

	// Check if arguments match (allowing for some flexibility)
	return reflect.DeepEqual(ref.Arguments, actual.Arguments)
}

func (e *TrajectoryMatchEvaluator) trajectoryToString(trajectory AgentTrajectory) string {
	var parts []string

	for _, step := range trajectory.Steps {
		stepStr := fmt.Sprintf("Step %d: %s -> %s", step.StepIndex, step.Reasoning, step.Action)
		if step.ToolCall != nil {
			stepStr += fmt.Sprintf(" [Tool: %s]", step.ToolCall.ToolName)
		}
		parts = append(parts, stepStr)
	}

	if trajectory.FinalAnswer != "" {
		parts = append(parts, "Final Answer: "+trajectory.FinalAnswer)
	}

	return strings.Join(parts, "\n")
}

// ToolUsageAccuracyEvaluator measures correctness of tool selection and usage
type ToolUsageAccuracyEvaluator struct {
	*LLMJudgeEvaluator
}

// NewToolUsageAccuracyEvaluator creates a new tool usage accuracy evaluator
func NewToolUsageAccuracyEvaluator(judgeModel evaluation.Model) *ToolUsageAccuracyEvaluator {
	rubric := `You are evaluating the accuracy of tool usage in an agent's execution.

Tool Usage Accuracy measures:
- Whether the agent selected appropriate tools for each sub-task
- Correctness of tool arguments and parameters
- Proper sequencing of tool calls
- Effective utilization of tool outputs

Evaluate based on:
- Tool selection appropriateness for each step
- Accuracy of arguments passed to tools
- Whether tool calls were necessary or redundant
- Integration of tool results into reasoning

Score on a scale of 1-5:
- 1: Poor tool usage (wrong tools, incorrect arguments)
- 2: Suboptimal tool usage (some correct choices, some errors)
- 3: Adequate tool usage (generally correct with minor issues)
- 4: Good tool usage (appropriate choices, minor inefficiencies)
- 5: Excellent tool usage (optimal selection and execution)`

	return &ToolUsageAccuracyEvaluator{
		LLMJudgeEvaluator: NewLLMJudgeEvaluator("ToolUsageAccuracy", judgeModel, rubric, [2]int{1, 5}),
	}
}

// TaskCompletionEvaluator evaluates overall task completion success
type TaskCompletionEvaluator struct {
	*LLMJudgeEvaluator
}

// NewTaskCompletionEvaluator creates a new task completion evaluator
func NewTaskCompletionEvaluator(judgeModel evaluation.Model) *TaskCompletionEvaluator {
	rubric := `You are evaluating whether an agent successfully completed the assigned task.

Task Completion measures:
- Whether the main objective was achieved
- Completeness of the solution
- Quality of the final outcome
- Adherence to task requirements

Evaluate based on:
- Clear accomplishment of stated goals
- All subtasks or requirements addressed
- Quality and accuracy of final deliverables
- Appropriate level of detail and thoroughness

Score on a scale of 1-5:
- 1: Task not completed (major objectives missed)
- 2: Partially completed (some objectives met)
- 3: Mostly completed (main objectives met, minor gaps)
- 4: Well completed (all main objectives, minor room for improvement)
- 5: Excellently completed (all objectives exceeded expectations)`

	return &TaskCompletionEvaluator{
		LLMJudgeEvaluator: NewLLMJudgeEvaluator("TaskCompletion", judgeModel, rubric, [2]int{1, 5}),
	}
}

// ReasoningQualityEvaluator assesses quality of agent reasoning steps
type ReasoningQualityEvaluator struct {
	*LLMJudgeEvaluator
}

// NewReasoningQualityEvaluator creates a new reasoning quality evaluator
func NewReasoningQualityEvaluator(judgeModel evaluation.Model) *ReasoningQualityEvaluator {
	rubric := `You are evaluating the quality of reasoning in an agent's problem-solving process.

Reasoning Quality measures:
- Logical coherence of reasoning steps
- Clarity of thought process
- Evidence-based decision making
- Appropriate problem decomposition

Evaluate based on:
- Clear logical flow between steps
- Well-justified decisions and actions
- Appropriate problem breakdown and analysis
- Recognition and handling of edge cases

Score on a scale of 1-5:
- 1: Poor reasoning (illogical, incoherent)
- 2: Weak reasoning (some logic but significant gaps)
- 3: Adequate reasoning (generally logical with minor issues)
- 4: Good reasoning (clear logic, well-structured)
- 5: Excellent reasoning (exceptional clarity and logic)`

	return &ReasoningQualityEvaluator{
		LLMJudgeEvaluator: NewLLMJudgeEvaluator("ReasoningQuality", judgeModel, rubric, [2]int{1, 5}),
	}
}

// PlanExecutionEvaluator measures plan creation and execution effectiveness
type PlanExecutionEvaluator struct {
	*LLMJudgeEvaluator
}

// NewPlanExecutionEvaluator creates a new plan execution evaluator
func NewPlanExecutionEvaluator(judgeModel evaluation.Model) *PlanExecutionEvaluator {
	rubric := `You are evaluating the effectiveness of plan creation and execution by an agent.

Plan Execution measures:
- Quality of initial plan formulation
- Adherence to the planned approach
- Adaptability when plans need adjustment
- Efficiency of plan execution

Evaluate based on:
- Clear and comprehensive initial planning
- Logical sequence of planned actions
- Flexibility in adapting plans when needed
- Efficient execution without unnecessary steps

Score on a scale of 1-5:
- 1: Poor planning/execution (no clear plan, chaotic execution)
- 2: Weak planning/execution (vague plan, inefficient execution)
- 3: Adequate planning/execution (reasonable plan, generally followed)
- 4: Good planning/execution (solid plan, well-executed)
- 5: Excellent planning/execution (comprehensive plan, flawless execution)`

	return &PlanExecutionEvaluator{
		LLMJudgeEvaluator: NewLLMJudgeEvaluator("PlanExecution", judgeModel, rubric, [2]int{1, 5}),
	}
}

// Helper function to find max of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
