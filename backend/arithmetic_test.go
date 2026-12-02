package main

import (
	"math/big"
	"strings"
	"testing"
)

func TestArithmeticReview(t *testing.T) {
	for _, test := range []struct {
		name   string
		lines  []string
		status []string
		solved bool
	}{
		{"exact mixed decimals", []string{`0{,}45 + \frac{7}{20} = 0,45 + 0,35`, `= \frac{4}{5}`, `\text{Ответ: } 0.80.`}, []string{"correct", "unchecked", "correct"}, true},
		{"line ending in equality", []string{"0,45 + 7/20 =", "0,45 + 0,35", "Ответ: 0,8"}, []string{"unchecked", "correct", "correct"}, true},
		{"exact fraction single answer", []string{`\boxed{8/10}`}, []string{"unchecked"}, false},
		{"labelled fraction still needs conversion", []string{"Ответ: 4/5"}, []string{"unchecked"}, false},
		{"standalone final result", []string{"=0,8"}, []string{"correct"}, true},
		{"equivalent unsimplified expression", []string{"0,45 + 7/20"}, []string{"unchecked"}, false},
		{"parallel computation", []string{"7:20 = 0,35", "0,45 + 0,35 = 0,8"}, []string{"correct", "correct"}, true},
		{"wrong continuation", []string{"0,45 + 7/20", "=0,7", "Ответ: 0,8"}, []string{"unchecked", "incorrect", "correct"}, false},
		{"incorrect intermediate value", []string{"0,45 + 0,35 = 0,85 = 0,8"}, []string{"incorrect"}, false},
		{"incorrect answer", []string{"Ответ: 0,7"}, []string{"incorrect"}, false},
		{"division by zero", []string{"0,8 : 0 = 0,8"}, []string{"incorrect"}, false},
		{"unreadable expression", []string{"0,45 + ..."}, []string{"unchecked"}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			review := arithmeticReview{expected: big.NewRat(4, 5)}
			for i, line := range test.lines {
				if row := review.check(line); row.Status != test.status[i] {
					t.Errorf("%q: got %s, want %s: %s", line, row.Status, test.status[i], row.Message)
				}
			}
			if review.solved() != test.solved {
				t.Errorf("solved = %t, want %t", review.solved(), test.solved)
			}
		})
	}
	for _, answer := range []string{`-1\frac{1}{2}`, `\frac{-3}{2}`} {
		review := arithmeticReview{expected: big.NewRat(-3, 2)}
		if row := review.check(answer); row.Status != "unchecked" || review.solved() {
			t.Errorf("%q: %#v", answer, row)
		}
		if row := review.check("-1.50"); row.Status != "correct" ||
			!strings.Contains(row.Message, "В бланк запишите -1,5.") || !review.solved() {
			t.Errorf("decimal after %q: %#v", answer, row)
		}
	}
}

func TestSurdReview(t *testing.T) {
	lines := []string{
		`(\sqrt{7} + 3)^2 - 6\sqrt{7} = 7 + 6\sqrt{7} + 9 - 6\sqrt{7}`,
		`\sqrt{28} = 2\sqrt{7}`,
		`7 + 9 = 16`,
	}
	review := arithmeticReview{expected: big.NewRat(16, 1)}
	for _, line := range lines {
		if row := review.check(line); row.Status != "correct" {
			t.Errorf("%s: %#v", line, row)
		}
	}
	if !review.solved() {
		t.Fatal("integer result was not credited")
	}
	review = arithmeticReview{expected: big.NewRat(13, 1)}
	if row := review.check(`√ 169 = \lvert-13\rvert = 13`); row.Status != "correct" || !review.solved() {
		t.Errorf("absolute value as a step in taking a root: %#v", row)
	}
	review = arithmeticReview{expected: big.NewRat(16, 1)}
	if row := review.check(`\sqrt{28} = 2\sqrt{8}`); row.Status != "incorrect" {
		t.Fatalf("mismatched radicals were not rejected: %#v", row)
	}
	if row := review.check("16"); row.Status != "correct" || review.solved() {
		t.Fatalf("a correct final answer should not hide a preceding error: %#v", row)
	}
}
