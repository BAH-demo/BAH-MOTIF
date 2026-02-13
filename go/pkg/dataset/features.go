package dataset

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

func ReadVectorizedFeatures(datasetDir string) ([][]float64, []float64, error) {
	X, err := readFloat64Matrix(filepath.Join(datasetDir, "X_train.dat"))
	if err != nil {
		return nil, nil, fmt.Errorf("reading X_train.dat: %w", err)
	}
	y, err := readFloat64Vector(filepath.Join(datasetDir, "y_train.dat"))
	if err != nil {
		return nil, nil, fmt.Errorf("reading y_train.dat: %w", err)
	}
	return X, y, nil
}

func readFloat64Matrix(path string) ([][]float64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading file %s: %w", path, err)
	}

	numFloats := len(data) / 8
	if numFloats == 0 {
		return nil, fmt.Errorf("empty feature file: %s", path)
	}

	flat := make([]float64, numFloats)
	for i := range flat {
		bits := binary.LittleEndian.Uint64(data[i*8 : (i+1)*8])
		flat[i] = math.Float64frombits(bits)
	}

	numFeatures := 2381
	numSamples := numFloats / numFeatures
	if numSamples == 0 {
		numFeatures = numFloats
		numSamples = 1
	}

	matrix := make([][]float64, numSamples)
	for i := range matrix {
		start := i * numFeatures
		end := start + numFeatures
		if end > len(flat) {
			end = len(flat)
		}
		row := make([]float64, end-start)
		copy(row, flat[start:end])
		matrix[i] = row
	}
	return matrix, nil
}

func readFloat64Vector(path string) ([]float64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading file %s: %w", path, err)
	}

	numFloats := len(data) / 8
	vec := make([]float64, numFloats)
	for i := range vec {
		bits := binary.LittleEndian.Uint64(data[i*8 : (i+1)*8])
		vec[i] = math.Float64frombits(bits)
	}
	return vec, nil
}
