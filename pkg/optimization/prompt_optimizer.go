package optimization

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/logging"
)

// PromptOptimizer automatically optimizes prompts based on evaluation feedback
type PromptOptimizer struct {
	model                evaluation.Model
	evaluators           []evaluation.Evaluator
	optimizationGoals    []OptimizationGoal
	strategies           []OptimizationStrategy
	maxIterations        int
	convergenceThreshold float64
	logger               logging.Logger
	mu                   sync.RWMutex
}

// OptimizationGoal defines what to optimize for
type OptimizationGoal struct {
	Evaluator      string  `json:"evaluator"`
	TargetScore    float64 `json:"target_score"`
	Weight         float64 `json:"weight"`
	MinImprovement float64 `json:"min_improvement"`
}

// OptimizationStrategy defines how to optimize prompts
type OptimizationStrategy string

const (
	StrategyGradientDescent  OptimizationStrategy = "gradient_descent"
	StrategyGeneticAlgorithm OptimizationStrategy = "genetic_algorithm"
	StrategyHillClimbing     OptimizationStrategy = "hill_climbing"
	StrategyBayesianOpt      OptimizationStrategy = "bayesian_optimization"
	StrategyLLMGuided        OptimizationStrategy = "llm_guided"
)

// PromptCandidate represents a prompt variant being optimized
type PromptCandidate struct {
	Template    string                         `json:"template"`
	Variables   map[string]string              `json:"variables"`
	Score       float64                        `json:"score"`
	Scores      map[string]float64             `json:"scores"`
	Generation  int                            `json:"generation"`
	Parent      string                         `json:"parent,omitempty"`
	Mutations   []string                       `json:"mutations,omitempty"`
	Metadata    map[string]interface{}         `json:"metadata"`
	TestResults []*evaluation.EvaluationResult `json:"test_results,omitempty"`
}

// PromptOptimizationConfig configures the prompt optimizer
type PromptOptimizationConfig struct {
	MaxIterations        int                  `json:"max_iterations"`
	PopulationSize       int                  `json:"population_size"`
	ConvergenceThreshold float64              `json:"convergence_threshold"`
	MutationRate         float64              `json:"mutation_rate"`
	CrossoverRate        float64              `json:"crossover_rate"`
	Strategy             OptimizationStrategy `json:"strategy"`
	Goals                []OptimizationGoal   `json:"goals"`
	ParallelEvaluations  int                  `json:"parallel_evaluations"`
	EarlyStoppingRounds  int                  `json:"early_stopping_rounds"`
}

// DefaultPromptOptimizationConfig returns default prompt optimization configuration
func DefaultPromptOptimizationConfig() *PromptOptimizationConfig {
	return &PromptOptimizationConfig{
		MaxIterations:        20,
		PopulationSize:       10,
		ConvergenceThreshold: 0.01,
		MutationRate:         0.3,
		CrossoverRate:        0.7,
		Strategy:             StrategyLLMGuided,
		ParallelEvaluations:  3,
		EarlyStoppingRounds:  3,
		Goals: []OptimizationGoal{
			{
				Evaluator:      "faithfulness",
				TargetScore:    0.9,
				Weight:         1.0,
				MinImprovement: 0.05,
			},
		},
	}
}

// NewPromptOptimizer creates a new prompt optimizer
func NewPromptOptimizer(model evaluation.Model, evaluators []evaluation.Evaluator, config *PromptOptimizationConfig) *PromptOptimizer {
	if config == nil {
		config = DefaultPromptOptimizationConfig()
	}

	return &PromptOptimizer{
		model:                model,
		evaluators:           evaluators,
		optimizationGoals:    config.Goals,
		maxIterations:        config.MaxIterations,
		convergenceThreshold: config.ConvergenceThreshold,
		logger:               logging.GetGlobalLogger(),
	}
}

