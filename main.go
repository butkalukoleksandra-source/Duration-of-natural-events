package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/butkalukoleksandra-source/Duration-of-natural-events/analyzer"
)

const (
	appName            = "Duration of Natural Events"
	appVersion         = "1.0.0"
	variantName        = "Тривалість природних подій"
	variantNumber      = "3"
	schemaVersion      = 1
	variantID          = "duration-natural-events"
	maxInputBytes      = 1 << 20
	reportTemplatePath = "report.tmpl.html"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "error: missing subcommand")
		printTopHelp(stderr)
		return 2
	}

	switch args[0] {
	case "analyze":
		return runAnalyze(args[1:], stdout, stderr)
	case "help":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "error: help does not accept arguments")
			return 2
		}
		printTopHelp(stdout)
		return 0
	case "version":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "error: version does not accept arguments")
			return 2
		}
		fmt.Fprintf(stdout, "%s %s\n", appName, appVersion)
		return 0
	default:
		fmt.Fprintf(stderr, "error: unknown subcommand %q\n", args[0])
		printTopHelp(stderr)
		return 2
	}
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintf(stderr, "Usage: %s analyze [--mode online] --count 20 --subject \"Вінниця\" [--seed 42] [--save dataset.json] [--report report.html]\n", appName)
		fmt.Fprintf(stderr, "       %s analyze --mode offline [--input dataset.json] [--report report.html]\n\n", appName)
		fmt.Fprintf(stderr, "Options:\n")
		fs.PrintDefaults()
	}

	count := 0
	subject := ""
	seed := int64(0)
	mode := ""
	savePath := ""
	inputPath := ""
	reportPath := ""
	seedSet := false
	countSet := false
	subjectSet := false
	modeSet := false
	saveSet := false
	inputSet := false
	reportSet := false

	fs.Var(&countValue{value: &count, set: &countSet}, "count", "number of observations (5-100)")
	fs.Var(&subjectValue{value: &subject, set: &subjectSet}, "subject", "natural event category")
	fs.Var(&seedValue{value: &seed, set: &seedSet}, "seed", "optional reproducible generation seed")
	fs.Var(&modeValue{value: &mode, set: &modeSet}, "mode", "online or offline")
	fs.Var(&pathValue{value: &savePath, set: &saveSet}, "save", "new JSON output path")
	fs.Var(&pathValue{value: &inputPath, set: &inputSet}, "input", "offline JSON input path")
	fs.Var(&pathValue{value: &reportPath, set: &reportSet}, "report", "new HTML report path")

	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		fmt.Fprintf(stderr, "error: invalid arguments: %v\n", err)
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "error: unexpected positional arguments: %s\n", strings.Join(fs.Args(), " "))
		return 2
	}
	if !modeSet {
		mode = "online"
	}
	if mode != "online" && mode != "offline" {
		fmt.Fprintf(stderr, "error: unknown mode %q\n", mode)
		return 2
	}

	var dataset *analyzer.Dataset
	var stored DatasetFile
	var now = time.Now()
	var err error

	if mode == "offline" {
		if countSet || subjectSet || seedSet || saveSet {
			fmt.Fprintln(stderr, "error: --count, --subject, --seed and --save are forbidden in offline mode")
			return 2
		}
		if inputSet && strings.TrimSpace(inputPath) == "" {
			fmt.Fprintln(stderr, "error: --input path must not be empty")
			return 2
		}
		if reportSet && strings.TrimSpace(reportPath) == "" {
			fmt.Fprintln(stderr, "error: --report path must not be empty")
			return 2
		}
		if !inputSet {
			inputPath = "dataset.json"
		}
		stored, err = readDatasetFile(inputPath)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		values := make([]analyzer.NaturalEventDuration, len(stored.Values))
		for i, value := range stored.Values {
			values[i] = analyzer.NaturalEventDuration(value)
		}
		dataset, err = analyzer.NewDataset(stored.Subject, values)
		if err != nil {
			fmt.Fprintf(stderr, "error: invalid dataset data: %v\n", err)
			return 1
		}
	} else {
		if inputSet {
			fmt.Fprintln(stderr, "error: --input is forbidden in online mode")
			return 2
		}
		if saveSet && strings.TrimSpace(savePath) == "" {
			fmt.Fprintln(stderr, "error: --save path must not be empty")
			return 2
		}
		if reportSet && strings.TrimSpace(reportPath) == "" {
			fmt.Fprintln(stderr, "error: --report path must not be empty")
			return 2
		}
		if !countSet {
			fmt.Fprintln(stderr, "error: missing required --count")
			return 2
		}
		if !subjectSet {
			fmt.Fprintln(stderr, "error: missing required --subject")
			return 2
		}
		if count < analyzer.MinCount || count > analyzer.MaxCount {
			fmt.Fprintf(stderr, "error: --count must be between %d and %d\n", analyzer.MinCount, analyzer.MaxCount)
			return 2
		}
		subject = strings.TrimSpace(subject)
		if subject == "" {
			fmt.Fprintln(stderr, "error: --subject must not be empty")
			return 2
		}
		if len([]rune(subject)) > analyzer.MaxSubjectLen {
			fmt.Fprintf(stderr, "error: --subject must not exceed %d characters\n", analyzer.MaxSubjectLen)
			return 2
		}
		var values []analyzer.NaturalEventDuration
		var err error
		if seedSet {
			values, err = analyzer.GenerateSeed(count, subject, seed)
		} else {
			values, err = analyzer.Generate(count, subject)
		}
		if err != nil {
			fmt.Fprintf(stderr, "error: generator failed: %v\n", err)
			return 1
		}
		dataset, err = analyzer.NewDataset(subject, values)
		if err != nil {
			fmt.Fprintf(stderr, "error: invalid generated data: %v\n", err)
			return 1
		}
		rawValues := dataset.Durations()
		stored.Values = make([]int, len(rawValues))
		for i, value := range rawValues {
			stored.Values[i] = int(value)
		}
		stored.SchemaVersion = schemaVersion
		stored.Variant = variantID
		stored.Subject = dataset.Subject
		stored.Units = "дні"
		stored.Origin = "generator"
		stored.ObtainedAt = now.UTC().Format(time.RFC3339)
		stored.Count = len(stored.Values)
		if seedSet {
			seedCopy := seed
			stored.Seed = &seedCopy
		}
	}

	result, err := dataset.Analyze()
	if err != nil {
		fmt.Fprintf(stderr, "error: analysis failed: %v\n", err)
		return 1
	}

	if saveSet && reportSet {
		equal, err := samePath(savePath, reportPath)
		if err != nil || equal {
			fmt.Fprintln(stderr, "error: --save and --report must be different paths")
			return 2
		}
	}
	if mode == "online" && reportSet && reportPath != "" {
		if equal, _ := samePath(reportPath, inputPath); inputSet && equal {
			fmt.Fprintln(stderr, "error: --input and --report must not be the same path")
			return 2
		}
	}
	if mode == "offline" && reportSet {
		if equal, err := samePath(inputPath, reportPath); err != nil || equal {
			fmt.Fprintln(stderr, "error: --input and --report must not be the same path")
			return 2
		}
	}
	if saveSet {
		if equal, err := samePath(savePath, reportTemplatePath); err != nil || equal {
			fmt.Fprintln(stderr, "error: --save must not overwrite the report template")
			return 2
		}
	}
	if reportSet {
		if equal, err := samePath(reportPath, reportTemplatePath); err != nil || equal {
			fmt.Fprintln(stderr, "error: --report must not overwrite the report template")
			return 2
		}
	}
	if mode == "offline" && inputSet {
		if equal, err := samePath(inputPath, reportTemplatePath); err != nil || equal {
			fmt.Fprintln(stderr, "error: --input must not be the report template")
			return 2
		}
	}

	if saveSet {
		if err := requireNewOutput(savePath); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
	}
	if reportSet {
		if err := requireNewOutput(reportPath); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
	}

	if reportSet {
		view, err := buildReportView(stored, dataset, result, mode, now)
		if err != nil {
			fmt.Fprintf(stderr, "error: report data failed: %v\n", err)
			return 1
		}
		templateSource, err := os.ReadFile(reportTemplatePath)
		if err != nil {
			fmt.Fprintf(stderr, "error: reading template %q: %v\n", reportTemplatePath, err)
			return 1
		}
		html, err := renderReport(templateSource, view)
		if err != nil {
			fmt.Fprintf(stderr, "error: rendering report: %v\n", err)
			return 1
		}

		var jsonBytes []byte
		if saveSet {
			jsonBytes, err = marshalDataset(stored)
			if err != nil {
				fmt.Fprintf(stderr, "error: preparing JSON: %v\n", err)
				return 1
			}
		}

		if saveSet {
			if err := writeNew(savePath, jsonBytes); err != nil {
				fmt.Fprintf(stderr, "error: %v\n", err)
				return 1
			}
			fmt.Fprintf(stdout, "JSON-набір збережено: %s\n", savePath)
		}
		if err := writeNew(reportPath, html); err != nil {
			if saveSet {
				fmt.Fprintf(stdout, "JSON-набір уже створено: %s\n", savePath)
			}
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "HTML-звіт створено: %s\n", reportPath)
		return 0
	}

	if saveSet {
		jsonBytes, err := marshalDataset(stored)
		if err != nil {
			fmt.Fprintf(stderr, "error: preparing JSON: %v\n", err)
			return 1
		}
		if err := writeNew(savePath, jsonBytes); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "JSON-набір збережено: %s\n", savePath)
	}

	writeResult(stdout, dataset.Subject, dataset.Durations(), result)
	return 0
}

