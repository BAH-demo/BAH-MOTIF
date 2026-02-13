package model

import (
	"testing"
)

func TestIsolationForestFitPredict(t *testing.T) {
	trainData := make([][]float64, 100)
	for i := range trainData {
		trainData[i] = []float64{float64(i % 10), float64(i / 10)}
	}

	ifo := NewIsolationForest(10, 50, 42)
	ifo.Fit(trainData)

	if len(ifo.Trees) != 10 {
		t.Errorf("expected 10 trees, got %d", len(ifo.Trees))
	}

	testData := [][]float64{
		{5.0, 5.0},
		{100.0, 100.0},
	}

	predictions := ifo.Predict(testData)
	if len(predictions) != 2 {
		t.Fatalf("expected 2 predictions, got %d", len(predictions))
	}

	for _, p := range predictions {
		if p != 1 && p != -1 {
			t.Errorf("prediction should be 1 or -1, got %d", p)
		}
	}
}

func TestIsolationForestEmpty(t *testing.T) {
	ifo := NewIsolationForest(5, 10, 42)
	ifo.Fit([][]float64{{1.0, 2.0}})

	predictions := ifo.Predict([][]float64{{1.0, 2.0}})
	if len(predictions) != 1 {
		t.Fatalf("expected 1 prediction, got %d", len(predictions))
	}
}

func TestLocalOutlierFactorFitPredict(t *testing.T) {
	trainData := make([][]float64, 50)
	for i := range trainData {
		trainData[i] = []float64{float64(i), float64(i * 2)}
	}

	lof := NewLocalOutlierFactor(5, true, 42)
	lof.Fit(trainData)

	if len(lof.TrainData) != 50 {
		t.Errorf("expected 50 training points, got %d", len(lof.TrainData))
	}

	testData := [][]float64{
		{25.0, 50.0},
		{1000.0, 2000.0},
	}

	predictions := lof.Predict(testData)
	if len(predictions) != 2 {
		t.Fatalf("expected 2 predictions, got %d", len(predictions))
	}

	for _, p := range predictions {
		if p != 1 && p != -1 {
			t.Errorf("prediction should be 1 or -1, got %d", p)
		}
	}
}

func TestOutlierDetectorInterface(t *testing.T) {
	var d OutlierDetector

	d = NewIsolationForest(10, 50, 42)
	if d == nil {
		t.Error("IsolationForest should implement OutlierDetector")
	}

	d = NewLocalOutlierFactor(5, true, 42)
	if d == nil {
		t.Error("LocalOutlierFactor should implement OutlierDetector")
	}
}

func TestEuclideanDist(t *testing.T) {
	a := []float64{0, 0}
	b := []float64{3, 4}
	dist := euclideanDist(a, b)
	if dist != 5.0 {
		t.Errorf("expected distance=5.0, got %f", dist)
	}
}

func TestEuclideanDistSame(t *testing.T) {
	a := []float64{1, 2, 3}
	dist := euclideanDist(a, a)
	if dist != 0.0 {
		t.Errorf("expected distance=0.0, got %f", dist)
	}
}

func TestTopKIndices(t *testing.T) {
	dists := []float64{5.0, 1.0, 3.0, 0.5, 4.0}
	result := topKIndices(dists, 3)

	if len(result) != 3 {
		t.Fatalf("expected 3 indices, got %d", len(result))
	}
	if result[0] != 3 {
		t.Errorf("expected nearest index=3, got %d", result[0])
	}
	if result[1] != 1 {
		t.Errorf("expected second nearest index=1, got %d", result[1])
	}
}

func TestAveragePathLength(t *testing.T) {
	result := averagePathLength(1)
	if result != 0 {
		t.Errorf("averagePathLength(1) should be 0, got %f", result)
	}

	result2 := averagePathLength(256)
	if result2 <= 0 {
		t.Errorf("averagePathLength(256) should be positive, got %f", result2)
	}
}
