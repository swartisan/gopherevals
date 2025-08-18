package gophereval

import (
	"testing"
)

func TestMultimodalTestCaseValidation(t *testing.T) {
	testCase := MultimodalTestCase{
		LLMTestCase: LLMTestCase{
			Input: "Test multimodal input",
		},
		ImagePath: "/path/to/image.jpg",
		Modalities: []string{"text", "image"},
	}
	
	err := ValidateMultimodalTestCase(testCase)
	if err != nil {
		t.Errorf("Valid test case should not return error: %v", err)
	}
	
	// Test invalid case
	invalidCase := MultimodalTestCase{
		LLMTestCase: LLMTestCase{
			Input: "Test input",
		},
		Modalities: []string{}, // Empty modalities
	}
	
	err = ValidateMultimodalTestCase(invalidCase)
	if err == nil {
		t.Error("Empty modalities should return error")
	}
}

func TestExtractImageFeatures(t *testing.T) {
	features, err := ExtractImageFeatures("/test/path/image.jpg")
	if err != nil {
		t.Errorf("ExtractImageFeatures should not return error: %v", err)
	}
	
	if len(features) == 0 {
		t.Error("Features map should not be empty")
	}
	
	if _, exists := features["objects"]; !exists {
		t.Error("Features should contain 'objects' key")
	}
}

func TestImageCaptioningMetricName(t *testing.T) {
	mockModel := &MockModel{}
	metric := ImageCaptioning(0.8, mockModel).Build()
	
	if metric.Name() != "ImageCaptioning" {
		t.Errorf("Expected metric name 'ImageCaptioning', got '%s'", metric.Name())
	}
	
	if metric.Threshold() != 0.8 {
		t.Errorf("Expected threshold 0.8, got %f", metric.Threshold())
	}
}

func TestVisualQuestionAnsweringMetricName(t *testing.T) {
	mockModel := &MockModel{}
	metric := VisualQuestionAnswering(0.75, mockModel).Build()
	
	if metric.Name() != "VisualQuestionAnswering" {
		t.Errorf("Expected metric name 'VisualQuestionAnswering', got '%s'", metric.Name())
	}
	
	if metric.Threshold() != 0.75 {
		t.Errorf("Expected threshold 0.75, got %f", metric.Threshold())
	}
}