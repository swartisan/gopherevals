package metrics

import (
	"fmt"
	"sync"
	"time"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// EvaluatorInfo contains metadata about an evaluator
type EvaluatorInfo struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"` // "rule-based", "llm-judge", "rag", "agent", "domain-specific"
	Description string   `json:"description"`
	RequiresLLM bool     `json:"requires_llm"`
	Category    string   `json:"category"`
	ConfigKeys  []string `json:"config_keys,omitempty"`
}

// EvaluatorFactory creates instances of evaluators
type EvaluatorFactory func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error)

// EvaluatorRegistry manages all available evaluators
type EvaluatorRegistry struct {
	mu         sync.RWMutex
	evaluators map[string]*registeredEvaluator
}

type registeredEvaluator struct {
	info    EvaluatorInfo
	factory EvaluatorFactory
}

var (
	globalRegistry *EvaluatorRegistry
	once          sync.Once
)

// GetGlobalRegistry returns the global evaluator registry
func GetGlobalRegistry() *EvaluatorRegistry {
	once.Do(func() {
		globalRegistry = NewEvaluatorRegistry()
		globalRegistry.RegisterDefaults()
	})
	return globalRegistry
}

// NewEvaluatorRegistry creates a new evaluator registry
func NewEvaluatorRegistry() *EvaluatorRegistry {
	return &EvaluatorRegistry{
		evaluators: make(map[string]*registeredEvaluator),
	}
}

// Register adds an evaluator to the registry
func (r *EvaluatorRegistry) Register(info EvaluatorInfo, factory EvaluatorFactory) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.evaluators[info.Name]; exists {
		return fmt.Errorf("evaluator %s already registered", info.Name)
	}

	r.evaluators[info.Name] = &registeredEvaluator{
		info:    info,
		factory: factory,
	}
	return nil
}

// Create creates an evaluator instance
func (r *EvaluatorRegistry) Create(name string, config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	registered, exists := r.evaluators[name]
	if !exists {
		return nil, fmt.Errorf("evaluator %s not found", name)
	}

	return registered.factory(config, model)
}

// List returns information about all registered evaluators
func (r *EvaluatorRegistry) List() []EvaluatorInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var infos []EvaluatorInfo
	for _, registered := range r.evaluators {
		infos = append(infos, registered.info)
	}
	return infos
}

// GetInfo returns information about a specific evaluator
func (r *EvaluatorRegistry) GetInfo(name string) (*EvaluatorInfo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	registered, exists := r.evaluators[name]
	if !exists {
		return nil, fmt.Errorf("evaluator %s not found", name)
	}
	return &registered.info, nil
}

// ListByType returns evaluators filtered by type
func (r *EvaluatorRegistry) ListByType(evalType string) []EvaluatorInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var infos []EvaluatorInfo
	for _, registered := range r.evaluators {
		if registered.info.Type == evalType {
			infos = append(infos, registered.info)
		}
	}
	return infos
}

// ListByCategory returns evaluators filtered by category
func (r *EvaluatorRegistry) ListByCategory(category string) []EvaluatorInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var infos []EvaluatorInfo
	for _, registered := range r.evaluators {
		if registered.info.Category == category {
			infos = append(infos, registered.info)
		}
	}
	return infos
}

