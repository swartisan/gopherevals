package evaluators

import (
	"context"
	"fmt"
	"math"

	"github.com/swartisan/gopherevals/pkg/evaluation"
	"github.com/swartisan/gopherevals/pkg/logging"
	"github.com/swartisan/gopherevals/pkg/metrics"
)

// EmbeddingEvaluator provides semantic similarity evaluation using embeddings
type EmbeddingEvaluator struct {
	metrics.BaseEvaluator
	embeddingService EmbeddingService
	logger           logging.Logger
}

// EmbeddingService defines the interface for embedding generation
type EmbeddingService interface {
	GetEmbedding(ctx context.Context, text string) ([]float64, error)
}

// NewEmbeddingEvaluator creates a new embedding evaluator
func NewEmbeddingEvaluator(embeddingService EmbeddingService) *EmbeddingEvaluator {
	return &EmbeddingEvaluator{
		BaseEvaluator:    *metrics.NewBaseEvaluator("semantic_similarity", 0.7),
		embeddingService: embeddingService,
		logger:           logging.GetGlobalLogger(),
	}
}

func (e *EmbeddingEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	if expected == "" {
		return evaluation.EvaluationResult{
			Score:       0.0,
			Passed:      false,
			Explanation: "No expected output provided for semantic similarity evaluation",
			Metadata: map[string]interface{}{
				"error": "missing_expected_output",
			},
		}, nil
	}

	// Get embeddings for output and expected
	outputEmbedding, err := e.embeddingService.GetEmbedding(ctx, output)
	if err != nil {
		return evaluation.EvaluationResult{}, fmt.Errorf("failed to get output embedding: %w", err)
	}

	expectedEmbedding, err := e.embeddingService.GetEmbedding(ctx, expected)
	if err != nil {
		return evaluation.EvaluationResult{}, fmt.Errorf("failed to get expected embedding: %w", err)
	}

	// Calculate cosine similarity
	similarity := cosineSimilarity(outputEmbedding, expectedEmbedding)
	passed := similarity >= 0.7

	return evaluation.EvaluationResult{
		Score:       similarity,
		Passed:      passed,
		Explanation: fmt.Sprintf("Semantic similarity: %.3f (threshold: 0.7)", similarity),
		Metadata: map[string]interface{}{
			"similarity_score":    similarity,
			"threshold":           0.7,
			"embedding_dimension": len(outputEmbedding),
		},
	}, nil
}

// CrossEncoderEvaluator uses cross-encoder models for similarity evaluation
type CrossEncoderEvaluator struct {
	metrics.BaseEvaluator
	crossEncoder CrossEncoderService
	logger       logging.Logger
}

// CrossEncoderService defines the interface for cross-encoder evaluation
type CrossEncoderService interface {
	Score(ctx context.Context, text1, text2 string) (float64, error)
}

// NewCrossEncoderEvaluator creates a new cross-encoder evaluator
func NewCrossEncoderEvaluator(crossEncoder CrossEncoderService) *CrossEncoderEvaluator {
	return &CrossEncoderEvaluator{
		BaseEvaluator: *metrics.NewBaseEvaluator("cross_encoder_similarity", 0.6),
		crossEncoder:  crossEncoder,
		logger:        logging.GetGlobalLogger(),
	}
}

func (e *CrossEncoderEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	if expected == "" {
		return evaluation.EvaluationResult{
			Score:       0.0,
			Passed:      false,
			Explanation: "No expected output provided for cross-encoder evaluation",
			Metadata: map[string]interface{}{
				"error": "missing_expected_output",
			},
		}, nil
	}

	score, err := e.crossEncoder.Score(ctx, output, expected)
	if err != nil {
		return evaluation.EvaluationResult{}, fmt.Errorf("cross-encoder scoring failed: %w", err)
	}

	passed := score >= 0.6

	return evaluation.EvaluationResult{
		Score:       score,
		Passed:      passed,
		Explanation: fmt.Sprintf("Cross-encoder similarity: %.3f (threshold: 0.6)", score),
		Metadata: map[string]interface{}{
			"cross_encoder_score": score,
			"threshold":           0.6,
		},
	}, nil
}

// BERTScoreEvaluator implements BERT-based evaluation
type BERTScoreEvaluator struct {
	metrics.BaseEvaluator
	bertService BERTService
	logger      logging.Logger
}

// BERTService defines the interface for BERT-based scoring
type BERTService interface {
	ComputeBERTScore(ctx context.Context, candidate, reference string) (*BERTScoreResult, error)
}

// BERTScoreResult contains precision, recall, and F1 scores
type BERTScoreResult struct {
	Precision float64 `json:"precision"`
	Recall    float64 `json:"recall"`
	F1        float64 `json:"f1"`
}

// NewBERTScoreEvaluator creates a new BERT score evaluator
func NewBERTScoreEvaluator(bertService BERTService) *BERTScoreEvaluator {
	return &BERTScoreEvaluator{
		BaseEvaluator: *metrics.NewBaseEvaluator("bert_score", 0.7),
		bertService:   bertService,
		logger:        logging.GetGlobalLogger(),
	}
}

func (e *BERTScoreEvaluator) Evaluate(ctx context.Context, input, output, expected string, contextData map[string]interface{}) (evaluation.EvaluationResult, error) {
	if expected == "" {
		return evaluation.EvaluationResult{
			Score:       0.0,
			Passed:      false,
			Explanation: "No expected output provided for BERT score evaluation",
			Metadata: map[string]interface{}{
				"error": "missing_expected_output",
			},
		}, nil
	}

	bertScore, err := e.bertService.ComputeBERTScore(ctx, output, expected)
	if err != nil {
		return evaluation.EvaluationResult{}, fmt.Errorf("BERT score computation failed: %w", err)
	}

	// Use F1 score as the primary metric
	score := bertScore.F1
	passed := score >= 0.7

	return evaluation.EvaluationResult{
		Score:       score,
		Passed:      passed,
		Explanation: fmt.Sprintf("BERT F1 Score: %.3f, Precision: %.3f, Recall: %.3f", bertScore.F1, bertScore.Precision, bertScore.Recall),
		Metadata: map[string]interface{}{
			"bert_precision": bertScore.Precision,
			"bert_recall":    bertScore.Recall,
			"bert_f1":        bertScore.F1,
			"threshold":      0.7,
		},
	}, nil
}

// Utility functions

// cosineSimilarity calculates the cosine similarity between two vectors
func cosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) {
		return 0.0
	}

	var dotProduct, normA, normB float64

	for i := 0; i < len(a); i++ {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0.0 || normB == 0.0 {
		return 0.0
	}

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}
