package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/BAH-demo/BAH-MOTIF/go/pkg/config"
	"github.com/BAH-demo/BAH-MOTIF/go/pkg/dataset"
	"github.com/BAH-demo/BAH-MOTIF/go/pkg/metrics"
	"github.com/BAH-demo/BAH-MOTIF/go/pkg/model"
	"github.com/BAH-demo/BAH-MOTIF/go/pkg/preprocessing"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s <dataset_dir>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Train outlier detection models on MOTIF dataset\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(1)
	}

	datasetDir := flag.Arg(0)
	if info, err := os.Stat(datasetDir); err != nil || !info.IsDir() {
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

	outlierLabels, _ := preprocessing.IdentifyOutliers(y)

	xOutliers, _, xInliers, yInliers := preprocessing.SplitByLabels(X, y, outlierLabels)

	cfg := config.DefaultOutlierConfig()
	xTrain, xTest, _, yTest := preprocessing.TrainTestSplit(xInliers, yInliers, cfg.TestSize, int64(cfg.RandomState))

	xTestFull := append(xTest, xOutliers...)
	yTestFull := make([]int, len(yTest)+len(xOutliers))
	for i := range yTest {
		yTestFull[i] = 1
	}
	for i := range xOutliers {
		yTestFull[len(yTest)+i] = -1
	}

	xTestFull, yTestFull = shuffleTestData(xTestFull, yTestFull, int64(cfg.RandomState))

	fmt.Printf("Training data: %d samples\n", len(xTrain))
	fmt.Printf("Test data: %d samples (%d inliers, %d outliers)\n",
		len(xTestFull), len(yTest), len(xOutliers))

	maxSamples := len(xTrain)
	if maxSamples > 256 {
		maxSamples = 256
	}

	type detectorEntry struct {
		name     string
		detector model.OutlierDetector
	}

	detectors := []detectorEntry{
		{"Isolation Forest", model.NewIsolationForest(100, maxSamples, int64(cfg.RandomState))},
		{"Local Outlier Factor", model.NewLocalOutlierFactor(20, true, int64(cfg.RandomState))},
	}

	for _, d := range detectors {
		fmt.Printf("Training %s...\n", d.name)
		d.detector.Fit(xTrain)
		predictions := d.detector.Predict(xTestFull)
		result := metrics.PrecisionRecallF1(yTestFull, predictions, -1)
		fmt.Printf("Precision, Recall, F1 of %s: %.4f, %.4f, %.4f\n",
			d.name, result.Precision, result.Recall, result.F1)
	}

	fmt.Println("\nNote: This Go implementation provides Isolation Forest and LOF.")
	fmt.Println("One-Class SVM requires a dedicated SVM library (e.g., libsvm bindings).")
}

func shuffleTestData(X [][]float64, y []int, seed int64) ([][]float64, []int) {
	return preprocessing.ShuffleData(X, y, seed)
}
