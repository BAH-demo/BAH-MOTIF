package model

import (
	"math"
	"testing"
)

func TestDefaultMalConvConfig(t *testing.T) {
	cfg := DefaultMalConvConfig()
	if cfg.OutSize != 2 {
		t.Errorf("expected OutSize=2, got %d", cfg.OutSize)
	}
	if cfg.Channels != 128 {
		t.Errorf("expected Channels=128, got %d", cfg.Channels)
	}
	if cfg.WindowSize != 512 {
		t.Errorf("expected WindowSize=512, got %d", cfg.WindowSize)
	}
	if cfg.Stride != 512 {
		t.Errorf("expected Stride=512, got %d", cfg.Stride)
	}
	if cfg.EmbdSize != 8 {
		t.Errorf("expected EmbdSize=8, got %d", cfg.EmbdSize)
	}
}

func TestNewMalConv(t *testing.T) {
	cfg := DefaultMalConvConfig()
	mc := NewMalConv(cfg)

	if mc.Embd == nil {
		t.Fatal("embedding should not be nil")
	}
	if mc.Conv1 == nil {
		t.Fatal("conv1 should not be nil")
	}
	if mc.Conv2 == nil {
		t.Fatal("conv2 should not be nil")
	}
	if mc.FC1 == nil {
		t.Fatal("fc1 should not be nil")
	}
	if mc.FC2 == nil {
		t.Fatal("fc2 should not be nil")
	}
}

func TestMalConvForward(t *testing.T) {
	cfg := MalConvConfig{
		OutSize:    3,
		Channels:   16,
		WindowSize: 8,
		Stride:     4,
		EmbdSize:   4,
	}
	mc := NewMalConv(cfg)

	input := make([]int16, 32)
	for i := range input {
		input[i] = int16(i%256) + 1
	}

	output, penult, postConv := mc.Forward(input)

	if len(output) != cfg.OutSize {
		t.Errorf("output size: expected %d, got %d", cfg.OutSize, len(output))
	}
	if len(penult) != cfg.Channels {
		t.Errorf("penult size: expected %d, got %d", cfg.Channels, len(penult))
	}
	if len(postConv) != cfg.Channels {
		t.Errorf("postConv size: expected %d, got %d", cfg.Channels, len(postConv))
	}

	for _, v := range output {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatal("output contains NaN or Inf")
		}
	}
}

func TestMalConvLogStride(t *testing.T) {
	logStride := 3
	cfg := MalConvConfig{
		OutSize:    2,
		Channels:   16,
		WindowSize: 8,
		Stride:     4,
		EmbdSize:   4,
		LogStride:  &logStride,
	}
	mc := NewMalConv(cfg)

	if mc.Conv1.Stride != 8 {
		t.Errorf("expected stride=8 (2^3), got %d", mc.Conv1.Stride)
	}
}

func TestEmbeddingForward(t *testing.T) {
	cfg := DefaultMalConvConfig()
	mc := NewMalConv(cfg)

	indices := []int16{0, 1, 2, 256}
	result := mc.Embd.Forward(indices)

	if len(result) != 4 {
		t.Fatalf("expected 4 embeddings, got %d", len(result))
	}

	for j := range result[0] {
		if result[0][j] != 0 {
			t.Error("padding index 0 should have zero embedding")
			break
		}
	}
}

func TestGlobalMaxPool(t *testing.T) {
	cfg := MalConvConfig{Channels: 3}
	mc := &MalConv{Config: cfg}

	features := [][]float64{
		{1.0, 5.0, 3.0},
		{4.0, 2.0, 6.0},
		{7.0, 1.0, 2.0},
	}

	pooled := mc.GlobalMaxPool(features)

	expected := []float64{7.0, 5.0, 6.0}
	for i, v := range pooled {
		if v != expected[i] {
			t.Errorf("pooled[%d]: expected %f, got %f", i, expected[i], v)
		}
	}
}

func TestGlobalMaxPoolEmpty(t *testing.T) {
	cfg := MalConvConfig{Channels: 3}
	mc := &MalConv{Config: cfg}

	pooled := mc.GlobalMaxPool(nil)
	if len(pooled) != 3 {
		t.Errorf("expected 3 channels for empty input, got %d", len(pooled))
	}
}

func TestGetParams(t *testing.T) {
	params := GetParams()

	if _, ok := params["channels"]; !ok {
		t.Error("missing channels param")
	}
	if _, ok := params["log_stride"]; !ok {
		t.Error("missing log_stride param")
	}
	if _, ok := params["window_size"]; !ok {
		t.Error("missing window_size param")
	}
	if _, ok := params["embd_size"]; !ok {
		t.Error("missing embd_size param")
	}

	ch := params["channels"]
	if ch.Low != 32 || ch.High != 1024 {
		t.Errorf("channels range: expected [32,1024], got [%d,%d]", ch.Low, ch.High)
	}
}

func TestConv1DForward(t *testing.T) {
	cfg := MalConvConfig{
		OutSize:    2,
		Channels:   4,
		WindowSize: 3,
		Stride:     1,
		EmbdSize:   2,
	}
	mc := NewMalConv(cfg)

	input := [][]float64{
		{1.0, 0.5},
		{0.5, 1.0},
		{1.0, 1.0},
		{0.0, 0.5},
		{0.5, 0.0},
	}

	result := mc.Conv1.Forward(input)
	expectedLen := (5 - 3) / 1 + 1
	if len(result) != expectedLen {
		t.Errorf("expected output length %d, got %d", expectedLen, len(result))
	}
	if len(result[0]) != 4 {
		t.Errorf("expected 4 channels, got %d", len(result[0]))
	}
}

func TestConv1DForwardTooShort(t *testing.T) {
	cfg := MalConvConfig{
		Channels:   4,
		WindowSize: 5,
		Stride:     1,
		EmbdSize:   2,
	}
	mc := NewMalConv(cfg)

	input := [][]float64{
		{1.0, 0.5},
		{0.5, 1.0},
	}

	result := mc.Conv1.Forward(input)
	if result != nil {
		t.Error("expected nil for input shorter than kernel")
	}
}

func TestLinearForward(t *testing.T) {
	cfg := MalConvConfig{
		Channels: 4,
		OutSize:  2,
	}
	mc := NewMalConv(cfg)

	input := []float64{1.0, 2.0, 3.0, 4.0}
	result := mc.FC2.Forward(input)
	if len(result) != 2 {
		t.Errorf("expected 2 outputs, got %d", len(result))
	}
}

func TestSigmoid(t *testing.T) {
	if math.Abs(sigmoid(0)-0.5) > 1e-10 {
		t.Errorf("sigmoid(0) should be 0.5, got %f", sigmoid(0))
	}
	if sigmoid(100) < 0.99 {
		t.Errorf("sigmoid(100) should be ~1.0, got %f", sigmoid(100))
	}
	if sigmoid(-100) > 0.01 {
		t.Errorf("sigmoid(-100) should be ~0.0, got %f", sigmoid(-100))
	}
}

func TestRelu(t *testing.T) {
	if relu(5.0) != 5.0 {
		t.Errorf("relu(5) should be 5, got %f", relu(5.0))
	}
	if relu(-5.0) != 0.0 {
		t.Errorf("relu(-5) should be 0, got %f", relu(-5.0))
	}
	if relu(0.0) != 0.0 {
		t.Errorf("relu(0) should be 0, got %f", relu(0.0))
	}
}
