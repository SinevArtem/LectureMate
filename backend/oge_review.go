package main

import (
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

func reviewForTask(t task) (boardReview, error) {
	switch t.Kind {
	case oge7Kind:
		return &choiceReview{task: t}, nil
	case oge9Kind:
		equation, err := equationDifference(t.Equation)
		if err != nil {
			return nil, err
		}
		if t.Topic == "linear" {
			answer, ok := new(big.Rat).SetString(t.Answer)
			if !ok || equation[2].Sign() != 0 || equation[1].Sign() == 0 {
				return nil, errFormula
			}
			return &linearExamReview{arithmeticReview: arithmeticReview{expected: answer}}, nil
		}
		if !equation[2].IsInt() || !equation[1].IsInt() || !equation[0].IsInt() || equation[2].Sign() == 0 {
			return nil, errFormula
		}
		t.A, t.B, t.C = int(equation[2].Num().Int64()), int(equation[1].Num().Int64()), int(equation[0].Num().Int64())
		t.Discriminant = t.B*t.B - 4*t.A*t.C
		return &quadraticExamReview{solutionReview: solutionReview{task: t}}, nil
	case oge10Kind:
		answer, ok := new(big.Rat).SetString(t.Answer)
		if !ok {
			return nil, errFormula
		}
		return &probabilityReview{arithmeticReview: arithmeticReview{expected: answer}}, nil
	case oge11Kind:
		if t.Topic == "transforms" && t.Details != nil && t.Details.Figure != nil &&
			len(t.Details.Figure.Graphs) == 1 && len(t.Details.Choices) > 0 {
			return &choiceReview{task: t}, nil
		}
		return &matchingReview{expected: t.Answer}, nil
	case oge12Kind, oge14Kind:
		answer, ok := new(big.Rat).SetString(t.Answer)
		if !ok {
			return nil, errFormula
		}
		guide := ""
		if t.Details != nil {
			guide = t.Details.Hint
		}
		return &valueReview{arithmeticReview: arithmeticReview{expected: answer, Guide: guide}}, nil
	case oge13Kind:
		return &choiceReview{task: t}, nil
	case oge6Kind, oge8Kind:
		answer, err := exactArithmetic(t.Equation)
		if err != nil {
			return nil, err
		}
		if !answer.value.isScalar() {
			return nil, errFormula
		}
		return &arithmeticReview{expected: &answer.value[0]}, nil
	default:
		return &solutionReview{task: t}, nil
	}
}

// valueReview checks computed values for formula and progression tasks. It
// accepts a line that assigns the result to a single variable, e.g. "v = 15"
// or "a₈ = 25 + 21 = 46", and appends a task-specific hint when the final
// answer does not match.
type valueReview struct {
	arithmeticReview
}

var variableAssignment = regexp.MustCompile(`^[A-Za-zА-Яа-я][₀-₉0-9]{0,2}$`)

func (s *valueReview) check(latex string) resultRow {
	line, labelled := splitAnswer(latex)
	if !labelled {
		if left, right, ok := strings.Cut(strings.TrimSpace(line), "="); ok && variableAssignment.MatchString(strings.TrimSpace(left)) {
			row := s.arithmeticReview.check("Ответ: " + strings.TrimSpace(right))
			row.Latex = latex
			return row
		}
	}
	return s.arithmeticReview.check(latex)
}

type matchingReview struct {
	expected string
	complete bool
}

func (s *matchingReview) breakChain() {}

func (s *matchingReview) solved() bool { return s.complete }

func (s *matchingReview) check(latex string) resultRow {
	line, _ := splitAnswer(latex)
	line = strings.TrimSpace(strings.TrimSuffix(line, "."))
	line = strings.NewReplacer("–", " ", "—", " ", "-", " ", ",", " ", ";", " ", "→", " ", "\\,", " ", "\\;", " ", "\\quad", " ", "\\qquad", " ").Replace(line)
	fields := strings.Fields(line)
	expected := strings.Fields(s.expected)
	count := len(expected)
	if len(fields) != count {
		return feedback(latex, "unchecked", fmt.Sprintf("Запишите %s номера вариантов в порядке графиков, например: %s.", numberWord(count), exampleSequence(count)))
	}
	for _, field := range fields {
		if value, err := strconv.Atoi(field); err != nil || value < 1 || value > count {
			return feedback(latex, "unchecked", fmt.Sprintf("Каждое соответствие должно быть номером варианта от 1 до %d.", count))
		}
	}
	answer := strings.Join(fields, " ")
	if answer == s.expected {
		s.complete = true
		return feedback(latex, "correct", "Все соответствия установлены верно.")
	}
	correct := 0
	wrong := make([]string, 0, len(fields))
	for i := range fields {
		if fields[i] == expected[i] {
			correct++
		} else {
			wrong = append(wrong, strconv.Itoa(i+1))
		}
	}
	return feedback(latex, "incorrect", fmt.Sprintf("Верно установлено %d из %d соответствий. Проверьте графики %s и номера вариантов.", correct, count, strings.Join(wrong, ", ")))
}

func numberWord(n int) string {
	return [5]string{"", "один", "два", "три", "четыре"}[n]
}

func exampleSequence(n int) string {
	fields := make([]string, n)
	for i := range fields {
		fields[i] = strconv.Itoa(i + 1)
	}
	return strings.Join(fields, " ")
}

func equationDifference(line string) (*polynomial, error) {
	left, right, ok := strings.Cut(line, "=")
	if !ok {
		return nil, errFormula
	}
	options := formulaOptions{variable: true}
	a, err := parseFormula(compactArithmetic(left), options)
	if err != nil {
		return nil, err
	}
	b, err := parseFormula(compactArithmetic(right), options)
	if err != nil {
		return nil, err
	}
	return a, a.combine(b, true)
}

type choiceReview struct {
	task    task
	answer  bool
	mistake bool
}

var (
	comparisonSigns = strings.NewReplacer("\\leq", "≤", "\\geq", "≥", "\\neq", "≠",
		"\\le", "≤", "\\ge", "≥", "\\ne", "≠", "<=", "≤", ">=", "≥", "!=", "≠")
	comparisonSign = regexp.MustCompile(`[<>=≤≥≠]`)
	latinWord      = regexp.MustCompile(`[A-Za-z]+`)
	choiceDigit    = regexp.MustCompile(`^[1-4]$`)
	rootSequence   = regexp.MustCompile(`^-?[0-9]+(?:-[0-9]+)*$`)
	separatedRoots = regexp.MustCompile(`^-?[0-9]+(?:[,;]-?[0-9]+)+$`)
	probabilityP   = regexp.MustCompile(`^[PРpр](\([^=]{1,48}\))?=`)
)

func (s *choiceReview) breakChain() {}
func (s *choiceReview) solved() bool {
	return s.answer && !s.mistake
}

func (s *choiceReview) check(latex string) resultRow {
	line, labelled := splitAnswer(latex)
	line = strings.TrimPrefix(strings.TrimSuffix(compactMath(line), "."), "№")
	line = arithmeticBox.ReplaceAllString(line, "$1")
	if choiceDigit.MatchString(line) {
		s.answer = line == s.task.Answer
		if s.answer {
			return feedback(latex, "correct", "Вариант выбран верно. В бланк запишите "+line+".")
		}
		if s.task.Details != nil && s.task.Details.Hint != "" {
			return feedback(latex, "incorrect", "Этот вариант не подходит. "+s.task.Details.Hint)
		}
		return feedback(latex, "incorrect", "Этот вариант не подходит. Проверьте числа и знаки неравенства.")
	}
	if labelled || blankNumber.MatchString(line) {
		s.answer = false
		return feedback(latex, "unchecked", "В бланк нужен номер варианта от 1 до 4.")
	}
	line = comparisonSigns.Replace(line)
	if details := s.task.Details; details != nil && details.Figure != nil {
		for _, point := range details.Figure.Points {
			if point.Label == "a" && strings.Contains(line, "a") {
				row := intervalComparison(latex, line, point.At)
				s.mistake = s.mistake || row.Status == "incorrect"
				return row
			}
		}
	}
	row := numericComparison(latex, line)
	s.mistake = s.mistake || row.Status == "incorrect"
	return row
}

func intervalComparison(latex, line string, midpoint int) resultRow {
	line = latinWord.ReplaceAllStringFunc(line, func(word string) string {
		if word == "a" {
			return "x"
		}
		return word
	})
	operators := comparisonSign.FindAllString(line, -1)
	if len(operators) == 0 || len(line) > 512 {
		return unclearStep(latex)
	}
	parts := comparisonSign.Split(line, -1)
	bounds := [2]*big.Rat{big.NewRat(int64(midpoint-2), 4), big.NewRat(int64(midpoint+2), 4)}
	for i, op := range operators {
		difference, err := equationDifference(parts[i] + "=" + parts[i+1])
		if err != nil || difference[2].Sign() != 0 {
			return unclearStep(latex)
		}
		at := func(bound *big.Rat) int {
			value := new(big.Rat).Mul(&difference[1], bound)
			return value.Add(value, &difference[0]).Sign()
		}
		left, right := at(bounds[0]), at(bounds[1])
		lo, hi := min(left, right), max(left, right)
		negative, positive := hi <= 0 && lo < 0, lo >= 0 && hi > 0
		valid := map[string]bool{"<": negative, "≤": hi <= 0, "=": lo == 0 && hi == 0,
			"≠": negative || positive, "≥": lo >= 0, ">": positive}
		if !valid[op] {
			return feedback(latex, "incorrect", "Сравнение не следует из положения точки на прямой. Проверьте числа и знак.")
		}
	}
	return feedback(latex, "correct", "Сравнение согласуется с точкой на прямой.")
}

func numericComparison(latex, line string) resultRow {
	operators := comparisonSign.FindAllString(line, -1)
	if len(operators) == 0 || len(line) > 512 {
		return unclearStep(latex)
	}
	var previous *big.Rat
	for i, part := range comparisonSign.Split(line, -1) {
		value, err := exactArithmetic(part)
		if err != nil || !value.value.isScalar() {
			return unclearStep(latex)
		}
		current := &value.value[0]
		if previous != nil {
			order := previous.Cmp(current)
			valid := map[string]bool{"<": order < 0, "≤": order <= 0, "=": order == 0,
				"≠": order != 0, "≥": order >= 0, ">": order > 0}
			if !valid[operators[i-1]] {
				return feedback(latex, "incorrect", "Проверьте знак сравнения. Эти числа расположены иначе.")
			}
		}
		previous = current
	}
	return feedback(latex, "correct", "Сравнение выполнено верно.")
}

type linearExamReview struct {
	arithmeticReview
}

func (s *linearExamReview) check(latex string) resultRow {
	line := compactArithmetic(stripMath(latex))
	if rhs, ok := strings.CutPrefix(line, "x="); ok {
		row := s.arithmeticReview.check("Ответ: " + rhs)
		row.Latex = latex
		return row
	}
	if !strings.Contains(line, "x") {
		return s.arithmeticReview.check(latex)
	}
	s.breakChain()
	value, err := equationDifference(line)
	if isDomainError(err) {
		s.mistake = true
		return feedback(latex, "incorrect", err.Error())
	}
	if err != nil || value[2].Sign() != 0 {
		return unclearStep(latex)
	}
	if value[1].Sign() != 0 {
		root := new(big.Rat).Quo(new(big.Rat).Neg(&value[0]), &value[1])
		if root.Cmp(s.expected) == 0 {
			return feedback(latex, "correct", "Уравнение равносильно исходному. Продолжите до числового значения x.")
		}
	}
	s.mistake = true
	return feedback(latex, "incorrect", "После этого преобразования изменилось решение уравнения. Проверьте вычисление.")
}

type quadraticExamReview struct {
	solutionReview
	answer  bool
	mistake bool
}

func (s *quadraticExamReview) solved() bool {
	return s.answer && !s.mistake
}

func (s *quadraticExamReview) check(latex string) resultRow {
	line, labelled := splitAnswer(latex)
	line = arithmeticBox.ReplaceAllString(strings.TrimSuffix(compactMath(line), "."), "$1")
	if rootSequence.MatchString(line) || labelled || separatedRoots.MatchString(line) {
		s.answer = line == s.task.Answer
		if s.answer {
			return feedback(latex, "correct", "Ответ верный. В бланк запишите "+line+".")
		}
		if separatedRoots.MatchString(line) {
			return feedback(latex, "unchecked", "Запишите корни по возрастанию слитно, без разделителей.")
		}
		return feedback(latex, "incorrect", "Ответ не совпадает с решением. Проверьте корни и порядок записи.")
	}
	row := s.solutionReview.check(latex)
	s.mistake = s.mistake || row.Status == "incorrect"
	if row.Status == "correct" && s.solutionReview.solved() {
		if s.task.Discriminant == 0 && strings.HasSuffix(line, "="+s.task.Answer) {
			s.answer = true
			return feedback(latex, "correct", "Корень найден верно. В бланк запишите "+s.task.Answer+".")
		}
		row.Message += " Запишите итог отдельной строкой в формате бланка."
	}
	return row
}

type probabilityReview struct {
	arithmeticReview
}

func (s *probabilityReview) check(latex string) resultRow {
	line := compactArithmetic(stripMath(latex))
	prefix := probabilityP.FindString(line)
	if prefix == "" {
		return s.arithmeticReview.check(latex)
	}
	rhs := strings.TrimPrefix(line, prefix)
	input := "Ответ: " + rhs
	if strings.Contains(prefix, "(") {
		input = rhs
	}
	row := s.arithmeticReview.checkArithmetic(input, strings.Contains(prefix, "("))
	row.Latex = latex
	return row
}
