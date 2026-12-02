package main

import "math/big"

// Each formula uses one square-free radical. Its value has the exact form a+b√d.
func (p *mathParser) sqrtSurd(value *big.Rat) (*polynomial, error) {
	scaled := new(big.Int).Mul(value.Num(), value.Denom())
	const maxRadicand = 100_000_000
	if scaled.Sign() <= 0 || !scaled.IsInt64() || scaled.Int64() > maxRadicand {
		return nil, errFormula
	}
	radicand, factor := scaled.Int64(), int64(1)
	for root := int64(2); root*root <= radicand; root++ {
		square := root * root
		for radicand%square == 0 {
			radicand /= square
			factor *= root
		}
	}
	if p.options.radicand != 0 && p.options.radicand != int(radicand) {
		return nil, errFormula
	}
	p.options.radicand = int(radicand)
	result := new(polynomial)
	result[1].SetFrac(big.NewInt(factor), value.Denom())
	return result, nil
}

func (p *mathParser) quotient(left, right *polynomial) (*polynomial, error) {
	if right.isScalar() || !p.options.surds {
		return divide(left, right)
	}
	conjugate := new(polynomial)
	conjugate[0].Set(&right[0])
	conjugate[1].Neg(&right[1])
	denominator, err := multiply(right, conjugate, p.options.radicand)
	if err != nil {
		return nil, err
	}
	numerator, err := multiply(left, conjugate, p.options.radicand)
	if err != nil {
		return nil, err
	}
	return divide(numerator, denominator)
}

func (p *mathParser) integerSurdPower(base *polynomial, exponent *big.Rat) (*polynomial, error) {
	if !exponent.IsInt() || !exponent.Num().IsInt64() {
		return nil, errFormula
	}
	n := exponent.Num().Int64()
	if n < -100 || n > 100 {
		return nil, errFormula
	}
	result := scalar(big.NewRat(1, 1))
	if n < 0 {
		var err error
		base, err = p.quotient(result, base)
		if err != nil {
			return nil, err
		}
		n = -n
	}
	for range n {
		var err error
		result, err = multiply(result, base, p.options.radicand)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}
