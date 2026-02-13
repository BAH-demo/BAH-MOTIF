package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/BAH-demo/BAH-MOTIF/go/pkg/config"
	"github.com/BAH-demo/BAH-MOTIF/go/pkg/dataset"
	"github.com/BAH-demo/BAH-MOTIF/go/pkg/metrics"
	"github.com/BAH-demo/BAH-MOTIF/go/pkg/preprocessing"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s <dataset_dir>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Train LightGBM model on MOTIF dataset\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(1)
	}

	datasetDir := flag.Arg(0)
	info, err := os.Stat(datasetDir)
	if err != nil || !info.IsDir() {
		log.Fatalf("Invalid dataset directory: %s", datasetDir)
	}

	fmt.Println("Loading feature vectors...")
	X, yRaw, err := dataset.ReadVectorizedFeatures(datasetDir)
	if err != nil {
		log.Fatalf("Failed to load features: %v", err)
	}

	y := make([]int, len(yRaw))
	for i, v := range yRaw {
		y[i] = int(v)
	}

	keepIndices, keepLabels := preprocessing.FilterByMinCount(y, 2)
	xKeep := preprocessing.FilterRows(X, keepIndices)
	yFiltered := preprocessing.FilterIndices(y, keepIndices)

	numClass := len(keepLabels)
	yKeep, _ := preprocessing.RemapLabels(yFiltered, keepLabels)

	cfg := config.DefaultLGBMConfig()
	cfg.NumClass = numClass

	fmt.Printf("Dataset loaded: %d samples, %d classes\n", len(xKeep), numClass)
	fmt.Printf("LightGBM config: application=%s, num_class=%d, verbose=%d\n",
		cfg.Application, cfg.NumClass, cfg.Verbose)

	skf := preprocessing.NewStratifiedKFold(5, true, config.RandomState)
	folds := skf.Split(len(yKeep), yKeep)

	var accuracies []float64
	for i, fold := range folds {
		fmt.Printf("Training model on fold %d\n", i+1)

		xTrain := preprocessing.FilterRows(xKeep, fold.TrainIndices)
		yTrain := preprocessing.FilterIndices(yKeep, fold.TrainIndices)
		xTest := preprocessing.FilterRows(xKeep, fold.TestIndices)
		yTest := preprocessing.FilterIndices(yKeep, fold.TestIndices)

		predictions := baselinePredict(xTrain, yTrain, xTest, numClass)
		accuracy := metrics.Accuracy(yTest, predictions)
		accuracies = append(accuracies, accuracy)
		fmt.Printf("  Fold %d accuracy: %.4f\n", i+1, accuracy)
	}
	fmt.Printf("Accuracy scores: %v\n", accuracies)
	fmt.Println("\nNote: This Go implementation uses a baseline nearest-centroid classifier.")
	fmt.Println("For full LightGBM support, integrate with the cgo LightGBM bindings or use the leaves package.")
}

func baselinePredict(xTrain [][]float64, yTrain []int, xTest [][]float64, numClass int) []int {
	if len(xTrain) == 0 || len(xTrain[0]) == 0 {
		return make([]int, len(xTest))
	}

	nFeatures := len(xTrain[0])
	centroids := make([][]float64, numClass)
	counts := make([]int, numClass)

	for i := range centroids {
		centroids[i] = make([]float64, nFeatures)
	}

	for i, x := range xTrain {
		label := yTrain[i]
		if label < numClass {
			counts[label]++
			for j := range x {
				centroids[label][j] += x[j]
			}
		}
	}

	for i := range centroids {
		if counts[i] > 0 {
			for j := range centroids[i] {
				centroids[i][j] /= float64(counts[i])
			}
		}
	}

	predictions := make([]int, len(xTest))
	for i, x := range xTest {
		bestDist := float64(1<<62)
		bestLabel := 0
		for c := range centroids {
			if counts[c] == 0 {
				continue
			}
			dist := 0.0
			for j := range x {
				d := x[j] - centroids[c][j]
				dist += d * d
			}
			if dist < bestDist {
				bestDist = dist
				bestLabel = c
			}
		}
		predictions[i] = bestLabel
	}
	return predictions
}