// OptimizationResult contains the results of prompt optimization
type PromptOptimizationResult struct {
	BestPrompt       *PromptCandidate     `json:"best_prompt"`
	AllCandidates    []*PromptCandidate   `json:"all_candidates"`
	Iterations       int                  `json:"iterations"`
	Converged        bool                 `json:"converged"`
	ImprovementScore float64              `json:"improvement_score"`
	OptimizationTime time.Duration        `json:"optimization_time"`
	Strategy         OptimizationStrategy `json:"strategy"`
	FinalScores      map[string]float64   `json:"final_scores"`
	OptimizationLog  []OptimizationStep   `json:"optimization_log"`
}

// OptimizationStep represents one step in the optimization process
type OptimizationStep struct {
	Iteration      int                    `json:"iteration"`
	BestScore      float64                `json:"best_score"`
	PopulationSize int                    `json:"population_size"`
	Improvements   int                    `json:"improvements"`
	Strategy       string                 `json:"strategy"`
	Metadata       map[string]interface{} `json:"metadata"`
	Timestamp      time.Time              `json:"timestamp"`
}

// OptimizePrompt optimizes a prompt template using evaluation feedback
func (po *PromptOptimizer) OptimizePrompt(ctx context.Context, initialPrompt string, testCases []TestCase) (*PromptOptimizationResult, error) {
	startTime := time.Now()

	po.logger.WithFields(logging.Fields{
		"initial_prompt_length": len(initialPrompt),
		"test_case_count":       len(testCases),
		"evaluator_count":       len(po.evaluators),
		"max_iterations":        po.maxIterations,
	}).Info("Starting prompt optimization")

	// Initialize population
	population := po.initializePopulation(initialPrompt)

	// Evaluate initial population
	if err := po.evaluatePopulation(ctx, population, testCases); err != nil {
		return nil, fmt.Errorf("failed to evaluate initial population: %w", err)
	}

	bestCandidate := po.getBestCandidate(population)
	optimizationLog := make([]OptimizationStep, 0, po.maxIterations)

	noImprovementRounds := 0
	converged := false

	// Optimization loop
	for iteration := 0; iteration < po.maxIterations && !converged; iteration++ {
		stepStart := time.Now()

		// Generate new candidates
		newCandidates, err := po.generateCandidates(population, iteration)
		if err != nil {
			po.logger.WithError(err).Warn("Failed to generate candidates")
			continue
		}

		// Evaluate new candidates
		if err := po.evaluatePopulation(ctx, newCandidates, testCases); err != nil {
			po.logger.WithError(err).Warn("Failed to evaluate new candidates")
			continue
		}

		// Update population
		population = po.updatePopulation(population, newCandidates)

		// Check for improvement
		newBest := po.getBestCandidate(population)
		improvement := newBest.Score - bestCandidate.Score

		if improvement > po.convergenceThreshold {
			bestCandidate = newBest
			noImprovementRounds = 0
			po.logger.WithFields(logging.Fields{
				"iteration":   iteration,
				"improvement": improvement,
				"new_score":   newBest.Score,
			}).Info("Prompt improvement found")
		} else {
			noImprovementRounds++
		}

		// Log optimization step
		step := OptimizationStep{
			Iteration:      iteration,
			BestScore:      bestCandidate.Score,
			PopulationSize: len(population),
			Improvements:   po.countImprovements(population),
			Strategy:       string(StrategyLLMGuided), // Current strategy
			Timestamp:      time.Now(),
			Metadata: map[string]interface{}{
				"step_duration": time.Since(stepStart),
				"improvement":   improvement,
			},
		}
		optimizationLog = append(optimizationLog, step)

		// Check convergence
		if noImprovementRounds >= 3 || improvement < po.convergenceThreshold/10 {
			converged = true
			po.logger.WithField("iteration", iteration).Info("Optimization converged")
		}
	}

	// Collect all candidates
	allCandidates := make([]*PromptCandidate, len(population))
	copy(allCandidates, population)

	result := &PromptOptimizationResult{
		BestPrompt:       bestCandidate,
		AllCandidates:    allCandidates,
		Iterations:       len(optimizationLog),
		Converged:        converged,
		ImprovementScore: bestCandidate.Score - population[0].Score, // vs initial
		OptimizationTime: time.Since(startTime),
		Strategy:         StrategyLLMGuided,
		FinalScores:      bestCandidate.Scores,
		OptimizationLog:  optimizationLog,
	}

	po.logger.WithFields(logging.Fields{
		"best_score":        bestCandidate.Score,
		"improvement":       result.ImprovementScore,
		"iterations":        result.Iterations,
		"converged":         converged,
		"optimization_time": result.OptimizationTime,
	}).Info("Prompt optimization completed")

	return result, nil
}

