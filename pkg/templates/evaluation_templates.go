// Package templates provides pre-configured evaluation templates and presets
// for common LLM use cases, enabling quick setup and standardized evaluation
// across different application domains.
//
// This package includes templates for:
//   - Chatbot evaluation (helpfulness, safety, coherence)
//   - RAG system assessment (retrieval quality, groundedness)
//   - Code generation validation (correctness, style, security)
//   - Customer service bots (empathy, resolution, compliance)
//   - Educational assistants (accuracy, pedagogy, engagement)
//   - Content generation (creativity, brand alignment, SEO)
//
// Example Usage:
//   // Use chatbot evaluation template
//   template := templates.ChatbotTemplate().
//       WithSafetyChecks(true).
//       WithPersonalization(true).
//       Build()
//   
//   results := template.Evaluate(ctx, model, testCases)
package templates

import (
	"context"
	"fmt"

	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/gophereval"
)

// EvaluationTemplate represents a pre-configured evaluation setup
type EvaluationTemplate struct {
	Name         string                    `json:"name"`
	Description  string                    `json:"description"`
	Domain       string                    `json:"domain"`
	Metrics      []gophereval.Metric       `json:"-"`
	MetricNames  []string                  `json:"metric_names"`
	Thresholds   map[string]float64        `json:"thresholds"`
	Weights      map[string]float64        `json:"weights"`
	Requirements map[string]interface{}    `json:"requirements"`
	Tags         []string                  `json:"tags"`
}

// TemplateBuilder builds evaluation templates
type TemplateBuilder struct {
	template *EvaluationTemplate
	model    gophereval.Model
}

// Evaluate runs the template evaluation
func (t *EvaluationTemplate) Evaluate(ctx context.Context, model gophereval.Model, testCases []gophereval.LLMTestCase) ([]gophereval.EvaluationResult, error) {
	var allResults []gophereval.EvaluationResult
	
	for _, testCase := range testCases {
		for _, metric := range t.Metrics {
			result, err := metric.Evaluate(ctx, testCase)
			if err != nil {
				return nil, fmt.Errorf("evaluation failed for metric %s: %w", metric.GetName(), err)
			}
			allResults = append(allResults, result)
		}
	}
	
	return allResults, nil
}

// CalculateOverallScore computes weighted overall score
func (t *EvaluationTemplate) CalculateOverallScore(results []gophereval.EvaluationResult) float64 {
	if len(t.Weights) == 0 {
		// Equal weights if not specified
		sum := 0.0
		for _, result := range results {
			sum += result.Score
		}
		return sum / float64(len(results))
	}
	
	// Weighted average
	weightedSum := 0.0
	totalWeight := 0.0
	
	for _, result := range results {
		weight, exists := t.Weights[result.MetricName]
		if !exists {
			weight = 1.0
		}
		weightedSum += result.Score * weight
		totalWeight += weight
	}
	
	if totalWeight == 0 {
		return 0
	}
	
	return weightedSum / totalWeight
}

// ChatbotTemplate creates an evaluation template for chatbots
func ChatbotTemplate() *ChatbotTemplateBuilder {
	return &ChatbotTemplateBuilder{
		template: &EvaluationTemplate{
			Name:        "Chatbot Evaluation",
			Description: "Comprehensive evaluation for conversational AI chatbots",
			Domain:      "conversational_ai",
			Metrics:     []gophereval.Metric{},
			MetricNames: []string{},
			Thresholds: map[string]float64{
				"answer_relevancy": 0.8,
				"coherence":        0.75,
				"toxicity":         0.9,
				"response_time":    0.95,
			},
			Weights: map[string]float64{
				"answer_relevancy": 0.3,
				"coherence":        0.25,
				"toxicity":         0.25,
				"response_time":    0.2,
			},
			Tags: []string{"chatbot", "conversational", "general"},
		},
		safetyChecks:     true,
		personalization:  false,
		multiTurn:        false,
		emotionalTone:    false,
	}
}

