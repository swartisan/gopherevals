package statistics

import "testing"

func TestBasicStatisticalTest(t *testing.T) {
	test := StatisticalTest{
		TestName:          "Basic T-Test",
		TestType:         "ttest",
		SignificanceLevel: 0.05,
		TestStatistic:    2.45,
		PValue:          0.023,
		EffectSize:      0.67,
	}
	
	if test.TestName == "" {
		t.Error("Test name should not be empty")
	}
	
	if test.PValue < 0 || test.PValue > 1 {
		t.Error("P-value should be between 0 and 1")
	}
	
	if test.SignificanceLevel <= 0 || test.SignificanceLevel >= 1 {
		t.Error("Significance level should be between 0 and 1")
	}
}