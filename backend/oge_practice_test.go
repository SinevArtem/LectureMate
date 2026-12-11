package main

import (
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestGeneratedOGECatalog(t *testing.T) {
	catalog := practiceCatalog{count: make(map[string]int)}
	catalog.choices()
	catalog.equations()
	catalog.probabilities()
	catalog.graphs()
	catalog.formulas()
	catalog.inequalities()
	catalog.progressions()
	catalog.choiceExtras()
	catalog.probabilityExtras()
	catalog.transforms()
	if catalog.count[oge7Kind] != 288 || catalog.count[oge9Kind] != 216 || catalog.count[oge10Kind] != 426 ||
		catalog.count[oge11Kind] != 64 || catalog.count[oge12Kind] != 30 ||
		catalog.count[oge13Kind] != 36 || catalog.count[oge14Kind] != 30 {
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
					if strings.HasPrefix(item.Equation, "x") {
						verifySolutionChoice(t, item, i, option, correct)
						continue
					}
					if len(item.Details.Figure.Points) == 2 {
						verifyStatementChoice(t, item, i, option, correct)
						continue
					}
					row := intervalComparison(option, comparisonSigns.Replace(compactMath(option)), item.Details.Figure.Points[0].At)
					if (row.Status == "correct") != (i == correct-1) {
						t.Fatalf("%s: wrong inequality answer for %s: %s", item.ID, option, row.Status)
					}
				case "comparison":
					verifyComparisonChoice(t, item, i, option, correct)
				case "number-line":
					verifyNumberLineChoice(t, item, i, option, correct)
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
			if value.Sign() <= 0 || (item.Topic != "theorems" && value.Cmp(big.NewRat(1, 1)) >= 0) {
				t.Fatalf("%s: invalid probability %s", item.ID, answer)
			}
			if !terminating(value) {
				t.Fatalf("%s: non-terminating answer %s", item.ID, answer)
			}
			answer = decimal(value)
		case oge11Kind:
			fields := strings.Fields(answer)
			count := len(fields)
			if count == 1 {
				correct, err := strconv.Atoi(answer)
				if item.Topic == "transforms" {
					if err != nil || correct < 1 || correct > 4 || len(item.Details.Choices) != 4 ||
						len(item.Details.Figure.Graphs) != 1 {
						t.Fatalf("%s: invalid single graph answer %s", item.ID, answer)
					}
					break
				}
				t.Fatalf("%s: unexpected single-number answer %s", item.ID, answer)
			}
			if item.Details.Figure == nil || len(item.Details.Figure.Graphs) != count || len(item.Details.Choices) != count {
				t.Fatalf("%s: mismatched matching answer %s", item.ID, answer)
			}
			used := make(map[string]bool, count)
			for _, field := range fields {
				if field < "1" || field > strconv.Itoa(count) || used[field] {
					t.Fatalf("%s: invalid matching answer %s", item.ID, answer)
				}
				used[field] = true
			}
		case oge12Kind:
			value, ok := new(big.Rat).SetString(answer)
			if !ok {
				t.Fatalf("%s: invalid formula answer %s", item.ID, answer)
			}
			answer = decimal(value)
			verifyGuidedValueReview(t, item, review, answer)
		case oge13Kind:
			correct, err := strconv.Atoi(answer)
			if err != nil || len(item.Details.Choices) != 4 || correct < 1 || correct > 4 {
				t.Fatal(item.ID, answer, item.Details)
			}
			verifyIntervalAnswer(t, item, correct)
			if item.Details.Hint == "" {
				t.Fatalf("%s: missing error guide", item.ID)
			}
			probe, err := reviewForTask(item)
			if err != nil {
				t.Fatalf("%s: %v", item.ID, err)
			}
			wrong := "1"
			if answer == "1" {
				wrong = "2"
			}
			if row := probe.check("Ответ: " + wrong); row.Status != "incorrect" || !strings.Contains(row.Message, item.Details.Hint) {
				t.Fatalf("%s: wrong choice was not guided: %+v", item.ID, row)
			}
		case oge14Kind:
			value, ok := new(big.Rat).SetString(answer)
			if !ok || !value.IsInt() || value.Sign() <= 0 {
				t.Fatalf("%s: invalid progression answer %s", item.ID, answer)
			}
			verifyGuidedValueReview(t, item, review, answer)
		}
		if row := review.check("Ответ: " + answer); row.Status != "correct" || !review.solved() {
			t.Fatalf("%s: failed to accept %s: %s", item.ID, answer, row.Message)
		}
	}
}

var intervalNumbers = regexp.MustCompile(`-?[0-9]+`)