// initializePopulation creates initial population of prompt candidates
func (po *PromptOptimizer) initializePopulation(initialPrompt string) []*PromptCandidate {
	population := make([]*PromptCandidate, 0, 10)

	// Add original prompt
	population = append(population, &PromptCandidate{
		Template:   initialPrompt,
		Variables:  make(map[string]string),
		Generation: 0,
		Metadata:   map[string]interface{}{"type": "original"},
	})

	// Generate variations
	variations := po.generateVariations(initialPrompt, 9)
	for i, variation := range variations {
		population = append(population, &PromptCandidate{
			Template:   variation,
			Variables:  make(map[string]string),
			Generation: 0,
			Parent:     "original",
			Metadata:   map[string]interface{}{"type": "initial_variation", "index": i},
		})
	}

	return population
}

// generateVariations creates variations of the initial prompt
func (po *PromptOptimizer) generateVariations(prompt string, count int) []string {
	variations := make([]string, 0, count)

	// Different variation strategies
	strategies := []func(string) string{
		po.addInstructions,
		po.addExamples,
		po.addConstraints,
		po.rephraseSentences,
		po.addContext,
		po.adjustTone,
		po.addStepByStep,
		po.addRolePlay,
		po.addFormatting,
	}

	for i := 0; i < count && i < len(strategies); i++ {
		if variation := strategies[i](prompt); variation != prompt {
			variations = append(variations, variation)
		}
	}

	return variations
}

// Variation strategies
func (po *PromptOptimizer) addInstructions(prompt string) string {
	return prompt + "\n\nPlease be precise and thorough in your response."
}

func (po *PromptOptimizer) addExamples(prompt string) string {
	return prompt + "\n\nFor example, consider similar cases and provide detailed reasoning."
}

func (po *PromptOptimizer) addConstraints(prompt string) string {
	return prompt + "\n\nEnsure your answer is factual and well-supported."
}

func (po *PromptOptimizer) rephraseSentences(prompt string) string {
	// Simple rephrasing - in practice, could use LLM for better rephrasing
	rephrased := strings.ReplaceAll(prompt, "Please", "Kindly")
	rephrased = strings.ReplaceAll(rephrased, "tell me", "provide")
	return rephrased
}

func (po *PromptOptimizer) addContext(prompt string) string {
	return "Context: You are an expert assistant.\n\n" + prompt
}

func (po *PromptOptimizer) adjustTone(prompt string) string {
	return "Please respond in a professional and helpful manner:\n\n" + prompt
}

func (po *PromptOptimizer) addStepByStep(prompt string) string {
	return prompt + "\n\nPlease think through this step by step."
}

func (po *PromptOptimizer) addRolePlay(prompt string) string {
	return "As an expert in this field, " + strings.ToLower(string(prompt[0])) + prompt[1:]
}

func (po *PromptOptimizer) addFormatting(prompt string) string {
	return prompt + "\n\nPlease format your response clearly with appropriate structure."
}

// evaluatePopulation evaluates all candidates in the population
func (po *PromptOptimizer) evaluatePopulation(ctx context.Context, population []*PromptCandidate, testCases []TestCase) error {
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 3) // Limit concurrent evaluations

	for _, candidate := range population {
		if candidate.Score > 0 {
			continue // Already evaluated
		}

		wg.Add(1)
		go func(c *PromptCandidate) {
			defer wg.Done()
			semaphore <- struct{}{}        // Acquire
			defer func() { <-semaphore }() // Release

			if err := po.evaluateCandidate(ctx, c, testCases); err != nil {
				po.logger.WithError(err).WithField("candidate", c.Template[:50]).Warn("Failed to evaluate candidate")
			}
		}(candidate)
	}

	wg.Wait()
	return nil
}

