package main

import (
	"errors"
	"math/big"
	"strings"
)

type solutionReview struct {
	task         task
	working      *polynomial
	continuation string
	roots        [2]*polynomial
	named        [2]bool
	otherRoots   [2]*polynomial
	unfinished   bool
	noRoots      bool
}

func (s *solutionReview) breakChain() {
	s.continuation = ""
}

func (s *solutionReview) solved() bool {
	if s.task.Discriminant < 0 {
		return s.noRoots
	}
	if s.unfinished {
		return false
	}
	for i := range s.named {
		if s.named[i] && s.roots[i] == nil {
			return false
		}
	}
	var first *polynomial
	for _, root := range [4]*polynomial{s.roots[0], s.roots[1], s.otherRoots[0], s.otherRoots[1]} {
		if root == nil {
			continue
		}
		if s.task.Discriminant == 0 || (first != nil && !sameValue(first, root)) {
			return true
		}
		first = root
	}
	return false
}

func feedback(latex, status, message string) resultRow {
	return resultRow{Latex: latex, Status: status, Message: message}
}

func unclearStep(latex string) resultRow {
	return feedback(latex, "unchecked", "Не удалось проверить этот шаг. Сверьте распознанную строку и запишите одно действие целиком.")
}

func isDomainError(err error) bool {
	return errors.Is(err, errDivision) || errors.Is(err, errDomain)
}

var rootNotation = strings.NewReplacer("_", "", "{", "", "}", "", "₁", "1", "₂", "2", ".", ",")

func stepSymbol(value string) string { return rootNotation.Replace(compactMath(value)) }

func (s *solutionReview) coefficients() *polynomial {
	if s.working != nil {
		return s.working
	}
	p := new(polynomial)
	for i, value := range []int{s.task.C, s.task.B, s.task.A} {
		p[i].SetInt64(int64(value))
	}
	return p
}

func (s *solutionReview) discriminant() *big.Rat {
	if s.working == nil {
		return big.NewRat(int64(s.task.Discriminant), 1)
	}
	c := s.working
	square := new(big.Rat).Mul(&c[1], &c[1])
	product := new(big.Rat).Mul(&c[2], &c[0])
	return square.Sub(square, product.Mul(product, big.NewRat(4, 1)))
}

func (s *solutionReview) check(latex string) resultRow {
	if len(latex) > 512 {
		s.continuation = ""
		return unclearStep(latex)
	}
	line := stripMath(latex)
	line = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(line, "\\Rightarrow"), "⇒"))
	parts := strings.Split(line, "=")
	left := strings.TrimSpace(discriminantD.ReplaceAllString(strings.TrimSpace(parts[0]), "$1"))
	continuing := len(parts) > 1 && left == "" && s.continuation != ""
	if continuing {
		left, parts[0] = s.continuation, s.continuation
	}
	s.continuation = ""
	symbol := stepSymbol(left)
	switch strings.TrimSuffix(strings.ToLower(left), ".") {
	case "d", "д", "δ", "\\delta", "дискриминант":
		row, _ := checkDiscriminantValue(strings.Join(parts, "="), s.discriminant(), false)
		row.Latex = latex
		s.continuation = left
		return row
	case "нет корней", "нет действительных корней", "корней нет", "действительных корней нет":
		if len(parts) == 1 {
			return s.checkNoRoots(latex)
		}
	}
	switch compactMath(line) {
	case "\\varnothing", "\\emptyset", "x\\in\\varnothing", "x\\in\\emptyset", "x=\\varnothing", "x=\\emptyset":
		return s.checkNoRoots(latex)
	}
	if text := strings.ToLower(compactMath(line)); text == "d<0" || text == "\\delta<0" || text == "δ<0" {
		if s.task.Discriminant < 0 {
			return feedback(latex, "correct", "Дискриминант отрицательный. Сделайте вывод о действительных корнях.")
		}
		return feedback(latex, "incorrect", "Дискриминант этого уравнения не отрицательный. Проверьте вычисление D.")
	}
	if len(parts) < 2 {
		return unclearStep(latex)
	}
	switch symbol {
	case "x", "x1", "x2", "x1,2", "x2,1":
		s.continuation = left
		if len(parts) > 2 {
			other := stepSymbol(parts[1])
			if (symbol == "x1" && other == "x2") || (symbol == "x2" && other == "x1") {
				s.continuation = "x1,2"
				return s.root(latex, "x1,2", parts[2:])
			}
		}
		return s.root(latex, symbol, parts[1:])
	case "a", "b", "c":
		s.continuation = left
		value, row := numericEquality(latex, parts[1:])
		if value == nil {
			return row
		}
		coefficient := &s.coefficients()['c'-symbol[0]]
		if value.Cmp(coefficient) == 0 {
			return feedback(latex, "correct", "Коэффициент "+symbol+" определён верно.")
		}
		return feedback(latex, "incorrect", "Проверьте значение и знак коэффициента "+symbol+" в уравнении.")
	default:
		if strings.Contains(compactMath(line), "x") {
			if len(parts) == 2 {
				return s.equation(latex, parts)
			}
			return unclearStep(latex)
		}
		_, row := numericEquality(latex, parts)
		return row
	}
}

