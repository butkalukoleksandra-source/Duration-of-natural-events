package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/butkalukoleksandra-source/Duration-of-natural-events/analyzer"
)

const (
	appName       = "Duration of Natural Events"
	appVersion    = "1.0.0"
	variantName   = "Тривалість природних подій"
	variantNumber = "3"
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
		fmt.Fprintf(stderr, "Usage: %s analyze --count 20 --subject \"Вінниця\" [--seed 42]\n\n", appName)
		fmt.Fprintf(stderr, "Options:\n")
		fs.PrintDefaults()
	}

	count := 0
	subject := ""
	seed := int64(0)
	seedSet := false
	countSet := false
	subjectSet := false

	fs.Var(&countValue{value: &count, set: &countSet}, "count", "number of observations (5-100)")
	fs.Var(&subjectValue{value: &subject, set: &subjectSet}, "subject", "natural event category")
	fs.Var(&seedValue{value: &seed, set: &seedSet}, "seed", "optional reproducible generation seed")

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

	var (
		values []analyzer.NaturalEventDuration
		err    error
	)
	if seedSet {
		values, err = analyzer.GenerateSeed(count, subject, seed)
	} else {
		values, err = analyzer.Generate(count, subject)
	}
	if err != nil {
		fmt.Fprintf(stderr, "error: generator failed: %v\n", err)
		return 1
	}

	dataset, err := analyzer.NewDataset(subject, values)
	if err != nil {
		fmt.Fprintf(stderr, "error: invalid generated data: %v\n", err)
		return 1
	}
	result, err := dataset.Analyze()
	if err != nil {
		fmt.Fprintf(stderr, "error: analysis failed: %v\n", err)
		return 1
	}

	writeResult(stdout, dataset.Subject, values, result)
	return 0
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
	fmt.Fprintln(w, "  analyze  Аналізує згенеровану тривалість природних подій")
	fmt.Fprintln(w, "  help     Показує довідку")
	fmt.Fprintln(w, "  version  Показує версію")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  go run . -- analyze --count 20 --subject \"Вінниця\" [--seed 42]")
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
