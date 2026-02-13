package config

type MalConvConfig struct {
	FilterSize   int
	FilterStride int
	EmbdSize     int
	NumChannels  int
	Epochs       int
	NonNeg       bool
	BatchSize    int
	MaxLen       int
	GPUs         []int
}

func DefaultMalConvConfig() MalConvConfig {
	return MalConvConfig{
		FilterSize:   512,
		FilterStride: 512,
		EmbdSize:     8,
		NumChannels:  128,
		Epochs:       10,
		NonNeg:       false,
		BatchSize:    128,
		MaxLen:       16000000,
	}
}

type LGBMConfig struct {
	Application string
	NumClass    int
	Verbose     int
}

func DefaultLGBMConfig() LGBMConfig {
	return LGBMConfig{
		Application: "multiclass",
		Verbose:     0,
	}
}

type OutlierConfig struct {
	TestSize    float64
	RandomState int
}

func DefaultOutlierConfig() OutlierConfig {
	return OutlierConfig{
		TestSize:    0.1,
		RandomState: 42,
	}
}

const RandomState = 42