type DatasetFile struct {
	SchemaVersion int    `json:"schemaVersion"`
	Variant       string `json:"variant"`
	Subject       string `json:"subject"`
	Values        []int  `json:"values"`
	Units         string `json:"units"`
	Origin        string `json:"origin"`
	ObtainedAt    string `json:"obtainedAt"`
	Seed          *int64 `json:"seed,omitempty"`
	Count         int    `json:"count"`
}

type ReportRow struct {
	Position int
	Value    analyzer.NaturalEventDuration
}

type RepeatRow struct {
	Value     analyzer.NaturalEventDuration
	Frequency int
}

type CategoryRow struct {
	Name  string
	Min   analyzer.NaturalEventDuration
	Max   analyzer.NaturalEventDuration
	Count int
}

type ReportView struct {
	VariantNumber string
	VariantName   string
	Subject       string
	Mode          string
	Origin        string
	ObtainedAt    string
	GeneratedAt   string
	Units         string
	Seed          *int64
	Rows          []ReportRow
	Count         int
	Sum           int
	Minimum       analyzer.NaturalEventDuration
	Maximum       analyzer.NaturalEventDuration
	Average       float64
	Categories    []CategoryRow
	Repeats       []RepeatRow
}

func marshalDataset(dataset DatasetFile) ([]byte, error) {
	raw, err := json.MarshalIndent(dataset, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("serialisation JSON: %w", err)
	}
	return append(raw, '\n'), nil
}

