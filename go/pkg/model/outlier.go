package model

import (
	"math"
	"math/rand"
	"sort"
)

type OutlierDetector interface {
	Fit(X [][]float64)
	Predict(X [][]float64) []int
}

type IsolationForest struct {
	Trees       []*IsolationTree
	NumTrees    int
	MaxSamples  int
	RandomState int64
}

type IsolationTree struct {
	Left      *IsolationTree
	Right     *IsolationTree
	SplitAttr int
	SplitVal  float64
	Size      int
	IsLeaf    bool
}

func NewIsolationForest(numTrees, maxSamples int, randomState int64) *IsolationForest {
	return &IsolationForest{
		NumTrees:    numTrees,
		MaxSamples:  maxSamples,
		RandomState: randomState,
	}
}

func (ifo *IsolationForest) Fit(X [][]float64) {
	rng := rand.New(rand.NewSource(ifo.RandomState))
	maxDepth := int(math.Ceil(math.Log2(float64(ifo.MaxSamples))))
	if maxDepth < 1 {
		maxDepth = 8
	}

	ifo.Trees = make([]*IsolationTree, ifo.NumTrees)
	for i := 0; i < ifo.NumTrees; i++ {
		sample := sampleRows(X, ifo.MaxSamples, rng)
		ifo.Trees[i] = buildIsolationTree(sample, 0, maxDepth, rng)
	}
}

func (ifo *IsolationForest) Predict(X [][]float64) []int {
	n := len(X)
	scores := make([]float64, n)

	for i, x := range X {
		totalPath := 0.0
		for _, tree := range ifo.Trees {
			totalPath += float64(pathLength(x, tree, 0))
		}
		avgPath := totalPath / float64(len(ifo.Trees))
		c := averagePathLength(float64(ifo.MaxSamples))
		scores[i] = math.Pow(2, -avgPath/c)
	}

	threshold := computeThreshold(scores)
	result := make([]int, n)
	for i, s := range scores {
		if s > threshold {
			result[i] = -1
		} else {
			result[i] = 1
		}
	}
	return result
}

func buildIsolationTree(X [][]float64, depth, maxDepth int, rng *rand.Rand) *IsolationTree {
	if len(X) <= 1 || depth >= maxDepth {
		return &IsolationTree{Size: len(X), IsLeaf: true}
	}

	nFeatures := len(X[0])
	attr := rng.Intn(nFeatures)

	minVal, maxVal := X[0][attr], X[0][attr]
	for _, row := range X[1:] {
		if row[attr] < minVal {
			minVal = row[attr]
		}
		if row[attr] > maxVal {
			maxVal = row[attr]
		}
	}

	if minVal == maxVal {
		return &IsolationTree{Size: len(X), IsLeaf: true}
	}

	splitVal := minVal + rng.Float64()*(maxVal-minVal)

	var left, right [][]float64
	for _, row := range X {
		if row[attr] < splitVal {
			left = append(left, row)
		} else {
			right = append(right, row)
		}
	}

	return &IsolationTree{
		SplitAttr: attr,
		SplitVal:  splitVal,
		Left:      buildIsolationTree(left, depth+1, maxDepth, rng),
		Right:     buildIsolationTree(right, depth+1, maxDepth, rng),
		Size:      len(X),
	}
}

func pathLength(x []float64, tree *IsolationTree, depth int) int {
	if tree.IsLeaf {
		if tree.Size <= 1 {
			return depth
		}
		return depth + int(averagePathLength(float64(tree.Size)))
	}
	if x[tree.SplitAttr] < tree.SplitVal {
		return pathLength(x, tree.Left, depth+1)
	}
	return pathLength(x, tree.Right, depth+1)
}

func averagePathLength(n float64) float64 {
	if n <= 1 {
		return 0
	}
	return 2*(math.Log(n-1)+0.5772156649) - 2*(n-1)/n
}

func sampleRows(X [][]float64, n int, rng *rand.Rand) [][]float64 {
	if n >= len(X) {
		return X
	}
	indices := rng.Perm(len(X))[:n]
	result := make([][]float64, n)
	for i, idx := range indices {
		result[i] = X[idx]
	}
	return result
}

func computeThreshold(scores []float64) float64 {
	sorted := make([]float64, len(scores))
	copy(sorted, scores)
	sort.Float64s(sorted)
	idx := int(float64(len(sorted)) * 0.9)
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

type LocalOutlierFactor struct {
	K           int
	TrainData   [][]float64
	Novelty     bool
	RandomState int64
}

func NewLocalOutlierFactor(k int, novelty bool, randomState int64) *LocalOutlierFactor {
	return &LocalOutlierFactor{
		K:           k,
		Novelty:     novelty,
		RandomState: randomState,
	}
}

func (lof *LocalOutlierFactor) Fit(X [][]float64) {
	lof.TrainData = make([][]float64, len(X))
	for i, row := range X {
		lof.TrainData[i] = make([]float64, len(row))
		copy(lof.TrainData[i], row)
	}
}

func (lof *LocalOutlierFactor) Predict(X [][]float64) []int {
	scores := make([]float64, len(X))
	for i, x := range X {
		scores[i] = lof.lofScore(x)
	}

	threshold := computeThreshold(scores)
	result := make([]int, len(X))
	for i, s := range scores {
		if s > threshold {
			result[i] = -1
		} else {
			result[i] = 1
		}
	}
	return result
}

func (lof *LocalOutlierFactor) lofScore(point []float64) float64 {
	dists := make([]float64, len(lof.TrainData))
	for i, t := range lof.TrainData {
		dists[i] = euclideanDist(point, t)
	}

	kIndices := topKIndices(dists, lof.K)
	kDist := dists[kIndices[len(kIndices)-1]]

	lrdPoint := 0.0
	for _, idx := range kIndices {
		reachDist := math.Max(kDist, dists[idx])
		lrdPoint += reachDist
	}
	if lrdPoint > 0 {
		lrdPoint = float64(lof.K) / lrdPoint
	}

	lofSum := 0.0
	for _, idx := range kIndices {
		neighborDists := make([]float64, len(lof.TrainData))
		for j, t := range lof.TrainData {
			neighborDists[j] = euclideanDist(lof.TrainData[idx], t)
		}
		nKIndices := topKIndices(neighborDists, lof.K)
		nKDist := neighborDists[nKIndices[len(nKIndices)-1]]

		lrdNeighbor := 0.0
		for _, nIdx := range nKIndices {
			reachDist := math.Max(nKDist, neighborDists[nIdx])
			lrdNeighbor += reachDist
		}
		if lrdNeighbor > 0 {
			lrdNeighbor = float64(lof.K) / lrdNeighbor
		}

		if lrdPoint > 0 {
			lofSum += lrdNeighbor / lrdPoint
		}
	}
	return lofSum / float64(lof.K)
}

func euclideanDist(a, b []float64) float64 {
	sum := 0.0
	for i := range a {
		if i >= len(b) {
			break
		}
		d := a[i] - b[i]
		sum += d * d
	}
	return math.Sqrt(sum)
}

func topKIndices(dists []float64, k int) []int {
	type indexDist struct {
		idx  int
		dist float64
	}
	pairs := make([]indexDist, len(dists))
	for i, d := range dists {
		pairs[i] = indexDist{idx: i, dist: d}
	}
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].dist < pairs[j].dist
	})

	if k > len(pairs) {
		k = len(pairs)
	}
	result := make([]int, k)
	for i := 0; i < k; i++ {
		result[i] = pairs[i].idx
	}
	return result
}
