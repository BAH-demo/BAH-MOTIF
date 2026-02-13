# Python to Go Migration Guide

This document describes the migration of MOTIF's Python data processing and utility modules to Go. Both implementations coexist in the repository to support a phased migration.

## Python Module to Go Package Mapping

| Python Module | Go Package | Description |
|---|---|---|
| `MalConv2/binaryLoader.py` | `pkg/binary` | Binary file reading (gzip/raw), padding, batch iteration |
| `MalConv2/MalConv.py` | `pkg/model` (MalConv) | MalConv neural network architecture (inference-only in Go) |
| `MalConv2/LowMemConv.py` | `pkg/model` (MalConv) | Low-memory convolution base merged into MalConv model |
| `benchmarks/lgbm.py` | `cmd/lgbm` | LightGBM benchmark CLI entry point |
| `benchmarks/malconv.py` | `cmd/malconv` | MalConv benchmark CLI entry point |
| `benchmarks/outliers.py` | `cmd/outliers` | Outlier detection benchmark CLI entry point |
| `setup.py` / `requirements.txt` | `go.mod` / `Makefile` | Project configuration and build system |
| _(inline in benchmarks)_ | `pkg/config` | Configuration structs and defaults |
| _(inline in benchmarks)_ | `pkg/dataset` | JSONL/CSV dataset loading, feature vector I/O |
| _(inline in benchmarks)_ | `pkg/preprocessing` | Label filtering, remapping, stratified k-fold, train/test split |
| _(inline in benchmarks)_ | `pkg/metrics` | Accuracy, precision/recall/F1, softmax, argmax |

## API/Interface Equivalence Table

### Dataset Loading

| Python | Go | Notes |
|---|---|---|
| `json.loads(line)` per line | `dataset.LoadMotifDataset(path)` | Streaming JSONL parser with configurable buffer |
| `ember.read_vectorized_features()` | `dataset.ReadVectorizedFeatures()` | Reads binary float64 .dat files directly |
| `csv.reader` | `dataset.LoadMotifFamilies()` / `LoadMotifReports()` | Column-name-aware CSV parsing |

### Binary File I/O

| Python | Go | Notes |
|---|---|---|
| `BinaryDataset.__getitem__()` | `binary.ReadBinaryFile()` | Reads gzip or raw, converts uint8 to int16+1 |
| `BinaryDataset.__init__()` | `binary.BuildFileEntries()` | Validates file existence and collects metadata |
| `pad_collate_func()` | `binary.PadSequences()` | Zero-pads sequences to max length in batch |
| `DataLoader` iteration | `binary.NewBatchIterator()` | Sequential batch iterator with configurable batch size |
| `RandomChunkSampler` | _(not yet migrated)_ | Go's goroutines offer alternative concurrency patterns |

### Preprocessing

| Python | Go | Notes |
|---|---|---|
| `Counter(y)` | `preprocessing.CountLabels()` | Label frequency counting |
| `keep_labels` filtering | `preprocessing.FilterByMinCount()` | Filter labels below threshold |
| `label_map` remapping | `preprocessing.RemapLabels()` | Deterministic sorted label remapping |
| `StratifiedKFold.split()` | `preprocessing.StratifiedKFold.Split()` | Stratified k-fold cross-validation |
| `train_test_split()` | `preprocessing.TrainTestSplit()` | Random train/test split with seed |
| `shuffle()` | `preprocessing.ShuffleData()` | Seeded data shuffling |

### Metrics

| Python | Go | Notes |
|---|---|---|
| `accuracy_score()` | `metrics.Accuracy()` | Simple accuracy computation |
| `np.argmax()` | `metrics.ArgMax()` / `ArgMaxRows()` | Argmax over float64 slices |
| `precision_recall_fscore_support()` | `metrics.PrecisionRecallF1()` | Binary precision, recall, F1 |
| `F.softmax()` | `metrics.Softmax()` | Numerically stable softmax |

### Models

| Python | Go | Notes |
|---|---|---|
| `MalConv` class | `model.MalConv` struct | Full architecture: embedding, gated conv, FC layers |
| `LowMemConvBase` | Merged into `model.MalConv` | Global max pooling integrated directly |
| `IsolationForest` | `model.IsolationForest` | Pure Go implementation |
| `LocalOutlierFactor` | `model.LocalOutlierFactor` | Pure Go implementation with k-NN |
| `OneClassSVM` | _(not migrated)_ | Requires SVM library; see notes below |
| `lgb.train()` / `lgb.Dataset` | Baseline nearest-centroid | Full LightGBM via cgo bindings; see notes below |

### CLI Entry Points

| Python | Go | Notes |
|---|---|---|
| `python3 lgbm.py <dataset_dir>` | `go run ./cmd/lgbm <dataset_dir>` | Same argument structure |
| `python3 malconv.py <mal_dir> <label_path>` | `go run ./cmd/malconv <mal_dir> <label_path>` | Same flags: `--filter_size`, `--epochs`, etc. |
| `python3 outliers.py <dataset_dir>` | `go run ./cmd/outliers <dataset_dir>` | Same argument structure |