// TestCase represents a test case for prompt evaluation
type TestCase struct {
	Input          string  `json:"input"`
	ExpectedOutput string  `json:"expected_output"`
	Context        string  `json:"context"`
	Weight         float64 `json:"weight"`
}

// evaluateCandidate evaluates a single prompt candidate
func (po *PromptOptimizer) evaluateCandidate(ctx context.Context, candidate *PromptCandidate, testCases []TestCase) error {
	scores := make(map[string]float64)
	allResults := make([]*evaluation.EvaluationResult, 0)

	for _, testCase := range testCases {
		// Generate response using candidate prompt
		fullPrompt := po.renderPrompt(candidate.Template, testCase)
		response, err := po.model.Generate(ctx, fullPrompt)
		if err != nil {
			return fmt.Errorf("failed to generate response: %w", err)
		}

		// Evaluate response
		for _, evaluator := range po.evaluators {
			result, err := evaluator.Evaluate(ctx, testCase.Input, response, testCase.ExpectedOutput, map[string]interface{}{"context": testCase.Context})
			if err != nil {
				po.logger.WithError(err).WithField("evaluator", evaluator.Name()).Warn("Evaluator failed")
				continue
			}

			evaluatorName := evaluator.Name()
			if _, exists := scores[evaluatorName]; !exists {
				scores[evaluatorName] = 0
			}

			weight := testCase.Weight
			if weight == 0 {
				weight = 1.0
			}

			scores[evaluatorName] += result.Score * weight
			allResults = append(allResults, &result)
		}
	}

	// Normalize scores by number of test cases
	for evaluatorName := range scores {
		scores[evaluatorName] /= float64(len(testCases))
	}

	// Calculate composite score based on optimization goals
	candidate.Score = po.calculateCompositeScore(scores)
	candidate.Scores = scores
	candidate.TestResults = allResults

	return nil
}

// calculateCompositeScore calculates a composite score based on optimization goals
func (po *PromptOptimizer) calculateCompositeScore(scores map[string]float64) float64 {
	if len(po.optimizationGoals) == 0 {
		// Default: average all scores
		total := 0.0
		count := 0
		for _, score := range scores {
			total += score
			count++
		}
		if count == 0 {
			return 0
		}
		return total / float64(count)
	}

	// Weighted combination based on goals
	totalWeightedScore := 0.0
	totalWeight := 0.0

	for _, goal := range po.optimizationGoals {
		if score, exists := scores[goal.Evaluator]; exists {
			totalWeightedScore += score * goal.Weight
			totalWeight += goal.Weight
		}
	}

	if totalWeight == 0 {
		return 0
	}

	return totalWeightedScore / totalWeight
}

// renderPrompt renders a prompt template with test case data
func (po *PromptOptimizer) renderPrompt(template string, testCase TestCase) string {
	// Simple template rendering - could be more sophisticated
	rendered := strings.ReplaceAll(template, "{input}", testCase.Input)
	rendered = strings.ReplaceAll(rendered, "{context}", testCase.Context)
	return rendered
}

// generateCandidates generates new candidates for the next iteration
func (po *PromptOptimizer) generateCandidates(population []*PromptCandidate, iteration int) ([]*PromptCandidate, error) {
	// Sort population by score
	sort.Slice(population, func(i, j int) bool {
		return population[i].Score > population[j].Score
	})

	newCandidates := make([]*PromptCandidate, 0)

	// LLM-guided generation based on best performers
	best := population[0]
	llmVariations, err := po.generateLLMGuidedVariations(best, iteration)
	if err != nil {
		po.logger.WithError(err).Warn("Failed to generate LLM-guided variations")
	} else {
		newCandidates = append(newCandidates, llmVariations...)
	}

	// Crossover between top candidates
	if len(population) >= 2 {
		crossoverCandidates := po.performCrossover(population[0], population[1], iteration)
		newCandidates = append(newCandidates, crossoverCandidates...)
	}

	// Random mutations
	mutationCandidates := po.performMutations(best, iteration, 2)
	newCandidates = append(newCandidates, mutationCandidates...)

	return newCandidates, nil
}

