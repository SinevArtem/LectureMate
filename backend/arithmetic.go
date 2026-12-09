package main

import (
	"math/big"
	"regexp"
	"strings"
)

type arithmeticReview struct {
	expected *big.Rat
	previous *arithmeticValue
	trailing bool
	answer   bool
	mistake  bool
	// Guide is an error hint about the task itself, appended to the message
	// when the final answer does not match, e.g. how to check the formula used.
	Guide string
}

type arithmeticValue struct {
	value    *polynomial
	radicand int
}

func (v arithmeticValue) equals(other arithmeticValue) bool {
	return (v.radicand == other.radicand || (v.value.isScalar() && other.value.isScalar())) &&
		sameValue(v.value, other.value)
}

var (
	answerText       = regexp.MustCompile(`(?i)^\\(?:text|mathrm|mathbf|textbf)\{\s*((?:ответ|answer)[^{}]*)\}`)
	answerLabel      = regexp.MustCompile(`(?i)^(?:ответ|answer)\s*[:.=]?\s*`)
	arithmeticBox    = regexp.MustCompile(`^\\boxed\{(.*)\}$`)
	arithmeticOps    = strings.NewReplacer("{.}", ".", "\\colon", "/", ":", "/", "√", "\\sqrt", "\\lvert", "|", "\\rvert", "|")
	rootArgument     = regexp.MustCompile(`√\s*([0-9]+(?:[.,][0-9]+)?)`)
	mixedArithmetic  = regexp.MustCompile(`(^|[^0-9.])([0-9]+)\\frac\{([0-9]+)\}\{([0-9]+)\}`)
	arithmeticNumber = regexp.MustCompile(`^\(?[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+|[0-9]+/[+-]?[0-9]+|(?:[0-9]+)?\\frac(?:\{[+-]?[0-9]+\}|[0-9])(?:\{[+-]?[0-9]+\}|[0-9]))\)?$`)
	blankNumber      = regexp.MustCompile(`^[+-]?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)$`)
)

func compactArithmetic(text string) string {
	text = rootArgument.ReplaceAllString(text, "\\sqrt{$1}")
	return arithmeticOps.Replace(compactMath(text))
}

func exactArithmetic(text string) (arithmeticValue, error) {
	text = compactArithmetic(stripMath(text))
	text = mixedArithmetic.ReplaceAllString(text, `${1}(${2}+\frac{${3}}{${4}})`)
	value, radicand, err := parseFormulaWithRadicand(text, formulaOptions{surds: true})
	return arithmeticValue{value, radicand}, err
}

func blankDecimal(value *big.Rat, written string) string {
	_, decimals, _ := strings.Cut(written, ".")
	places := len(strings.TrimRight(decimals, "0"))
	return strings.Replace(value.FloatString(places), ".", ",", 1)
}

func splitAnswer(latex string) (string, bool) {
	line := answerText.ReplaceAllString(stripMath(latex), "$1 ")
	label := answerLabel.FindString(line)
	return strings.TrimPrefix(line, label), label != ""
}

func (s *arithmeticReview) solved() bool {
	return s.answer && !s.mistake
}

func (s *arithmeticReview) breakChain() {
	s.previous, s.trailing = nil, false
}

func (s *arithmeticReview) check(latex string) resultRow {
	return s.checkArithmetic(latex, false)
}

func (s *arithmeticReview) checkArithmetic(latex string, intermediate bool) resultRow {
	row := s.checkLine(latex, intermediate)
	if row.Status == "incorrect" {
		s.mistake = true
	}
	return row
}

func (s *arithmeticReview) checkLine(latex string, intermediate bool) resultRow {
	previous, trailing := s.previous, s.trailing
	s.breakChain()
	if len(latex) > 512 {
		return unclearStep(latex)
	}
	line, labelled := splitAnswer(latex)
	if labelled {
		s.answer = false
	}
	line = compactArithmetic(line)
	line = strings.TrimSuffix(line, ".")
	parts := strings.Split(line, "=")
	for i := range parts {
		parts[i] = strings.ReplaceAll(arithmeticBox.ReplaceAllString(parts[i], "$1"), "x", "*")
	}
	leading := len(parts) > 1 && parts[0] == ""
	if leading {
		parts = parts[1:]
	}
	unfinished := parts[len(parts)-1] == ""
	if unfinished {
		parts = parts[:len(parts)-1]
	}
	if len(parts) == 0 {
		return unclearStep(latex)
	}
	final := parts[len(parts)-1]
	number := arithmeticNumber.MatchString(final)
	continuing := !labelled && previous != nil && (leading || trailing)
	var value *arithmeticValue
	if continuing {
		value = previous
	}
	for _, part := range parts {
		parsed, err := exactArithmetic(part)
		if isDomainError(err) {
			return feedback(latex, "incorrect", err.Error())
		}
		if err != nil {
			return unclearStep(latex)
		}
		if value != nil && !value.equals(parsed) {
			if value.value.isScalar() && parsed.value.isScalar() {
				return feedback(latex, "incorrect", "Слева получается "+value.value[0].RatString()+", справа "+parsed.value[0].RatString()+". Проверьте вычисление.")
			}
			return feedback(latex, "incorrect", "Левая и правая части не равны. Проверьте вычисление.")
		}
		value = &parsed
	}
	s.previous, s.trailing = value, unfinished
	matches := value.value.isScalar() && value.value[0].Cmp(s.expected) == 0
	switch {
	case unfinished:
		return feedback(latex, "unchecked", "Продолжите вычисление после знака =.")
	case matches && blankNumber.MatchString(final):
		s.answer = true
		return feedback(latex, "correct", "Итоговый ответ верный. В бланк запишите "+blankDecimal(&value.value[0], final)+".")
	case matches && (number || labelled):
		return feedback(latex, "unchecked", "Значение верное. Для бланка запишите его целым числом или десятичной дробью.")
	case intermediate && (!value.value.isScalar() || value.value[0].Sign() < 0 || value.value[0].Cmp(big.NewRat(1, 1)) > 0):
		return feedback(latex, "incorrect", "Вероятность должна быть от 0 до 1.")
	case intermediate:
		return feedback(latex, "unchecked", "Запись вычислена. Отдельно укажите вероятность события из условия.")
	case number && (labelled || (!continuing && (len(parts) == 1 || leading))):
		if s.Guide != "" {
			return feedback(latex, "incorrect", "Ответ не совпадает с верным значением. "+s.Guide)
		}
		return feedback(latex, "incorrect", "Ответ не совпадает со значением выражения из условия. Проверьте вычисления.")
	case labelled:
		return feedback(latex, "unchecked", "Запишите целое число или десятичную дробь после слова «Ответ».")
	case len(parts) == 1 && !leading && !trailing:
		return feedback(latex, "unchecked", "Запишите следующее действие или итоговый ответ.")
	default:
		return feedback(latex, "correct", "Вычисление верно.")
	}
}