func readDatasetFile(path string) (DatasetFile, error) {
	file, err := os.Open(path)
	if err != nil {
		return DatasetFile{}, fmt.Errorf("open input %q: %w", path, err)
	}
	raw, readErr := io.ReadAll(io.LimitReader(file, maxInputBytes+1))
	closeErr := file.Close()
	if readErr != nil {
		return DatasetFile{}, fmt.Errorf("read input %q: %w", path, readErr)
	}
	if closeErr != nil {
		return DatasetFile{}, fmt.Errorf("close input %q: %w", path, closeErr)
	}
	if len(raw) > maxInputBytes {
		return DatasetFile{}, fmt.Errorf("input %q exceeds 1 MiB", path)
	}

	var dataset DatasetFile
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&dataset); err != nil {
		return DatasetFile{}, fmt.Errorf("decode JSON in %q: %w", path, err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return DatasetFile{}, fmt.Errorf("input %q contains more than one JSON document", path)
		}
		return DatasetFile{}, fmt.Errorf("input %q contains text after the JSON document: %w", path, err)
	}
	if err := validateDatasetFile(dataset); err != nil {
		return DatasetFile{}, fmt.Errorf("invalid dataset in %q: %w", path, err)
	}
	return dataset, nil
}

func validateDatasetFile(dataset DatasetFile) error {
	if dataset.SchemaVersion != schemaVersion {
		return fmt.Errorf("unsupported schemaVersion %d", dataset.SchemaVersion)
	}
	if dataset.Variant != variantID {
		return fmt.Errorf("variant must be %q", variantID)
	}
	subject := strings.TrimSpace(dataset.Subject)
	if subject == "" {
		return errors.New("subject must not be empty")
	}
	if len([]rune(subject)) > analyzer.MaxSubjectLen {
		return fmt.Errorf("subject must not exceed %d characters", analyzer.MaxSubjectLen)
	}
	if dataset.Units != "дні" {
		return errors.New("units must be \"дні\"")
	}
	if dataset.Origin != "generator" {
		return fmt.Errorf("unsupported origin %q", dataset.Origin)
	}
	if _, err := time.Parse(time.RFC3339, dataset.ObtainedAt); err != nil {
		return fmt.Errorf("obtainedAt must be RFC 3339: %w", err)
	}
	if len(dataset.Values) < analyzer.MinCount || len(dataset.Values) > analyzer.MaxCount {
		return fmt.Errorf("count must be between %d and %d", analyzer.MinCount, analyzer.MaxCount)
	}
	if dataset.Count != len(dataset.Values) {
		return fmt.Errorf("count %d does not match values length %d", dataset.Count, len(dataset.Values))
	}
	for i, value := range dataset.Values {
		if value < analyzer.MinDuration || value > analyzer.MaxDuration {
			return fmt.Errorf("value at index %d must be between %d and %d", i, analyzer.MinDuration, analyzer.MaxDuration)
		}
	}
	return nil
}