// generateLLMGuidedVariations uses LLM to generate improved prompt variations
func (po *PromptOptimizer) generateLLMGuidedVariations(best *PromptCandidate, iteration int) ([]*PromptCandidate, error) {
	optimizationPrompt := fmt.Sprintf(`
You are an expert prompt engineer. Analyze the following prompt and create 3 improved variations.

CURRENT PROMPT:
%s

CURRENT PERFORMANCE:
- Overall Score: %.3f
- Detailed Scores: %v

OPTIMIZATION GOALS:
%s

Please create 3 improved variations of this prompt that would score higher on the evaluation metrics. Focus on:
1. Clarity and specificity
2. Better instructions
3. Improved context setting

Return the variations as:
VARIATION 1:
[prompt text]

VARIATION 2:
[prompt text]

VARIATION 3:
[prompt text]
`, best.Template, best.Score, best.Scores, po.formatOptimizationGoals())

	response, err := po.model.Generate(context.Background(), optimizationPrompt)
	if err != nil {
		return nil, err
	}

	variations := po.parseVariationsFromResponse(response)
	candidates := make([]*PromptCandidate, 0, len(variations))

	for i, variation := range variations {
		candidates = append(candidates, &PromptCandidate{
			Template:   variation,
			Variables:  make(map[string]string),
			Generation: iteration,
			Parent:     "llm_guided",
			Mutations:  []string{"llm_optimization"},
			Metadata: map[string]interface{}{
				"type":          "llm_guided",
				"variation_idx": i,
				"parent_score":  best.Score,
			},
		})
	}

	return candidates, nil
}

func (po *PromptOptimizer) formatOptimizationGoals() string {
	goals := make([]string, len(po.optimizationGoals))
	for i, goal := range po.optimizationGoals {
		goals[i] = fmt.Sprintf("- %s: target %.2f (weight %.2f)", goal.Evaluator, goal.TargetScore, goal.Weight)
	}
	return strings.Join(goals, "\n")
}

func (po *PromptOptimizer) parseVariationsFromResponse(response string) []string {
	variations := make([]string, 0)
	lines := strings.Split(response, "\n")

	var currentVariation strings.Builder
	inVariation := false

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "VARIATION ") {
			if inVariation && currentVariation.Len() > 0 {
				variations = append(variations, strings.TrimSpace(currentVariation.String()))
				currentVariation.Reset()
			}
			inVariation = true
			continue
		}

		if inVariation {
			currentVariation.WriteString(line)
			currentVariation.WriteString("\n")
		}
	}

	// Add the last variation
	if inVariation && currentVariation.Len() > 0 {
		variations = append(variations, strings.TrimSpace(currentVariation.String()))
	}

	return variations
}

// performCrossover creates new candidates by combining aspects of two parent candidates
func (po *PromptOptimizer) performCrossover(parent1, parent2 *PromptCandidate, iteration int) []*PromptCandidate {
	// Simple crossover: combine different parts of the prompts
	crossovers := make([]*PromptCandidate, 0, 2)

	// Split prompts into sentences and combine
	sentences1 := strings.Split(parent1.Template, ".")
	sentences2 := strings.Split(parent2.Template, ".")

	if len(sentences1) > 1 && len(sentences2) > 1 {
		// First half from parent1, second half from parent2
		midpoint1 := len(sentences1) / 2
		crossover1 := strings.Join(sentences1[:midpoint1], ".") + "." + strings.Join(sentences2[midpoint1:], ".")

		// First half from parent2, second half from parent1
		midpoint2 := len(sentences2) / 2
		crossover2 := strings.Join(sentences2[:midpoint2], ".") + "." + strings.Join(sentences1[midpoint2:], ".")

		crossovers = append(crossovers,
			&PromptCandidate{
				Template:   strings.TrimSpace(crossover1),
				Variables:  make(map[string]string),
				Generation: iteration,
				Parent:     "crossover",
				Mutations:  []string{"crossover_1_2"},
				Metadata: map[string]interface{}{
					"type":    "crossover",
					"parents": []string{parent1.Template[:30], parent2.Template[:30]},
				},
			},
			&PromptCandidate{
				Template:   strings.TrimSpace(crossover2),
				Variables:  make(map[string]string),
				Generation: iteration,
				Parent:     "crossover",
				Mutations:  []string{"crossover_2_1"},
				Metadata: map[string]interface{}{
					"type":    "crossover",
					"parents": []string{parent2.Template[:30], parent1.Template[:30]},
				},
			},
		)
	}

	return crossovers
}

