package analyze

import (
	"archive/zip"
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
)

const (
	maxFileBytes = 50 << 20 // 50 MB
)

type entry struct {
	Name  string
	Size  int64
	IsDir bool
}

type analysisSummary struct {
	Status  string
	Success bool
	Details []CheckResult
}

func analyze(filename string, data []byte) analysisSummary {
	// 0. non_empty - critical
	if len(data) == 0 {
		return aggregate([]CheckResult{
			{Check: "non_empty", Passed: false, Message: "file is empty"},
			{Check: "archive_valid", Passed: false, Message: "skipped: file is empty"},
			{Check: "has_readme", Passed: false, Message: "skipped: file is empty"},
		})
	}
	checks := []CheckResult{
		{Check: "non_empty", Passed: true, Message: fmt.Sprintf("size=%d bytes", len(data))},
	}

	// 1. archive_valid - critical
	kind, entries, err := extractEntries(filename, data)
	if err != nil {
		checks = append(checks,
			CheckResult{Check: "archive_valid", Passed: false, Message: err.Error()},
			CheckResult{Check: "has_readme", Passed: false, Message: "skipped: archive invalid"},
		)
		return aggregate(checks)
	}
	checks = append(checks, CheckResult{
		Check: "archive_valid", Passed: true,
		Message: fmt.Sprintf("%s: %d entries", kind, len(entries)),
	})

	// 2. has_readme - warning
	checks = append(checks, checkReadme(entries))

	return aggregate(checks)
}

func checkReadme(entries []entry) CheckResult {
	var readmeEntry *entry

	for i := range entries {
		if entries[i].IsDir {
			continue
		}
		base := strings.ToLower(filepath.Base(entries[i].Name))
		if strings.HasPrefix(base, "readme") {
			readmeEntry = &entries[i]
			break
		}
	}

	if readmeEntry == nil {
		return CheckResult{Check: "has_readme", Passed: false, Message: "README not found"}
	}

	return CheckResult{Check: "has_readme", Passed: true, Message: readmeEntry.Name}
}

func aggregate(checks []CheckResult) analysisSummary {
	for i := 0; i < 2 && i < len(checks); i++ {
		if !checks[i].Passed {
			return analysisSummary{Status: StatusFailed, Success: false, Details: checks}
		}
	}

	for i := 2; i < len(checks); i++ {
		if !checks[i].Passed {
			return analysisSummary{Status: StatusWarning, Success: false, Details: checks}
		}
	}

	return analysisSummary{Status: StatusOK, Success: true, Details: checks}
}

func extractEntries(filename string, data []byte) (kind string, entries []entry, err error) {
	lower := strings.ToLower(filename)
	switch {
	case strings.HasSuffix(lower, ".zip"):
		return extractZip(data)
	default:
		return "single", []entry{{Name: filepath.Base(filename), Size: int64(len(data))}}, nil
	}
}

func extractZip(data []byte) (string, []entry, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", nil, fmt.Errorf("invalid zip: %w", err)
	}

	if len(zr.File) == 0 {
		return "", nil, fmt.Errorf("empty zip archive")
	}

	entries := make([]entry, 0, len(zr.File))
	for _, f := range zr.File {
		entries = append(entries, entry{
			Name:  f.Name,
			Size:  int64(f.UncompressedSize64),
			IsDir: f.FileInfo().IsDir(),
		})
	}

	return "zip", entries, nil
}
