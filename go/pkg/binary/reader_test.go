package binary

import (
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func TestReadBinaryFileRaw(t *testing.T) {
	tmpDir := t.TempDir()
	fp := filepath.Join(tmpDir, "test.bin")

	data := []byte{0x00, 0x01, 0x02, 0xFF, 0xFE}
	if err := os.WriteFile(fp, data, 0644); err != nil {
		t.Fatal(err)
	}

	result, err := ReadBinaryFile(fp, DefaultMaxLen)
	if err != nil {
		t.Fatalf("ReadBinaryFile failed: %v", err)
	}

	if len(result) != len(data) {
		t.Fatalf("expected %d values, got %d", len(data), len(result))
	}

	for i, b := range data {
		expected := int16(b) + 1
		if result[i] != expected {
			t.Errorf("result[%d]: expected %d, got %d", i, expected, result[i])
		}
	}
}

func TestReadBinaryFileGzip(t *testing.T) {
	tmpDir := t.TempDir()
	fp := filepath.Join(tmpDir, "test.gz")

	f, err := os.Create(fp)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	data := []byte{0x10, 0x20, 0x30}
	if _, err := gz.Write(data); err != nil {
		t.Fatal(err)
	}
	gz.Close()
	f.Close()

	result, err := ReadBinaryFile(fp, DefaultMaxLen)
	if err != nil {
		t.Fatalf("ReadBinaryFile failed: %v", err)
	}

	if len(result) != len(data) {
		t.Fatalf("expected %d values, got %d", len(data), len(result))
	}

	for i, b := range data {
		expected := int16(b) + 1
		if result[i] != expected {
			t.Errorf("result[%d]: expected %d, got %d", i, expected, result[i])
		}
	}
}

func TestReadBinaryFileMaxLen(t *testing.T) {
	tmpDir := t.TempDir()
	fp := filepath.Join(tmpDir, "test.bin")

	data := make([]byte, 100)
	for i := range data {
		data[i] = byte(i)
	}
	if err := os.WriteFile(fp, data, 0644); err != nil {
		t.Fatal(err)
	}

	result, err := ReadBinaryFile(fp, 10)
	if err != nil {
		t.Fatalf("ReadBinaryFile failed: %v", err)
	}

	if len(result) != 10 {
		t.Fatalf("expected 10 values, got %d", len(result))
	}
}

func TestReadBinaryFileNotFound(t *testing.T) {
	_, err := ReadBinaryFile("/nonexistent/file.bin", DefaultMaxLen)
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestPadSequences(t *testing.T) {
	seqs := [][]int16{
		{1, 2, 3},
		{4, 5},
		{6, 7, 8, 9},
	}

	padded := PadSequences(seqs)
	if len(padded) != 3 {
		t.Fatalf("expected 3 sequences, got %d", len(padded))
	}

	for i, p := range padded {
		if len(p) != 4 {
			t.Errorf("padded[%d]: expected length 4, got %d", i, len(p))
		}
	}

	if padded[0][0] != 1 || padded[0][3] != 0 {
		t.Errorf("unexpected padding for seq 0: %v", padded[0])
	}
	if padded[1][0] != 4 || padded[1][2] != 0 {
		t.Errorf("unexpected padding for seq 1: %v", padded[1])
	}
	if padded[2][3] != 9 {
		t.Errorf("unexpected value for seq 2: %v", padded[2])
	}
}

func TestBuildFileEntries(t *testing.T) {
	tmpDir := t.TempDir()
	fp := filepath.Join(tmpDir, "MOTIF_abc123")
	if err := os.WriteFile(fp, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	md5Labels := []struct {
		MD5   string
		Label int
	}{
		{MD5: "abc123", Label: 1},
	}

	entries, err := BuildFileEntries(tmpDir, md5Labels)
	if err != nil {
		t.Fatalf("BuildFileEntries failed: %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].Label != 1 {
		t.Errorf("expected label=1, got %d", entries[0].Label)
	}
	if entries[0].FileSize != 4 {
		t.Errorf("expected size=4, got %d", entries[0].FileSize)
	}
}

func TestBuildFileEntriesNotFound(t *testing.T) {
	md5Labels := []struct {
		MD5   string
		Label int
	}{
		{MD5: "nonexistent", Label: 1},
	}

	_, err := BuildFileEntries("/tmp", md5Labels)
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestBatchIterator(t *testing.T) {
	tmpDir := t.TempDir()
	for _, name := range []string{"f1", "f2", "f3"} {
		fp := filepath.Join(tmpDir, name)
		if err := os.WriteFile(fp, []byte{0x01, 0x02, 0x03}, 0644); err != nil {
			t.Fatal(err)
		}
	}

	entries := []FileEntry{
		{Path: filepath.Join(tmpDir, "f1"), Label: 0, FileSize: 3},
		{Path: filepath.Join(tmpDir, "f2"), Label: 1, FileSize: 3},
		{Path: filepath.Join(tmpDir, "f3"), Label: 0, FileSize: 3},
	}

	bi := NewBatchIterator(entries, 2, DefaultMaxLen)
	batch1, ok := bi.Next()
	if !ok {
		t.Fatal("expected first batch")
	}
	if len(batch1.Labels) != 2 {
		t.Errorf("expected 2 items in first batch, got %d", len(batch1.Labels))
	}

	batch2, ok := bi.Next()
	if !ok {
		t.Fatal("expected second batch")
	}
	if len(batch2.Labels) != 1 {
		t.Errorf("expected 1 item in second batch, got %d", len(batch2.Labels))
	}

	_, ok = bi.Next()
	if ok {
		t.Error("expected no more batches")
	}

	bi.Reset()
	_, ok = bi.Next()
	if !ok {
		t.Error("expected batch after reset")
	}
}