func buildReportView(dataset DatasetFile, data *analyzer.Dataset, result analyzer.AnalysisResult, mode string, now time.Time) (ReportView, error) {
	view := ReportView{
		VariantNumber: variantNumber,
		VariantName:   variantName,
		Subject:       data.Subject,
		Mode:          mode,
		Origin:        dataset.Origin,
		ObtainedAt:    dataset.ObtainedAt,
		GeneratedAt:   now.UTC().Format(time.RFC3339),
		Units:         dataset.Units,
		Seed:          dataset.Seed,
		Count:         result.Count,
		Sum:           result.Sum,
		Minimum:       result.Minimum,
		Maximum:       result.Maximum,
		Average:       result.Average,
	}
	for i, value := range data.Durations() {
		view.Rows = append(view.Rows, ReportRow{Position: i + 1, Value: value})
	}
	for _, category := range result.Categories {
		view.Categories = append(view.Categories, CategoryRow{
			Name: category.Name, Min: category.Min, Max: category.Max, Count: category.Count,
		})
	}
	for _, repeated := range result.Repeats {
		view.Repeats = append(view.Repeats, RepeatRow{
			Value: repeated.Value, Frequency: repeated.Frequency,
		})
	}
	return view, nil
}

func renderReport(source []byte, view ReportView) ([]byte, error) {
	tmpl, err := template.New("report").Option("missingkey=error").Parse(string(source))
	if err != nil {
		return nil, fmt.Errorf("parse template: %w", err)
	}
	var output bytes.Buffer
	if err := tmpl.Execute(&output, view); err != nil {
		return nil, fmt.Errorf("execute template: %w", err)
	}
	return output.Bytes(), nil
}

func writeNew(path string, content []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("creating %q: %w", path, err)
	}
	written, writeErr := file.Write(content)
	if writeErr == nil && written != len(content) {
		writeErr = io.ErrShortWrite
	}
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		cleanupErr := os.Remove(path)
		cleaned := ""
		if cleanupErr != nil {
			cleaned = fmt.Sprintf("; cleanup failed: %v", cleanupErr)
		}
		return fmt.Errorf("writing %q: %w%s", path, errors.Join(writeErr, closeErr), cleaned)
	}
	return nil
}

func samePath(first, second string) (bool, error) {
	firstAbs, err := filepath.Abs(first)
	if err != nil {
		return false, err
	}
	secondAbs, err := filepath.Abs(second)
	if err != nil {
		return false, err
	}
	return filepath.Clean(firstAbs) == filepath.Clean(secondAbs), nil
}

