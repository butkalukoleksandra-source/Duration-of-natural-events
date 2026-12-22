package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/butkalukoleksandra-source/Duration-of-natural-events/analyzer"
)

func TestRunAnalyzeValidation(t *testing.T) {
	tests := []struct {
		name string
		args []string
		code int
	}{
		{name: "відсутній count", args: []string{"analyze", "--subject", "Вінниця"}, code: 2},
		{name: "малий count", args: []string{"analyze", "--count", "4", "--subject", "Вінниця"}, code: 2},
		{name: "великий count", args: []string{"analyze", "--count", "101", "--subject", "Вінниця"}, code: 2},
		{name: "нечисловий count", args: []string{"analyze", "--count", "abc", "--subject", "Вінниця"}, code: 2},
		{name: "порожній subject", args: []string{"analyze", "--count", "5", "--subject", "  "}, code: 2},
		{name: "надто довгий subject", args: []string{"analyze", "--count", "5", "--subject", strings.Repeat("x", 101)}, code: 2},
		{name: "успішний seed", args: []string{"analyze", "--count", "5", "--subject", "-Лісова пожежа", "--seed", "42"}, code: 0},
		{name: "невідома підкоманда", args: []string{"unknown"}, code: 2},
		{name: "допомога", args: []string{"help"}, code: 0},
		{name: "версія", args: []string{"version"}, code: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			got := run(tt.args, &stdout, &stderr)
			if got != tt.code {
				t.Fatalf("очікуваний код %d, фактичний %d; stderr=%q", tt.code, got, stderr.String())
			}
		})
	}
}

func TestJSONSaveAndOfflineReanalysis(t *testing.T) {
	dir := t.TempDir()
	savePath := filepath.Join(dir, "dataset.json")
	reportPath := filepath.Join(dir, "report.html")
	var stdout, stderr bytes.Buffer
	code := run([]string{"analyze", "--mode", "online", "--count", "5", "--subject", "<b>Вінниця</b> & тест", "--seed", "0", "--save", savePath, "--report", reportPath}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("online code=%d stderr=%q", code, stderr.String())
	}
	raw, err := os.ReadFile(savePath)
	if err != nil {
		t.Fatal(err)
	}
	var dataset DatasetFile
	if err := json.Unmarshal(raw, &dataset); err != nil {
		t.Fatal(err)
	}
	if dataset.SchemaVersion != schemaVersion || dataset.Variant != variantID {
		t.Fatalf("wrong metadata: %+v", dataset)
	}
	if dataset.Seed == nil || *dataset.Seed != 0 {
		t.Fatalf("seed 0 must be preserved: %+v", dataset.Seed)
	}
	if len(dataset.Values) != 5 || dataset.Count != 5 {
		t.Fatalf("wrong values: %+v", dataset)
	}
	offlinePath := filepath.Join(dir, "offline.html")
	stdout.Reset()
	stderr.Reset()
	code = run([]string{"analyze", "--mode", "offline", "--input", savePath, "--report", offlinePath}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("offline code=%d stderr=%q", code, stderr.String())
	}
	html, err := os.ReadFile(offlinePath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(html, []byte("&lt;b&gt;Вінниця&lt;/b&gt; &amp; тест")) {
		t.Fatal("subject must be rendered as escaped text")
	}
	if !bytes.Contains(html, []byte("Походження набору: generator")) {
		t.Fatal("offline report must preserve dataset origin")
	}
	if bytes.Contains(html, []byte("<b>Вінниця</b>")) {
		t.Fatal("unsafe subject markup escaped incorrectly")
	}
}

func TestDatasetStrictValidation(t *testing.T) {
	valid := DatasetFile{
		SchemaVersion: schemaVersion,
		Variant:       variantID,
		Subject:       "Вінниця",
		Values:        []int{1, 2, 3, 4, 5},
		Units:         "дні",
		Origin:        "generator",
		ObtainedAt:    time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("UTC+2", 2*60*60)).Format(time.RFC3339),
		Count:         5,
	}
	cases := map[string]DatasetFile{
		"wrong schema":  func() DatasetFile { v := valid; v.SchemaVersion = 2; return v }(),
		"wrong variant": func() DatasetFile { v := valid; v.Variant = "other"; return v }(),
		"bad count":     func() DatasetFile { v := valid; v.Count = 4; return v }(),
		"bad duration":  func() DatasetFile { v := valid; v.Values = []int{1, 2, 3, 4, 366}; return v }(),
		"bad subject":   func() DatasetFile { v := valid; v.Subject = " "; return v }(),
	}
	for name, dataset := range cases {
		t.Run(name, func(t *testing.T) {
			if err := validateDatasetFile(dataset); err == nil {
				t.Fatal("invalid dataset accepted")
			}
		})
	}
}

