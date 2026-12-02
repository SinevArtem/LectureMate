package main

import (
	"math/big"
	"strconv"
	"strings"
	"testing"
)

func TestGeneratedOGECatalog(t *testing.T) {
	catalog := practiceCatalog{count: make(map[string]int)}
	catalog.choices()
	catalog.equations()
	catalog.probabilities()
	if catalog.count[oge7Kind] != 168 || catalog.count[oge9Kind] != 216 || catalog.count[oge10Kind] != 336 {
		t.Fatal(catalog.count)
	}
	seen := make(map[string]bool)
	for _, entry := range catalog.items {
		item := entry.task
		item.Answer = entry.Solution
		if seen[item.ID] {
			t.Fatalf("duplicate task ID %s", item.ID)
		}
		seen[item.ID] = true
		review, err := reviewForTask(item)
		if err != nil {
			t.Fatalf("%s: %v", item.ID, err)
		}
		answer := item.Answer
		switch item.Kind {
		case oge7Kind:
			correct, err := strconv.Atoi(answer)
			if err != nil || len(item.Details.Choices) != 4 || correct < 1 || correct > 4 {
				t.Fatal(item.ID, answer, item.Details)
			}
			for i, option := range item.Details.Choices {
				switch item.Topic {
				case "inequalities":
					row := intervalComparison(option, comparisonSigns.Replace(compactMath(option)), item.Details.Figure.Points[0].At)
					if (row.Status == "correct") != (i == correct-1) {
						t.Fatalf("%s: wrong inequality answer for %s: %s", item.ID, option, row.Status)
					}
				case "comparison":
					bounds := strings.Split(item.Equation, "<")
					row := numericComparison(option, bounds[0]+"<"+option+"<"+bounds[2])
					if (row.Status == "correct") != (i == correct-1) {
						t.Fatalf("%s: wrong comparison answer for %s: %s", item.ID, option, row.Status)
					}
				case "number-line":
					want, err := exactArithmetic(item.Equation)
					point := item.Details.Figure.Points[i]
					at := big.NewRat(int64(point.At), 4)
					if err != nil || option != point.Label || (want.value[0].Cmp(at) == 0) != (i == correct-1) {
						t.Fatalf("%s: wrong answer for point %s", item.ID, option)
					}
				}
			}
		case oge9Kind:
			if s, linear := review.(*linearExamReview); linear {
				equation, _ := equationDifference(item.Equation)
				if got := new(big.Rat).Quo(new(big.Rat).Neg(&equation[0]), &equation[1]); got.Cmp(s.expected) != 0 {
					t.Fatalf("%s: incorrect seed answer for %s", item.ID, item.Equation)
				}
				answer = decimal(s.expected)
			} else {
				s := review.(*quadraticExamReview)
				discriminant, ok := exactRoot(big.NewInt(int64(s.task.Discriminant)), 2)
				if !ok {
					t.Fatalf("%s: nonintegral discriminant root", item.ID)
				}
				var roots []int
				for _, sign := range []int{-1, 1} {
					numerator := -s.task.B + sign*int(discriminant.Int64())
					if numerator%(2*s.task.A) != 0 {
						t.Fatalf("%s: nonintegral root", item.ID)
					}
					roots = append(roots, numerator/(2*s.task.A))
				}
				want := strconv.Itoa(roots[0])
				if roots[0] != roots[1] {
					want += strconv.Itoa(roots[1])
				}
				if answer != want {
					t.Fatalf("%s: got %s, expected %s", item.ID, answer, want)
				}
			}
		case oge10Kind:
			value, _ := new(big.Rat).SetString(answer)
			if value.Sign() <= 0 || value.Cmp(big.NewRat(1, 1)) >= 0 {
				t.Fatalf("%s: invalid probability %s", item.ID, answer)
			}
			answer = decimal(value)
		}
		if row := review.check("Ответ: " + answer); row.Status != "correct" || !review.solved() {
			t.Fatalf("%s: failed to accept %s: %s", item.ID, answer, row.Message)
		}
	}
}
