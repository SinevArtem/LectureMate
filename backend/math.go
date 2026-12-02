package main

import (
	"errors"
	"math/big"
	"strings"
	"unicode"
)

var (
	errFormula  = errors.New("unsupported arithmetic")
	errDivision = errors.New("В вычислении есть деление на ноль.")
	errDomain   = errors.New("Вычисление не определено в действительных числах.")
)

var mathNotation = strings.NewReplacer(
	"−", "-", "–", "-", "×", "*", "·", "*", "÷", "/", ",", ".",
	"²", "^{2}", "³", "^{3}", "\\times", "*", "\\cdot", "*", "\\div", "/",
	"\\dfrac", "\\frac", "\\tfrac", "\\frac", "\\left", "", "\\right", "",
	"\\Delta", "D", "\\delta", "D", "Δ", "D", "δ", "D",
	"\\qquad", "", "\\quad", "", "\\,", "", "\\!", "", "\\;", "", "\\:", "", "\\ ", "",
)

type mathParser struct {
	text    string
	pos     int
	depth   int
	options formulaOptions
}

// A formula contains coefficients of 1, x and x². When checking irrational
// roots, the same representation uses √D instead of x, with (√D)² = D.
type polynomial [3]big.Rat

type formulaOptions struct {
	variable     bool
	radicand     int
	surds        bool
	coefficients *polynomial
	discriminant *big.Rat
}

func scalar(value *big.Rat) *polynomial {
	p := new(polynomial)
	p[0].Set(value)
	return p
}

func (p *polynomial) isScalar() bool {
	return p[1].Sign() == 0 && p[2].Sign() == 0
}

func (p *polynomial) combine(other *polynomial, subtract bool) error {
	for i := range p {
		if subtract {
			p[i].Sub(&p[i], &other[i])
		} else {
			p[i].Add(&p[i], &other[i])
		}
		if !withinLimit(&p[i]) {
			return errFormula
		}
	}
	return nil
}

func multiply(left, right *polynomial, radicand int) (*polynomial, error) {
	result := new(polynomial)
	for i := range left {
		for j := range right {
			if left[i].Sign() == 0 || right[j].Sign() == 0 {
				continue
			}
			k := i + j
			value := new(big.Rat).Mul(&left[i], &right[j])
			if radicand > 0 && k >= 2 {
				value.Mul(value, big.NewRat(int64(radicand), 1))
				k -= 2
			}
			if k >= len(result) {
				return nil, errFormula
			}
			result[k].Add(&result[k], value)
			if !withinLimit(&result[k]) {
				return nil, errFormula
			}
		}
	}
	return result, nil
}

func divide(left, right *polynomial) (*polynomial, error) {
	if !right.isScalar() {
		return nil, errFormula
	}
	if right[0].Sign() == 0 {
		return nil, errDivision
	}
	for i := range left {
		left[i].Quo(&left[i], &right[0])
		if !withinLimit(&left[i]) {
			return nil, errFormula
		}
	}
	return left, nil
}

func numericFormula(text string) (*big.Rat, error) {
	value, err := parseFormula(text, formulaOptions{})
	if err != nil {
		return nil, err
	}
	return &value[0], nil
}

func compactMath(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		if r == 'Х' || r == 'х' || r == 'X' {
			return 'x'
		}
		return r
	}, mathNotation.Replace(text))
}

func parseFormula(text string, options formulaOptions) (*polynomial, error) {
	value, _, err := parseFormulaWithRadicand(text, options)
	return value, err
}

func parseFormulaWithRadicand(text string, options formulaOptions) (*polynomial, int, error) {
	text = stripMath(text)
	if len(text) == 0 || len(text) > 256 {
		return nil, 0, errFormula
	}
	p := mathParser{text: compactMath(text), options: options}
	value, err := p.sum()
	if err != nil {
		return nil, 0, err
	}
	if p.pos != len(p.text) {
		return nil, 0, errFormula
	}
	return value, p.options.radicand, nil
}

func (p *mathParser) peek() byte {
	if p.pos == len(p.text) {
		return 0
	}
	return p.text[p.pos]
}

