package main

import (
	"fmt"
	"math/big"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// normalizeNumber reduces a numeric expression to an exact rational string
// when possible, so that e.g. "-58/10" and "-116/20" compare equal.
func normalizeNumber(text string) string {
	if v, err := exactArithmetic(text); err == nil && v.value.isScalar() {
		return v.value[0].RatString()
	}
	if r, ok := new(big.Rat).SetString(text); ok {
		return r.RatString()
	}
	return text
}

func normalizeEquation(eq string) string {
	if eq == "" {
		return ""
	}
	if parts := strings.Split(eq, "<x<"); len(parts) == 2 {
		return normalizeNumber(parts[0]) + "<x<" + normalizeNumber(parts[1])
	}
	if poly, err := equationDifference(eq); err == nil && poly[2].Sign() != 0 {
		coeffs := []*big.Rat{&poly[2], &poly[1], &poly[0]}
		lcm := func(a, b *big.Int) *big.Int {
			g := new(big.Int).GCD(nil, nil, a, b)
			if g.Sign() == 0 {
				return big.NewInt(1)
			}
			return new(big.Int).Quo(new(big.Int).Mul(a, b), g)
		}
		den := lcm(lcm(poly[2].Denom(), poly[1].Denom()), poly[0].Denom())
		ints := make([]*big.Int, 3)
		g := new(big.Int)
		for i, c := range coeffs {
			ints[i] = new(big.Int).Mul(c.Num(), new(big.Int).Quo(den, c.Denom()))
			g.GCD(nil, nil, g, ints[i])
		}
		if g.Sign() == 0 {
			g.SetInt64(1)
		}
		for i := range ints {
			ints[i].Quo(ints[i], g)
		}
		if ints[0].Sign() < 0 {
			for i := range ints {
				ints[i].Neg(ints[i])
			}
		}
		return fmt.Sprintf("%s,%s,%s", ints[0], ints[1], ints[2])
	}
	return eq
}

func normalizeFigure(f *taskFigure) string {
	if f == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString(f.Kind)
	for _, p := range f.Points {
		fmt.Fprintf(&b, "p%s=%d", p.Label, p.At)
	}
	for _, v := range f.Values {
		fmt.Fprintf(&b, "v%s;", normalizeNumber(v))
	}
	graphs := append([]graphPlot(nil), f.Graphs...)
	sort.Slice(graphs, func(i, j int) bool { return graphs[i].Label < graphs[j].Label })
	for _, g := range graphs {
		b.WriteString(g.Label)
		for _, p := range g.Points {
			fmt.Fprintf(&b, "(%.4f,%.4f)", p.X, p.Y)
		}
	}
	return b.String()
}

func taskFingerprint(item task) string {
	prompt, choicesRaw := "", []string(nil)
	var fig *taskFigure
	if item.Details != nil {
		prompt, choicesRaw, fig = item.Details.Prompt, item.Details.Choices, item.Details.Figure
	}
	figure := normalizeFigure(fig)
	answerFields := strings.Fields(item.Answer)
	// Matching tasks (assignment 11) specify the correspondence in graph order.
	if item.Kind == oge11Kind && len(answerFields) > 1 {
		return fmt.Sprintf("%s|%s|%s|%s|%v|%s", item.Kind, item.Topic, prompt, figure, choicesRaw, item.Answer)
	}
	choices := make([]string, len(choicesRaw))
	for i, c := range choicesRaw {
		choices[i] = normalizeNumber(c)
	}
	sort.Strings(choices)
	correct := normalizeNumber(item.Answer)
	if idx, err := strconv.Atoi(item.Answer); err == nil && idx >= 1 && idx <= len(choicesRaw) {
		correct = normalizeNumber(choicesRaw[idx-1])
	}
	return fmt.Sprintf("%s|%s|%s|%s|%s|%v|correct=%s",
		item.Kind, item.Topic, normalizeEquation(item.Equation), prompt, figure, choices, correct)
}

func TestGeneratedTasksAreUnique(t *testing.T) {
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
	seen := make(map[string][]string)
	for _, entry := range catalog.items {
		fp := taskFingerprint(entry.task)
		seen[fp] = append(seen[fp], entry.ID)
	}
	for fp, ids := range seen {
		if len(ids) > 1 {
			t.Errorf("duplicate tasks %v: %s", ids, fp)
		}
	}
}