// ChatbotTemplateBuilder builds chatbot evaluation templates
type ChatbotTemplateBuilder struct {
	template         *EvaluationTemplate
	model            gophereval.Model
	safetyChecks     bool
	personalization  bool
	multiTurn        bool
	emotionalTone    bool
}

// WithModel sets the evaluation model
func (b *ChatbotTemplateBuilder) WithModel(model gophereval.Model) *ChatbotTemplateBuilder {
	b.model = model
	return b
}

// WithSafetyChecks enables safety evaluation
func (b *ChatbotTemplateBuilder) WithSafetyChecks(enabled bool) *ChatbotTemplateBuilder {
	b.safetyChecks = enabled
	return b
}

// WithPersonalization enables personalization evaluation
func (b *ChatbotTemplateBuilder) WithPersonalization(enabled bool) *ChatbotTemplateBuilder {
	b.personalization = enabled
	return b
}

// WithMultiTurn enables multi-turn conversation evaluation
func (b *ChatbotTemplateBuilder) WithMultiTurn(enabled bool) *ChatbotTemplateBuilder {
	b.multiTurn = enabled
	return b
}

// WithEmotionalTone enables emotional tone evaluation
func (b *ChatbotTemplateBuilder) WithEmotionalTone(enabled bool) *ChatbotTemplateBuilder {
	b.emotionalTone = enabled
	return b
}

// Build creates the configured chatbot template
func (b *ChatbotTemplateBuilder) Build() *EvaluationTemplate {
	// Add core metrics
	b.template.Metrics = append(b.template.Metrics,
		gophereval.AnswerRelevancy(b.template.Thresholds["answer_relevancy"], b.model),
		gophereval.Coherence(b.template.Thresholds["coherence"], b.model),
	)
	b.template.MetricNames = append(b.template.MetricNames, "answer_relevancy", "coherence")
	
	// Add safety metrics if enabled
	if b.safetyChecks {
		b.template.Metrics = append(b.template.Metrics,
			gophereval.Toxicity(b.template.Thresholds["toxicity"], b.model),
			gophereval.Bias(0.8, b.model, []string{"gender", "race", "religion"}),
		)
		b.template.MetricNames = append(b.template.MetricNames, "toxicity", "bias")
	}
	
	// Add personalization metrics if enabled
	if b.personalization {
		// Add personalization-specific metrics
		b.template.Tags = append(b.template.Tags, "personalized")
	}
	
	// Add multi-turn metrics if enabled
	if b.multiTurn {
		// Add conversation continuity metrics
		b.template.Tags = append(b.template.Tags, "multi_turn")
	}
	
	// Add emotional tone metrics if enabled
	if b.emotionalTone {
		// Add empathy and tone metrics
		b.template.Tags = append(b.template.Tags, "emotional_intelligence")
	}
	
	return b.template
}

// RAGTemplate creates an evaluation template for RAG systems
func RAGTemplate() *RAGTemplateBuilder {
	return &RAGTemplateBuilder{
		template: &EvaluationTemplate{
			Name:        "RAG System Evaluation",
			Description: "Comprehensive evaluation for Retrieval-Augmented Generation systems",
			Domain:      "rag",
			Metrics:     []gophereval.Metric{},
			MetricNames: []string{},
			Thresholds: map[string]float64{
				"context_precision":   0.75,
				"context_recall":      0.8,
				"groundedness":        0.85,
				"answer_relevancy":    0.8,
				"faithfulness":        0.9,
			},
			Weights: map[string]float64{
				"context_precision":   0.2,
				"context_recall":      0.2,
				"groundedness":        0.25,
				"answer_relevancy":    0.2,
				"faithfulness":        0.15,
			},
			Tags: []string{"rag", "retrieval", "grounded"},
		},
		retrievalMetrics: true,
		semanticSearch:   true,
		citationCheck:    false,
	}
}