func (p *mathParser) take(text string) bool {
	if !strings.HasPrefix(p.text[p.pos:], text) {
		return false
	}
	p.pos += len(text)
	return true
}

func withinLimit(value *big.Rat) bool {
	return value.Num().BitLen() <= 512 && value.Denom().BitLen() <= 512
}

func (p *mathParser) sum() (*polynomial, error) {
	left, err := p.product()
	for err == nil && (p.peek() == '+' || p.peek() == '-') {
		op := p.peek()
		p.pos++
		right, nextErr := p.product()
		if nextErr != nil {
			return nil, nextErr
		}
		if err := left.combine(right, op == '-'); err != nil {
			return nil, err
		}
	}
	return left, err
}

func isDigit(b byte) bool { return '0' <= b && b <= '9' }

func (p *mathParser) product() (*polynomial, error) {
	left, err := p.unary()
	for err == nil {
		op := p.peek()
		switch {
		case op == '*' || op == '/':
			p.pos++
		case op == '(' || op == '{' || op == '[' || op == '\\' || isDigit(op) || strings.ContainsRune("xabcdD", rune(op)):
			op = '*'
		default:
			return left, nil
		}
		right, nextErr := p.unary()
		if nextErr != nil {
			return nil, nextErr
		}
		if op == '/' {
			left, err = p.quotient(left, right)
		} else {
			left, err = multiply(left, right, p.options.radicand)
		}
	}
	return left, err
}

func (p *mathParser) unary() (*polynomial, error) {
	if p.depth >= 32 {
		return nil, errFormula
	}
	p.depth++
	defer func() { p.depth-- }()
	if p.take("+") {
		return p.unary()
	}
	if p.take("-") {
		value, err := p.unary()
		if err == nil {
			for i := range value {
				value[i].Neg(&value[i])
			}
		}
		return value, err
	}
	base, err := p.atom()
	if err != nil || !p.take("^") {
		return base, err
	}
	exponent, err := p.unary()
	if err != nil {
		return nil, err
	}
	if !exponent.isScalar() {
		return nil, errFormula
	}
	return p.raise(base, &exponent[0])
}

func (p *mathParser) raise(base *polynomial, exponent *big.Rat) (*polynomial, error) {
	if base.isScalar() {
		value, err := power(&base[0], exponent)
		if err == nil {
			return scalar(value), nil
		}
		if err == errFormula && p.options.surds && exponent.Cmp(big.NewRat(1, 2)) == 0 {
			return p.sqrtSurd(&base[0])
		}
		if err == errFormula && p.options.radicand > 0 && exponent.Cmp(big.NewRat(1, 2)) == 0 {
			ratio := new(big.Rat).Quo(&base[0], big.NewRat(int64(p.options.radicand), 1))
			if factor, err := power(ratio, exponent); err == nil {
				result := new(polynomial)
				result[1].Set(factor)
				return result, nil
			}
		}
		return nil, err
	}
	if p.options.surds {
		return p.integerSurdPower(base, exponent)
	}
	if exponent.Sign() == 0 {
		return scalar(big.NewRat(1, 1)), nil
	}
	if exponent.Cmp(big.NewRat(1, 1)) == 0 {
		return base, nil
	}
	if exponent.Cmp(big.NewRat(2, 1)) == 0 {
		return multiply(base, base, p.options.radicand)
	}
	return nil, errFormula
}

func (p *mathParser) group(open, close string) (*polynomial, error) {
	if !p.take(open) {
		return nil, errFormula
	}
	value, err := p.sum()
	if err != nil {
		return nil, err
	}
	if !p.take(close) {
		return nil, errFormula
	}
	return value, nil
}

func (p *mathParser) argument() (*polynomial, error) {
	if isDigit(p.peek()) {
		value := p.peek() - '0'
		p.pos++
		return scalar(big.NewRat(int64(value), 1)), nil
	}
	if p.options.coefficients != nil && strings.ContainsRune("abcdD", rune(p.peek())) {
		return p.atom()
	}
	return p.group("{", "}")
}