func requireNewOutput(path string) error {
	_, err := os.Lstat(path)
	if err == nil {
		return fmt.Errorf("output %q already exists", path)
	}
	if !os.IsNotExist(err) {
		return fmt.Errorf("checking output %q: %w", path, err)
	}
	return nil
}

type modeValue struct {
	value *string
	set   *bool
}

func (v *modeValue) String() string { return *v.value }
func (v *modeValue) Set(raw string) error {
	*v.value = raw
	*v.set = true
	return nil
}

type pathValue struct {
	value *string
	set   *bool
}

func (v *pathValue) String() string { return *v.value }
func (v *pathValue) Set(raw string) error {
	*v.value = raw
	*v.set = true
	return nil
}

type countValue struct {
	value *int
	set   *bool
}

func (v *countValue) String() string { return fmt.Sprint(*v.value) }
func (v *countValue) Set(raw string) error {
	var parsed int
	if _, err := fmt.Sscanf(raw, "%d", &parsed); err != nil {
		return fmt.Errorf("must be an integer")
	}
	if strings.TrimSpace(raw) != fmt.Sprint(parsed) {
		return fmt.Errorf("must be an integer")
	}
	*v.value = parsed
	*v.set = true
	return nil
}

type subjectValue struct {
	value *string
	set   *bool
}

func (v *subjectValue) String() string { return *v.value }
func (v *subjectValue) Set(raw string) error {
	*v.value = raw
	*v.set = true
	return nil
}

type seedValue struct {
	value *int64
	set   *bool
}

func (v *seedValue) String() string { return fmt.Sprint(*v.value) }
func (v *seedValue) Set(raw string) error {
	var parsed int64
	if _, err := fmt.Sscanf(raw, "%d", &parsed); err != nil {
		return fmt.Errorf("must be an integer")
	}
	if strings.TrimSpace(raw) != fmt.Sprint(parsed) {
		return fmt.Errorf("must be an integer")
	}
	*v.value = parsed
	*v.set = true
	return nil
}

func printTopHelp(w io.Writer) {
	fmt.Fprintf(w, "%s\n", appName)
	fmt.Fprintf(w, "Наскрізний варіант №%s: %s\n", variantNumber, variantName)
	fmt.Fprintln(w, "Commands:")
	fmt.Fprintln(w, "  analyze  Аналізує тривалість природних подій у online/offline режимі")
	fmt.Fprintln(w, "  help     Показує довідку")
	fmt.Fprintln(w, "  version  Показує версію")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  go run . -- analyze --count 20 --subject \"Вінниця\" [--seed 42]")
	fmt.Fprintln(w, "  go run . -- analyze --mode offline [--input dataset.json] [--report report.html]")
	fmt.Fprintln(w, "  go run . -- help")
	fmt.Fprintln(w, "  go run . -- version")
}

func writeResult(w io.Writer, subject string, values []analyzer.NaturalEventDuration, result analyzer.AnalysisResult) {
	fmt.Fprintf(w, "Тривалість подій для категорії %q (дні): %v\n", subject, values)
	fmt.Fprintf(w, "Кількість спостережень: %d\n", result.Count)
	fmt.Fprintf(w, "Сумарна тривалість: %d днів\n", result.Sum)
	fmt.Fprintf(w, "Мінімум: %d днів\n", result.Minimum)
	fmt.Fprintf(w, "Максимум: %d днів\n", result.Maximum)
	fmt.Fprintf(w, "Середнє: %.2f днів\n", result.Average)
	fmt.Fprintln(w, "Кількість за категоріями:")
	for _, category := range result.Categories {
		fmt.Fprintf(w, "  %s (%d–%d): %d\n", category.Name, category.Min, category.Max, category.Count)
	}
	fmt.Fprintln(w, "Повтори:")
	if len(result.Repeats) == 0 {
		fmt.Fprintln(w, "  повторів немає")
		return
	}
	for _, repeated := range result.Repeats {
		fmt.Fprintf(w, "  %d днів — %d появи\n", repeated.Value, repeated.Frequency)
	}
}
