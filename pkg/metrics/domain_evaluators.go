// Package evaluators provides domain-specific evaluation metrics for the GopherEvals
// framework. These evaluators are specialized for specific domains and tasks
// such as code generation, summarization, question answering, and creative writing.
//
// Domain evaluators include:
//   - CodeGenerationEvaluator: Evaluates generated code quality and correctness
//   - SummarizationEvaluator: Measures summary quality and information preservation
//   - QuestionAnsweringEvaluator: Evaluates QA accuracy and completeness
//   - CreativeWritingEvaluator: Assesses creativity and writing quality
//   - TranslationEvaluator: Measures translation accuracy and fluency
//   - MathReasoningEvaluator: Evaluates mathematical problem-solving
//
// These evaluators combine rule-based metrics with LLM-as-judge approaches
// for comprehensive domain-specific assessment.
package metrics

import (
	"context"
	"fmt"
	"go/parser"
	"go/token"
	"regexp"
	"strconv"
	"strings"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// CodeGenerationEvaluator evaluates generated code quality and correctness
type CodeGenerationEvaluator struct {
	*LLMJudgeEvaluator
	syntaxChecker SyntaxChecker
}

// SyntaxChecker interface for language-specific syntax validation
type SyntaxChecker interface {
	CheckSyntax(code string) (bool, []string)
	GetLanguage() string
}

// GoSyntaxChecker implements syntax checking for Go code
type GoSyntaxChecker struct{}

func (g *GoSyntaxChecker) CheckSyntax(code string) (bool, []string) {
	fset := token.NewFileSet()
	_, err := parser.ParseFile(fset, "temp.go", code, parser.ParseComments)
	if err != nil {
		return false, []string{err.Error()}
	}
	return true, nil
}

func (g *GoSyntaxChecker) GetLanguage() string {
	return "go"
}

// PythonSyntaxChecker implements basic syntax checking for Python code
type PythonSyntaxChecker struct{}

func (p *PythonSyntaxChecker) CheckSyntax(code string) (bool, []string) {
	// Basic Python syntax checks
	errors := []string{}

	// Check for basic indentation issues
	lines := strings.Split(code, "\n")
	inFunction := false

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		// Check for function definitions
		if strings.HasPrefix(trimmed, "def ") && strings.Contains(trimmed, ":") {
			inFunction = true
			continue
		}

		// Check for basic indentation after function definition
		if inFunction && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") && trimmed != "" {
			if !strings.HasPrefix(trimmed, "def ") && !strings.HasPrefix(trimmed, "class ") {
				errors = append(errors, fmt.Sprintf("Line %d: Expected indentation after function definition", i+1))
			}
			inFunction = false
		}

		// Check for unmatched parentheses (basic check)
		openParen := strings.Count(line, "(")
		closeParen := strings.Count(line, ")")
		if openParen != closeParen && !strings.HasSuffix(strings.TrimSpace(line), "\\") {
			// This is a very basic check - real Python parsing would be more complex
			// Note: Proper implementation would track parentheses across continuation lines
			errors = append(errors, fmt.Sprintf("Line %d: Unmatched parentheses", i+1))
		}
	}

	return len(errors) == 0, errors
}

func (p *PythonSyntaxChecker) GetLanguage() string {
	return "python"
}

// NewCodeGenerationEvaluator creates a new code generation evaluator
func NewCodeGenerationEvaluator(judgeModel evaluation.Model, syntaxChecker SyntaxChecker) *CodeGenerationEvaluator {
	language := "code"
	if syntaxChecker != nil {
		language = syntaxChecker.GetLanguage()
	}

	rubric := fmt.Sprintf(`You are evaluating the quality of generated %s code.

Code Generation Quality measures:
- Correctness: Does the code solve the given problem?
- Readability: Is the code well-structured and easy to understand?
- Efficiency: Is the solution reasonably efficient?
- Best Practices: Does it follow language conventions and best practices?
- Completeness: Are all requirements addressed?

Evaluate based on:
- Functional correctness for the given requirements
- Code structure and organization
- Variable naming and documentation
- Error handling and edge cases
- Performance considerations

Score on a scale of 1-5:
- 1: Incorrect or non-functional code
- 2: Partially working code with significant issues
- 3: Working code with some quality issues
- 4: Good quality code with minor improvements needed
- 5: Excellent, production-ready code`, language)

	return &CodeGenerationEvaluator{
		LLMJudgeEvaluator: NewLLMJudgeEvaluator("CodeGeneration", judgeModel, rubric, [2]int{1, 5}),
		syntaxChecker:     syntaxChecker,
	}
}

