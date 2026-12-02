package main

import (
	"errors"
	"math/big"
	"regexp"
	"strings"
)

type resultRow struct {
	Line    int    `json:"line"`
	Latex   string `json:"latex"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

func stripMath(text string) string {
	text = strings.TrimSpace(text)
	for _, delimiters := range [][2]string{{"$$", "$$"}, {"$", "$"}, {"\\[", "\\]"}, {"\\(", "\\)"}} {
		first, last := delimiters[0], delimiters[1]
		if len(text) >= len(first)+len(last) && strings.HasPrefix(text, first) && strings.HasSuffix(text, last) {
			return strings.TrimSpace(text[len(first) : len(text)-len(last)])
		}
	}
	return text
}

var (
	ocrEnvironment = regexp.MustCompile(`^\\begin\{(array|aligned|alignedat|align\*?|gather(?:ed)?\*?|split|eqnarray\*?)\}`)
	arrayColumns   = regexp.MustCompile(`^\s*\{[lcr| ]+\}`)
	alignedColumns = regexp.MustCompile(`^\s*\{\d+\}`)
	ocrRowBreak    = regexp.MustCompile(`\\\\(?:[ \t]*\[[^\]\r\n]*\])?`)
	discriminantD  = regexp.MustCompile(`^\\(?:mathrm|text|mathbf)\{([^{}]+)\}$`)
)

func splitOcrLines(latex string) []string {
	source := stripMath(latex)
	if environment := ocrEnvironment.FindStringSubmatch(source); environment != nil {
		end := "\\end{" + environment[1] + "}"
		if strings.HasSuffix(source, end) {
			source = source[len(environment[0]) : len(source)-len(end)]
			switch environment[1] {
			case "array":
				source = arrayColumns.ReplaceAllString(source, "")
			case "alignedat":
				source = alignedColumns.ReplaceAllString(source, "")
			}
		}
	}
	var rows []string
	for _, raw := range ocrRowBreak.Split(source, -1) {
		if line := strings.TrimSpace(strings.ReplaceAll(raw, "&", "")); line != "" {
			rows = append(rows, line)
		}
	}
	if len(rows) == 1 && strings.Count(rows[0], "\n") > 0 {
		var lines []string
		equalities := 0
		for _, raw := range strings.Split(rows[0], "\n") {
			if line := strings.TrimSpace(raw); line != "" {
				lines = append(lines, line)
				if strings.Contains(line, "=") {
					equalities++
				}
			}
		}
		if equalities > 1 {
			return lines
		}
	}
	return rows
}

func checkDiscriminant(latex string, expected int, continuing bool) (resultRow, bool) {
	return checkDiscriminantValue(latex, big.NewRat(int64(expected), 1), continuing)
}

func checkDiscriminantValue(latex string, expected *big.Rat, continuing bool) (resultRow, bool) {
	row := resultRow{Latex: latex, Status: "unchecked"}
	parts := strings.Split(stripMath(latex), "=")
	left := strings.TrimSpace(discriminantD.ReplaceAllString(strings.TrimSpace(parts[0]), "$1"))
	switch strings.ToLower(left) {
	case "d", "д", "δ", "\\delta", "дискриминант":
	case "":
		if continuing && len(parts) > 1 {
			break
		}
		fallthrough
	default:
		row.Message = "Чтобы проверить дискриминант, начните строку с D = …"
		return row, false
	}

	if len(parts) < 2 || strings.TrimSpace(parts[len(parts)-1]) == "" {
		row.Message = "Допишите значение D или продолжите вычисление со знака =."
		return row, true
	}
	var previous *big.Rat
	for _, part := range parts[1:] {
		value, err := numericFormula(part)
		if errors.Is(err, errDivision) || errors.Is(err, errDomain) {
			row.Status, row.Message = "incorrect", err.Error()
			return row, true
		}
		if previous != nil && value != nil && previous.Cmp(value) != 0 {
			row.Status = "incorrect"
			row.Message = "В вычислении слева получается " + previous.RatString() + ", справа " + value.RatString() + "."
			return row, true
		}
		previous = value
	}
	if previous == nil {
		row.Message = "Запишите численное значение D или продолжите вычисление со знака =."
		return row, true
	}
	result := "D = " + previous.RatString()
	if previous.Cmp(expected) == 0 {
		row.Status, row.Message = "correct", result+" — верный дискриминант."
	} else {
		row.Status = "incorrect"
		row.Message = result + " не совпадает с дискриминантом задачи. Проверьте коэффициенты и знаки в b² − 4ac."
	}
	return row, true
}