// verifyIntervalAnswer checks that the numbers in the correct interval choice
// match the inequality stored in the task equation.
func verifyIntervalAnswer(t *testing.T, item task, correct int) {
	t.Helper()
	choice := item.Details.Choices[correct-1]
	numbers := intervalNumbers.FindAllString(choice, -1)
	if len(numbers) == 0 {
		t.Fatalf("%s: no bounds in correct choice %s", item.ID, choice)
	}
	if strings.HasSuffix(item.Equation, "=0") && !strings.Contains(item.Equation, ";") {
		polynomial, err := equationDifference(item.Equation)
		if err != nil {
			t.Fatalf("%s: unparsable inequality equation %s", item.ID, item.Equation)
		}
		evaluate := func(bound int64) bool {
			value := new(big.Rat).Mul(&polynomial[2], big.NewRat(bound*bound, 1))
			value.Add(value, new(big.Rat).Mul(&polynomial[1], big.NewRat(bound, 1)))
			return value.Add(value, &polynomial[0]).Sign() == 0
		}
		if strings.HasPrefix(item.Equation, "x^{2}") {
			if polynomial[2].Sign() != 1 || len(numbers) != 2 ||
				!evaluate(mustAtoi(numbers[0])) || !evaluate(mustAtoi(numbers[1])) {
				t.Fatalf("%s: bounds %v are not roots of %s", item.ID, numbers, item.Equation)
			}
			return
		}
		if polynomial[2].Sign() != 0 || polynomial[1].Sign() == 0 ||
			len(numbers) != 1 || !evaluate(mustAtoi(numbers[0])) {
			t.Fatalf("%s: bound %v is not a root of %s", item.ID, numbers, item.Equation)
		}
		return
	}
	raw := intervalNumbers.FindAllString(item.Equation, -1)
	equationNumbers := make([]string, 0, len(raw))
	for _, number := range raw {
		if number != "0" {
			equationNumbers = append(equationNumbers, number)
		}
	}
	if len(equationNumbers) != 2 || equationNumbers[0] != numbers[0] || equationNumbers[1] != numbers[1] {
		t.Fatalf("%s: choice %s does not match system %s", item.ID, choice, item.Equation)
	}
}

func mustAtoi(text string) int64 {
	value, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		panic(err)
	}
	return value
}

// verifyGuidedValueReview checks that a wrong final answer gets a
// task-specific hint and that an assignment like "v = …" is accepted.
func verifyGuidedValueReview(t *testing.T, item task, review boardReview, answer string) {
	t.Helper()
	if item.Details.Hint == "" {
		t.Fatalf("%s: missing error guide", item.ID)
	}
	probe, err := reviewForTask(item)
	if err != nil {
		t.Fatalf("%s: %v", item.ID, err)
	}
	if row := probe.check("Ответ: 999999"); row.Status != "incorrect" || !strings.Contains(row.Message, item.Details.Hint) {
		t.Fatalf("%s: wrong answer was not guided: %+v", item.ID, row)
	}
	assigned, err := reviewForTask(item)
	if err != nil {
		t.Fatalf("%s: %v", item.ID, err)
	}
	if row := assigned.check("v = " + answer); row.Status != "correct" || !assigned.solved() {
		t.Fatalf("%s: variable assignment was rejected: %+v", item.ID, row)
	}
}

func TestMatchingReview(t *testing.T) {
	review := &matchingReview{expected: "3 4 2 1"}
	if row := review.check(`Ответ: 3 4 2 1`); row.Status != "correct" || !review.solved() {
		t.Fatalf("correct matching answer was rejected: %+v", row)
	}
	review = &matchingReview{expected: "3 4 2 1"}
	if row := review.check(`1 1 2 4`); row.Status != "incorrect" || !strings.Contains(row.Message, "1 из 4") {
		t.Fatalf("incorrect matching answer was not explained: %+v", row)
	}
	review = &matchingReview{expected: "2 3 1"}
	if row := review.check(`Ответ: 2 3 1`); row.Status != "correct" || !review.solved() {
		t.Fatalf("correct three-graph matching answer was rejected: %+v", row)
	}
	review = &matchingReview{expected: "2 3 1"}
	if row := review.check(`1 2 3 4`); row.Status != "unchecked" {
		t.Fatalf("wrong field count was not explained: %+v", row)
	}
}

// choiceRat parses a displayed choice (decimal, fraction or root form) into
// an exact number for ordering checks.
func choiceRat(t *testing.T, choice string) big.Rat {
	t.Helper()
	value, err := exactArithmetic(choice)
	if err != nil || !value.value.isScalar() {
		t.Fatalf("unparsable choice %q: %v", choice, err)
	}
	return value.value[0]
}

// verifySolutionChoice checks "Which number is (not) a solution of x < m?"
// tasks; the equation field carries the machine-checkable inequality.
func verifySolutionChoice(t *testing.T, item task, i int, option string, correct int) {
	t.Helper()
	runes := []rune(item.Equation)
	if len(runes) < 3 {
		t.Fatalf("%s: malformed equation %q", item.ID, item.Equation)
	}
	bound := choiceRat(t, string(runes[2:]))
	v := choiceRat(t, option)
	satisfied := false
	switch string(runes[1]) {
	case "<":
		satisfied = v.Cmp(&bound) < 0
	case "≤":
		satisfied = v.Cmp(&bound) <= 0
	case ">":
		satisfied = v.Cmp(&bound) > 0
	case "≥":
		satisfied = v.Cmp(&bound) >= 0
	default:
		t.Fatalf("%s: unknown sign in %q", item.ID, item.Equation)
	}
	if strings.Contains(item.Details.Prompt, "НЕ является") {
		satisfied = !satisfied
	}
	if satisfied != (i == correct-1) {
		t.Fatalf("%s: option %q matches=%t, correct=%d", item.ID, option, satisfied, correct)
	}
}

