package main

import (
	"errors"
	"reflect"
	"testing"
)

func TestNumericFormula(t *testing.T) {
	tests := map[string]string{
		"2 5 - 2 4":               "1",
		"(-5)^2-4(1)(6)":          "1",
		"0,1+0,2":                 "3/10",
		"2^2^3":                   "256",
		"-2²":                     "-4",
		"\\frac{2}{6}":            "1/3",
		"\\sqrt{9}-\\sqrt[3]{-8}": "5",
		"(-2)^{-3}":               "-1/8",
	}
	for expression, want := range tests {
		value, err := numericFormula(expression)
		if err != nil || value.RatString() != want {
			t.Errorf("%s: got %v, %v; want %s", expression, value, err, want)
		}
	}
	for expression, want := range map[string]error{
		"1/(2-2)": errDivision, "\\sqrt{-1}": errDomain, "2^{1000}": errFormula,
		"x+1": errFormula, "1+": errFormula, "\\sqrt{2}": errFormula,
	} {
		if _, err := numericFormula(expression); !errors.Is(err, want) {
			t.Errorf("%s: got %v; want %v", expression, err, want)
		}
	}
}

func TestDiscriminant(t *testing.T) {
	for _, tt := range []struct {
		input      string
		expected   int
		continuing bool
		status     string
	}{
		{"D = 25 - 24", 1, false, "correct"},
		{"D = b^2 - 4ac", 1, false, "unchecked"},
		{"= 1", 1, true, "correct"},
		{"= 1", 1, false, "unchecked"},
		{"25 - 24 = 1", 1, false, "unchecked"},
		{"\\Delta = b^2 - 4ac = 25 - 24 = 1", 1, false, "correct"},
		{"D = 25 - 23 = 1", 1, false, "incorrect"},
		{"D = 1/(2-2)", 1, false, "incorrect"},
		{"D = -4", -4, false, "correct"},
		{"D = 1.00000000000000001", 1, false, "incorrect"},
	} {
		row, _ := checkDiscriminant(tt.input, tt.expected, tt.continuing)
		if row.Status != tt.status {
			t.Errorf("%s: got %s (%s); want %s", tt.input, row.Status, row.Message, tt.status)
		}
	}
}

func TestSplitOcrLines(t *testing.T) {
	for input, want := range map[string][]string{
		"$$\n\\begin{array}{l} 4 0 + 1 0 = 8 \\\\ 4 / 8 = 1 2 \\\\ \\end{array}\n$$": {"4 0 + 1 0 = 8", "4 / 8 = 1 2"},
		"\\begin{aligned}D&=25-24\\\\[2pt]&=1\\end{aligned}":                         {"D=25-24", "=1"},
		"$$\nD=\\frac{2}{2}\n$$": {"D=\\frac{2}{2}"},
		"D = 25\n - 24":          {"D = 25\n - 24"},
	} {
		if got := splitOcrLines(input); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %q; want %q", input, got, want)
		}
	}
}
