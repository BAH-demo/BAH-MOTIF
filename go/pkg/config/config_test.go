package config

import "testing"

func TestDefaultMalConvConfig(t *testing.T) {
	cfg := DefaultMalConvConfig()
	if cfg.FilterSize != 512 {
		t.Errorf("expected FilterSize=512, got %d", cfg.FilterSize)
	}
	if cfg.FilterStride != 512 {
		t.Errorf("expected FilterStride=512, got %d", cfg.FilterStride)
	}
	if cfg.EmbdSize != 8 {
		t.Errorf("expected EmbdSize=8, got %d", cfg.EmbdSize)
	}
	if cfg.NumChannels != 128 {
		t.Errorf("expected NumChannels=128, got %d", cfg.NumChannels)
	}
	if cfg.Epochs != 10 {
		t.Errorf("expected Epochs=10, got %d", cfg.Epochs)
	}
	if cfg.NonNeg {
		t.Error("expected NonNeg=false")
	}
	if cfg.BatchSize != 128 {
		t.Errorf("expected BatchSize=128, got %d", cfg.BatchSize)
	}
	if cfg.MaxLen != 16000000 {
		t.Errorf("expected MaxLen=16000000, got %d", cfg.MaxLen)
	}
}

func TestDefaultLGBMConfig(t *testing.T) {
	cfg := DefaultLGBMConfig()
	if cfg.Application != "multiclass" {
		t.Errorf("expected Application=multiclass, got %s", cfg.Application)
	}
	if cfg.Verbose != 0 {
		t.Errorf("expected Verbose=0, got %d", cfg.Verbose)
	}
}

func TestDefaultOutlierConfig(t *testing.T) {
	cfg := DefaultOutlierConfig()
	if cfg.TestSize != 0.1 {
		t.Errorf("expected TestSize=0.1, got %f", cfg.TestSize)
	}
	if cfg.RandomState != 42 {
		t.Errorf("expected RandomState=42, got %d", cfg.RandomState)
	}
}

func TestRandomState(t *testing.T) {
	if RandomState != 42 {
		t.Errorf("expected RandomState=42, got %d", RandomState)
	}
}