// Evaluate assesses generated code quality
func (e *CodeGenerationEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	// First check syntax if syntax checker is available
	syntaxValid := true
	syntaxErrors := []string{}

	if e.syntaxChecker != nil {
		syntaxValid, syntaxErrors = e.syntaxChecker.CheckSyntax(output)
	}

	// Run LLM-based evaluation
	result, err := e.LLMJudgeEvaluator.Evaluate(ctx, input, output, expected, contextData)
	if err != nil {
		return result, err
	}

	// Adjust score based on syntax validity
	if !syntaxValid {
		result.Score = result.Score * 0.3 // Heavily penalize syntax errors
		result.Passed = false
		result.Explanation = fmt.Sprintf("Syntax errors detected: %v. %s", syntaxErrors, result.Explanation)
	}

	// Add syntax information to metadata
	result.Metadata["syntax_valid"] = syntaxValid
	result.Metadata["syntax_errors"] = syntaxErrors
	result.Metadata["language"] = e.syntaxChecker.GetLanguage()

	return result, nil
}

// SummarizationEvaluator measures summary quality and information preservation
type SummarizationEvaluator struct {
	*LLMJudgeEvaluator
	maxLength    int
	minLength    int
	keywordCheck bool
}

// NewSummarizationEvaluator creates a new summarization evaluator
func NewSummarizationEvaluator(judgeModel evaluation.Model, minLength, maxLength int, keywordCheck bool) *SummarizationEvaluator {
	rubric := `You are evaluating the quality of a text summarization.

Summarization Quality measures:
- Information Preservation: Key information from source is retained
- Conciseness: Summary is appropriately concise without unnecessary details
- Coherence: Summary flows logically and is well-structured
- Factual Accuracy: All information is accurate to the source
- Completeness: All important aspects are covered

Evaluate based on:
- Coverage of main points from the source text
- Appropriate level of detail and abstraction
- Logical flow and readability
- Absence of hallucinated information
- Appropriate length for the content

Score on a scale of 1-5:
- 1: Poor summary (missing key info, inaccurate, or incoherent)
- 2: Weak summary (some key info missing or poorly structured)
- 3: Adequate summary (covers basics but may miss some details)
- 4: Good summary (comprehensive and well-structured)
- 5: Excellent summary (perfectly captures essence concisely)`

	return &SummarizationEvaluator{
		LLMJudgeEvaluator: NewLLMJudgeEvaluator("Summarization", judgeModel, rubric, [2]int{1, 5}),
		minLength:         minLength,
		maxLength:         maxLength,
		keywordCheck:      keywordCheck,
	}
}

// Evaluate assesses summary quality
func (e *SummarizationEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	// Check length constraints
	outputLen := len(strings.Fields(output))
	lengthPenalty := 0.0

	if e.minLength > 0 && outputLen < e.minLength {
		lengthPenalty += 0.2 * (1.0 - float64(outputLen)/float64(e.minLength))
	}

	if e.maxLength > 0 && outputLen > e.maxLength {
		lengthPenalty += 0.2 * (float64(outputLen-e.maxLength) / float64(e.maxLength))
	}

	// Run LLM-based evaluation
	result, err := e.LLMJudgeEvaluator.Evaluate(ctx, input, output, expected, contextData)
	if err != nil {
		return result, err
	}

	// Apply length penalty
	if lengthPenalty > 0 {
		result.Score = result.Score * (1.0 - lengthPenalty)
		result.Explanation = fmt.Sprintf("Length penalty applied (%.1f%%). %s", lengthPenalty*100, result.Explanation)
	}

	// Add length information to metadata
	result.Metadata["output_word_count"] = outputLen
	result.Metadata["min_length"] = e.minLength
	result.Metadata["max_length"] = e.maxLength
	result.Metadata["length_penalty"] = lengthPenalty

	return result, nil
}

// QuestionAnsweringEvaluator evaluates QA accuracy and completeness
type QuestionAnsweringEvaluator struct {
	*LLMJudgeEvaluator
	requireEvidence bool
}

