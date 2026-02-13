package preprocessing

import "sort"

func CountLabels(labels []int) map[int]int {
	counts := make(map[int]int)
	for _, l := range labels {
		counts[l]++
	}
	return counts
}

func FilterByMinCount(labels []int, minCount int) (keepIndices []int, keepLabels map[int]bool) {
	counts := CountLabels(labels)
	keepLabels = make(map[int]bool)
	for label, count := range counts {
		if count >= minCount {
			keepLabels[label] = true
		}
	}

	for idx, label := range labels {
		if keepLabels[label] {
			keepIndices = append(keepIndices, idx)
		}
	}
	return keepIndices, keepLabels
}

func RemapLabels(labels []int, keepLabels map[int]bool) ([]int, map[int]int) {
	sortedLabels := make([]int, 0, len(keepLabels))
	for l := range keepLabels {
		sortedLabels = append(sortedLabels, l)
	}
	sort.Ints(sortedLabels)

	labelMap := make(map[int]int)
	for i, l := range sortedLabels {
		labelMap[l] = i
	}

	remapped := make([]int, len(labels))
	for i, l := range labels {
		remapped[i] = labelMap[l]
	}
	return remapped, labelMap
}

func FilterIndices[T any](data []T, indices []int) []T {
	result := make([]T, len(indices))
	for i, idx := range indices {
		result[i] = data[idx]
	}
	return result
}

func FilterRows(matrix [][]float64, indices []int) [][]float64 {
	result := make([][]float64, len(indices))
	for i, idx := range indices {
		result[i] = matrix[idx]
	}
	return result
}

func FilterFloat64s(data []float64, indices []int) []float64 {
	result := make([]float64, len(indices))
	for i, idx := range indices {
		result[i] = data[idx]
	}
	return result
}

func IdentifyOutliers(labels []int) (outlierLabels, inlierLabels map[int]bool) {
	counts := CountLabels(labels)
	outlierLabels = make(map[int]bool)
	inlierLabels = make(map[int]bool)

	for label, count := range counts {
		if count == 1 {
			outlierLabels[label] = true
		} else {
			inlierLabels[label] = true
		}
	}
	return outlierLabels, inlierLabels
}

func SplitByLabels(data [][]float64, labels []int, targetLabels map[int]bool) (matched [][]float64, matchedLabels []int, rest [][]float64, restLabels []int) {
	for i, l := range labels {
		if targetLabels[l] {
			matched = append(matched, data[i])
			matchedLabels = append(matchedLabels, l)
		} else {
			rest = append(rest, data[i])
			restLabels = append(restLabels, l)
		}
	}
	return
}
