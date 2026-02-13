package binary

import (
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const DefaultMaxLen = 4000000

type FileEntry struct {
	Path     string
	Label    int
	FileSize int64
}

func BuildFileEntries(malDir string, md5Labels []struct{ MD5 string; Label int }) ([]FileEntry, error) {
	var entries []FileEntry
	for _, ml := range md5Labels {
		fp := filepath.Join(malDir, fmt.Sprintf("MOTIF_%s", ml.MD5))
		info, err := os.Stat(fp)
		if err != nil {
			return nil, fmt.Errorf("file not found: %s", fp)
		}
		entries = append(entries, FileEntry{
			Path:     fp,
			Label:    ml.Label,
			FileSize: info.Size(),
		})
	}
	return entries, nil
}

func ReadBinaryFile(path string, maxLen int) ([]int16, error) {
	if maxLen <= 0 {
		maxLen = DefaultMaxLen
	}

	data, err := readWithGzip(path, maxLen)
	if err != nil {
		data, err = readRaw(path, maxLen)
		if err != nil {
			return nil, fmt.Errorf("reading binary file %s: %w", path, err)
		}
	}

	result := make([]int16, len(data))
	for i, b := range data {
		result[i] = int16(b) + 1
	}
	return result, nil
}

func readWithGzip(path string, maxLen int) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer gz.Close()

	buf := make([]byte, maxLen)
	n, err := io.ReadFull(gz, buf)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return nil, err
	}
	return buf[:n], nil
}

func readRaw(path string, maxLen int) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	buf := make([]byte, maxLen)
	n, err := io.ReadFull(f, buf)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return nil, err
	}
	return buf[:n], nil
}

func PadSequences(sequences [][]int16) [][]int16 {
	maxLen := 0
	for _, seq := range sequences {
		if len(seq) > maxLen {
			maxLen = len(seq)
		}
	}

	padded := make([][]int16, len(sequences))
	for i, seq := range sequences {
		if len(seq) < maxLen {
			padded[i] = make([]int16, maxLen)
			copy(padded[i], seq)
		} else {
			padded[i] = seq
		}
	}
	return padded
}

type Batch struct {
	X      [][]int16
	Labels []int
}

type BatchIterator struct {
	entries   []FileEntry
	batchSize int
	maxLen    int
	index     int
}

func NewBatchIterator(entries []FileEntry, batchSize, maxLen int) *BatchIterator {
	return &BatchIterator{
		entries:   entries,
		batchSize: batchSize,
		maxLen:    maxLen,
	}
}

func (bi *BatchIterator) Next() (*Batch, bool) {
	if bi.index >= len(bi.entries) {
		return nil, false
	}

	end := bi.index + bi.batchSize
	if end > len(bi.entries) {
		end = len(bi.entries)
	}

	batchEntries := bi.entries[bi.index:end]
	bi.index = end

	var sequences [][]int16
	var labels []int
	for _, entry := range batchEntries {
		data, err := ReadBinaryFile(entry.Path, bi.maxLen)
		if err != nil {
			continue
		}
		sequences = append(sequences, data)
		labels = append(labels, entry.Label)
	}

	if len(sequences) == 0 {
		return nil, false
	}

	padded := PadSequences(sequences)
	return &Batch{X: padded, Labels: labels}, true
}

func (bi *BatchIterator) Reset() {
	bi.index = 0
}
