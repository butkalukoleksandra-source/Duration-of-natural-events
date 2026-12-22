package main

import (
	"bytes"
	"strings"
	"testing"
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
			if tt.code == 0 && stdout.Len() == 0 {
				t.Fatal("успішний запуск повинен писати в stdout")
			}
			if tt.code != 0 && stderr.Len() == 0 {
				t.Fatal("помилка повинна писати в stderr")
			}
		})
	}
}
