package dataset

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type MotifEntry struct {
	MD5            string            `json:"md5"`
	SHA1           string            `json:"sha1"`
	SHA256         string            `json:"sha256"`
	ReportedHash   string            `json:"reported_hash"`
	ReportedFamily string            `json:"reported_family"`
	Aliases        []string          `json:"aliases"`
	Label          int               `json:"label"`
	ReportSource   string            `json:"report_source"`
	ReportDate     string            `json:"report_date"`
	ReportURL      string            `json:"report_url"`
	ReportIOCURL   string            `json:"report_ioc_url"`
	Appeared       string            `json:"appeared"`
	Histogram      json.RawMessage   `json:"histogram"`
	ByteEntropy    json.RawMessage   `json:"byteentropy"`
	Strings        json.RawMessage   `json:"strings"`
	General        json.RawMessage   `json:"general"`
	Header         json.RawMessage   `json:"header"`
	Section        json.RawMessage   `json:"section"`
	Imports        json.RawMessage   `json:"imports"`
	Exports        json.RawMessage   `json:"exports"`
	DataDirectories json.RawMessage  `json:"datadirectories"`
}

type MD5Label struct {
	MD5   string
	Label int
}

type FamilyInfo struct {
	Name        string
	Aliases     string
	Description string
	Attribution string
}

type ReportInfo struct {
	ReportedHash   string
	ReportedFamily string
	ReportSource   string
	ReportDate     string
	ReportURL      string
	ReportIOCURL   string
}

func LoadMotifDataset(path string) ([]MotifEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening dataset file: %w", err)
	}
	defer f.Close()

	var entries []MotifEntry
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 10*1024*1024), 10*1024*1024)

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var entry MotifEntry
		if err := json.Unmarshal(line, &entry); err != nil {
			return nil, fmt.Errorf("parsing line %d: %w", lineNum, err)
		}
		entries = append(entries, entry)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanning dataset: %w", err)
	}
	return entries, nil
}

func ExtractMD5Labels(entries []MotifEntry) []MD5Label {
	result := make([]MD5Label, len(entries))
	for i, e := range entries {
		result[i] = MD5Label{MD5: e.MD5, Label: e.Label}
	}
	return result
}

func ExtractLabels(entries []MotifEntry) []int {
	labels := make([]int, len(entries))
	for i, e := range entries {
		labels[i] = e.Label
	}
	return labels
}

func LoadMotifFamilies(path string) ([]FamilyInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening families file: %w", err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("reading CSV header: %w", err)
	}

	colIdx := make(map[string]int)
	for i, col := range header {
		colIdx[col] = i
	}

	var families []FamilyInfo
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("reading CSV record: %w", err)
		}
		fi := FamilyInfo{}
		if idx, ok := colIdx["Aliases"]; ok && idx < len(record) {
			fi.Aliases = record[idx]
		}
		if idx, ok := colIdx["Description"]; ok && idx < len(record) {
			fi.Description = record[idx]
		}
		if idx, ok := colIdx["Attribution (If any)"]; ok && idx < len(record) {
			fi.Attribution = record[idx]
		}
		families = append(families, fi)
	}
	return families, nil
}

func LoadMotifReports(path string) ([]ReportInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening reports file: %w", err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("reading CSV header: %w", err)
	}

	colIdx := make(map[string]int)
	for i, col := range header {
		colIdx[col] = i
	}

	var reports []ReportInfo
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("reading CSV record: %w", err)
		}
		ri := ReportInfo{}
		if idx, ok := colIdx["reported_hash"]; ok && idx < len(record) {
			ri.ReportedHash = record[idx]
		}
		if idx, ok := colIdx["reported_family"]; ok && idx < len(record) {
			ri.ReportedFamily = record[idx]
		}
		if idx, ok := colIdx["report_source"]; ok && idx < len(record) {
			ri.ReportSource = record[idx]
		}
		if idx, ok := colIdx["report_date"]; ok && idx < len(record) {
			ri.ReportDate = record[idx]
		}
		if idx, ok := colIdx["report_url"]; ok && idx < len(record) {
			ri.ReportURL = record[idx]
		}
		if idx, ok := colIdx["report_ioc_url"]; ok && idx < len(record) {
			ri.ReportIOCURL = record[idx]
		}
		reports = append(reports, ri)
	}
	return reports, nil
}

func DatasetDir(baseDir string) string {
	return filepath.Join(baseDir, "dataset")
}

func MotifDatasetPath(baseDir string) string {
	return filepath.Join(baseDir, "dataset", "motif_dataset.jsonl")
}

func MotifFamiliesPath(baseDir string) string {
	return filepath.Join(baseDir, "dataset", "motif_families.csv")
}

func MotifReportsPath(baseDir string) string {
	return filepath.Join(baseDir, "dataset", "motif_reports.csv")
}