func (p *mathParser) atom() (*polynomial, error) {
	switch p.peek() {
	case '(':
		return p.group("(", ")")
	case '{':
		return p.group("{", "}")
	case '[':
		return p.group("[", "]")
	case '|':
		if p.options.surds {
			value, err := p.group("|", "|")
			if err != nil {
				return nil, err
			}
			if !value.isScalar() {
				return nil, errFormula
			}
			value[0].Abs(&value[0])
			return value, nil
		}
	case 'x':
		if p.options.variable {
			p.pos++
			value := new(polynomial)
			value[1].SetInt64(1)
			return value, nil
		}
	case 'a', 'b', 'c', 'd', 'D':
		if c := p.options.coefficients; c != nil {
			value := p.options.discriminant
			switch p.peek() {
			case 'a':
				value = &c[2]
			case 'b':
				value = &c[1]
			case 'c':
				value = &c[0]
			}
			p.pos++
			return scalar(value), nil
		}
	}
	if p.take("\\frac") {
		left, err := p.argument()
		if err != nil {
			return nil, err
		}
		right, err := p.argument()
		if err != nil {
			return nil, err
		}
		return p.quotient(left, right)
	}
	if p.take("\\sqrt") {
		degree := big.NewRat(2, 1)
		if p.peek() == '[' {
			index, err := p.group("[", "]")
			if err != nil {
				return nil, err
			}
			if !index.isScalar() || !index[0].IsInt() || index[0].Sign() == 0 {
				return nil, errFormula
			}
			degree = &index[0]
		}
		var value *polynomial
		var err error
		if p.options.surds && p.peek() == '(' {
			value, err = p.group("(", ")")
		} else {
			value, err = p.argument()
		}
		if err != nil {
			return nil, err
		}
		return p.raise(value, new(big.Rat).Inv(degree))
	}
	start := p.pos
	for isDigit(p.peek()) || p.peek() == '.' {
		p.pos++
	}
	if start == p.pos {
		return nil, errFormula
	}
	value, ok := new(big.Rat).SetString(p.text[start:p.pos])
	if !ok || !withinLimit(value) {
		return nil, errFormula
	}
	return scalar(value), nil
}

func power(base, exponent *big.Rat) (*big.Rat, error) {
	if !exponent.Num().IsInt64() || !exponent.Denom().IsInt64() {
		return nil, errFormula
	}
	n, degree := exponent.Num().Int64(), exponent.Denom().Int64()
	if n < -100 || n > 100 || degree > 100 {
		return nil, errFormula
	}
	if base.Sign() == 0 && n <= 0 {
		return nil, errDomain
	}
	if base.Sign() < 0 && degree%2 == 0 {
		return nil, errDomain
	}
	numerator, ok := exactRoot(base.Num(), degree)
	if !ok {
		return nil, errFormula
	}
	denominator, ok := exactRoot(base.Denom(), degree)
	if !ok {
		return nil, errFormula
	}
	if n < 0 {
		numerator, denominator, n = denominator, numerator, -n
	}
	exp := big.NewInt(n)
	value := new(big.Rat).SetFrac(numerator.Exp(numerator, exp, nil), denominator.Exp(denominator, exp, nil))
	if !withinLimit(value) {
		return nil, errFormula
	}
	return value, nil
}

func exactRoot(value *big.Int, degree int64) (*big.Int, bool) {
	if degree == 1 || value.Sign() == 0 {
		return new(big.Int).Set(value), true
	}
	absolute := new(big.Int).Abs(value)
	low := new(big.Int)
	high := new(big.Int).Lsh(big.NewInt(1), uint((int64(absolute.BitLen())+degree-1)/degree))
	mid, squared := new(big.Int), new(big.Int)
	exp, one := big.NewInt(degree), big.NewInt(1)
	for low.Cmp(high) <= 0 {
		mid.Add(low, high).Rsh(mid, 1)
		switch squared.Exp(mid, exp, nil).Cmp(absolute) {
		case -1:
			low.Add(mid, one)
		case 1:
			high.Sub(mid, one)
		default:
			if value.Sign() < 0 {
				mid.Neg(mid)
			}
			return mid, true
		}
	}
	return nil, false
}
