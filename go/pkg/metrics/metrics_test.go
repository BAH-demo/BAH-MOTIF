package metrics

import (
	"math"
	"testing"
)

func TestAccuracy(t *testing.T) {
	tests := []struct {
		name     string
		yTrue    []int
		yPred    []int
		expected float64
	}{
		{"perfect", []int{1, 2, 3}, []int{1, 2, 3}, 1.0},
		{"none_correct", []int{1, 2, 3}, []int{4, 5, 6}, 0.0},
		{"half_correct", []int{1, 2, 3, 4}, []int{1, 2, 5, 6}, 0.5},
		{"empty", []int{}, []int{}, 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Accuracy(tt.yTrue, tt.yPred)
			if math.Abs(result-tt.expected) > 1e-10 {
				t.Errorf("expected %f, got %f", tt.expected, result)
			}
		})
	}
}

func TestArgMax(t *testing.T) {
	tests := []struct {
		name     string
		values   []float64
		expected int
	}{
		{"simple", []float64{1.0, 3.0, 2.0}, 1},
		{"first", []float64{5.0, 1.0, 2.0}, 0},
		{"last", []float64{1.0, 2.0, 3.0}, 2},
		{"negative", []float64{-3.0, -1.0, -2.0}, 1},
		{"empty", []float64{}, -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ArgMax(tt.values)
			if result != tt.expected {
				t.Errorf("expected %d, got %d", tt.expected, result)
			}
		})
	}
}

func TestArgMaxRows(t *testing.T) {
	matrix := [][]float64{
		{1.0, 3.0, 2.0},
		{5.0, 1.0, 2.0},
		{1.0, 2.0, 3.0},
	}

	result := ArgMaxRows(matrix)
	expected := []int{1, 0, 2}
	for i, v := range result {
		if v != expected[i] {
			t.Errorf("result[%d]: expected %d, got %d", i, expected[i], v)
		}
	}
}

func TestPrecisionRecallF1(t *testing.T) {
	yTrue := []int{-1, -1, 1, 1, -1, 1}
	yPred := []int{-1, 1, 1, 1, -1, -1}

	result := PrecisionRecallF1(yTrue, yPred, -1)

	expectedPrecision := 2.0 / 3.0
	if math.Abs(result.Precision-expectedPrecision) > 1e-10 {
		t.Errorf("precision: expected %f, got %f", expectedPrecision, result.Precision)
	}

	expectedRecall := 2.0 / 3.0
	if math.Abs(result.Recall-expectedRecall) > 1e-10 {
		t.Errorf("recall: expected %f, got %f", expectedRecall, result.Recall)
	}

	expectedF1 := 2 * expectedPrecision * expectedRecall / (expectedPrecision + expectedRecall)
	if math.Abs(result.F1-expectedF1) > 1e-10 {
		t.Errorf("f1: expected %f, got %f", expectedF1, result.F1)
	}
}

func TestPrecisionRecallF1AllCorrect(t *testing.T) {
	yTrue := []int{-1, -1, -1}
	yPred := []int{-1, -1, -1}

	result := PrecisionRecallF1(yTrue, yPred, -1)

	if result.Precision != 1.0 {
		t.Errorf("expected precision=1.0, got %f", result.Precision)
	}
	if result.Recall != 1.0 {
		t.Errorf("expected recall=1.0, got %f", result.Recall)
	}
	if result.F1 != 1.0 {
		t.Errorf("expected f1=1.0, got %f", result.F1)
	}
}

func TestSoftmax(t *testing.T) {
	logits := []float64{1.0, 2.0, 3.0}
	result := Softmax(logits)

	sum := 0.0
	for _, v := range result {
		sum += v
	}
	if math.Abs(sum-1.0) > 1e-10 {
		t.Errorf("softmax sum should be 1.0, got %f", sum)
	}

	if result[2] <= result[1] || result[1] <= result[0] {
		t.Error("softmax should preserve order")
	}
}

func TestSoftmaxNumericalStability(t *testing.T) {
	logits := []float64{1000.0, 1001.0, 1002.0}
	result := Softmax(logits)

	sum := 0.0
	for _, v := range result {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatal("softmax produced NaN or Inf")
		}
		sum += v
	}
	if math.Abs(sum-1.0) > 1e-10 {
		t.Errorf("softmax sum should be 1.0, got %f", sum)
	}
}
