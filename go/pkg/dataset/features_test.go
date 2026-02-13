package dataset

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestReadVectorizedFeatures(t *testing.T) {
	tmpDir := t.TempDir()

	numSamples := 3
	numFeatures := 2381
	xData := make([]byte, numSamples*numFeatures*8)
	for i := 0; i < numSamples*numFeatures; i++ {
		bits := math.Float64bits(float64(i) * 0.01)
		binary.LittleEndian.PutUint64(xData[i*8:], bits)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "X_train.dat"), xData, 0644); err != nil {
		t.Fatal(err)
	}

	yData := make([]byte, numSamples*8)
	for i := 0; i < numSamples; i++ {
		bits := math.Float64bits(float64(i))
		binary.LittleEndian.PutUint64(yData[i*8:], bits)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "y_train.dat"), yData, 0644); err != nil {
		t.Fatal(err)
	}

	X, y, err := ReadVectorizedFeatures(tmpDir)
	if err != nil {
		t.Fatalf("ReadVectorizedFeatures failed: %v", err)
	}

	if len(X) != numSamples {
		t.Errorf("expected %d samples, got %d", numSamples, len(X))
	}
	if len(X[0]) != numFeatures {
		t.Errorf("expected %d features, got %d", numFeatures, len(X[0]))
	}
	if len(y) != numSamples {
		t.Errorf("expected %d labels, got %d", numSamples, len(y))
	}

	if math.Abs(X[0][0]) > 1e-10 {
		t.Errorf("expected X[0][0]=0, got %f", X[0][0])
	}
	if math.Abs(y[0]) > 1e-10 {
		t.Errorf("expected y[0]=0, got %f", y[0])
	}
	if math.Abs(y[1]-1.0) > 1e-10 {
		t.Errorf("expected y[1]=1, got %f", y[1])
	}
}

func TestReadVectorizedFeaturesFileNotFound(t *testing.T) {
	_, _, err := ReadVectorizedFeatures("/nonexistent/dir")
	if err == nil {
		t.Error("expected error for nonexistent directory")
	}
}