func (s *solutionReview) checkNoRoots(latex string) resultRow {
	if s.task.Discriminant < 0 {
		s.noRoots = true
		return feedback(latex, "correct", "Верно, у этого уравнения нет действительных корней.")
	}
	s.unfinished = true
	return feedback(latex, "incorrect", "У этого уравнения есть действительные корни. Проверьте знак дискриминанта.")
}

func numericEquality(latex string, parts []string) (*big.Rat, resultRow) {
	var previous *big.Rat
	for _, part := range parts {
		value, err := numericFormula(part)
		if isDomainError(err) {
			return nil, feedback(latex, "incorrect", err.Error())
		}
		if err != nil {
			return nil, unclearStep(latex)
		}
		if previous != nil && previous.Cmp(value) != 0 {
			return nil, feedback(latex, "incorrect", "Слева получается "+previous.RatString()+", справа "+value.RatString()+". Проверьте вычисление.")
		}
		previous = value
	}
	return previous, feedback(latex, "correct", "Вычисление верно.")
}

func (s *solutionReview) equation(latex string, parts []string) resultRow {
	options := formulaOptions{variable: true}
	left, leftErr := parseFormula(parts[0], options)
	right, rightErr := parseFormula(parts[1], options)
	if isDomainError(leftErr) {
		return feedback(latex, "incorrect", leftErr.Error())
	}
	if isDomainError(rightErr) {
		return feedback(latex, "incorrect", rightErr.Error())
	}
	if leftErr != nil || rightErr != nil || s.task.A == 0 {
		return unclearStep(latex)
	}
	if left.isScalar() && left[0].Sign() == 0 {
		left, right = right, left
	}
	standardForm := right.isScalar() && right[0].Sign() == 0
	if left.combine(right, true) != nil {
		return unclearStep(latex)
	}
	if left.isScalar() {
		return feedback(latex, "unchecked", "После упрощения переменная исчезла. Уточните, как эта строка связана с исходным уравнением.")
	}
	if left[2].Sign() == 0 {
		root := new(big.Rat).Quo(new(big.Rat).Neg(&left[0]), &left[1])
		if s.isRoot(scalar(root)) {
			return s.rootFeedback(latex)
		}
		return feedback(latex, "incorrect", "Из этой строки получается значение x, которое не подходит исходному уравнению. Проверьте переход.")
	}
	for i, coefficient := range []int{s.task.C, s.task.B} {
		before := new(big.Rat).Mul(&left[i], big.NewRat(int64(s.task.A), 1))
		after := new(big.Rat).Mul(&left[2], big.NewRat(int64(coefficient), 1))
		if before.Cmp(after) != 0 {
			return feedback(latex, "incorrect", "Проверьте знаки и коэффициенты после преобразования. Получилось другое квадратное уравнение.")
		}
	}
	if standardForm {
		s.working = left
	}
	return feedback(latex, "correct", "Эта запись равносильна исходному уравнению.")
}

var plusMinus = strings.NewReplacer("\\pm", "±", "\\mp", "±", "∓", "±")

