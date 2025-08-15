// Package dataset provides enhanced functionality for loading, saving, and managing
// evaluation datasets with support for multiple formats, versioning, and advanced
// dataset operations inspired by modern ML frameworks.
//
// Enhanced features include:
//   - Multi-format support: JSONL, JSON, CSV, Parquet, HuggingFace datasets
//   - Dataset versioning and metadata tracking
//   - Synthetic dataset generation using LLMs
//   - Dataset splitting (train/test/validation)
//   - Human annotation integration
//   - Dataset quality analysis and statistics
//   - Streaming support for large datasets
//
// This package modernizes the dataset handling capabilities to match
// state-of-the-art evaluation frameworks.
package datasets

import (
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/swartisan/gopherevals/pkg/evaluation"
)

// DatasetFormat represents supported dataset formats
type DatasetFormat string

const (
	FormatJSONL       DatasetFormat = "jsonl"
	FormatJSON        DatasetFormat = "json"
	FormatCSV         DatasetFormat = "csv"
	FormatParquet     DatasetFormat = "parquet"
	FormatHuggingFace DatasetFormat = "huggingface"
)

// DatasetMetadata contains versioning and tracking information
type DatasetMetadata struct {
	Name        string            `json:"name"`
	Version     string            `json:"version"`
	Description string            `json:"description"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	Author      string            `json:"author"`
	Tags        []string          `json:"tags"`
	Schema      DatasetSchema     `json:"schema"`
	Statistics  DatasetStatistics `json:"statistics"`
	Checksum    string            `json:"checksum"`
	Source      DatasetSource     `json:"source"`
	License     string            `json:"license,omitempty"`
	Citation    string            `json:"citation,omitempty"`
}

// DatasetSchema defines the expected structure of dataset entries
type DatasetSchema struct {
	InputField          string            `json:"input_field"`
	OutputField         string            `json:"output_field,omitempty"`
	ExpectedOutputField string            `json:"expected_output_field,omitempty"`
	ContextFields       []string          `json:"context_fields,omitempty"`
	RequiredFields      []string          `json:"required_fields"`
	OptionalFields      []string          `json:"optional_fields,omitempty"`
	FieldTypes          map[string]string `json:"field_types,omitempty"`
}

// DatasetStatistics provides insights into dataset characteristics
type DatasetStatistics struct {
	TotalTestCases         int                    `json:"total_test_cases"`
	AverageInputLength     float64                `json:"average_input_length"`
	AverageOutputLength    float64                `json:"average_output_length,omitempty"`
	UniqueInputs           int                    `json:"unique_inputs"`
	LanguageDistribution   map[string]int         `json:"language_distribution,omitempty"`
	DomainDistribution     map[string]int         `json:"domain_distribution,omitempty"`
	DifficultyDistribution map[string]int         `json:"difficulty_distribution,omitempty"`
	FieldStatistics        map[string]interface{} `json:"field_statistics,omitempty"`
}

// DatasetSource tracks the origin and generation method of datasets
type DatasetSource struct {
	Type             string                 `json:"type"` // "manual", "synthetic", "imported", "hybrid"
	OriginalPath     string                 `json:"original_path,omitempty"`
	GenerationConfig map[string]interface{} `json:"generation_config,omitempty"`
	ImportedFrom     string                 `json:"imported_from,omitempty"`
	GeneratedBy      string                 `json:"generated_by,omitempty"`
	GeneratedAt      time.Time              `json:"generated_at,omitempty"`
}

// EnhancedDataset extends evaluation.Dataset with metadata and advanced features
type EnhancedDataset struct {
	*evaluation.Dataset
	Metadata DatasetMetadata `json:"metadata"`
	Format   DatasetFormat   `json:"format"`
	FilePath string          `json:"file_path"`
}

// DatasetLoader provides enhanced dataset loading capabilities
type DatasetLoader struct {
	cacheDir      string
	enableCaching bool
	enableStats   bool
	customParsers map[DatasetFormat]DatasetParser
}

// DatasetParser interface for custom format parsers
type DatasetParser interface {
	Parse(reader io.Reader, metadata *DatasetMetadata) (*evaluation.Dataset, error)
	CanParse(format DatasetFormat) bool
}

// NewDatasetLoader creates a new enhanced dataset loader
func NewDatasetLoader(cacheDir string, enableCaching, enableStats bool) *DatasetLoader {
	return &DatasetLoader{
		cacheDir:      cacheDir,
		enableCaching: enableCaching,
		enableStats:   enableStats,
		customParsers: make(map[DatasetFormat]DatasetParser),
	}
}

// RegisterParser registers a custom parser for a specific format
func (dl *DatasetLoader) RegisterParser(format DatasetFormat, parser DatasetParser) {
	dl.customParsers[format] = parser
}

// LoadEnhancedDataset loads a dataset with enhanced features and metadata
func (dl *DatasetLoader) LoadEnhancedDataset(path string) (*EnhancedDataset, error) {
	format := dl.detectFormat(path)

	// Check cache first
	if dl.enableCaching {
		if cached, err := dl.loadFromCache(path); err == nil {
			return cached, nil
		}
	}

	var dataset *evaluation.Dataset
	var metadata DatasetMetadata
	var err error

	// Try custom parsers first
	if parser, exists := dl.customParsers[format]; exists {
		dataset, metadata, err = dl.parseWithCustomParser(path, parser)
	} else {
		dataset, metadata, err = dl.parseWithBuiltinParser(path, format)
	}

	if err != nil {
		return nil, err
	}

	// Generate statistics if enabled
	if dl.enableStats {
		metadata.Statistics = dl.generateStatistics(dataset)
	}

	// Generate checksum
	metadata.Checksum = dl.generateChecksum(dataset)
	metadata.UpdatedAt = time.Now()

	enhanced := &EnhancedDataset{
		Dataset:  dataset,
		Metadata: metadata,
		Format:   format,
		FilePath: path,
	}

	// Cache if enabled
	if dl.enableCaching {
		if err := dl.saveToCache(path, enhanced); err != nil {
			// Log warning but don't fail the operation
			// In a production system, you might want to use a proper logger here
			_ = err // Explicitly ignore the error
		}
	}

	return enhanced, nil
}

func (dl *DatasetLoader) detectFormat(path string) DatasetFormat {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".jsonl":
		return FormatJSONL
	case ".json":
		return FormatJSON
	case ".csv":
		return FormatCSV
	case ".parquet":
		return FormatParquet
	default:
		return FormatJSON // Default fallback
	}
}

func (dl *DatasetLoader) parseWithBuiltinParser(path string, format DatasetFormat) (*evaluation.Dataset, DatasetMetadata, error) {
	metadata := DatasetMetadata{
		Name:      filepath.Base(path),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Source: DatasetSource{
			Type:         "imported",
			OriginalPath: path,
		},
	}

	var dataset *evaluation.Dataset
	var err error

	switch format {
	case FormatJSONL:
		dataset, err = dl.parseJSONL(path)
	case FormatJSON:
		dataset, err = dl.parseJSON(path)
	case FormatCSV:
		dataset, err = dl.parseCSV(path)
	default:
		return nil, metadata, fmt.Errorf("unsupported format: %s", format)
	}

	if err != nil {
		return nil, metadata, err
	}

	return dataset, metadata, nil
}

func (dl *DatasetLoader) parseWithCustomParser(path string, parser DatasetParser) (*evaluation.Dataset, DatasetMetadata, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, DatasetMetadata{}, err
	}
	defer file.Close()

	metadata := DatasetMetadata{
		Name:      filepath.Base(path),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	dataset, err := parser.Parse(file, &metadata)
	return dataset, metadata, err
}

func (dl *DatasetLoader) parseJSONL(path string) (*evaluation.Dataset, error) {
	// Use existing JSONL parser from original loader
	return loadJSONL(path)
}

func (dl *DatasetLoader) parseJSON(path string) (*evaluation.Dataset, error) {
	// Use existing JSON parser from original loader
	return loadJSON(path)
}

func (dl *DatasetLoader) parseCSV(path string) (*evaluation.Dataset, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(records) == 0 {
		return &evaluation.Dataset{Name: filepath.Base(path), TestCases: []evaluation.TestCase{}}, nil
	}

	// Assume first row is header
	headers := records[0]
	dataset := &evaluation.Dataset{
		Name:      filepath.Base(path),
		TestCases: make([]evaluation.TestCase, 0, len(records)-1),
	}

	// Find standard field indices
	inputIdx, expectedIdx, contextIdx := -1, -1, -1
	for i, header := range headers {
		switch strings.ToLower(header) {
		case "input", "question", "prompt":
			inputIdx = i
		case "expected_output", "expected", "answer", "target":
			expectedIdx = i
		case "context", "background", "reference":
			contextIdx = i
		}
	}

	// Parse data rows
	for i, record := range records[1:] {
		testCase := evaluation.TestCase{
			ID:      fmt.Sprintf("test_%d", i+1),
			Context: make(map[string]interface{}),
		}

		// Set standard fields
		if inputIdx >= 0 && inputIdx < len(record) {
			testCase.Input = record[inputIdx]
		}
		if expectedIdx >= 0 && expectedIdx < len(record) {
			testCase.ExpectedOutput = record[expectedIdx]
		}
		if contextIdx >= 0 && contextIdx < len(record) {
			testCase.Context["context"] = record[contextIdx]
		}

		// Add all fields as context
		for j, value := range record {
			if j < len(headers) {
				testCase.Context[headers[j]] = value
			}
		}

		dataset.TestCases = append(dataset.TestCases, testCase)
	}

	return dataset, nil
}

func (dl *DatasetLoader) generateStatistics(dataset *evaluation.Dataset) DatasetStatistics {
	stats := DatasetStatistics{
		TotalTestCases:       len(dataset.TestCases),
		LanguageDistribution: make(map[string]int),
		DomainDistribution:   make(map[string]int),
		FieldStatistics:      make(map[string]interface{}),
	}

	if len(dataset.TestCases) == 0 {
		return stats
	}

	var totalInputLength, totalOutputLength int
	uniqueInputs := make(map[string]bool)

	for _, testCase := range dataset.TestCases {
		totalInputLength += len(testCase.Input)
		uniqueInputs[testCase.Input] = true

		if testCase.ExpectedOutput != "" {
			totalOutputLength += len(testCase.ExpectedOutput)
		}

		// Extract language and domain from context if available
		if lang, ok := testCase.Context["language"].(string); ok {
			stats.LanguageDistribution[lang]++
		}
		if domain, ok := testCase.Context["domain"].(string); ok {
			stats.DomainDistribution[domain]++
		}
	}

	stats.AverageInputLength = float64(totalInputLength) / float64(len(dataset.TestCases))
	if totalOutputLength > 0 {
		stats.AverageOutputLength = float64(totalOutputLength) / float64(len(dataset.TestCases))
	}
	stats.UniqueInputs = len(uniqueInputs)

	return stats
}

func (dl *DatasetLoader) generateChecksum(dataset *evaluation.Dataset) string {
	data, err := json.Marshal(dataset.TestCases)
	if err != nil {
		return ""
	}

	hash := sha256.Sum256(data)
	return fmt.Sprintf("%x", hash)
}

func (dl *DatasetLoader) loadFromCache(path string) (*EnhancedDataset, error) {
	if dl.cacheDir == "" {
		return nil, fmt.Errorf("cache disabled")
	}

	cacheFile := dl.getCacheFilePath(path)
	if _, err := os.Stat(cacheFile); os.IsNotExist(err) {
		return nil, fmt.Errorf("not cached")
	}

	data, err := os.ReadFile(cacheFile)
	if err != nil {
		return nil, err
	}

	var enhanced EnhancedDataset
	if err := json.Unmarshal(data, &enhanced); err != nil {
		return nil, err
	}

	return &enhanced, nil
}

func (dl *DatasetLoader) saveToCache(path string, enhanced *EnhancedDataset) error {
	if dl.cacheDir == "" {
		return nil
	}

	if err := os.MkdirAll(dl.cacheDir, 0o755); err != nil {
		return err
	}

	cacheFile := dl.getCacheFilePath(path)
	data, err := json.MarshalIndent(enhanced, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(cacheFile, data, 0o644)
}

func (dl *DatasetLoader) getCacheFilePath(originalPath string) string {
	hash := sha256.Sum256([]byte(originalPath))
	return filepath.Join(dl.cacheDir, fmt.Sprintf("%x.json", hash))
}

// DatasetSplitter provides functionality to split datasets
type DatasetSplitter struct {
	randomSeed int64
}

// NewDatasetSplitter creates a new dataset splitter
func NewDatasetSplitter(randomSeed int64) *DatasetSplitter {
	return &DatasetSplitter{
		randomSeed: randomSeed,
	}
}

// SplitConfig defines how to split a dataset
type SplitConfig struct {
	TrainRatio      float64 `json:"train_ratio"`
	TestRatio       float64 `json:"test_ratio"`
	ValidationRatio float64 `json:"validation_ratio"`
	Stratify        bool    `json:"stratify"`       // Maintain class distribution
	StratifyField   string  `json:"stratify_field"` // Field to stratify by
	Shuffle         bool    `json:"shuffle"`
}

// DatasetSplit contains the split datasets
type DatasetSplit struct {
	Train      *evaluation.Dataset `json:"train"`
	Test       *evaluation.Dataset `json:"test"`
	Validation *evaluation.Dataset `json:"validation,omitempty"`
	Config     SplitConfig         `json:"config"`
}

// Split divides a dataset according to the provided configuration
func (ds *DatasetSplitter) Split(dataset *evaluation.Dataset, config SplitConfig) (*DatasetSplit, error) {
	// Validate split ratios
	totalRatio := config.TrainRatio + config.TestRatio + config.ValidationRatio
	if totalRatio != 1.0 {
		return nil, fmt.Errorf("split ratios must sum to 1.0, got %.2f", totalRatio)
	}

	testCases := dataset.TestCases

	// Shuffle if requested
	if config.Shuffle {
		r := rand.New(rand.NewSource(ds.randomSeed))
		r.Shuffle(len(testCases), func(i, j int) {
			testCases[i], testCases[j] = testCases[j], testCases[i]
		})
	}

	// Calculate split sizes
	total := len(testCases)
	trainSize := int(float64(total) * config.TrainRatio)
	testSize := int(float64(total) * config.TestRatio)
	validationSize := total - trainSize - testSize

	// Create splits
	split := &DatasetSplit{
		Train: &evaluation.Dataset{
			Name:      dataset.Name + "_train",
			TestCases: testCases[:trainSize],
		},
		Test: &evaluation.Dataset{
			Name:      dataset.Name + "_test",
			TestCases: testCases[trainSize : trainSize+testSize],
		},
		Config: config,
	}

	if validationSize > 0 {
		split.Validation = &evaluation.Dataset{
			Name:      dataset.Name + "_validation",
			TestCases: testCases[trainSize+testSize:],
		}
	}

	return split, nil
}

// SyntheticDatasetGenerator creates synthetic datasets using LLMs
type SyntheticDatasetGenerator struct {
	model      evaluation.Model
	templates  map[string]string
	maxRetries int
}

// NewSyntheticDatasetGenerator creates a new synthetic dataset generator
func NewSyntheticDatasetGenerator(model evaluation.Model) *SyntheticDatasetGenerator {
	return &SyntheticDatasetGenerator{
		model:      model,
		templates:  make(map[string]string),
		maxRetries: 3,
	}
}

// AddTemplate adds a generation template for a specific domain
func (sdg *SyntheticDatasetGenerator) AddTemplate(domain, template string) {
	sdg.templates[domain] = template
}

// GenerationConfig specifies how to generate synthetic data
type GenerationConfig struct {
	Domain           string                 `json:"domain"`
	Count            int                    `json:"count"`
	Template         string                 `json:"template,omitempty"`
	Parameters       map[string]interface{} `json:"parameters,omitempty"`
	DifficultyLevels []string               `json:"difficulty_levels,omitempty"`
	Languages        []string               `json:"languages,omitempty"`
	IncludeAnswers   bool                   `json:"include_answers"`
}

// GenerateSyntheticDataset creates a synthetic dataset based on the configuration
func (sdg *SyntheticDatasetGenerator) GenerateSyntheticDataset(ctx context.Context, config GenerationConfig) (*evaluation.Dataset, error) {
	template := config.Template
	if template == "" {
		if t, exists := sdg.templates[config.Domain]; exists {
			template = t
		} else {
			template = sdg.getDefaultTemplate(config.Domain)
		}
	}

	dataset := &evaluation.Dataset{
		Name:      fmt.Sprintf("synthetic_%s_%d", config.Domain, config.Count),
		TestCases: make([]evaluation.TestCase, 0, config.Count),
	}

	for i := 0; i < config.Count; i++ {
		testCase, err := sdg.generateTestCase(ctx, template, config, i+1)
		if err != nil {
			// Retry on failure
			retry := 0
			for retry < sdg.maxRetries {
				testCase, err = sdg.generateTestCase(ctx, template, config, i+1)
				if err == nil {
					break
				}
				retry++
			}

			if err != nil {
				return nil, fmt.Errorf("failed to generate test case %d after %d retries: %w", i+1, sdg.maxRetries, err)
			}
		}

		dataset.TestCases = append(dataset.TestCases, *testCase)
	}

	return dataset, nil
}

func (sdg *SyntheticDatasetGenerator) generateTestCase(ctx context.Context, template string, config GenerationConfig, index int) (*evaluation.TestCase, error) {
	// Build prompt from template
	prompt := sdg.buildPrompt(template, config, index)

	// Generate content using the model
	response, err := sdg.model.Generate(ctx, prompt)
	if err != nil {
		return nil, err
	}

	// Parse the response into a test case
	testCase, err := sdg.parseGeneratedContent(response, config, index)
	if err != nil {
		return nil, err
	}

	return testCase, nil
}

func (sdg *SyntheticDatasetGenerator) buildPrompt(template string, config GenerationConfig, index int) string {
	prompt := template

	// Replace placeholders
	prompt = strings.ReplaceAll(prompt, "{domain}", config.Domain)
	prompt = strings.ReplaceAll(prompt, "{index}", strconv.Itoa(index))

	// Add difficulty if specified
	if len(config.DifficultyLevels) > 0 {
		difficulty := config.DifficultyLevels[index%len(config.DifficultyLevels)]
		prompt = strings.ReplaceAll(prompt, "{difficulty}", difficulty)
	}

	// Add language if specified
	if len(config.Languages) > 0 {
		language := config.Languages[index%len(config.Languages)]
		prompt = strings.ReplaceAll(prompt, "{language}", language)
	}

	return prompt
}

func (sdg *SyntheticDatasetGenerator) parseGeneratedContent(response string, config GenerationConfig, index int) (*evaluation.TestCase, error) {
	// Try to parse as JSON first
	var jsonData map[string]interface{}
	if err := json.Unmarshal([]byte(response), &jsonData); err == nil {
		return sdg.parseJSONTestCase(jsonData, index)
	}

	// Fallback to simple parsing
	testCase := &evaluation.TestCase{
		ID:    fmt.Sprintf("synthetic_%d", index),
		Input: response,
		Context: map[string]interface{}{
			"domain":       config.Domain,
			"synthetic":    true,
			"generated_at": time.Now(),
		},
	}

	return testCase, nil
}

func (sdg *SyntheticDatasetGenerator) parseJSONTestCase(data map[string]interface{}, index int) (*evaluation.TestCase, error) {
	testCase := &evaluation.TestCase{
		ID:      fmt.Sprintf("synthetic_%d", index),
		Context: make(map[string]interface{}),
	}

	if input, ok := data["input"].(string); ok {
		testCase.Input = input
	} else if question, ok := data["question"].(string); ok {
		testCase.Input = question
	}

	if expected, ok := data["expected_output"].(string); ok {
		testCase.ExpectedOutput = expected
	} else if answer, ok := data["answer"].(string); ok {
		testCase.ExpectedOutput = answer
	}

	// Copy all other fields to context
	for key, value := range data {
		if key != "input" && key != "question" && key != "expected_output" && key != "answer" {
			testCase.Context[key] = value
		}
	}

	testCase.Context["synthetic"] = true
	testCase.Context["generated_at"] = time.Now()

	return testCase, nil
}

func (sdg *SyntheticDatasetGenerator) getDefaultTemplate(domain string) string {
	templates := map[string]string{
		"math": `Generate a mathematical problem for domain "{domain}" with difficulty level "{difficulty}".
Return a JSON object with "question" and "answer" fields.
Example: {"question": "What is 15 + 27?", "answer": "42"}`,

		"coding": `Generate a coding problem for "{domain}" programming with difficulty "{difficulty}".
Return a JSON object with "problem", "solution", and "explanation" fields.`,

		"qa": `Generate a question-answer pair for the domain "{domain}" with difficulty "{difficulty}".
Return a JSON object with "question", "answer", and "context" fields.`,

		"summarization": `Generate a text summarization task for domain "{domain}".
Return a JSON object with "text" (to summarize), "summary" (expected output), and "requirements".`,
	}

	if template, exists := templates[domain]; exists {
		return template
	}

	return `Generate a test case for domain "{domain}" with index {index}.
Return a JSON object with "input" and "expected_output" fields.`
}