// performMutations creates mutated versions of a candidate
func (po *PromptOptimizer) performMutations(candidate *PromptCandidate, iteration, count int) []*PromptCandidate {
	mutations := make([]*PromptCandidate, 0, count)

	mutationStrategies := []func(string) (string, string){
		po.addRandomInstruction,
		po.adjustRandomPhrasing,
		po.addRandomConstraint,
	}

	for i := 0; i < count && i < len(mutationStrategies); i++ {
		mutated, mutationType := mutationStrategies[i](candidate.Template)
		if mutated != candidate.Template {
			mutations = append(mutations, &PromptCandidate{
				Template:   mutated,
				Variables:  make(map[string]string),
				Generation: iteration,
				Parent:     candidate.Template[:30],
				Mutations:  []string{mutationType},
				Metadata: map[string]interface{}{
					"type":          "mutation",
					"mutation_type": mutationType,
					"parent_score":  candidate.Score,
				},
			})
		}
	}

	return mutations
}

func (po *PromptOptimizer) addRandomInstruction(prompt string) (string, string) {
	instructions := []string{
		"Be concise and direct.",
		"Provide detailed explanations.",
		"Consider multiple perspectives.",
		"Use examples to illustrate points.",
		"Think step by step.",
	}

	idx := int(time.Now().UnixNano()) % len(instructions)
	return prompt + " " + instructions[idx], "add_instruction"
}

func (po *PromptOptimizer) adjustRandomPhrasing(prompt string) (string, string) {
	replacements := map[string]string{
		"Please":  "Kindly",
		"tell me": "explain",
		"give me": "provide",
		"show me": "demonstrate",
	}

	for old, new := range replacements {
		if strings.Contains(prompt, old) {
			return strings.ReplaceAll(prompt, old, new), "adjust_phrasing"
		}
	}

	return prompt, "no_change"
}

func (po *PromptOptimizer) addRandomConstraint(prompt string) (string, string) {
	constraints := []string{
		"Keep your response under 200 words.",
		"Use simple, clear language.",
		"Include relevant examples.",
		"Be accurate and factual.",
	}

	idx := int(time.Now().UnixNano()) % len(constraints)
	return prompt + " " + constraints[idx], "add_constraint"
}

// updatePopulation updates the population with new candidates
func (po *PromptOptimizer) updatePopulation(current, new []*PromptCandidate) []*PromptCandidate {
	// Combine populations
	combined := append(current, new...)

	// Sort by score
	sort.Slice(combined, func(i, j int) bool {
		return combined[i].Score > combined[j].Score
	})

	// Keep top candidates
	populationSize := 10
	if len(combined) < populationSize {
		return combined
	}

	return combined[:populationSize]
}

func (po *PromptOptimizer) getBestCandidate(population []*PromptCandidate) *PromptCandidate {
	if len(population) == 0 {
		return nil
	}

	best := population[0]
	for _, candidate := range population[1:] {
		if candidate.Score > best.Score {
			best = candidate
		}
	}

	return best
}

func (po *PromptOptimizer) countImprovements(population []*PromptCandidate) int {
	if len(population) == 0 {
		return 0
	}

	baseline := population[0].Score
	improvements := 0

	for _, candidate := range population {
		if candidate.Score > baseline+0.01 { // Small threshold for improvement
			improvements++
		}
	}

	return improvements
}
