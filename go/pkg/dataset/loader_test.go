package dataset

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadMotifDataset(t *testing.T) {
	tmpDir := t.TempDir()
	jsonlPath := filepath.Join(tmpDir, "test.jsonl")

	content := `{"md5":"abc123","sha1":"def456","sha256":"ghi789","reported_hash":"abc123","reported_family":"testfam","aliases":["alias1"],"label":1,"report_source":"test","report_date":"2020-01-01","report_url":"http://test.com","report_ioc_url":"","appeared":"2020-01"}
{"md5":"xyz789","sha1":"uvw321","sha256":"rst654","reported_hash":"xyz789","reported_family":"testfam2","aliases":[],"label":2,"report_source":"test2","report_date":"2020-06-01","report_url":"http://test2.com","report_ioc_url":"","appeared":"2020-06"}
`
	if err := os.WriteFile(jsonlPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	entries, err := LoadMotifDataset(jsonlPath)
	if err != nil {
		t.Fatalf("LoadMotifDataset failed: %v", err)
	}

	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}

	if entries[0].MD5 != "abc123" {
		t.Errorf("expected md5=abc123, got %s", entries[0].MD5)
	}
	if entries[0].Label != 1 {
		t.Errorf("expected label=1, got %d", entries[0].Label)
	}
	if entries[0].ReportedFamily != "testfam" {
		t.Errorf("expected family=testfam, got %s", entries[0].ReportedFamily)
	}
	if len(entries[0].Aliases) != 1 || entries[0].Aliases[0] != "alias1" {
		t.Errorf("unexpected aliases: %v", entries[0].Aliases)
	}

	if entries[1].MD5 != "xyz789" {
		t.Errorf("expected md5=xyz789, got %s", entries[1].MD5)
	}
	if entries[1].Label != 2 {
		t.Errorf("expected label=2, got %d", entries[1].Label)
	}
}

func TestLoadMotifDatasetFileNotFound(t *testing.T) {
	_, err := LoadMotifDataset("/nonexistent/path.jsonl")
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestExtractMD5Labels(t *testing.T) {
	entries := []MotifEntry{
		{MD5: "aaa", Label: 1},
		{MD5: "bbb", Label: 2},
		{MD5: "ccc", Label: 1},
	}

	result := ExtractMD5Labels(entries)
	if len(result) != 3 {
		t.Fatalf("expected 3 results, got %d", len(result))
	}
	if result[0].MD5 != "aaa" || result[0].Label != 1 {
		t.Errorf("unexpected result[0]: %+v", result[0])
	}
	if result[1].MD5 != "bbb" || result[1].Label != 2 {
		t.Errorf("unexpected result[1]: %+v", result[1])
	}
}

func TestExtractLabels(t *testing.T) {
	entries := []MotifEntry{
		{Label: 5},
		{Label: 3},
		{Label: 7},
	}

	labels := ExtractLabels(entries)
	expected := []int{5, 3, 7}
	for i, l := range labels {
		if l != expected[i] {
			t.Errorf("labels[%d]: expected %d, got %d", i, expected[i], l)
		}
	}
}

func TestLoadMotifFamilies(t *testing.T) {
	tmpDir := t.TempDir()
	csvPath := filepath.Join(tmpDir, "families.csv")

	content := "Aliases,Description,Attribution (If any)\n\"alias1,alias2\",A test family,APT1\n\"alias3\",Another family,\n"
	if err := os.WriteFile(csvPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	families, err := LoadMotifFamilies(csvPath)
	if err != nil {
		t.Fatalf("LoadMotifFamilies failed: %v", err)
	}

	if len(families) != 2 {
		t.Fatalf("expected 2 families, got %d", len(families))
	}
	if families[0].Description != "A test family" {
		t.Errorf("expected description='A test family', got '%s'", families[0].Description)
	}
	if families[0].Attribution != "APT1" {
		t.Errorf("expected attribution='APT1', got '%s'", families[0].Attribution)
	}
}

func TestDatasetPaths(t *testing.T) {
	base := "/test/base"
	if got := DatasetDir(base); got != "/test/base/dataset" {
		t.Errorf("DatasetDir: got %s", got)
	}
	if got := MotifDatasetPath(base); got != "/test/base/dataset/motif_dataset.jsonl" {
		t.Errorf("MotifDatasetPath: got %s", got)
	}
	if got := MotifFamiliesPath(base); got != "/test/base/dataset/motif_families.csv" {
		t.Errorf("MotifFamiliesPath: got %s", got)
	}
	if got := MotifReportsPath(base); got != "/test/base/dataset/motif_reports.csv" {
		t.Errorf("MotifReportsPath: got %s", got)
	}
}