// NewQuestionAnsweringEvaluator creates a new question answering evaluator
func NewQuestionAnsweringEvaluator(judgeModel evaluation.Model, requireEvidence bool) *QuestionAnsweringEvaluator {
	evidenceText := ""
	if requireEvidence {
		evidenceText = "- Evidence: Answer is supported by evidence or reasoning"
	}

	rubric := fmt.Sprintf(`You are evaluating the quality of a question answering response.

Question Answering Quality measures:
- Accuracy: Answer is factually correct
- Completeness: All parts of the question are addressed
- Relevance: Answer directly addresses the question asked
- Clarity: Answer is clear and well-structured
%s

Evaluate based on:
- Factual correctness of the information provided
- Complete coverage of all aspects of the question
- Direct relevance to what was asked
- Clear and understandable explanation
- Appropriate level of detail

Score on a scale of 1-5:
- 1: Incorrect or completely irrelevant answer
- 2: Partially correct but missing key information
- 3: Generally correct but may lack completeness or clarity
- 4: Good answer that addresses most aspects well
- 5: Excellent, comprehensive and accurate answer`, evidenceText)

	return &QuestionAnsweringEvaluator{
		LLMJudgeEvaluator: NewLLMJudgeEvaluator("QuestionAnswering", judgeModel, rubric, [2]int{1, 5}),
		requireEvidence:   requireEvidence,
	}
}

// MathReasoningEvaluator evaluates mathematical problem-solving
type MathReasoningEvaluator struct {
	BaseEvaluator
	judgeModel        evaluation.Model
	checkFinalAnswer  bool
	requireStepByStep bool
}

// NewMathReasoningEvaluator creates a new math reasoning evaluator
func NewMathReasoningEvaluator(judgeModel evaluation.Model, checkFinalAnswer, requireStepByStep bool) *MathReasoningEvaluator {
	return &MathReasoningEvaluator{
		BaseEvaluator: BaseEvaluator{
			name:      "MathReasoning",
			threshold: 0.7,
		},
		judgeModel:        judgeModel,
		checkFinalAnswer:  checkFinalAnswer,
		requireStepByStep: requireStepByStep,
	}
}

// Evaluate assesses mathematical reasoning and problem-solving
func (e *MathReasoningEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	score := 0.0
	explanation := ""
	metadata := map[string]interface{}{
		"final_answer_check":    e.checkFinalAnswer,
		"step_by_step_required": e.requireStepByStep,
	}

	// Extract numerical answer if checking final answer
	var finalAnswerScore float64
	if e.checkFinalAnswer && expected != "" {
		actualAnswer := e.extractNumericalAnswer(output)
		expectedAnswer := e.extractNumericalAnswer(expected)

		if actualAnswer != nil && expectedAnswer != nil {
			if *actualAnswer == *expectedAnswer {
				finalAnswerScore = 1.0
			} else {
				finalAnswerScore = 0.0
			}
			metadata["extracted_actual"] = *actualAnswer
			metadata["extracted_expected"] = *expectedAnswer
		}
	}

	// Check for step-by-step reasoning
	var reasoningScore float64
	if e.requireStepByStep {
		reasoningScore = e.evaluateStepByStepReasoning(output)
		metadata["reasoning_score"] = reasoningScore
	}

	// Use LLM judge for overall mathematical reasoning quality
	if e.judgeModel != nil {
		rubric := `You are evaluating mathematical reasoning and problem-solving quality.

Mathematical Reasoning measures:
- Problem Understanding: Correct interpretation of the problem
- Method Selection: Appropriate mathematical approach
- Calculation Accuracy: Correct mathematical operations
- Logical Flow: Clear step-by-step reasoning
- Final Answer: Correct final result

Evaluate the mathematical reasoning shown in the response.

Score on a scale of 1-5:
- 1: Incorrect approach, major mathematical errors
- 2: Some correct elements but significant errors
- 3: Generally correct approach with minor errors
- 4: Good mathematical reasoning with minimal issues
- 5: Excellent, rigorous mathematical reasoning`

		judgeEval := NewLLMJudgeEvaluator("MathReasoningJudge", e.judgeModel, rubric, [2]int{1, 5})
		result, err := judgeEval.Evaluate(ctx, input, output, expected, contextData)
		if err == nil {
			score = result.Score
			explanation = result.Explanation
		}
	}

	// Combine scores if multiple components are evaluated
	if e.checkFinalAnswer && e.requireStepByStep {
		score = (score + finalAnswerScore + reasoningScore) / 3.0
		explanation = fmt.Sprintf("Combined score: LLM judge (%.2f), Final answer (%.2f), Reasoning (%.2f). %s",
			score, finalAnswerScore, reasoningScore, explanation)
	} else if e.checkFinalAnswer {
		score = (score + finalAnswerScore) / 2.0
		explanation = fmt.Sprintf("Combined score: LLM judge (%.2f), Final answer (%.2f). %s",
			score, finalAnswerScore, explanation)
	} else if e.requireStepByStep {
		score = (score + reasoningScore) / 2.0
		explanation = fmt.Sprintf("Combined score: LLM judge (%.2f), Reasoning (%.2f). %s",
			score, reasoningScore, explanation)
	}

	return evaluation.EvaluationResult{
		Score:       score,
		Passed:      score >= e.threshold,
		Explanation: explanation,
		Metadata:    metadata,
	}, nil
}

