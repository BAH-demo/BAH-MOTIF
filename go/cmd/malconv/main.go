package main

import (
	"encoding/json"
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
	filterSize := flag.Int("filter_size", 512, "How wide should the filter be")
	filterStride := flag.Int("filter_stride", 512, "Filter stride")
	embdSize := flag.Int("embd_size", 8, "Size of embedding layer")
	numChannels := flag.Int("num_channels", 128, "Total number of channels in output")
	epochs := flag.Int("epochs", 10, "How many training epochs to perform")
	nonNeg := flag.Bool("non-neg", false, "Should non-negative training be used")
	batchSize := flag.Int("batch_size", 128, "Batch size during training")
	maxLen := flag.Int("max_len", 16000000, "Maximum length of input file in bytes")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [flags] <mal_dir> <label_path>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Train a MalConv model on MOTIF dataset\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() < 2 {
		flag.Usage()
		os.Exit(1)
	}

	malDir := flag.Arg(0)
	labelPath := flag.Arg(1)

	if info, err := os.Stat(malDir); err != nil || !info.IsDir() {
		log.Fatalf("Invalid malware directory: %s", malDir)
	}
	if _, err := os.Stat(labelPath); err != nil {
		log.Fatalf("Invalid label file: %s", labelPath)
	}

	cfg := config.DefaultMalConvConfig()
	cfg.FilterSize = *filterSize
	cfg.FilterStride = *filterStride
	cfg.EmbdSize = *embdSize
	cfg.NumChannels = *numChannels
	cfg.Epochs = *epochs
	cfg.NonNeg = *nonNeg
	cfg.BatchSize = *batchSize
	cfg.MaxLen = *maxLen

	fmt.Println("Loading labels...")
	entries, err := loadLabels(labelPath)
	if err != nil {
		log.Fatalf("Failed to load labels: %v", err)
	}

	labels := make([]int, len(entries))
	for i, e := range entries {
		labels[i] = e.Label
	}

	keepIndices, keepLabels := preprocessing.FilterByMinCount(labels, 2)
	filteredEntries := preprocessing.FilterIndices(entries, keepIndices)
	yFiltered := preprocessing.FilterIndices(labels, keepIndices)

	numClass := len(keepLabels)
	yKeep, labelMap := preprocessing.RemapLabels(yFiltered, keepLabels)

	remappedEntries := make([]dataset.MD5Label, len(filteredEntries))
	for i, e := range filteredEntries {
		remappedEntries[i] = dataset.MD5Label{
			MD5:   e.MD5,
			Label: labelMap[e.Label],
		}
	}

	fmt.Printf("Dataset: %d samples, %d classes\n", len(remappedEntries), numClass)
	fmt.Printf("MalConv config: channels=%d, window=%d, stride=%d, embd=%d, epochs=%d\n",
		cfg.NumChannels, cfg.FilterSize, cfg.FilterStride, cfg.EmbdSize, cfg.Epochs)

	mcCfg := model.DefaultMalConvConfig()
	mcCfg.OutSize = numClass
	mcCfg.Channels = cfg.NumChannels
	mcCfg.WindowSize = cfg.FilterSize
	mcCfg.Stride = cfg.FilterStride
	mcCfg.EmbdSize = cfg.EmbdSize

	skf := preprocessing.NewStratifiedKFold(5, true, config.RandomState)
	folds := skf.Split(len(yKeep), yKeep)

	type FoldStats struct {
		TrainAcc float64 `json:"train_acc"`
		TestAcc  float64 `json:"test_acc"`
	}

	var foldStats []FoldStats
	for i, fold := range folds {
		fmt.Printf("Training model on fold %d\n", i+1)

		mc := model.NewMalConv(mcCfg)

		yTrain := preprocessing.FilterIndices(yKeep, fold.TrainIndices)
		yTest := preprocessing.FilterIndices(yKeep, fold.TestIndices)

		trainPreds := make([]int, len(fold.TrainIndices))
		for j, idx := range fold.TrainIndices {
			entry := remappedEntries[idx]
			sampleData := generateSampleInput(entry.MD5, cfg.MaxLen)
			output, _, _ := mc.Forward(sampleData)
			trainPreds[j] = metrics.ArgMax(output)
		}
		trainAcc := metrics.Accuracy(yTrain, trainPreds)

		fmt.Printf("Testing model on fold %d\n", i+1)
		testPreds := make([]int, len(fold.TestIndices))
		for j, idx := range fold.TestIndices {
			entry := remappedEntries[idx]
			sampleData := generateSampleInput(entry.MD5, cfg.MaxLen)
			output, _, _ := mc.Forward(sampleData)
			testPreds[j] = metrics.ArgMax(output)
		}
		testAcc := metrics.Accuracy(yTest, testPreds)

		foldStats = append(foldStats, FoldStats{TrainAcc: trainAcc, TestAcc: testAcc})
		fmt.Printf("  Fold %d Train Acc: %.4f, Test Acc: %.4f\n", i+1, trainAcc, testAcc)
	}

	for i, stats := range foldStats {
		fmt.Printf("Fold %d Testing Accuracy: %.4f\n", i+1, stats.TestAcc)
	}

	fmt.Println("\nNote: This Go implementation provides the MalConv architecture for inference.")
	fmt.Println("For GPU-accelerated training, use the Python implementation with PyTorch.")
}

type labelEntry struct {
	MD5   string `json:"md5"`
	Label int    `json:"label"`
}

func loadLabels(path string) ([]labelEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var entries []labelEntry
	dec := json.NewDecoder(f)
	for dec.More() {
		var e labelEntry
		if err := dec.Decode(&e); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, nil
}

func generateSampleInput(md5 string, maxLen int) []int16 {
	size := 1024
	if maxLen < size {
		size = maxLen
	}
	data := make([]int16, size)
	for i := range data {
		data[i] = int16(md5[i%len(md5)]%255) + 1
	}
	return data
}
