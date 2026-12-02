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
	"\\qquad", "", "\\quad", "", "\\,", "", "\\!", "", "\\;", "", "\\:", "", "\\ ", "",
)

type mathParser struct {
	text  string
	pos   int
	depth int
}

func numericFormula(text string) (*big.Rat, error) {
	text = stripMath(text)
	if len(text) == 0 || len(text) > 256 {
		return nil, errFormula
	}
	text = mathNotation.Replace(text)
	text = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, text)
	p := mathParser{text: text}
	value, err := p.sum()
	if err != nil {
		return nil, err
	}
	if p.pos != len(p.text) {
		return nil, errFormula
	}
	return value, nil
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

func (p *mathParser) sum() (*big.Rat, error) {
	left, err := p.product()
	for err == nil && (p.peek() == '+' || p.peek() == '-') {
		op := p.peek()
		p.pos++
		right, nextErr := p.product()
		if nextErr != nil {
			return nil, nextErr
		}
		if op == '+' {
			left.Add(left, right)
		} else {
			left.Sub(left, right)
		}
		if !withinLimit(left) {
			return nil, errFormula
		}
	}
	return left, err
}

func isDigit(b byte) bool { return '0' <= b && b <= '9' }

func (p *mathParser) product() (*big.Rat, error) {
	left, err := p.unary()
	for err == nil {
		op := p.peek()
		switch {
		case op == '*' || op == '/':
			p.pos++
		case op == '(' || op == '{' || op == '[' || op == '\\' || isDigit(op):
			op = '*'
		default:
			return left, nil
		}
		right, nextErr := p.unary()
		if nextErr != nil {
			return nil, nextErr
		}
		if op == '/' {
			if right.Sign() == 0 {
				return nil, errDivision
			}
			left.Quo(left, right)
		} else {
			left.Mul(left, right)
		}
		if !withinLimit(left) {
			return nil, errFormula
		}
	}
	return left, err
}

func (p *mathParser) unary() (*big.Rat, error) {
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
			value.Neg(value)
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
	return power(base, exponent)
}

func (p *mathParser) group(open, close string) (*big.Rat, error) {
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

func (p *mathParser) argument() (*big.Rat, error) {
	if isDigit(p.peek()) {
		value := p.peek() - '0'
		p.pos++
		return new(big.Rat).SetInt64(int64(value)), nil
	}
	return p.group("{", "}")
}

func (p *mathParser) atom() (*big.Rat, error) {
	switch p.peek() {
	case '(':
		return p.group("(", ")")
	case '{':
		return p.group("{", "}")
	case '[':
		return p.group("[", "]")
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
		if right.Sign() == 0 {
			return nil, errDivision
		}
		value := left.Quo(left, right)
		if !withinLimit(value) {
			return nil, errFormula
		}
		return value, nil
	}
	if p.take("\\sqrt") {
		degree := big.NewRat(2, 1)
		if p.peek() == '[' {
			index, err := p.group("[", "]")
			if err != nil {
				return nil, err
			}
			if !index.IsInt() || index.Sign() == 0 {
				return nil, errFormula
			}
			degree = index
		}
		value, err := p.argument()
		if err != nil {
			return nil, err
		}
		return power(value, degree.Inv(degree))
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
	return value, nil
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