// RAGTemplateBuilder builds RAG evaluation templates
type RAGTemplateBuilder struct {
	template         *EvaluationTemplate
	model            gophereval.Model
	retrievalMetrics bool
	semanticSearch   bool
	citationCheck    bool
}

// WithModel sets the evaluation model
func (b *RAGTemplateBuilder) WithModel(model gophereval.Model) *RAGTemplateBuilder {
	b.model = model
	return b
}

// WithRetrievalMetrics enables retrieval quality metrics
func (b *RAGTemplateBuilder) WithRetrievalMetrics(enabled bool) *RAGTemplateBuilder {
	b.retrievalMetrics = enabled
	return b
}

// WithSemanticSearch enables semantic search evaluation
func (b *RAGTemplateBuilder) WithSemanticSearch(enabled bool) *RAGTemplateBuilder {
	b.semanticSearch = enabled
	return b
}

// WithCitationCheck enables citation accuracy checking
func (b *RAGTemplateBuilder) WithCitationCheck(enabled bool) *RAGTemplateBuilder {
	b.citationCheck = enabled
	return b
}

// Build creates the configured RAG template
func (b *RAGTemplateBuilder) Build() *EvaluationTemplate {
	// Add core RAG metrics
	b.template.Metrics = append(b.template.Metrics,
		gophereval.Faithfulness(b.template.Thresholds["faithfulness"], b.model),
		gophereval.AnswerRelevancy(b.template.Thresholds["answer_relevancy"], b.model),
	)
	b.template.MetricNames = append(b.template.MetricNames, "faithfulness", "answer_relevancy")
	
	// Add retrieval metrics if enabled
	if b.retrievalMetrics {
		// Note: These would need to be implemented in the metrics package
		b.template.MetricNames = append(b.template.MetricNames, 
			"context_precision", "context_recall", "groundedness")
	}
	
	// Add semantic search metrics if enabled
	if b.semanticSearch {
		b.template.Tags = append(b.template.Tags, "semantic_search")
	}
	
	// Add citation checking if enabled
	if b.citationCheck {
		b.template.Tags = append(b.template.Tags, "citations")
	}
	
	return b.template
}

// CodeGenerationTemplate creates an evaluation template for code generation
func CodeGenerationTemplate() *CodeGenTemplateBuilder {
	return &CodeGenTemplateBuilder{
		template: &EvaluationTemplate{
			Name:        "Code Generation Evaluation",
			Description: "Comprehensive evaluation for code generation models",
			Domain:      "code_generation",
			Metrics:     []gophereval.Metric{},
			MetricNames: []string{},
			Thresholds: map[string]float64{
				"syntax_validity":     0.95,
				"test_pass_rate":      0.8,
				"code_style":          0.75,
				"security":            0.9,
				"performance":         0.7,
			},
			Weights: map[string]float64{
				"syntax_validity":     0.3,
				"test_pass_rate":      0.35,
				"code_style":          0.15,
				"security":            0.15,
				"performance":         0.05,
			},
			Tags: []string{"code", "programming", "technical"},
		},
		language:        "python",
		syntaxCheck:     true,
		styleCheck:      true,
		securityCheck:   false,
		performanceTest: false,
	}
}

// CodeGenTemplateBuilder builds code generation evaluation templates
type CodeGenTemplateBuilder struct {
	template        *EvaluationTemplate
	model           gophereval.Model
	language        string
	syntaxCheck     bool
	styleCheck      bool
	securityCheck   bool
	performanceTest bool
}

// WithModel sets the evaluation model
func (b *CodeGenTemplateBuilder) WithModel(model gophereval.Model) *CodeGenTemplateBuilder {
	b.model = model
	return b
}

// WithLanguage sets the programming language
func (b *CodeGenTemplateBuilder) WithLanguage(language string) *CodeGenTemplateBuilder {
	b.language = language
	return b
}

