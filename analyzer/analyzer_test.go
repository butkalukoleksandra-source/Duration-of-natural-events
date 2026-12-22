package analyzer

import (
	"reflect"
	"strings"
	"testing"
)

func TestDatasetAnalyzeTable(t *testing.T) {
	tests := []struct {
		name      string
		subject   string
		values    []NaturalEventDuration
		want      AnalysisResult
		wantError string
	}{
		{
			name:    "коректний статичний набір",
			subject: "Вінниця",
			values:  []NaturalEventDuration{10, 12, 10, 15, 20},
			want: AnalysisResult{
				Count:   5,
				Sum:     67,
				Minimum: 10,
				Maximum: 20,
				Average: 13.4,
				Categories: []CategoryCount{
					{Name: "Коротка", Min: 1, Max: 7, Count: 0},
					{Name: "Середня", Min: 8, Max: 30, Count: 5},
					{Name: "Тривала", Min: 31, Max: 120, Count: 0},
					{Name: "Дуже тривала", Min: 121, Max: 365, Count: 0},
				},
				Repeats: []RepeatedDuration{{Value: 10, Frequency: 2}},
			},
		},
		{
			name:    "граничні значення категорій",
			subject: "Посуха",
			values:  []NaturalEventDuration{1, 7, 8, 30, 31, 120, 121, 365, 365},
			want: AnalysisResult{
				Count:   9,
				Sum:     1048,
				Minimum: 1,
				Maximum: 365,
				Average: float64(1048) / 9,
				Categories: []CategoryCount{
					{Name: "Коротка", Min: 1, Max: 7, Count: 2},
					{Name: "Середня", Min: 8, Max: 30, Count: 2},
					{Name: "Тривала", Min: 31, Max: 120, Count: 2},
					{Name: "Дуже тривала", Min: 121, Max: 365, Count: 3},
				},
				Repeats: []RepeatedDuration{{Value: 365, Frequency: 2}},
			},
		},
		{
			name:    "набір без повторів",
			subject: "Повінь",
			values:  []NaturalEventDuration{1, 8, 31, 121, 365},
			want: AnalysisResult{
				Count:   5,
				Sum:     526,
				Minimum: 1,
				Maximum: 365,
				Average: 105.2,
				Categories: []CategoryCount{
					{Name: "Коротка", Min: 1, Max: 7, Count: 1},
					{Name: "Середня", Min: 8, Max: 30, Count: 1},
					{Name: "Тривала", Min: 31, Max: 120, Count: 1},
					{Name: "Дуже тривала", Min: 121, Max: 365, Count: 2},
				},
				Repeats: []RepeatedDuration{},
			},
		},
		{
			name:    "кілька повторів у стабільному порядку",
			subject: "Пожежа",
			values:  []NaturalEventDuration{20, 5, 20, 100, 5, 100, 5},
			want: AnalysisResult{
				Count:   7,
				Sum:     255,
				Minimum: 5,
				Maximum: 100,
				Average: float64(255) / 7,
				Categories: []CategoryCount{
					{Name: "Коротка", Min: 1, Max: 7, Count: 3},
					{Name: "Середня", Min: 8, Max: 30, Count: 2},
					{Name: "Тривала", Min: 31, Max: 120, Count: 2},
					{Name: "Дуже тривала", Min: 121, Max: 365, Count: 0},
				},
				Repeats: []RepeatedDuration{
					{Value: 5, Frequency: 3},
					{Value: 20, Frequency: 2},
					{Value: 100, Frequency: 2},
				},
			},
		},
		{
			name:      "недостатній набір",
			subject:   "Ураган",
			values:    []NaturalEventDuration{1, 2, 3, 4},
			wantError: "count",
		},
		{
			name:      "значення поза предметним діапазоном",
			subject:   "Снігопад",
			values:    []NaturalEventDuration{1, 2, 3, 4, 366},
			wantError: "duration",
		},
		{
			name:      "порожній предметний параметр",
			subject:   "  ",
			values:    []NaturalEventDuration{1, 2, 3, 4, 5},
			wantError: "subject",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dataset, err := NewDataset(tt.subject, tt.values)
			if tt.wantError != "" {
				if err == nil {
					t.Fatalf("очікувана помилка містить %q, отримано nil", tt.wantError)
				}
				if !strings.Contains(err.Error(), tt.wantError) {
					t.Fatalf("очікувана помилка містить %q, отримано %q", tt.wantError, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("неочікувана помилка: %v", err)
			}

			got, err := dataset.Analyze()
			if err != nil {
				t.Fatalf("неочікувана помилка аналізу: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("очікуваний результат:\n%+v\nфактичний результат:\n%+v", tt.want, got)
			}
		})
	}
}

func TestGenerateSeedIsReproducible(t *testing.T) {
	first, err := GenerateSeed(20, "Вінниця", 42)
	if err != nil {
		t.Fatalf("GenerateSeed: %v", err)
	}
	second, err := GenerateSeed(20, "Вінниця", 42)
	if err != nil {
		t.Fatalf("GenerateSeed: %v", err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("однаковий seed має давати однаковий набір: перший=%v, другий=%v", first, second)
	}
}
