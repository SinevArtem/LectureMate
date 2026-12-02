package main

import (
	"strings"
	"testing"
)

func TestSolutionReview(t *testing.T) {
	s := solutionReview{task: task{A: 1, B: -5, C: 6, Discriminant: 1}}
	for _, step := range []struct {
		line, status string
	}{
		{"x² - 5x + 6 = 0", "correct"},
		{"b = 5", "incorrect"},
		{"b = -5", "correct"},
		{"D = (-5)^2 - 4(1)(6)", "correct"},
		{"= 2", "incorrect"},
		{"25 - 24 = 2", "incorrect"},
		{"x² + 6 = 5x", "correct"},
		{"2x²-10x+12=0", "correct"},
		{"(x-2)(x-3)=0", "correct"},
		{"(x-2)(x+3)=0", "incorrect"},
		{"x-2=0", "correct"},
		{"x+2=0", "incorrect"},
		{"x_1 = 2", "correct"},
		{"x_2 = 2", "incorrect"},
		{"x_2 = 3", "correct"},
		{"x = \\frac{-b\\pm\\sqrt{D}}{2a}", "correct"},
		{"x = \\frac{5\\pm1}{2} = 3\\pm1", "incorrect"},
		{"x = \\frac{5\\pm1}{", "unchecked"},
		{"x^3=0", "unchecked"},
		{"1/0=0", "incorrect"},
		{"нечитаемая запись", "unchecked"},
		{"\\text{нет корней}", "incorrect"},
	} {
		row := s.check(step.line)
		if row.Status != step.status {
			t.Errorf("%s: got %s (%s); want %s", step.line, row.Status, row.Message, step.status)
		}
	}
}

func TestIrrationalAndMissingRoots(t *testing.T) {
	s := solutionReview{task: task{A: 1, B: 0, C: -2, Discriminant: 8}}
	for _, expression := range []string{"x_{1,2}=\\pm\\sqrt{2}", "x=\\frac{\\pm\\sqrt{8}}{2}", "x_1=\\sqrt{2}"} {
		if row := s.check(expression); row.Status != "correct" {
			t.Errorf("%s: %#v", expression, row)
		}
	}
	if row := s.check("x=1+\\sqrt{2}"); row.Status != "incorrect" {
		t.Fatal(row)
	}
	s = solutionReview{task: task{A: 1, B: 0, C: 1, Discriminant: -4}}
	if row := s.check("D < 0"); row.Status != "correct" || !strings.Contains(row.Message, "вывод") {
		t.Fatal(row)
	}
	if row := s.check("нет действительных корней"); row.Status != "correct" {
		t.Fatal(row)
	}
}

func TestSolutionReviewNormalizedCoefficients(t *testing.T) {
	s := solutionReview{task: task{A: 2, B: -7, C: 3, Discriminant: 25}}
	for _, line := range []string{"x^2-3.5x+1.5=0", "a=1", "b=-3.5", "D=6.25", "x=\\frac{-b\\pm\\sqrt D}{2a}"} {
		if row := s.check(line); row.Status != "correct" {
			t.Errorf("%s: %#v", line, row)
		}
	}
}

func TestSeparateRootFractions(t *testing.T) {
	s := solutionReview{task: task{A: 1, B: -5, C: 6, Discriminant: 1}}
	if row := s.check("x_{1}=\\frac{5+1}{2}=3"); row.Status != "correct" || !strings.Contains(row.Message, "x₁ записан верно") {
		t.Fatal(row)
	}
	if row := s.check("x_{2}=\\frac{5-1}{2}=3"); row.Status != "incorrect" {
		t.Fatal(row)
	}
	if row := s.check("x_{2}=\\frac{5-1}{2}=2"); row.Status != "correct" || !strings.Contains(row.Message, "Оба значения подходят") {
		t.Fatal(row)
	}
}