func (s *solutionReview) root(latex, symbol string, parts []string) resultRow {
	s.noRoots = false
	index := -1
	if symbol == "x1" || symbol == "x2" {
		index = int(symbol[1] - '1')
		s.named[index] = true
		s.roots[index] = nil
	} else {
		s.unfinished = true
	}
	if s.task.A == 0 {
		return unclearStep(latex)
	}
	var candidates []*polynomial
	options := formulaOptions{
		radicand: s.task.Discriminant, coefficients: s.coefficients(), discriminant: s.discriminant(),
	}
	for _, part := range parts {
		expression := plusMinus.Replace(part)
		expressions := []string{expression}
		if count := strings.Count(expression, "±"); count == 1 {
			expressions = []string{strings.ReplaceAll(expression, "±", "+"), strings.ReplaceAll(expression, "±", "-")}
		} else if count > 1 {
			return unclearStep(latex)
		}
		next := make([]*polynomial, 0, len(expressions))
		for _, expression := range expressions {
			value, err := parseFormula(expression, options)
			if isDomainError(err) {
				return feedback(latex, "incorrect", err.Error())
			}
			if err != nil {
				return feedback(latex, "unchecked", "Не удалось проверить запись корня. Проверьте распознанную строку или упростите выражение.")
			}
			next = append(next, value)
		}
		if len(candidates) > 0 && !sameValues(candidates, next) {
			return feedback(latex, "incorrect", "При упрощении выражения для корня изменилось его значение. Проверьте вычисление.")
		}
		candidates = next
	}
	for _, candidate := range candidates {
		if !s.isRoot(candidate) {
			return feedback(latex, "incorrect", "Это значение не обращает исходное уравнение в ноль. Проверьте знаки и деление на 2a.")
		}
	}
	if s.task.Discriminant > 0 &&
		((len(candidates) == 2 && sameValue(candidates[0], candidates[1])) ||
			(len(candidates) == 1 && (symbol == "x1,2" || symbol == "x2,1"))) {
		return feedback(latex, "incorrect", "При положительном дискриминанте корни должны различаться.")
	}
	if len(candidates) == 2 {
		s.roots = [2]*polynomial{}
		s.named = [2]bool{}
		s.otherRoots = [2]*polynomial{candidates[0], candidates[1]}
		s.unfinished = false
		return feedback(latex, "correct", "Оба значения подходят исходному уравнению.")
	}
	if s.task.Discriminant == 0 && (symbol == "x1,2" || symbol == "x2,1") {
		s.named = [2]bool{}
		s.roots = [2]*polynomial{}
	}
	if index >= 0 {
		i := index
		label := [2]string{"x₁", "x₂"}[i]
		if other := s.roots[1-i]; s.task.Discriminant > 0 && other != nil && sameValue(other, candidates[0]) {
			return feedback(latex, "incorrect", "Это значение уже записано как другой корень. Найдите второй корень.")
		}
		s.roots[i] = candidates[0]
		s.unfinished = false
		if s.roots[1-i] != nil {
			return feedback(latex, "correct", label+" записан верно. Оба значения подходят исходному уравнению.")
		}
		if s.task.Discriminant > 0 {
			return feedback(latex, "correct", label+" записан верно. Проверьте и второй корень.")
		}
	} else {
		s.unfinished = false
		if s.otherRoots[0] == nil {
			s.otherRoots[0] = candidates[0]
		} else if !sameValue(s.otherRoots[0], candidates[0]) {
			s.otherRoots[1] = candidates[0]
			return feedback(latex, "correct", "Оба значения подходят исходному уравнению.")
		}
	}
	return s.rootFeedback(latex)
}

func sameValue(a, b *polynomial) bool {
	for i := range a {
		if a[i].Cmp(&b[i]) != 0 {
			return false
		}
	}
	return true
}

func sameValues(left, right []*polynomial) bool {
	if len(left) != len(right) {
		return false
	}
	if len(left) == 1 {
		return sameValue(left[0], right[0])
	}
	return (sameValue(left[0], right[0]) && sameValue(left[1], right[1])) ||
		(sameValue(left[0], right[1]) && sameValue(left[1], right[0]))
}

func (s *solutionReview) isRoot(value *polynomial) bool {
	square, err := multiply(value, value, s.task.Discriminant)
	if err != nil {
		return false
	}
	for i := range square {
		aTerm := new(big.Rat).Mul(&square[i], big.NewRat(int64(s.task.A), 1))
		bTerm := new(big.Rat).Mul(&value[i], big.NewRat(int64(s.task.B), 1))
		aTerm.Add(aTerm, bTerm)
		if i == 0 {
			aTerm.Add(aTerm, big.NewRat(int64(s.task.C), 1))
		}
		if aTerm.Sign() != 0 {
			return false
		}
	}
	return true
}

func (s *solutionReview) rootFeedback(latex string) resultRow {
	if s.task.Discriminant > 0 {
		return feedback(latex, "correct", "Это один из корней. При положительном дискриминанте проверьте и второй.")
	}
	return feedback(latex, "correct", "Значение x подходит исходному уравнению.")
}