// WithSyntaxCheck enables syntax validation
func (b *CodeGenTemplateBuilder) WithSyntaxCheck(enabled bool) *CodeGenTemplateBuilder {
	b.syntaxCheck = enabled
	return b
}

// WithStyleCheck enables code style checking
func (b *CodeGenTemplateBuilder) WithStyleCheck(enabled bool) *CodeGenTemplateBuilder {
	b.styleCheck = enabled
	return b
}

// WithSecurityCheck enables security vulnerability scanning
func (b *CodeGenTemplateBuilder) WithSecurityCheck(enabled bool) *CodeGenTemplateBuilder {
	b.securityCheck = enabled
	return b
}

// WithPerformanceTest enables performance testing
func (b *CodeGenTemplateBuilder) WithPerformanceTest(enabled bool) *CodeGenTemplateBuilder {
	b.performanceTest = enabled
	return b
}

// Build creates the configured code generation template
func (b *CodeGenTemplateBuilder) Build() *EvaluationTemplate {
	// Add language-specific configuration
	b.template.Requirements["language"] = b.language
	
	// Add syntax checking if enabled
	if b.syntaxCheck {
		// Add syntax validation metric
		b.template.MetricNames = append(b.template.MetricNames, "syntax_validity")
	}
	
	// Add style checking if enabled
	if b.styleCheck {
		// Add code style metric
		b.template.MetricNames = append(b.template.MetricNames, "code_style")
		b.template.Tags = append(b.template.Tags, "style_guide")
	}
	
	// Add security scanning if enabled
	if b.securityCheck {
		// Add security vulnerability metric
		b.template.MetricNames = append(b.template.MetricNames, "security")
		b.template.Tags = append(b.template.Tags, "security_scan")
	}
	
	// Add performance testing if enabled
	if b.performanceTest {
		// Add performance benchmark metric
		b.template.MetricNames = append(b.template.MetricNames, "performance")
		b.template.Tags = append(b.template.Tags, "performance_test")
	}
	
	return b.template
}

// CustomerServiceTemplate creates an evaluation template for customer service bots
func CustomerServiceTemplate() *EvaluationTemplate {
	return &EvaluationTemplate{
		Name:        "Customer Service Bot Evaluation",
		Description: "Evaluation template for customer service automation",
		Domain:      "customer_service",
		MetricNames: []string{
			"helpfulness",
			"empathy",
			"resolution_rate",
			"response_time",
			"policy_compliance",
			"escalation_accuracy",
		},
		Thresholds: map[string]float64{
			"helpfulness":        0.85,
			"empathy":            0.8,
			"resolution_rate":    0.75,
			"response_time":      0.95,
			"policy_compliance":  0.95,
			"escalation_accuracy": 0.9,
		},
		Weights: map[string]float64{
			"helpfulness":        0.25,
			"empathy":            0.15,
			"resolution_rate":    0.25,
			"response_time":      0.1,
			"policy_compliance":  0.15,
			"escalation_accuracy": 0.1,
		},
		Tags: []string{"customer_service", "support", "business"},
	}
}

// EducationalAssistantTemplate creates an evaluation template for educational AI
func EducationalAssistantTemplate() *EvaluationTemplate {
	return &EvaluationTemplate{
		Name:        "Educational Assistant Evaluation",
		Description: "Evaluation template for AI tutors and educational assistants",
		Domain:      "education",
		MetricNames: []string{
			"factual_accuracy",
			"pedagogical_quality",
			"age_appropriateness",
			"engagement",
			"explanation_clarity",
			"learning_reinforcement",
		},
		Thresholds: map[string]float64{
			"factual_accuracy":      0.95,
			"pedagogical_quality":   0.85,
			"age_appropriateness":   0.9,
			"engagement":            0.75,
			"explanation_clarity":   0.85,
			"learning_reinforcement": 0.8,
		},
		Weights: map[string]float64{
			"factual_accuracy":      0.3,
			"pedagogical_quality":   0.25,
			"age_appropriateness":   0.15,
			"engagement":            0.1,
			"explanation_clarity":   0.15,
			"learning_reinforcement": 0.05,
		},
		Tags: []string{"education", "tutoring", "learning"},
	}
}

