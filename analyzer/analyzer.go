package analyzer

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

const (
	MinCount      = 5
	MaxCount      = 100
	MaxSubjectLen = 100
	MinDuration   = 1
	MaxDuration   = 365
)

type NaturalEventDuration int

type Dataset struct {
	Subject   string
	durations []NaturalEventDuration
}

type CategoryCount struct {
	Name  string
	Min   NaturalEventDuration
	Max   NaturalEventDuration
	Count int
}

type RepeatedDuration struct {
	Value     NaturalEventDuration
	Frequency int
}

type AnalysisResult struct {
	Count      int
	Sum        int
	Minimum    NaturalEventDuration
	Maximum    NaturalEventDuration
	Average    float64
	Categories []CategoryCount
	Repeats    []RepeatedDuration
}

func (d *Dataset) Durations() []NaturalEventDuration {
	if d == nil {
		return nil
	}
	copied := make([]NaturalEventDuration, len(d.durations))
	copy(copied, d.durations)
	return copied
}

func NewDataset(subject string, durations []NaturalEventDuration) (*Dataset, error) {
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return nil, fmt.Errorf("subject must not be empty")
	}
	if len([]rune(subject)) > MaxSubjectLen {
		return nil, fmt.Errorf("subject must not exceed %d characters", MaxSubjectLen)
	}
	if len(durations) < MinCount || len(durations) > MaxCount {
		return nil, fmt.Errorf("count must be between %d and %d", MinCount, MaxCount)
	}

	copied := make([]NaturalEventDuration, len(durations))
	copy(copied, durations)
	for i, duration := range copied {
		if duration < MinDuration || duration > MaxDuration {
			return nil, fmt.Errorf("duration at index %d must be between %d and %d", i, MinDuration, MaxDuration)
		}
	}

	return &Dataset{Subject: subject, durations: copied}, nil
}

func Generate(count int, subject string) ([]NaturalEventDuration, error) {
	if count < MinCount || count > MaxCount {
		return nil, fmt.Errorf("count must be between %d and %d", MinCount, MaxCount)
	}
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return nil, fmt.Errorf("subject must not be empty")
	}
	return generate(count, rand.New(rand.NewSource(time.Now().UnixNano())))
}

func GenerateSeed(count int, subject string, seed int64) ([]NaturalEventDuration, error) {
	if count < MinCount || count > MaxCount {
		return nil, fmt.Errorf("count must be between %d and %d", MinCount, MaxCount)
	}
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return nil, fmt.Errorf("subject must not be empty")
	}
	return generate(count, rand.New(rand.NewSource(seed)))
}

func generate(count int, rng *rand.Rand) ([]NaturalEventDuration, error) {
	values := make([]NaturalEventDuration, count)
	for i := range values {
		values[i] = NaturalEventDuration(MinDuration + rng.Intn(MaxDuration-MinDuration+1))
	}
	return values, nil
}

func (d Dataset) CategoryCounts() []CategoryCount {
	categories := []CategoryCount{
		{Name: "Коротка", Min: 1, Max: 7},
		{Name: "Середня", Min: 8, Max: 30},
		{Name: "Тривала", Min: 31, Max: 120},
		{Name: "Дуже тривала", Min: 121, Max: 365},
	}

	for _, duration := range d.durations {
		for i := range categories {
			if duration >= categories[i].Min && duration <= categories[i].Max {
				categories[i].Count++
				break
			}
		}
	}
	return categories
}

func (d Dataset) RepeatedDurations() []RepeatedDuration {
	frequencies := make(map[NaturalEventDuration]int)
	for _, duration := range d.durations {
		frequencies[duration]++
	}

	uniqueValues := make([]NaturalEventDuration, 0, len(frequencies))
	for duration, frequency := range frequencies {
		if frequency > 1 {
			uniqueValues = append(uniqueValues, duration)
		}
	}
	sortDurations(uniqueValues)

	repeated := make([]RepeatedDuration, 0, len(uniqueValues))
	for _, duration := range uniqueValues {
		repeated = append(repeated, RepeatedDuration{
			Value:     duration,
			Frequency: frequencies[duration],
		})
	}
	return repeated
}

func sortDurations(values []NaturalEventDuration) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}

func (d *Dataset) Analyze() (AnalysisResult, error) {
	if d == nil || len(d.durations) == 0 {
		return AnalysisResult{}, fmt.Errorf("dataset is empty")
	}

	sum := 0
	minimum := d.durations[0]
	maximum := d.durations[0]
	for _, duration := range d.durations {
		value := int(duration)
		sum += value
		if duration < minimum {
			minimum = duration
		}
		if duration > maximum {
			maximum = duration
		}
	}

	return AnalysisResult{
		Count:      len(d.durations),
		Sum:        sum,
		Minimum:    minimum,
		Maximum:    maximum,
		Average:    float64(sum) / float64(len(d.durations)),
		Categories: d.CategoryCounts(),
		Repeats:    d.RepeatedDurations(),
	}, nil
}
