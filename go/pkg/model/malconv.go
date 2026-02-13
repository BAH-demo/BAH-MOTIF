package model

import (
	"math"
	"math/rand"
)

type MalConvConfig struct {
	OutSize    int
	Channels   int
	WindowSize int
	Stride     int
	EmbdSize   int
	LogStride  *int
}

func DefaultMalConvConfig() MalConvConfig {
	return MalConvConfig{
		OutSize:    2,
		Channels:   128,
		WindowSize: 512,
		Stride:     512,
		EmbdSize:   8,
	}
}

type Embedding struct {
	Weight [][]float64
	Dim    int
}

func NewEmbedding(numEmbeddings, embeddingDim int, rng *rand.Rand) *Embedding {
	weight := make([][]float64, numEmbeddings)
	scale := 1.0 / math.Sqrt(float64(embeddingDim))
	for i := range weight {
		weight[i] = make([]float64, embeddingDim)
		if i == 0 {
			continue
		}
		for j := range weight[i] {
			weight[i][j] = rng.NormFloat64() * scale
		}
	}
	return &Embedding{Weight: weight, Dim: embeddingDim}
}

func (e *Embedding) Forward(indices []int16) [][]float64 {
	result := make([][]float64, len(indices))
	for i, idx := range indices {
		if int(idx) < len(e.Weight) {
			result[i] = make([]float64, e.Dim)
			copy(result[i], e.Weight[int(idx)])
		} else {
			result[i] = make([]float64, e.Dim)
		}
	}
	return result
}

type Conv1D struct {
	Weight [][]float64
	Bias   []float64
	InCh   int
	OutCh  int
	Kernel int
	Stride int
}

func NewConv1D(inChannels, outChannels, kernelSize, stride int, rng *rand.Rand) *Conv1D {
	scale := math.Sqrt(2.0 / float64(inChannels*kernelSize))
	weight := make([][]float64, outChannels)
	for i := range weight {
		weight[i] = make([]float64, inChannels*kernelSize)
		for j := range weight[i] {
			weight[i][j] = rng.NormFloat64() * scale
		}
	}
	bias := make([]float64, outChannels)
	return &Conv1D{
		Weight: weight,
		Bias:   bias,
		InCh:   inChannels,
		OutCh:  outChannels,
		Kernel: kernelSize,
		Stride: stride,
	}
}

func (c *Conv1D) Forward(input [][]float64) [][]float64 {
	seqLen := len(input)
	if seqLen < c.Kernel {
		return nil
	}

	outLen := (seqLen - c.Kernel) / c.Stride + 1
	output := make([][]float64, outLen)

	for i := 0; i < outLen; i++ {
		output[i] = make([]float64, c.OutCh)
		start := i * c.Stride
		for oc := 0; oc < c.OutCh; oc++ {
			sum := c.Bias[oc]
			wIdx := 0
			for k := 0; k < c.Kernel; k++ {
				for ic := 0; ic < c.InCh; ic++ {
					sum += c.Weight[oc][wIdx] * input[start+k][ic]
					wIdx++
				}
			}
			output[i][oc] = sum
		}
	}
	return output
}

type Linear struct {
	Weight [][]float64
	Bias   []float64
	InSize int
	OutSize int
}

func NewLinear(inSize, outSize int, rng *rand.Rand) *Linear {
	scale := math.Sqrt(2.0 / float64(inSize))
	weight := make([][]float64, outSize)
	for i := range weight {
		weight[i] = make([]float64, inSize)
		for j := range weight[i] {
			weight[i][j] = rng.NormFloat64() * scale
		}
	}
	bias := make([]float64, outSize)
	return &Linear{
		Weight:  weight,
		Bias:    bias,
		InSize:  inSize,
		OutSize: outSize,
	}
}

func (l *Linear) Forward(input []float64) []float64 {
	output := make([]float64, l.OutSize)
	for i := 0; i < l.OutSize; i++ {
		sum := l.Bias[i]
		for j := 0; j < l.InSize; j++ {
			sum += l.Weight[i][j] * input[j]
		}
		output[i] = sum
	}
	return output
}

type MalConv struct {
	Config MalConvConfig
	Embd   *Embedding
	Conv1  *Conv1D
	Conv2  *Conv1D
	FC1    *Linear
	FC2    *Linear
}

func NewMalConv(cfg MalConvConfig) *MalConv {
	rng := rand.New(rand.NewSource(42))

	stride := cfg.Stride
	if cfg.LogStride != nil {
		stride = 1 << uint(*cfg.LogStride)
	}

	return &MalConv{
		Config: cfg,
		Embd:   NewEmbedding(257, cfg.EmbdSize, rng),
		Conv1:  NewConv1D(cfg.EmbdSize, cfg.Channels, cfg.WindowSize, stride, rng),
		Conv2:  NewConv1D(cfg.EmbdSize, cfg.Channels, cfg.WindowSize, stride, rng),
		FC1:    NewLinear(cfg.Channels, cfg.Channels, rng),
		FC2:    NewLinear(cfg.Channels, cfg.OutSize, rng),
	}
}

func sigmoid(x float64) float64 {
	return 1.0 / (1.0 + math.Exp(-x))
}

func relu(x float64) float64 {
	if x > 0 {
		return x
	}
	return 0
}

func (m *MalConv) ProcessRange(x []int16) [][]float64 {
	embedded := m.Embd.Forward(x)

	conv1Out := m.Conv1.Forward(embedded)
	conv2Out := m.Conv2.Forward(embedded)

	if conv1Out == nil || conv2Out == nil {
		return nil
	}

	gated := make([][]float64, len(conv1Out))
	for i := range conv1Out {
		gated[i] = make([]float64, len(conv1Out[i]))
		for j := range conv1Out[i] {
			gated[i][j] = conv1Out[i][j] * sigmoid(conv2Out[i][j])
		}
	}
	return gated
}

func (m *MalConv) GlobalMaxPool(features [][]float64) []float64 {
	if len(features) == 0 {
		return make([]float64, m.Config.Channels)
	}

	channels := len(features[0])
	pooled := make([]float64, channels)
	for c := 0; c < channels; c++ {
		pooled[c] = features[0][c]
	}

	for i := 1; i < len(features); i++ {
		for c := 0; c < channels; c++ {
			if features[i][c] > pooled[c] {
				pooled[c] = features[i][c]
			}
		}
	}
	return pooled
}

func (m *MalConv) Forward(x []int16) (output, penult, postConv []float64) {
	features := m.ProcessRange(x)
	postConv = m.GlobalMaxPool(features)

	penult = make([]float64, len(postConv))
	fc1Out := m.FC1.Forward(postConv)
	for i := range fc1Out {
		penult[i] = relu(fc1Out[i])
	}

	output = m.FC2.Forward(penult)
	return output, penult, postConv
}

type HyperParamRange struct {
	Name string
	Low  int
	High int
}

func GetParams() map[string]HyperParamRange {
	return map[string]HyperParamRange{
		"channels":    {Name: "channels", Low: 32, High: 1024},
		"log_stride":  {Name: "log2_stride", Low: 2, High: 9},
		"window_size": {Name: "window_size", Low: 32, High: 512},
		"embd_size":   {Name: "embd_size", Low: 4, High: 64},
	}
}