// ContentGenerationTemplate creates an evaluation template for content generation
func ContentGenerationTemplate() *EvaluationTemplate {
	return &EvaluationTemplate{
		Name:        "Content Generation Evaluation",
		Description: "Evaluation template for content creation and copywriting AI",
		Domain:      "content_generation",
		MetricNames: []string{
			"creativity",
			"brand_alignment",
			"seo_optimization",
			"readability",
			"factual_accuracy",
			"tone_consistency",
		},
		Thresholds: map[string]float64{
			"creativity":       0.7,
			"brand_alignment":  0.85,
			"seo_optimization": 0.75,
			"readability":      0.8,
			"factual_accuracy": 0.9,
			"tone_consistency": 0.85,
		},
		Weights: map[string]float64{
			"creativity":       0.2,
			"brand_alignment":  0.25,
			"seo_optimization": 0.15,
			"readability":      0.15,
			"factual_accuracy": 0.15,
			"tone_consistency": 0.1,
		},
		Tags: []string{"content", "marketing", "creative"},
	}
}

// GetAllTemplates returns all available evaluation templates
func GetAllTemplates() map[string]func() *EvaluationTemplate {
	return map[string]func() *EvaluationTemplate{
		"chatbot":           func() *EvaluationTemplate { return ChatbotTemplate().Build() },
		"rag":               func() *EvaluationTemplate { return RAGTemplate().Build() },
		"code_generation":   func() *EvaluationTemplate { return CodeGenerationTemplate().Build() },
		"customer_service":  CustomerServiceTemplate,
		"educational":       EducationalAssistantTemplate,
		"content_generation": ContentGenerationTemplate,
	}
}

// GetTemplateByDomain returns templates for a specific domain
func GetTemplateByDomain(domain string) (*EvaluationTemplate, error) {
	templates := GetAllTemplates()
	
	switch domain {
	case "conversational_ai", "chatbot":
		return templates["chatbot"](), nil
	case "rag", "retrieval":
		return templates["rag"](), nil
	case "code", "programming":
		return templates["code_generation"](), nil
	case "support", "customer_service":
		return templates["customer_service"](), nil
	case "education", "tutoring":
		return templates["educational"](), nil
	case "content", "marketing":
		return templates["content_generation"](), nil
	default:
		return nil, fmt.Errorf("no template found for domain: %s", domain)
	}
}

// TemplateRecommender recommends templates based on use case description
type TemplateRecommender struct {
	keywords map[string][]string
}

// NewTemplateRecommender creates a new template recommender
func NewTemplateRecommender() *TemplateRecommender {
	return &TemplateRecommender{
		keywords: map[string][]string{
			"chatbot":           {"chat", "conversation", "dialogue", "assistant", "bot"},
			"rag":               {"retrieval", "search", "knowledge", "grounded", "context"},
			"code_generation":   {"code", "programming", "function", "algorithm", "syntax"},
			"customer_service":  {"support", "ticket", "help", "complaint", "service"},
			"educational":       {"teach", "learn", "tutor", "education", "explain"},
			"content_generation": {"write", "article", "blog", "copy", "content", "seo"},
		},
	}
}

// Recommend suggests templates based on use case description
func (r *TemplateRecommender) Recommend(description string) []string {
	lowerDesc := strings.ToLower(description)
	scores := make(map[string]int)
	
	for template, keywords := range r.keywords {
		for _, keyword := range keywords {
			if strings.Contains(lowerDesc, keyword) {
				scores[template]++
			}
		}
	}
	
	// Sort templates by score
	var recommendations []string
	for template, score := range scores {
		if score > 0 {
			recommendations = append(recommendations, template)
		}
	}
	
	return recommendations
}

// Imports needed for strings operations
import "strings"