func TestOfflineForbiddenFlagsAndOutputProtection(t *testing.T) {
	dir := t.TempDir()
	savePath := filepath.Join(dir, "dataset.json")
	var stdout, stderr bytes.Buffer
	code := run([]string{"analyze", "--mode", "offline", "--count", "5", "--subject", "Вінниця"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("forbidden flags code=%d", code)
	}

	code = run([]string{"analyze", "--mode", "online", "--count", "5", "--subject", "Вінниця", "--save", savePath}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("save code=%d stderr=%q", code, stderr.String())
	}
	before, err := os.ReadFile(savePath)
	if err != nil {
		t.Fatal(err)
	}
	code = run([]string{"analyze", "--mode", "online", "--count", "5", "--subject", "Вінниця", "--save", savePath}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("existing output code=%d", code)
	}
	after, err := os.ReadFile(savePath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("existing output was changed")
	}

	code = run([]string{"analyze", "--mode", "online", "--count", "5", "--subject", "Вінниця", "--save", savePath + "x", "--report", savePath + "x"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("save/report collision code=%d", code)
	}
}

func TestReadDatasetRejectsSecondDocumentAndUnknownField(t *testing.T) {
	dir := t.TempDir()
	validPath := filepath.Join(dir, "valid.json")
	valid, err := marshalDataset(DatasetFile{
		SchemaVersion: schemaVersion, Variant: variantID, Subject: "Вінниця",
		Values: []int{1, 2, 3, 4, 5}, Units: "дні", Origin: "generator",
		ObtainedAt: "2026-01-02T03:04:05+02:00", Count: 5,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(validPath, valid, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readDatasetFile(validPath); err != nil {
		t.Fatal(err)
	}
	secondPath := filepath.Join(dir, "second.json")
	if err := os.WriteFile(secondPath, append(valid, []byte("{}")...), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readDatasetFile(secondPath); err == nil {
		t.Fatal("second JSON document accepted")
	}
	unknownPath := filepath.Join(dir, "unknown.json")
	unknown := []byte(strings.ReplaceAll(string(valid), "\"subject\":", "\"extra\": true,\n  \"subject\":"))
	if err := os.WriteFile(unknownPath, unknown, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readDatasetFile(unknownPath); err == nil {
		t.Fatal("unknown field accepted")
	}
}

func TestInputSizeAndTemplateCollision(t *testing.T) {
	dir := t.TempDir()
	largePath := filepath.Join(dir, "large.json")
	if err := os.WriteFile(largePath, make([]byte, maxInputBytes+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readDatasetFile(largePath); err == nil {
		t.Fatal("file larger than 1 MiB accepted")
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{"analyze", "--mode", "offline", "--input", "dataset.json", "--report", reportTemplatePath}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("template collision code=%d stderr=%q", code, stderr.String())
	}
}

func TestDatasetSizeBoundaries(t *testing.T) {
	for _, count := range []int{5, 100} {
		values := make([]int, count)
		for i := range values {
			values[i] = i%analyzer.MaxDuration + 1
		}
		dataset := DatasetFile{
			SchemaVersion: schemaVersion,
			Variant:       variantID,
			Subject:       "Вінниця",
			Values:        values,
			Units:         "дні",
			Origin:        "generator",
			ObtainedAt:    "2026-12-22T15:00:00+02:00",
			Count:         count,
		}
		if err := validateDatasetFile(dataset); err != nil {
			t.Fatalf("count %d rejected: %v", count, err)
		}
	}
	for _, count := range []int{4, 101} {
		values := make([]int, count)
		dataset := DatasetFile{
			SchemaVersion: schemaVersion,
			Variant:       variantID,
			Subject:       "Вінниця",
			Values:        values,
			Units:         "дні",
			Origin:        "generator",
			ObtainedAt:    "2026-12-22T15:00:00+02:00",
			Count:         count,
		}
		if err := validateDatasetFile(dataset); err == nil {
			t.Fatalf("count %d accepted", count)
		}
	}
}

func TestJSONSavedBeforeUnavailableReport(t *testing.T) {
	dir := t.TempDir()
	savePath := filepath.Join(dir, "dataset.json")
	reportPath := filepath.Join(dir, "missing", "report.html")
	var stdout, stderr bytes.Buffer
	code := run([]string{"analyze", "--mode", "online", "--count", "5", "--subject", "Вінниця", "--save", savePath, "--report", reportPath}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("partial output code=%d stderr=%q", code, stderr.String())
	}
	if _, err := os.Stat(savePath); err != nil {
		t.Fatalf("JSON output missing after partial failure: %v", err)
	}
	if !bytes.Contains(stdout.Bytes(), []byte("JSON-набір уже створено")) && !bytes.Contains(stderr.Bytes(), []byte(savePath)) {
		t.Fatal("partial failure does not report the created JSON path")
	}
}
