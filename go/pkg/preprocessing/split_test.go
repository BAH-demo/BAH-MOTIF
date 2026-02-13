package preprocessing

import (
	"testing"
)

func TestStratifiedKFold(t *testing.T) {
	labels := []int{0, 0, 0, 0, 1, 1, 1, 1, 2, 2, 2, 2}
	skf := NewStratifiedKFold(3, true, 42)
	folds := skf.Split(len(labels), labels)

	if len(folds) != 3 {
		t.Fatalf("expected 3 folds, got %d", len(folds))
	}

	for i, fold := range folds {
		totalIndices := len(fold.TrainIndices) + len(fold.TestIndices)
		if totalIndices != len(labels) {
			t.Errorf("fold %d: total indices=%d, expected %d", i, totalIndices, len(labels))
		}

		seen := make(map[int]bool)
		for _, idx := range fold.TrainIndices {
			if seen[idx] {
				t.Errorf("fold %d: duplicate train index %d", i, idx)
			}
			seen[idx] = true
		}
		for _, idx := range fold.TestIndices {
			if seen[idx] {
				t.Errorf("fold %d: duplicate test index %d", i, idx)
			}
			seen[idx] = true
		}
	}
}

func TestStratifiedKFoldPreservesDistribution(t *testing.T) {
	labels := make([]int, 100)
	for i := range labels {
		labels[i] = i % 5
	}

	skf := NewStratifiedKFold(5, true, 42)
	folds := skf.Split(len(labels), labels)

	for i, fold := range folds {
		testCounts := make(map[int]int)
		for _, idx := range fold.TestIndices {
			testCounts[labels[idx]]++
		}
		for label, count := range testCounts {
			if count < 2 || count > 6 {
				t.Errorf("fold %d: label %d has %d test samples (expected ~4)", i, label, count)
			}
		}
	}
}

func TestTrainTestSplit(t *testing.T) {
	X := make([][]float64, 100)
	y := make([]int, 100)
	for i := range X {
		X[i] = []float64{float64(i)}
		y[i] = i % 3
	}

	xTrain, xTest, yTrain, yTest := TrainTestSplit(X, y, 0.2, 42)

	if len(xTrain) != 80 {
		t.Errorf("expected 80 train samples, got %d", len(xTrain))
	}
	if len(xTest) != 20 {
		t.Errorf("expected 20 test samples, got %d", len(xTest))
	}
	if len(yTrain) != 80 {
		t.Errorf("expected 80 train labels, got %d", len(yTrain))
	}
	if len(yTest) != 20 {
		t.Errorf("expected 20 test labels, got %d", len(yTest))
	}
}

func TestTrainTestSplitDeterministic(t *testing.T) {
	X := make([][]float64, 50)
	y := make([]int, 50)
	for i := range X {
		X[i] = []float64{float64(i)}
		y[i] = i % 2
	}

	xTrain1, _, _, _ := TrainTestSplit(X, y, 0.3, 123)
	xTrain2, _, _, _ := TrainTestSplit(X, y, 0.3, 123)

	if len(xTrain1) != len(xTrain2) {
		t.Fatal("deterministic split produced different sizes")
	}
	for i := range xTrain1 {
		if xTrain1[i][0] != xTrain2[i][0] {
			t.Errorf("deterministic split differs at index %d", i)
		}
	}
}

func TestShuffleData(t *testing.T) {
	X := make([][]float64, 20)
	y := make([]int, 20)
	for i := range X {
		X[i] = []float64{float64(i)}
		y[i] = i
	}

	xShuffled, yShuffled := ShuffleData(X, y, 42)

	if len(xShuffled) != 20 || len(yShuffled) != 20 {
		t.Fatal("shuffle changed length")
	}

	different := false
	for i := range y {
		if yShuffled[i] != y[i] {
			different = true
			break
		}
	}
	if !different {
		t.Error("shuffle did not change order")
	}

	sum := 0
	for _, v := range yShuffled {
		sum += v
	}
	expectedSum := 190
	if sum != expectedSum {
		t.Errorf("shuffle changed sum: expected %d, got %d", expectedSum, sum)
	}
}
