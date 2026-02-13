package preprocessing

import (
	"testing"
)

func TestCountLabels(t *testing.T) {
	labels := []int{1, 2, 1, 3, 2, 1}
	counts := CountLabels(labels)

	if counts[1] != 3 {
		t.Errorf("expected count[1]=3, got %d", counts[1])
	}
	if counts[2] != 2 {
		t.Errorf("expected count[2]=2, got %d", counts[2])
	}
	if counts[3] != 1 {
		t.Errorf("expected count[3]=1, got %d", counts[3])
	}
}

func TestFilterByMinCount(t *testing.T) {
	labels := []int{1, 2, 1, 3, 2, 1, 4}

	keepIndices, keepLabels := FilterByMinCount(labels, 2)

	if !keepLabels[1] || !keepLabels[2] {
		t.Error("labels 1 and 2 should be kept")
	}
	if keepLabels[3] || keepLabels[4] {
		t.Error("labels 3 and 4 should be filtered out")
	}

	if len(keepIndices) != 5 {
		t.Errorf("expected 5 kept indices, got %d", len(keepIndices))
	}
}

func TestRemapLabels(t *testing.T) {
	labels := []int{5, 10, 5, 10}
	keepLabels := map[int]bool{5: true, 10: true}

	remapped, labelMap := RemapLabels(labels, keepLabels)

	if labelMap[5] != 0 {
		t.Errorf("expected labelMap[5]=0, got %d", labelMap[5])
	}
	if labelMap[10] != 1 {
		t.Errorf("expected labelMap[10]=1, got %d", labelMap[10])
	}
	if remapped[0] != 0 || remapped[1] != 1 {
		t.Errorf("unexpected remapped values: %v", remapped)
	}
}

func TestFilterIndices(t *testing.T) {
	data := []string{"a", "b", "c", "d", "e"}
	indices := []int{0, 2, 4}

	result := FilterIndices(data, indices)
	expected := []string{"a", "c", "e"}
	for i, v := range result {
		if v != expected[i] {
			t.Errorf("result[%d]: expected %s, got %s", i, expected[i], v)
		}
	}
}

func TestFilterRows(t *testing.T) {
	matrix := [][]float64{
		{1, 2},
		{3, 4},
		{5, 6},
	}

	result := FilterRows(matrix, []int{0, 2})
	if len(result) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(result))
	}
	if result[0][0] != 1 || result[1][0] != 5 {
		t.Errorf("unexpected values: %v", result)
	}
}

func TestFilterFloat64s(t *testing.T) {
	data := []float64{1.0, 2.0, 3.0, 4.0}
	result := FilterFloat64s(data, []int{1, 3})
	if len(result) != 2 || result[0] != 2.0 || result[1] != 4.0 {
		t.Errorf("unexpected result: %v", result)
	}
}

func TestIdentifyOutliers(t *testing.T) {
	labels := []int{1, 2, 1, 3, 2, 4}
	outliers, inliers := IdentifyOutliers(labels)

	if !outliers[3] || !outliers[4] {
		t.Error("labels 3 and 4 should be outliers")
	}
	if !inliers[1] || !inliers[2] {
		t.Error("labels 1 and 2 should be inliers")
	}
}

func TestSplitByLabels(t *testing.T) {
	data := [][]float64{
		{1, 2},
		{3, 4},
		{5, 6},
		{7, 8},
	}
	labels := []int{1, 2, 1, 3}
	target := map[int]bool{1: true}

	matched, matchedLabels, rest, restLabels := SplitByLabels(data, labels, target)

	if len(matched) != 2 {
		t.Errorf("expected 2 matched, got %d", len(matched))
	}
	if len(rest) != 2 {
		t.Errorf("expected 2 rest, got %d", len(rest))
	}
	if matchedLabels[0] != 1 || matchedLabels[1] != 1 {
		t.Errorf("unexpected matched labels: %v", matchedLabels)
	}
	if restLabels[0] != 2 || restLabels[1] != 3 {
		t.Errorf("unexpected rest labels: %v", restLabels)
	}
}