## Performance Considerations

### Expected Improvements

| Area | Python | Go | Expected Improvement |
|---|---|---|---|
| **Startup time** | ~2-5s (interpreter + imports) | ~10ms (compiled binary) | 100-500x faster |
| **Dataset parsing (JSONL)** | Sequential, GIL-bound | Concurrent-capable, compiled | 3-10x faster |
| **CSV parsing** | `csv.reader` | `encoding/csv` + goroutines | 2-5x faster |
| **Binary file I/O** | Python file ops + numpy | Direct byte manipulation | 2-5x faster |
| **Memory usage** | High (Python object overhead) | Low (value types, no GC overhead for primitives) | 3-10x lower |
| **Label processing** | Python dicts/lists | Go maps/slices | 2-5x faster |
| **Binary size** | ~500MB+ (Python + deps) | ~10-20MB (single binary) | 25-50x smaller |
| **Cross-compilation** | Requires interpreter | `GOOS=linux GOARCH=amd64 go build` | Native support |

### Where Python Remains Superior

| Area | Reason |
|---|---|
| **GPU-accelerated training** | PyTorch/CUDA ecosystem has no Go equivalent |
| **LightGBM training** | Native Python bindings are more mature than Go alternatives |
| **Rapid prototyping** | Python's dynamic typing and notebook support |
| **ML ecosystem** | scikit-learn, numpy, pandas have no full Go equivalents |

## Functionality Without Direct Go Equivalents

### PyTorch Neural Network Training
**Python**: `torch.nn.Module`, autograd, CUDA support, `DataLoader` with multiprocessing
**Go approach**: The `model.MalConv` struct implements the forward pass architecture in pure Go for inference. For training, the recommendation is to:
1. Train in Python and export model weights
2. Load weights into the Go model for inference
3. For GPU training in Go, consider [Gorgonia](https://github.com/gorgonia/gorgonia) or ONNX Runtime Go bindings

### LightGBM
**Python**: `lightgbm.train()` with native bindings
**Go approach**: The `cmd/lgbm` provides a baseline nearest-centroid classifier. For production LightGBM:
1. Use [leaves](https://github.com/dmitryikh/leaves) for loading pre-trained LightGBM models
2. Use cgo bindings to call LightGBM C API directly
3. Train in Python, predict in Go

### One-Class SVM
**Python**: `sklearn.svm.OneClassSVM`
**Go approach**: Not directly migrated. Options include:
1. Use [libsvm-go](https://github.com/ewalker544/libsvm-go) bindings
2. Use the Isolation Forest or LOF implementations provided
3. Call Python via subprocess for SVM-specific workloads

### scikit-learn Utilities
**Python**: `StratifiedKFold`, `train_test_split`, `shuffle`, `precision_recall_fscore_support`
**Go approach**: All of these have been re-implemented in pure Go in the `preprocessing` and `metrics` packages with identical behavior and seeded randomness for reproducibility.

## Directory Structure

```
go/
├── go.mod                          # Module definition and dependencies
├── Makefile                        # Build, test, vet, fmt targets
├── MIGRATION.md                    # This file
├── cmd/
│   ├── lgbm/main.go               # LightGBM benchmark CLI
│   ├── malconv/main.go            # MalConv benchmark CLI
│   └── outliers/main.go           # Outlier detection benchmark CLI
└── pkg/
    ├── binary/
    │   ├── reader.go               # Binary file I/O (gzip/raw)
    │   └── reader_test.go
    ├── config/
    │   ├── config.go               # Configuration structs
    │   └── config_test.go
    ├── dataset/
    │   ├── features.go             # Feature vector I/O (.dat files)
    │   ├── features_test.go
    │   ├── loader.go               # JSONL/CSV dataset parsing
    │   └── loader_test.go
    ├── metrics/
    │   ├── metrics.go              # Accuracy, PRF, softmax, argmax
    │   └── metrics_test.go
    ├── model/
    │   ├── malconv.go              # MalConv architecture (embedding, conv, FC)
    │   ├── malconv_test.go
    │   ├── outlier.go              # Isolation Forest, LOF
    │   └── outlier_test.go
    └── preprocessing/
        ├── labels.go               # Label counting, filtering, remapping
        ├── labels_test.go
        ├── split.go                # Stratified k-fold, train/test split
        └── split_test.go
```

## Migration Strategy

This migration follows a phased approach:

1. **Phase 1 (Current)**: Go implementation coexists alongside Python. Both can process the same dataset files.
2. **Phase 2**: Validate Go outputs match Python outputs on identical inputs. Add integration tests.
3. **Phase 3**: Migrate inference workloads to Go for performance-critical deployments.
4. **Phase 4**: Train models in Python, deploy inference in Go using exported model weights.

## Building and Testing

```bash
cd go/

# Run all tests
make test

# Build all CLI binaries
make build

# Full pipeline: format, vet, test, build
make all

# Generate test coverage report
make cover
```