// verifyStatementChoice checks tasks with numbers a and b on an axis where
// exactly one statement about them is true for the shown positions.
func verifyStatementChoice(t *testing.T, item task, i int, option string, correct int) {
	t.Helper()
	points := item.Details.Figure.Points
	if len(points) != 2 || points[0].Label != "a" || points[1].Label != "b" {
		t.Fatalf("%s: unexpected statement figure %+v", item.ID, points)
	}
	va := decimal(big.NewRat(int64(points[0].At), 4))
	vb := decimal(big.NewRat(int64(points[1].At), 4))
	statement := strings.ReplaceAll(strings.ReplaceAll(option, "a", "("+va+")"), "b", "("+vb+")")
	row := numericComparison(statement, statement)
	if (row.Status == "correct") != (i == correct-1) {
		t.Fatalf("%s: statement %q is %s, correct=%d", item.ID, option, row.Status, correct)
	}
}

func verifyComparisonChoice(t *testing.T, item task, i int, option string, correct int) {
	t.Helper()
	switch {
	case strings.Contains(item.Equation, "\\frac"):
		bounds := strings.Split(item.Equation, "<")
		if len(bounds) != 3 {
			t.Fatalf("%s: malformed bounds %q", item.ID, item.Equation)
		}
		row := numericComparison(option, bounds[0]+"<"+option+"<"+bounds[2])
		if (row.Status == "correct") != (i == correct-1) {
			t.Fatalf("%s: wrong comparison answer for %s: %s", item.ID, option, row.Status)
		}
	case strings.Contains(item.Equation, "<x<"):
		parts := strings.Split(item.Equation, "<x<")
		if len(parts) != 2 {
			t.Fatalf("%s: malformed between equation %q", item.ID, item.Equation)
		}
		lo, hi := choiceRat(t, parts[0]), choiceRat(t, parts[1])
		v := choiceRat(t, option)
		inside := v.Cmp(&lo) > 0 && v.Cmp(&hi) < 0
		if inside != (i == correct-1) {
			t.Fatalf("%s: option %q inside=%t, correct=%d", item.ID, option, inside, correct)
		}
	case strings.Contains(option, "<"):
		row := numericComparison(option, option)
		if (row.Status == "correct") != (i == correct-1) {
			t.Fatalf("%s: chain %q is %s, correct=%d", item.ID, option, row.Status, correct)
		}
	default:
		v := choiceRat(t, option)
		strictlyGreatest, tied := true, false
		for _, other := range item.Details.Choices {
			if other == option {
				continue
			}
			o := choiceRat(t, other)
			if o.Cmp(&v) >= 0 {
				strictlyGreatest = false
			}
			if o.Cmp(&v) == 0 {
				tied = true
			}
		}
		if (strictlyGreatest && !tied) != (i == correct-1) {
			t.Fatalf("%s: option %q greatest=%t tied=%t, correct=%d", item.ID, option, strictlyGreatest, tied, correct)
		}
	}
}

func verifyNumberLineChoice(t *testing.T, item task, i int, option string, correct int) {
	t.Helper()
	points := item.Details.Figure.Points
	if item.Equation != "" {
		want, err := exactArithmetic(item.Equation)
		if err != nil {
			t.Fatalf("%s: unparsable value %q: %v", item.ID, item.Equation, err)
		}
		at := big.NewRat(int64(points[i].At), 4)
		if option != points[i].Label || (want.value[0].Cmp(at) == 0) != (i == correct-1) {
			t.Fatalf("%s: wrong answer for point %s", item.ID, option)
		}
		return
	}
	if len(points) == 2 {
		distance := big.NewRat(int64(abs(points[0].At-points[1].At)), 4)
		v := choiceRat(t, option)
		if (v.Cmp(distance) == 0) != (i == correct-1) {
			t.Fatalf("%s: distance option %q, correct=%d", item.ID, option, correct)
		}
		return
	}
	closest := strings.Contains(item.Details.Prompt, "ближе")
	rank := func(at int) int {
		if closest {
			return abs(at)
		}
		return at
	}
	best := 0
	for j := range points {
		if rank(points[j].At) < rank(points[best].At) {
			best = j
		}
	}
	for j := range points {
		if j != best && rank(points[j].At) == rank(points[best].At) {
			t.Fatalf("%s: non-unique extremal point", item.ID)
		}
	}
	if option != points[i].Label || (i == best) != (i == correct-1) {
		t.Fatalf("%s: label task option %q at index %d, correct=%d", item.ID, option, i, correct)
	}
}