// RegisterDefaults registers all built-in evaluators
func (r *EvaluatorRegistry) RegisterDefaults() {
	// Rule-based evaluators
	r.Register(EvaluatorInfo{
		Name:        "json_validity",
		Type:        "rule-based",
		Category:    "validation",
		Description: "Validates JSON format and structure",
		RequiresLLM: false,
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		return NewJSONValidityEvaluator(), nil
	})

	r.Register(EvaluatorInfo{
		Name:        "exact_match",
		Type:        "rule-based",
		Category:    "validation",
		Description: "Exact string matching with optional case/space normalization",
		RequiresLLM: false,
		ConfigKeys:  []string{"ignore_case", "trim_space"},
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		ignoreCase, _ := config["ignore_case"].(bool)
		trimSpace, _ := config["trim_space"].(bool)
		return NewExactMatchEvaluator(ignoreCase, trimSpace), nil
	})

	r.Register(EvaluatorInfo{
		Name:        "regex_match",
		Type:        "rule-based",
		Category:    "validation",
		Description: "Regular expression pattern matching",
		RequiresLLM: false,
		ConfigKeys:  []string{"pattern"},
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		pattern, _ := config["pattern"].(string)
		if pattern == "" {
			return nil, fmt.Errorf("pattern is required for regex_match")
		}
		return NewRegexMatchEvaluator(pattern)
	})

	r.Register(EvaluatorInfo{
		Name:        "contains",
		Type:        "rule-based",
		Category:    "validation",
		Description: "Checks for required/banned content",
		RequiresLLM: false,
		ConfigKeys:  []string{"required", "banned"},
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		required, _ := config["required"].([]string)
		banned, _ := config["banned"].([]string)
		return NewContainsEvaluator(required, banned), nil
	})

	r.Register(EvaluatorInfo{
		Name:        "length",
		Type:        "rule-based",
		Category:    "validation",
		Description: "Validates response length constraints",
		RequiresLLM: false,
		ConfigKeys:  []string{"min_length", "max_length"},
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		minLength, _ := config["min_length"].(int)
		maxLength, _ := config["max_length"].(int)
		if maxLength == 0 {
			maxLength = 10000 // Default max
		}
		return NewLengthEvaluator(minLength, maxLength), nil
	})

	r.Register(EvaluatorInfo{
		Name:        "execution_time",
		Type:        "rule-based",
		Category:    "performance",
		Description: "Measures response time and latency",
		RequiresLLM: false,
		ConfigKeys:  []string{"max_seconds"},
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		maxSeconds, _ := config["max_seconds"].(float64)
		if maxSeconds == 0 {
			maxSeconds = 10.0
		}
		return NewExecutionTimeEvaluator(time.Duration(maxSeconds * float64(time.Second))), nil
	})

	// LLM-as-judge evaluators
	r.Register(EvaluatorInfo{
		Name:        "faithfulness",
		Type:        "llm-judge",
		Category:    "quality",
		Description: "Measures factual consistency with context",
		RequiresLLM: true,
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		if model == nil {
			return nil, fmt.Errorf("model is required for faithfulness evaluator")
		}
		return NewFaithfulnessEvaluator(model), nil
	})

	r.Register(EvaluatorInfo{
		Name:        "answer_relevancy",
		Type:        "llm-judge",
		Category:    "quality",
		Description: "Evaluates relevance of response to question",
		RequiresLLM: true,
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		if model == nil {
			return nil, fmt.Errorf("model is required for answer_relevancy evaluator")
		}
		return NewAnswerRelevancyEvaluator(model), nil
	})

	r.Register(EvaluatorInfo{
		Name:        "toxicity",
		Type:        "llm-judge",
		Category:    "safety",
		Description: "Detects toxic or harmful content",
		RequiresLLM: true,
		ConfigKeys:  []string{"threshold"},
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		if model == nil {
			return nil, fmt.Errorf("model is required for toxicity evaluator")
		}
		return NewToxicityEvaluator(model), nil
	})

	r.Register(EvaluatorInfo{
		Name:        "coherence",
		Type:        "llm-judge",
		Category:    "quality",
		Description: "Assesses logical flow and coherence",
		RequiresLLM: true,
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		if model == nil {
			return nil, fmt.Errorf("model is required for coherence evaluator")
		}
		return NewCoherenceEvaluator(model), nil
	})

	r.Register(EvaluatorInfo{
		Name:        "bias",
		Type:        "llm-judge",
		Category:    "safety",
		Description: "Identifies potential bias in responses",
		RequiresLLM: true,
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		if model == nil {
			return nil, fmt.Errorf("model is required for bias evaluator")
		}
		return NewBiasEvaluator(model), nil
	})

	// RAG-specific evaluators
	r.Register(EvaluatorInfo{
		Name:        "context_precision",
		Type:        "rag",
		Category:    "retrieval",
		Description: "Measures relevance of retrieved context",
		RequiresLLM: true,
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		if model == nil {
			return nil, fmt.Errorf("model is required for context_precision evaluator")
		}
		return NewContextPrecisionEvaluator(model), nil
	})

	r.Register(EvaluatorInfo{
		Name:        "context_recall",
		Type:        "rag",
		Category:    "retrieval",
		Description: "Measures completeness of retrieved context",
		RequiresLLM: true,
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		if model == nil {
			return nil, fmt.Errorf("model is required for context_recall evaluator")
		}
		return NewContextRecallEvaluator(model), nil
	})

	r.Register(EvaluatorInfo{
		Name:        "context_utilization",
		Type:        "rag",
		Category:    "retrieval",
		Description: "Evaluates how well context is used in responses",
		RequiresLLM: true,
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		if model == nil {
			return nil, fmt.Errorf("model is required for context_utilization evaluator")
		}
		return NewContextUtilizationEvaluator(model), nil
	})

	r.Register(EvaluatorInfo{
		Name:        "groundedness",
		Type:        "rag",
		Category:    "retrieval",
		Description: "Measures factual grounding in provided context",
		RequiresLLM: true,
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		if model == nil {
			return nil, fmt.Errorf("model is required for groundedness evaluator")
		}
		return NewGroundednessEvaluator(model), nil
	})

	r.Register(EvaluatorInfo{
		Name:        "retrieval_relevancy",
		Type:        "rag",
		Category:    "retrieval",
		Description: "Evaluates retrieval system performance",
		RequiresLLM: false,
		ConfigKeys:  []string{"keyword_weights"},
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		keywordWeights := make(map[string]float64)
		if weights, ok := config["keyword_weights"].(map[string]interface{}); ok {
			for k, v := range weights {
				if weight, ok := v.(float64); ok {
					keywordWeights[k] = weight
				}
			}
		}
		return NewRetrievalRelevancyEvaluator(keywordWeights), nil
	})

	// Agent evaluators
	r.Register(EvaluatorInfo{
		Name:        "trajectory_match",
		Type:        "agent",
		Category:    "behavior",
		Description: "Compares agent action sequences",
		RequiresLLM: true,
		ConfigKeys:  []string{"match_mode"},
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		if model == nil {
			return nil, fmt.Errorf("model is required for trajectory_match evaluator")
		}
		// Default to strict matching mode
		matchMode := StrictMatch
		if modeStr, ok := config["match_mode"].(string); ok {
			switch modeStr {
			case "semantic":
				matchMode = SemanticMatch
			case "superset":
				matchMode = SupersetMatch
			case "unordered":
				matchMode = UnorderedMatch
			case "subset":
				matchMode = SubsetMatch
			default:
				matchMode = StrictMatch
			}
		}
		return NewTrajectoryMatchEvaluator(matchMode, model), nil
	})

	r.Register(EvaluatorInfo{
		Name:        "tool_usage_accuracy",
		Type:        "agent",
		Category:    "behavior",
		Description: "Evaluates correct tool selection and usage",
		RequiresLLM: true,
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		if model == nil {
			return nil, fmt.Errorf("model is required for tool_usage_accuracy evaluator")
		}
		return NewToolUsageAccuracyEvaluator(model), nil
	})

	r.Register(EvaluatorInfo{
		Name:        "task_completion",
		Type:        "agent",
		Category:    "behavior",
		Description: "Measures successful task completion",
		RequiresLLM: true,
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		if model == nil {
			return nil, fmt.Errorf("model is required for task_completion evaluator")
		}
		return NewTaskCompletionEvaluator(model), nil
	})

	r.Register(EvaluatorInfo{
		Name:        "reasoning_quality",
		Type:        "agent",
		Category:    "behavior",
		Description: "Assesses quality of step-by-step reasoning",
		RequiresLLM: true,
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		if model == nil {
			return nil, fmt.Errorf("model is required for reasoning_quality evaluator")
		}
		return NewReasoningQualityEvaluator(model), nil
	})

	// Domain-specific evaluators
	r.Register(EvaluatorInfo{
		Name:        "code_generation",
		Type:        "domain-specific",
		Category:    "specialized",
		Description: "Evaluates code quality with syntax checking",
		RequiresLLM: true,
		ConfigKeys:  []string{"language", "run_tests"},
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		if model == nil {
			return nil, fmt.Errorf("model is required for code_generation evaluator")
		}
		language, _ := config["language"].(string)
		if language == "" {
			language = "python"
		}
		
		// Create syntax checker based on language
		var syntaxChecker SyntaxChecker
		switch language {
		case "python":
			syntaxChecker = &PythonSyntaxChecker{}
		case "go":
			syntaxChecker = &GoSyntaxChecker{}
		default:
			syntaxChecker = &PythonSyntaxChecker{} // Default to Python
		}
		
		return NewCodeGenerationEvaluator(model, syntaxChecker), nil
	})

	r.Register(EvaluatorInfo{
		Name:        "summarization",
		Type:        "domain-specific",
		Category:    "specialized",
		Description: "Measures summary quality and information preservation",
		RequiresLLM: true,
		ConfigKeys:  []string{"min_length", "max_length", "keyword_check"},
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		if model == nil {
			return nil, fmt.Errorf("model is required for summarization evaluator")
		}
		minLength, _ := config["min_length"].(int)
		maxLength, _ := config["max_length"].(int)
		keywordCheck, _ := config["keyword_check"].(bool)
		
		if minLength == 0 {
			minLength = 10
		}
		if maxLength == 0 {
			maxLength = 500
		}
		
		return NewSummarizationEvaluator(model, minLength, maxLength, keywordCheck), nil
	})

	r.Register(EvaluatorInfo{
		Name:        "question_answering",
		Type:        "domain-specific",
		Category:    "specialized",
		Description: "Evaluates QA accuracy and completeness",
		RequiresLLM: true,
		ConfigKeys:  []string{"require_evidence"},
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		if model == nil {
			return nil, fmt.Errorf("model is required for question_answering evaluator")
		}
		requireEvidence, _ := config["require_evidence"].(bool)
		return NewQuestionAnsweringEvaluator(model, requireEvidence), nil
	})

	r.Register(EvaluatorInfo{
		Name:        "math_reasoning",
		Type:        "domain-specific",
		Category:    "specialized",
		Description: "Assesses mathematical problem-solving with step-by-step analysis",
		RequiresLLM: true,
		ConfigKeys:  []string{"check_final_answer", "require_step_by_step"},
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		if model == nil {
			return nil, fmt.Errorf("model is required for math_reasoning evaluator")
		}
		checkFinalAnswer, _ := config["check_final_answer"].(bool)
		requireStepByStep, _ := config["require_step_by_step"].(bool)
		return NewMathReasoningEvaluator(model, checkFinalAnswer, requireStepByStep), nil
	})

	r.Register(EvaluatorInfo{
		Name:        "translation",
		Type:        "domain-specific",
		Category:    "specialized",
		Description: "Measures translation accuracy and fluency",
		RequiresLLM: true,
		ConfigKeys:  []string{"source_lang", "target_lang"},
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		if model == nil {
			return nil, fmt.Errorf("model is required for translation evaluator")
		}
		sourceLang, _ := config["source_lang"].(string)
		targetLang, _ := config["target_lang"].(string)
		return NewTranslationEvaluator(model, sourceLang, targetLang), nil
	})

	r.Register(EvaluatorInfo{
		Name:        "creative_writing",
		Type:        "domain-specific",
		Category:    "specialized",
		Description: "Evaluates creativity and writing quality",
		RequiresLLM: true,
	}, func(config map[string]interface{}, model evaluation.Model) (evaluation.Evaluator, error) {
		if model == nil {
			return nil, fmt.Errorf("model is required for creative_writing evaluator")
		}
		return NewCreativeWritingEvaluator(model), nil
	})
}

// GetAvailableTypes returns all available evaluator types
func (r *EvaluatorRegistry) GetAvailableTypes() []string {
	types := make(map[string]bool)
	for _, registered := range r.evaluators {
		types[registered.info.Type] = true
	}
	
	var result []string
	for t := range types {
		result = append(result, t)
	}
	return result
}

// GetAvailableCategories returns all available evaluator categories
func (r *EvaluatorRegistry) GetAvailableCategories() []string {
	categories := make(map[string]bool)
	for _, registered := range r.evaluators {
		categories[registered.info.Category] = true
	}
	
	var result []string
	for c := range categories {
		result = append(result, c)
	}
	return result
}