func (e *MathReasoningEvaluator) extractNumericalAnswer(text string) *float64 {
	// Look for common patterns of final answers
	patterns := []string{
		`(?i)(?:final answer|answer|result):\s*([-+]?[0-9]*\.?[0-9]+)`,
		`(?i)(?:=|equals?)\s*([-+]?[0-9]*\.?[0-9]+)\s*$`,
		`([-+]?[0-9]*\.?[0-9]+)\s*$`, // Number at end of text
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(text)
		if len(matches) > 1 {
			if val, err := strconv.ParseFloat(matches[1], 64); err == nil {
				return &val
			}
		}
	}

	return nil
}

func (e *MathReasoningEvaluator) evaluateStepByStepReasoning(output string) float64 {
	score := 0.0

	outputLower := strings.ToLower(output)

	// Look for step indicators
	stepCount := 0
	for _, indicator := range []string{"step", "first", "then", "next"} {
		stepCount += strings.Count(outputLower, indicator)
	}

	if stepCount >= 2 {
		score += 0.4 // Points for step-by-step structure
	}

	// Look for mathematical operations
	mathOps := 0
	for _, op := range []string{"=", "+", "-", "*", "/"} {
		mathOps += strings.Count(output, op)
	}

	if mathOps >= 2 {
		score += 0.3 // Points for showing work
	}

	// Look for logical connectors
	logicCount := 0
	for _, connector := range []string{"therefore", "because", "since", "so"} {
		logicCount += strings.Count(outputLower, connector)
	}

	if logicCount >= 1 {
		score += 0.3 // Points for logical reasoning
	}

	return score
}

// CreativeWritingEvaluator assesses creativity and writing quality
type CreativeWritingEvaluator struct {
	*LLMJudgeEvaluator
}

// NewCreativeWritingEvaluator creates a new creative writing evaluator
func NewCreativeWritingEvaluator(judgeModel evaluation.Model) *CreativeWritingEvaluator {
	rubric := `You are evaluating the quality of creative writing.

Creative Writing Quality measures:
- Creativity: Original ideas, unique perspective, imaginative content
- Style: Writing voice, tone, and stylistic choices
- Structure: Organization, pacing, and narrative flow
- Language Use: Vocabulary, sentence variety, literary devices
- Engagement: How compelling and engaging the writing is

Evaluate based on:
- Originality and creative thinking
- Effective use of literary techniques
- Clear and engaging narrative structure
- Rich and varied language use
- Overall reader engagement and interest

Score on a scale of 1-5:
- 1: Poor writing (unoriginal, poorly structured, unengaging)
- 2: Below average (some creative elements but significant weaknesses)
- 3: Average writing (competent but not particularly creative or engaging)
- 4: Good writing (creative and well-executed with minor weaknesses)
- 5: Excellent writing (highly creative, expertly crafted, very engaging)`

	return &CreativeWritingEvaluator{
		LLMJudgeEvaluator: NewLLMJudgeEvaluator("CreativeWriting", judgeModel, rubric, [2]int{1, 5}),
	}
}

// TranslationEvaluator measures translation accuracy and fluency
type TranslationEvaluator struct {
	*LLMJudgeEvaluator
	sourceLanguage string
	targetLanguage string
}

// NewTranslationEvaluator creates a new translation evaluator
func NewTranslationEvaluator(judgeModel evaluation.Model, sourceLanguage, targetLanguage string) *TranslationEvaluator {
	rubric := fmt.Sprintf(`You are evaluating the quality of translation from %s to %s.

Translation Quality measures:
- Accuracy: Faithful representation of source meaning
- Fluency: Natural and readable in target language
- Completeness: All information from source is included
- Cultural Appropriateness: Proper handling of cultural context
- Style Preservation: Maintaining appropriate tone and style

Evaluate based on:
- Correct meaning transfer from source to target
- Natural flow and readability in target language
- Complete coverage of source content
- Appropriate cultural adaptations
- Preservation of original style and tone

Score on a scale of 1-5:
- 1: Poor translation (significant errors, unnatural language)
- 2: Below average (some correct elements but notable issues)
- 3: Adequate translation (generally correct but may lack fluency)
- 4: Good translation (accurate and mostly fluent)
- 5: Excellent translation (perfect accuracy and natural fluency)`, sourceLanguage, targetLanguage)

	return &TranslationEvaluator{
		LLMJudgeEvaluator: NewLLMJudgeEvaluator("Translation", judgeModel, rubric, [2]int{1, 5}),
		sourceLanguage:    sourceLanguage,
		targetLanguage:    targetLanguage,
	}
}
