package metrics

import "math"

func Accuracy(yTrue, yPred []int) float64 {
	if len(yTrue) == 0 {
		return 0.0
	}
	correct := 0
	for i := range yTrue {
		if yTrue[i] == yPred[i] {
			correct++
		}
	}
	return float64(correct) / float64(len(yTrue))
}

func ArgMax(values []float64) int {
	if len(values) == 0 {
		return -1
	}
	maxIdx := 0
	maxVal := values[0]
	for i := 1; i < len(values); i++ {
		if values[i] > maxVal {
			maxVal = values[i]
			maxIdx = i
		}
	}
	return maxIdx
}

func ArgMaxRows(matrix [][]float64) []int {
	result := make([]int, len(matrix))
	for i, row := range matrix {
		result[i] = ArgMax(row)
	}
	return result
}

type PRFResult struct {
	Precision float64
	Recall    float64
	F1        float64
}

func PrecisionRecallF1(yTrue, yPred []int, posLabel int) PRFResult {
	var tp, fp, fn int
	for i := range yTrue {
		if yPred[i] == posLabel && yTrue[i] == posLabel {
			tp++
		} else if yPred[i] == posLabel && yTrue[i] != posLabel {
			fp++
		} else if yPred[i] != posLabel && yTrue[i] == posLabel {
			fn++
		}
	}

	precision := 0.0
	if tp+fp > 0 {
		precision = float64(tp) / float64(tp+fp)
	}
	recall := 0.0
	if tp+fn > 0 {
		recall = float64(tp) / float64(tp+fn)
	}
	f1 := 0.0
	if precision+recall > 0 {
		f1 = 2 * precision * recall / (precision + recall)
	}

	return PRFResult{
		Precision: precision,
		Recall:    recall,
		F1:        f1,
	}
}

func Softmax(logits []float64) []float64 {
	maxVal := logits[0]
	for _, v := range logits[1:] {
		if v > maxVal {
			maxVal = v
		}
	}

	expSum := 0.0
	result := make([]float64, len(logits))
	for i, v := range logits {
		result[i] = math.Exp(v - maxVal)
		expSum += result[i]
	}
	for i := range result {
		result[i] /= expSum
	}
	return result
}
