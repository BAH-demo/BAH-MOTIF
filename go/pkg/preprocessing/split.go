package preprocessing

import (
	"math"
	"math/rand"
	"sort"
)

type StratifiedKFold struct {
	NSplits     int
	Shuffle     bool
	RandomState int64
}

func NewStratifiedKFold(nSplits int, shuffle bool, randomState int64) *StratifiedKFold {
	return &StratifiedKFold{
		NSplits:     nSplits,
		Shuffle:     shuffle,
		RandomState: randomState,
	}
}

type FoldIndices struct {
	TrainIndices []int
	TestIndices  []int
}

func (skf *StratifiedKFold) Split(n int, labels []int) []FoldIndices {
	rng := rand.New(rand.NewSource(skf.RandomState))

	labelIndices := make(map[int][]int)
	for i, l := range labels {
		labelIndices[l] = append(labelIndices[l], i)
	}

	sortedLabels := make([]int, 0, len(labelIndices))
	for l := range labelIndices {
		sortedLabels = append(sortedLabels, l)
	}
	sort.Ints(sortedLabels)

	if skf.Shuffle {
		for _, indices := range labelIndices {
			rng.Shuffle(len(indices), func(i, j int) {
				indices[i], indices[j] = indices[j], indices[i]
			})
		}
	}

	foldAssignment := make([]int, n)
	for _, label := range sortedLabels {
		indices := labelIndices[label]
		foldSizes := computeFoldSizes(len(indices), skf.NSplits)
		current := 0
		for fold, size := range foldSizes {
			for j := current; j < current+size; j++ {
				foldAssignment[indices[j]] = fold
			}
			current += size
		}
	}

	folds := make([]FoldIndices, skf.NSplits)
	for fold := 0; fold < skf.NSplits; fold++ {
		var trainIdx, testIdx []int
		for i := 0; i < n; i++ {
			if foldAssignment[i] == fold {
				testIdx = append(testIdx, i)
			} else {
				trainIdx = append(trainIdx, i)
			}
		}
		folds[fold] = FoldIndices{
			TrainIndices: trainIdx,
			TestIndices:  testIdx,
		}
	}
	return folds
}

func computeFoldSizes(n, nSplits int) []int {
	sizes := make([]int, nSplits)
	base := n / nSplits
	remainder := n % nSplits
	for i := range sizes {
		sizes[i] = base
		if i < remainder {
			sizes[i]++
		}
	}
	return sizes
}

func TrainTestSplit(X [][]float64, y []int, testSize float64, randomState int64) (xTrain, xTest [][]float64, yTrain, yTest []int) {
	rng := rand.New(rand.NewSource(randomState))
	n := len(X)
	nTest := int(math.Round(float64(n) * testSize))
	nTrain := n - nTest

	indices := make([]int, n)
	for i := range indices {
		indices[i] = i
	}
	rng.Shuffle(n, func(i, j int) {
		indices[i], indices[j] = indices[j], indices[i]
	})

	trainIndices := indices[:nTrain]
	testIndices := indices[nTrain:]

	xTrain = make([][]float64, nTrain)
	yTrain = make([]int, nTrain)
	for i, idx := range trainIndices {
		xTrain[i] = X[idx]
		yTrain[i] = y[idx]
	}

	xTest = make([][]float64, nTest)
	yTest = make([]int, nTest)
	for i, idx := range testIndices {
		xTest[i] = X[idx]
		yTest[i] = y[idx]
	}
	return
}

func ShuffleData(X [][]float64, y []int, randomState int64) ([][]float64, []int) {
	rng := rand.New(rand.NewSource(randomState))
	n := len(X)
	indices := make([]int, n)
	for i := range indices {
		indices[i] = i
	}
	rng.Shuffle(n, func(i, j int) {
		indices[i], indices[j] = indices[j], indices[i]
	})

	xShuffled := make([][]float64, n)
	yShuffled := make([]int, n)
	for i, idx := range indices {
		xShuffled[i] = X[idx]
		yShuffled[i] = y[idx]
	}
	return xShuffled, yShuffled
}
